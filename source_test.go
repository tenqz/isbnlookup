package isbnlookup_test

import (
	"context"
	"errors"
	"testing"

	"github.com/tenqz/isbnlookup"
)

func TestTitleUsesNormalizedISBN(t *testing.T) {
	ctx := t.Context()
	source := isbnlookup.Source(func(gotCtx context.Context, isbn string) (string, error) {
		if gotCtx != ctx || isbn != "9780140328721" {
			t.Fatalf("source received unexpected context or ISBN %q", isbn)
		}
		return "  Fantastic Mr. Fox  ", nil
	})
	title, err := source.Title(ctx, "978-0-14-032872-1")
	if err != nil || title != "Fantastic Mr. Fox" {
		t.Fatalf("Title() = %q, %v", title, err)
	}
}

func TestTitleSkipsSourceForInvalidISBNOrCanceledContext(t *testing.T) {
	source := isbnlookup.Source(func(context.Context, string) (string, error) {
		t.Fatal("source should not have been called")
		return "", nil
	})
	if _, err := source.Title(t.Context(), ""); !errors.Is(err, isbnlookup.ErrInvalidISBN) {
		t.Errorf("empty ISBN: got %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := source.Title(ctx, "0140328726"); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled context: got %v", err)
	}
}

func TestTitleDistinguishesMissingBooksFromSourceFailures(t *testing.T) {
	missing := isbnlookup.Source(func(context.Context, string) (string, error) { return "", nil })
	if _, err := missing.Title(t.Context(), "0140328726"); !errors.Is(err, isbnlookup.ErrNotFound) {
		t.Fatalf("missing title: got %v", err)
	}
	unavailable := errors.New("catalog unavailable")
	broken := isbnlookup.Source(func(context.Context, string) (string, error) { return "partial title", unavailable })
	if title, err := broken.Title(t.Context(), "0140328726"); title != "" || !errors.Is(err, unavailable) {
		t.Fatalf("source failure: got %q, %v", title, err)
	}
}
