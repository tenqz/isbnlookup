package isbnlookup

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
)

func TestLookupCombinesOneEditionWithAuthorNames(t *testing.T) {
	var editionRequests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/isbn/0140328726.json":
			editionRequests.Add(1)
			_, _ = io.WriteString(w, `{"title":"  Fantastic Mr. Fox  ","publishers":["Puffin"," ","Viking"],
				"publish_date":"October 1, 1988","authors":[{"key":"/authors/OL1A"}]}`)
		case "/authors/OL1A.json":
			_, _ = io.WriteString(w, `{"name":"Roald Dahl"}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	got, err := (openLibraryCatalog{server.URL, server.Client()}).lookup(t.Context(), "0-14-032872-6")
	want := Book{
		ISBN: "0140328726", Title: "Fantastic Mr. Fox", Authors: []string{"Roald Dahl"},
		Publishers: []string{"Puffin", "Viking"}, PublishDate: "October 1, 1988",
	}
	if err != nil || !reflect.DeepEqual(got, want) || editionRequests.Load() != 1 {
		t.Fatalf("Lookup = %+v, %v; edition requests = %d", got, err, editionRequests.Load())
	}
}

func TestLookupJSONForIncompleteEdition(t *testing.T) {
	catalog := authorTestCatalog(t, map[string]catalogReply{
		"/isbn/0140328726.json": {200, `{"title":"Anonymous"}`},
	})
	book, err := catalog.lookup(t.Context(), "0140328726")
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(book)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["authors"]) != "[]" || string(fields["publishers"]) != "[]" || fields["publish_date"] != nil {
		t.Fatalf("unexpected JSON for an incomplete edition: %s", data)
	}
}

func TestLookupErrors(t *testing.T) {
	catalog := authorTestCatalog(t, map[string]catalogReply{
		"/isbn/0140328726.json": {404, ""},
	})
	if _, err := Lookup(t.Context(), "1234551"); !errors.Is(err, ErrInvalidISBN) {
		t.Fatalf("invalid ISBN: got %v", err)
	}
	if _, err := catalog.lookup(t.Context(), "0140328726"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing edition: got %v", err)
	}
}

type metadataTestTransport func(*http.Request) (*http.Response, error)

func (f metadataTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// lookupEditionMetadata serves exactly one edition request and checks the public JSON shape.
func lookupEditionMetadata(t *testing.T, body string) (Book, map[string]json.RawMessage) {
	t.Helper()
	const path = "/isbn/0140328726.json"
	catalog := authorTestCatalog(t, map[string]catalogReply{
		path: {http.StatusOK, body},
	})
	base := catalog.client.Transport
	var requests atomic.Int32
	catalog.client.Transport = metadataTestTransport(func(req *http.Request) (*http.Response, error) {
		if requests.Add(1) != 1 || req.URL.String() != catalog.baseURL+path {
			t.Errorf("unexpected metadata request: %s", req.URL)
			return nil, errors.New("unexpected metadata request")
		}
		return base.RoundTrip(req)
	})
	book, err := catalog.lookup(t.Context(), "0-14-032872-6")
	if err != nil {
		t.Fatal(err)
	}
	if requests.Load() != 1 || book.ISBN != "0140328726" || book.Title != "Sample" {
		t.Fatalf("got %d requests and edition %+v", requests.Load(), book)
	}
	data, err := json.Marshal(book)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	return book, fields
}

func TestLookupEditionPageCount(t *testing.T) {
	for _, tt := range []struct {
		name string
		body string
		want int
		wire string
	}{
		{"integer", `{"title":"Sample","number_of_pages":384}`, 384, "384"},
		{"quoted integer", `{"title":"Sample","number_of_pages":"96"}`, 96, "96"},
		{"absent", `{"title":"Sample"}`, 0, ""},
		{"zero", `{"title":"Sample","number_of_pages":0}`, 0, ""},
		{"negative", `{"title":"Sample","number_of_pages":-1}`, 0, ""},
		{"unusable text", `{"title":"Sample","number_of_pages":"unpaged"}`, 0, ""},
		{"fractional", `{"title":"Sample","number_of_pages":12.5}`, 0, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			book, fields := lookupEditionMetadata(t, tt.body)
			if got := string(fields["pages"]); book.Pages != tt.want || got != tt.wire {
				t.Errorf("Pages = %d, JSON pages = %q; want %d, %q", book.Pages, got, tt.want, tt.wire)
			}
		})
	}
}

func TestLookupEditionLanguages(t *testing.T) {
	book, fields := lookupEditionMetadata(t, `{"title":"Sample","languages":[
		{"key":"/languages/fre"},{"key":"/subjects/history"},{"key":"/languages/eng"},{"key":"/languages/fre"}
	]}`)
	want := []string{"fre", "eng"}
	if !reflect.DeepEqual(book.Languages, want) || string(fields["languages"]) != `["fre","eng"]` {
		t.Errorf("Languages = %v, JSON languages = %s; want %v", book.Languages, fields["languages"], want)
	}

	for _, tt := range []struct {
		name string
		body string
	}{
		{"absent", `{"title":"Sample"}`},
		{"empty list", `{"title":"Sample","languages":[]}`},
		{"invalid keys", `{"title":"Sample","languages":[{},{"key":"/languages/"},{"key":"/works/OL1W"}]}`},
		{"invalid shape", `{"title":"Sample","languages":"unknown"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			book, fields := lookupEditionMetadata(t, tt.body)
			if len(book.Languages) != 0 || fields["languages"] != nil {
				t.Errorf("Languages = %v, JSON languages = %s; want omission", book.Languages, fields["languages"])
			}
		})
	}
}

func TestLookupEditionCoverURL(t *testing.T) {
	const url = "https://covers.openlibrary.org/b/id/42-L.jpg?default=false"
	for _, tt := range []struct {
		name string
		body string
		want string
	}{
		{"first usable ID", `{"title":"Sample","covers":[-1,0,42,99]}`, url},
		{"absent", `{"title":"Sample"}`, ""},
		{"empty list", `{"title":"Sample","covers":[]}`, ""},
		{"only placeholders", `{"title":"Sample","covers":[-1,0,-1]}`, ""},
		{"invalid shape", `{"title":"Sample","covers":"unknown"}`, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			book, fields := lookupEditionMetadata(t, tt.body)
			if book.CoverURL != tt.want {
				t.Errorf("CoverURL = %q; want %q", book.CoverURL, tt.want)
			}
			if tt.want == "" {
				if fields["cover_url"] != nil {
					t.Errorf("JSON cover_url = %s; want omission", fields["cover_url"])
				}
				return
			}
			var got string
			if err := json.Unmarshal(fields["cover_url"], &got); err != nil || got != tt.want {
				t.Errorf("JSON cover_url = %s, error = %v; want %q", fields["cover_url"], err, tt.want)
			}
		})
	}
}
