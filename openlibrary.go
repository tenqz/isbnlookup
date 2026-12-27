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

var defaultCatalog = openLibrarySource("https://openlibrary.org", &http.Client{Timeout: 10 * time.Second})

// Title returns the Open Library edition title for an ISBN-10 or ISBN-13.
// A missing edition returns ErrNotFound. Use a context deadline to shorten
// the default ten-second request timeout.
func Title(ctx context.Context, isbn string) (string, error) {
	return defaultCatalog.Title(ctx, isbn)
}

func openLibrarySource(baseURL string, client *http.Client) Source {
	return func(ctx context.Context, isbn string) (string, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/isbn/"+isbn+".json", nil)
		if err != nil {
			return "", err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "isbnlookup (github.com/tenqz/isbnlookup)")
		resp, err := client.Do(req)
		if err != nil {
			return "", fmt.Errorf("request Open Library edition: %w", err)
		}
		defer func() { _ = resp.Body.Close() }()

		switch resp.StatusCode {
		case http.StatusNotFound:
			return "", ErrNotFound
		case http.StatusOK:
			var edition struct {
				Title string `json:"title"`
			}
			if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&edition); err != nil {
				return "", fmt.Errorf("decode Open Library edition: %w", err)
			}
			if strings.TrimSpace(edition.Title) == "" {
				return "", errors.New("received an Open Library edition without a title")
			}
			return edition.Title, nil
		default:
			return "", fmt.Errorf("received HTTP %s from Open Library", resp.Status)
		}
	}
}
