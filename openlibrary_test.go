package isbnlookup

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenLibraryFollowsEditionRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Accept") != "application/json" {
			t.Errorf("unexpected request: %s %s", r.Method, r.Header.Get("Accept"))
		}
		switch r.URL.Path {
		case "/isbn/9780140328721.json":
			http.Redirect(w, r, "/books/OL7353617M.json", http.StatusFound)
		case "/books/OL7353617M.json":
			_, _ = io.WriteString(w, `{"title":"Fantastic Mr Fox","subtitle":"An edition subtitle"}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	got, err := (openLibraryCatalog{server.URL, server.Client()}).title(t.Context(), "978-0-14-032872-1")
	if err != nil || got != "Fantastic Mr Fox" {
		t.Fatalf("Title() = %q, %v", got, err)
	}
}

func TestOpenLibraryErrors(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"missing edition", 404, "", ErrNotFound.Error()},
		{"rate limit", 429, "", "429"},
		{"catalog unavailable", 503, "", "503"},
		{"malformed JSON", 200, "{", "decode Open Library edition"},
		{"missing title", 200, `{"key":"/books/OL1M"}`, "without a title"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()
			got, err := (openLibraryCatalog{server.URL, server.Client()}).title(t.Context(), "0140328726")
			if got != "" || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Title() = %q, %v; want error containing %q", got, err, tt.want)
			}
			if errors.Is(err, ErrNotFound) != (tt.status == http.StatusNotFound) {
				t.Fatalf("unexpected error classification: %v", err)
			}
		})
	}
}

func TestTitleRejectsInputBeforeRequest(t *testing.T) {
	if _, err := Title(t.Context(), "1234551"); !errors.Is(err, ErrInvalidISBN) {
		t.Fatalf("invalid input: got %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Title(ctx, "0140328726"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled request: got %v", err)
	}
}
