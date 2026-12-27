package isbnlookup

import (
	"context"
	"encoding/json"
	"strings"
)

// Book describes the edition identified by ISBN. Dates retain the catalog's
// precision, which can range from a year to a full publication date.
type Book struct {
	ISBN        string   `json:"isbn"`
	Title       string   `json:"title"`
	Authors     []string `json:"authors"`
	Publishers  []string `json:"publishers"`
	PublishDate string   `json:"publish_date,omitempty"`
	Pages       int      `json:"pages,omitempty"`
	Languages   []string `json:"languages,omitempty"`
	CoverURL    string   `json:"cover_url,omitempty"`
}

// Lookup returns an edition and its author credits from Open Library.
// The ISBN is normalized. Missing authors and publishers yield empty lists.
func Lookup(ctx context.Context, isbn string) (Book, error) {
	return defaultCatalog.lookup(ctx, isbn)
}

func (c openLibraryCatalog) lookup(ctx context.Context, input string) (Book, error) {
	var edition struct {
		authorCredits
		Title         string          `json:"title"`
		Publishers    []string        `json:"publishers"`
		PublishDate   string          `json:"publish_date"`
		NumberOfPages json.RawMessage `json:"number_of_pages"`
		Languages     json.RawMessage `json:"languages"`
		Covers        json.RawMessage `json:"covers"`
	}
	isbn, err := c.edition(ctx, input, &edition)
	if err != nil {
		return Book{}, err
	}
	title, err := editionTitle(edition.Title)
	if err != nil {
		return Book{}, err
	}
	authors, err := c.resolveAuthors(ctx, edition.authorCredits)
	if err != nil {
		return Book{}, err
	}
	publishers := make([]string, 0, len(edition.Publishers))
	for _, publisher := range edition.Publishers {
		if name := strings.TrimSpace(publisher); name != "" {
			publishers = append(publishers, name)
		}
	}
	return Book{
		ISBN: isbn, Title: title, Authors: authors,
		Publishers: publishers, PublishDate: strings.TrimSpace(edition.PublishDate),
		Pages:     positiveCatalogInt(edition.NumberOfPages),
		Languages: editionLanguages(edition.Languages),
		CoverURL:  editionCoverURL(edition.Covers),
	}, nil
}
