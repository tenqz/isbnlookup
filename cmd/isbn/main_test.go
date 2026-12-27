package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/tenqz/isbnlookup"
)

func TestTitle(t *testing.T) {
	const isbn = "978-0-306-40615-7"
	ctx := t.Context()
	var stdout, stderr bytes.Buffer
	lookup := func(gotCtx context.Context, gotISBN string) (string, error) {
		if gotCtx != ctx || gotISBN != isbn {
			t.Fatalf("lookup received context %v, ISBN %q", gotCtx, gotISBN)
		}
		return "An Example Title", nil
	}
	for _, args := range [][]string{{"--title", isbn}, {isbn}, {"--", isbn}} {
		stdout.Reset()
		stderr.Reset()
		if code := run(ctx, args, &stdout, &stderr, catalog{title: lookup}); code != 0 {
			t.Fatalf("args %v: exit %d: %s", args, code, &stderr)
		}
		if stdout.String() != "An Example Title\n" || stderr.Len() != 0 {
			t.Errorf("args %v: stdout = %q, stderr = %q", args, &stdout, &stderr)
		}
	}
}

func TestAuthors(t *testing.T) {
	const isbn = "9780306406157"
	for _, tt := range []struct {
		name    string
		authors []string
		output  string
	}{
		{"multiple authors", []string{"First Author", "Second Author"}, "First Author\nSecond Author\n"},
		{"unknown authors", nil, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			calls := 0
			source := catalog{authors: func(gotCtx context.Context, gotISBN string) ([]string, error) {
				calls++
				if gotCtx != ctx || gotISBN != isbn {
					t.Fatalf("unexpected context or ISBN %q", gotISBN)
				}
				return tt.authors, nil
			}}
			var stdout, stderr bytes.Buffer
			code := run(ctx, []string{"--author", isbn}, &stdout, &stderr, source)
			if code != 0 || calls != 1 || stdout.String() != tt.output || stderr.Len() != 0 {
				t.Errorf("exit %d, lookups %d, stdout = %q, stderr = %q", code, calls, &stdout, &stderr)
			}
		})
	}
}

func TestJSON(t *testing.T) {
	const isbn = "9780306406157"
	ctx := t.Context()
	calls := 0
	source := catalog{book: func(gotCtx context.Context, gotISBN string) (isbnlookup.Book, error) {
		calls++
		if gotCtx != ctx || gotISBN != isbn {
			t.Fatalf("unexpected context or ISBN %q", gotISBN)
		}
		return isbnlookup.Book{
			ISBN: isbn, Title: "Title \"with quotes\"", Authors: []string{},
			Publishers: []string{"Example Press"}, PublishDate: "2020",
		}, nil
	}}
	var stdout, stderr bytes.Buffer
	code := run(ctx, []string{"--json", isbn}, &stdout, &stderr, source)
	if code != 0 || calls != 1 || stderr.Len() != 0 {
		t.Fatalf("exit %d, lookups %d, stderr = %q", code, calls, &stderr)
	}
	var got map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	want := map[string]any{
		"isbn": isbn, "title": "Title \"with quotes\"", "authors": []any{},
		"publishers": []any{"Example Press"}, "publish_date": "2020",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("decoded output = %#v, want %#v", got, want)
	}
}

func TestLookupErrors(t *testing.T) {
	for _, tt := range []struct {
		name string
		isbn string
		err  error
		code int
	}{
		{"invalid ISBN", "1234551", fmt.Errorf("lookup: %w", isbnlookup.ErrInvalidISBN), 2},
		{"not found", "9780306406157", isbnlookup.ErrNotFound, 1},
		{"source failure", "9780306406157", errors.New("source unavailable"), 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			lookup := func(context.Context, string) (string, error) { return "", tt.err }
			code := run(t.Context(), []string{"--title", tt.isbn}, &stdout, &stderr, catalog{title: lookup})
			if code != tt.code || stdout.Len() != 0 || stderr.String() != tt.err.Error()+"\n" {
				t.Errorf("exit %d, stdout = %q, stderr = %q", code, &stdout, &stderr)
			}
		})
	}
}

func TestUsage(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		code int
	}{
		{"help", []string{"--help"}, 0},
		{"no arguments", nil, 2},
		{"no ISBN", []string{"--title"}, 2},
		{"unknown flag", []string{"--edition", "9780306406157"}, 2},
		{"mixed modes", []string{"--title", "9780306406157", "--author", "9780306406157"}, 2},
		{"JSON with another mode", []string{"--json", "9780306406157", "--author", "9780306406157"}, 2},
		{"repeated mode", []string{"--title", "9780306406157", "--title", "9780306406157"}, 2},
		{"two ISBNs", []string{"9780306406157", "9780306406157"}, 2},
		{"extra argument", []string{"--title", "9780306406157", "extra"}, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			// No catalog functions are installed: a lookup here would fail the test.
			code := run(t.Context(), tt.args, &stdout, &stderr, catalog{})
			message, other := &stderr, &stdout
			if tt.code == 0 {
				message, other = &stdout, &stderr
			}
			if code != tt.code || !strings.Contains(message.String(), usage) || other.Len() != 0 {
				t.Errorf("exit %d, stdout = %q, stderr = %q", code, &stdout, &stderr)
			}
		})
	}
}
