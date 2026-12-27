package isbnlookup

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

type catalogReply struct {
	status int
	body   string
}

func authorTestCatalog(t *testing.T, replies map[string]catalogReply) openLibraryCatalog {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply, ok := replies[r.URL.Path]
		if !ok || r.Method != http.MethodGet {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(reply.status)
		_, _ = io.WriteString(w, reply.body)
	}))
	t.Cleanup(server.Close)
	return openLibraryCatalog{baseURL: server.URL, client: server.Client()}
}

func TestAuthorsPreferEditionCreditsInOrder(t *testing.T) {
	catalog := authorTestCatalog(t, map[string]catalogReply{
		"/isbn/0140328726.json": {200, `{
			"title":"A joint edition",
			"authors":[{"key":"/authors/OL2A"},{"key":"/authors/OL1A"},{"key":"/authors/OL2A"}],
			"works":[{"key":"/works/OL8W"}],
			"contributions":["Someone Else (Illustrator)"]
		}`},
		"/authors/OL1A.json": {200, `{"name":"Alice Jones"}`},
		"/authors/OL2A.json": {200, `{"name":"Zoë Smith"}`},
	})
	got, err := catalog.authors(t.Context(), "0-14-032872-6")
	want := []string{"Zoë Smith", "Alice Jones"}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("authors() = %q, %v; want %q", got, err, want)
	}
}

func TestAuthorsResolveWorkWhenEditionHasNoCredits(t *testing.T) {
	catalog := authorTestCatalog(t, map[string]catalogReply{
		"/isbn/9780140328721.json": {200, `{
			"title":"Joint work", "authors":[], "works":[{"key":"/works/OL8W"}]
		}`},
		"/works/OL8W.json": {200, `{"authors":[
			{"type":{"key":"/type/author_role"},"author":{"key":"/authors/OL2A"}},
			{"key":"/authors/OL1A"}
		]}`},
		"/authors/OL1A.json": {200, `{"name":"Alice Jones"}`},
		"/authors/OL2A.json": {200, `{"name":"Zoë Smith"}`},
	})
	got, err := catalog.authors(t.Context(), "9780140328721")
	want := []string{"Zoë Smith", "Alice Jones"}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("authors() = %q, %v; want %q", got, err, want)
	}
}

func TestAuthorsResolveWorkWhenEditionCreditsAreUnavailable(t *testing.T) {
	catalog := authorTestCatalog(t, map[string]catalogReply{
		"/isbn/0140328726.json": {200, `{"title":"An edition",
			"authors":[{"key":"/authors/OL1A"}],"works":[{"key":"/works/OL8W"}]}`},
		"/authors/OL1A.json": {404, ""},
		"/works/OL8W.json":   {200, `{"authors":[{"author":{"key":"/authors/OL2A"}}]}`},
		"/authors/OL2A.json": {200, `{"name":"Zoë Smith"}`},
	})
	got, err := catalog.authors(t.Context(), "0140328726")
	want := []string{"Zoë Smith"}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("authors() = %q, %v; want %q", got, err, want)
	}
}

func TestAuthorsAllowIncompleteCatalogMetadata(t *testing.T) {
	t.Run("edition without linked authors or works", func(t *testing.T) {
		catalog := authorTestCatalog(t, map[string]catalogReply{
			"/isbn/0140328726.json": {200, `{"title":"Anonymous","authors":[],"works":[]}`},
		})
		got, err := catalog.authors(t.Context(), "0140328726")
		if err != nil || len(got) != 0 {
			t.Fatalf("authors() = %q, %v; want no authors", got, err)
		}
	})
	t.Run("broken link alongside a known author", func(t *testing.T) {
		catalog := authorTestCatalog(t, map[string]catalogReply{
			"/isbn/0140328726.json": {200, `{"title":"An edition","authors":[
				{"key":"/authors/OL1A"},{"key":"/authors/OL2A"}
			]}`},
			"/authors/OL1A.json": {404, ""},
			"/authors/OL2A.json": {200, `{"name":"Zoë Smith"}`},
		})
		got, err := catalog.authors(t.Context(), "0140328726")
		want := []string{"Zoë Smith"}
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("authors() = %q, %v; want %q", got, err, want)
		}
	})
}

func TestAuthorsReturnLookupErrors(t *testing.T) {
	t.Run("invalid ISBN avoids network", func(t *testing.T) {
		catalog := authorTestCatalog(t, nil)
		_, err := catalog.authors(t.Context(), "9780140328720")
		if !errors.Is(err, ErrInvalidISBN) {
			t.Fatalf("authors() error = %v; want ErrInvalidISBN", err)
		}
	})
	t.Run("missing edition", func(t *testing.T) {
		catalog := authorTestCatalog(t, map[string]catalogReply{
			"/isbn/0140328726.json": {404, ""},
		})
		_, err := catalog.authors(t.Context(), "0140328726")
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("authors() error = %v; want ErrNotFound", err)
		}
	})
	t.Run("rate limited fetching author", func(t *testing.T) {
		catalog := authorTestCatalog(t, map[string]catalogReply{
			"/isbn/0140328726.json": {200, `{"title":"An edition","authors":[{"key":"/authors/OL1A"}]}`},
			"/authors/OL1A.json":    {429, ""},
		})
		_, err := catalog.authors(t.Context(), "0140328726")
		if err == nil || errors.Is(err, ErrNotFound) || !strings.Contains(err.Error(), "429") {
			t.Fatalf("authors() error = %v; want HTTP 429", err)
		}
	})
}

func TestTitleLookupRequestsOnlyTheEdition(t *testing.T) {
	catalog := authorTestCatalog(t, map[string]catalogReply{
		"/isbn/0140328726.json": {200, `{
			"title":"A title", "authors":[{"key":"/authors/OL1A"}], "works":[{"key":"/works/OL8W"}]
		}`},
	})
	got, err := catalog.title(t.Context(), "0140328726")
	if err != nil || got != "A title" {
		t.Fatalf("title() = %q, %v; want edition title", got, err)
	}
}
