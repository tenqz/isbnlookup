package isbnlookup

import (
	"context"
	"regexp"
	"strings"
)

// Authors returns author names in catalog order. A known edition without
// author credits returns an empty slice. A missing edition returns ErrNotFound.
func Authors(ctx context.Context, isbn string) ([]string, error) {
	return defaultCatalog.authors(ctx, isbn)
}

type catalogRef struct {
	Key string `json:"key"`
}

type authorRef struct {
	Key    string     `json:"key"`
	Author catalogRef `json:"author"`
}

type authorCredits struct {
	Authors []authorRef  `json:"authors"`
	Works   []catalogRef `json:"works"`
}

var authorKey = regexp.MustCompile(`^/authors/OL[0-9]+A$`)
var workKey = regexp.MustCompile(`^/works/OL[0-9]+W$`)

func (c openLibraryCatalog) authors(ctx context.Context, input string) ([]string, error) {
	var credits authorCredits
	if _, err := c.edition(ctx, input, &credits); err != nil {
		return nil, err
	}
	return c.resolveAuthors(ctx, credits)
}

func (c openLibraryCatalog) resolveAuthors(ctx context.Context, credits authorCredits) ([]string, error) {
	names := []string{}
	seenAuthors := make(map[string]bool)
	addAuthors := func(refs []authorRef) error {
		for _, ref := range refs {
			key := ref.Key
			if key == "" {
				key = ref.Author.Key
			}
			if !authorKey.MatchString(key) || seenAuthors[key] {
				continue
			}
			seenAuthors[key] = true
			var author struct {
				Name string `json:"name"`
			}
			found, err := c.read(ctx, key, "author", &author)
			if err != nil {
				return err
			}
			if name := strings.TrimSpace(author.Name); found && name != "" {
				names = append(names, name)
			}
		}
		return nil
	}
	if err := addAuthors(credits.Authors); err != nil {
		return nil, err
	}
	if len(names) != 0 {
		return names, nil
	}
	seenWorks := make(map[string]bool)
	for _, work := range credits.Works {
		if !workKey.MatchString(work.Key) || seenWorks[work.Key] {
			continue
		}
		seenWorks[work.Key] = true
		var record authorCredits
		if _, err := c.read(ctx, work.Key, "work", &record); err != nil {
			return nil, err
		}
		if err := addAuthors(record.Authors); err != nil {
			return nil, err
		}
	}
	return names, nil
}
