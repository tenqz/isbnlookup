package isbnlookup

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
)

// Optional catalog numbers may be quoted or malformed in older records.
func positiveCatalogInt(raw json.RawMessage) int {
	var number json.Number
	if err := json.Unmarshal(raw, &number); err != nil {
		return 0
	}
	value, err := strconv.Atoi(number.String())
	if err != nil || value < 1 {
		return 0
	}
	return value
}

var languageKey = regexp.MustCompile(`^/languages/([a-z]{3})$`)

func editionLanguages(raw json.RawMessage) []string {
	var refs []json.RawMessage
	if err := json.Unmarshal(raw, &refs); err != nil {
		return nil
	}
	var codes []string
	for _, entry := range refs {
		var ref catalogRef
		if err := json.Unmarshal(entry, &ref); err != nil {
			continue
		}
		match := languageKey.FindStringSubmatch(ref.Key)
		if match != nil && !slices.Contains(codes, match[1]) {
			codes = append(codes, match[1])
		}
	}
	return codes
}

func editionCoverURL(raw json.RawMessage) string {
	var covers []json.RawMessage
	if err := json.Unmarshal(raw, &covers); err != nil {
		return ""
	}
	for _, entry := range covers {
		if id := positiveCatalogInt(entry); id != 0 {
			return "https://covers.openlibrary.org/b/id/" + strconv.Itoa(id) + "-L.jpg?default=false"
		}
	}
	return ""
}
