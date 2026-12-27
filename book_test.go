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
