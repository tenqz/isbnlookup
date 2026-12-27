package isbnlookup_test

import (
	"errors"
	"testing"

	"github.com/tenqz/isbnlookup"
)

func TestNormalize(t *testing.T) {
	for input, want := range map[string]string{
		"978-0-14-032872-1": "9780140328721",
		" 0 14 032872 6 ":   "0140328726",
		"0-8044-2957-x":     "080442957X",
		"979-10-90636-07-1": "9791090636071",
	} {
		got, err := isbnlookup.Normalize(input)
		if err != nil || got != want {
			t.Errorf("Normalize(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
}

func TestNormalizeRejectsInvalidISBN(t *testing.T) {
	for _, input := range []string{
		"", " - ", "1234551", "9780140328722", "0140328727",
		"X804429570", "978014032872X", "97801/0328721",
		"4006381333931", "9790060115615",
	} {
		if got, err := isbnlookup.Normalize(input); got != "" || !errors.Is(err, isbnlookup.ErrInvalidISBN) {
			t.Errorf("Normalize(%q) = %q, %v; want ErrInvalidISBN", input, got, err)
		}
	}
}
