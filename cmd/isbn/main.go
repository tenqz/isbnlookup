// Command isbn looks up book information by ISBN.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/tenqz/isbnlookup"
)

const usage = "Usage: isbn [--title | --author | --json] ISBN"

type catalog struct {
	title   func(context.Context, string) (string, error)
	authors func(context.Context, string) ([]string, error)
	book    func(context.Context, string) (isbnlookup.Book, error)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	status := run(ctx, os.Args[1:], os.Stdout, os.Stderr, catalog{
		title:   isbnlookup.Title,
		authors: isbnlookup.Authors,
		book:    isbnlookup.Lookup,
	})
	stop()
	os.Exit(status)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, source catalog) int {
	flags := flag.NewFlagSet("isbn", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {} // Route help to stdout and invalid usage to stderr below.

	var mode, isbn string
	selectMode := func(name string) func(string) error {
		return func(value string) error {
			if mode != "" {
				return errors.New("choose only one output mode")
			}
			mode, isbn = name, value
			return nil
		}
	}
	flags.Func("title", "look up the title", selectMode("title"))
	flags.Func("author", "list the authors", selectMode("author"))
	flags.Func("json", "print book details as JSON", selectMode("json"))
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			if _, err := fmt.Fprintln(stdout, usage); err != nil {
				_, _ = fmt.Fprintln(stderr, err)
				return 1
			}
			return 0
		}
		_, _ = fmt.Fprintln(stderr, usage)
		return 2
	}
	remaining := flags.Args()
	if mode == "" && len(remaining) == 1 {
		mode, isbn = "title", remaining[0]
		remaining = nil
	}
	if isbn == "" || len(remaining) != 0 {
		_, _ = fmt.Fprintln(stderr, usage)
		return 2
	}

	if err := source.writeResult(ctx, mode, isbn, stdout); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		if errors.Is(err, isbnlookup.ErrInvalidISBN) {
			return 2
		}
		return 1
	}
	return 0
}

func (source catalog) writeResult(ctx context.Context, mode, isbn string, stdout io.Writer) error {
	switch mode {
	case "json":
		book, err := source.book(ctx, isbn)
		if err != nil {
			return err
		}
		return json.NewEncoder(stdout).Encode(book)
	case "author":
		authors, err := source.authors(ctx, isbn)
		if err != nil {
			return err
		}
		for _, author := range authors {
			if _, err := fmt.Fprintln(stdout, author); err != nil {
				return err
			}
		}
		return nil
	default:
		title, err := source.title(ctx, isbn)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(stdout, title)
		return err
	}
}
