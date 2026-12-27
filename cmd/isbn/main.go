// Command isbn looks up a book's title by ISBN.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/tenqz/isbnlookup"
)

const usage = "Usage: isbn --title ISBN"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	status := run(ctx, os.Args[1:], os.Stdout, os.Stderr, isbnlookup.Title)
	stop()
	os.Exit(status)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, lookup func(context.Context, string) (string, error)) int {
	flags := flag.NewFlagSet("isbn", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {} // Route help to stdout and invalid usage to stderr below.
	isbn := flags.String("title", "", "look up the title for this ISBN")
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
	if *isbn == "" || flags.NArg() != 0 {
		_, _ = fmt.Fprintln(stderr, usage)
		return 2
	}

	title, err := lookup(ctx, *isbn)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		if errors.Is(err, isbnlookup.ErrInvalidISBN) {
			return 2
		}
		return 1
	}
	if _, err := fmt.Fprintln(stdout, title); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
