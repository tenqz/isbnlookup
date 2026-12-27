package isbnlookup

import (
	"encoding/json"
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
