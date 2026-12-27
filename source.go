package isbnlookup

import (
	"context"
	"errors"
	"strings"
)

// ErrNotFound means the catalog has no title for the requested ISBN.
var ErrNotFound = errors.New("no book title found for this ISBN")

// Source resolves a normalized ISBN to an edition title. It may return an
// empty title for a missing edition or an error when the catalog is unavailable.
type Source func(ctx context.Context, isbn string) (string, error)

// Title validates the ISBN and fetches its title from this source.
func (s Source) Title(ctx context.Context, input string) (string, error) {
	isbn, err := Normalize(input)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if s == nil {
		return "", errors.New("no ISBN source configured")
	}
	title, err := s(ctx, isbn)
	if err != nil {
		return "", err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return "", ErrNotFound
	}
	return title, nil
}
