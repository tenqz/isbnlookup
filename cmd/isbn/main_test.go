package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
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
	if code := run(ctx, []string{"--title", isbn}, &stdout, &stderr, lookup); code != 0 {
		t.Fatalf("exit %d: %s", code, &stderr)
	}
	if stdout.String() != "An Example Title\n" || stderr.Len() != 0 {
		t.Errorf("stdout = %q, stderr = %q", &stdout, &stderr)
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
			code := run(t.Context(), []string{"--title", tt.isbn}, &stdout, &stderr, lookup)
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
		{"unknown flag", []string{"--author", "9780306406157"}, 2},
		{"extra argument", []string{"--title", "9780306406157", "extra"}, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			lookup := func(context.Context, string) (string, error) {
				t.Fatal("usage must not call the source")
				return "", nil
			}
			code := run(t.Context(), tt.args, &stdout, &stderr, lookup)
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
