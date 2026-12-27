package isbnlookup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type openLibraryCatalog struct {
	baseURL string
	client  *http.Client
}

var defaultCatalog = openLibraryCatalog{"https://openlibrary.org", &http.Client{Timeout: 10 * time.Second}}

// Title returns the Open Library edition title for an ISBN-10 or ISBN-13.
// A missing edition returns ErrNotFound. Use a context deadline to shorten
// the default ten-second request timeout.
func Title(ctx context.Context, isbn string) (string, error) {
	return defaultCatalog.title(ctx, isbn)
}

func (c openLibraryCatalog) title(ctx context.Context, isbn string) (string, error) {
	var edition struct {
		Title string `json:"title"`
	}
	if _, err := c.edition(ctx, isbn, &edition); err != nil {
		return "", err
	}
	return editionTitle(edition.Title)
}

func editionTitle(raw string) (string, error) {
	title := strings.TrimSpace(raw)
	if title == "" {
		return "", errors.New("received an Open Library edition without a title")
	}
	return title, nil
}

// edition fills dst and returns the normalized ISBN that selected the edition.
func (c openLibraryCatalog) edition(ctx context.Context, input string, dst any) (string, error) {
	isbn, err := Normalize(input)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	found, err := c.read(ctx, "/isbn/"+isbn, "edition", dst)
	if err != nil {
		return "", err
	}
	if !found {
		return "", ErrNotFound
	}
	return isbn, nil
}

func (c openLibraryCatalog) read(ctx context.Context, key, kind string, dst any) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+key+".json", nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "isbnlookup (github.com/tenqz/isbnlookup)")
	resp, err := c.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("request Open Library %s: %w", kind, err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusNotFound:
		return false, nil
	case http.StatusOK:
		if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(dst); err != nil {
			return false, fmt.Errorf("decode Open Library %s: %w", kind, err)
		}
		return true, nil
	default:
		return false, fmt.Errorf("received HTTP %s from Open Library", resp.Status)
	}
}
