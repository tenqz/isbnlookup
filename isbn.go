// Package isbnlookup looks up book titles by ISBN.
package isbnlookup

import (
	"errors"
	"strings"
	"unicode"
)

// ErrInvalidISBN means the input is not a correctly formed ISBN-10 or ISBN-13.
var ErrInvalidISBN = errors.New("invalid ISBN: expected an ISBN-10 or ISBN-13 with a valid check digit")

// Normalize removes spaces and hyphens, uppercases the ISBN-10 check digit,
// and validates the checksum. It preserves the input's ISBN format.
func Normalize(input string) (string, error) {
	isbn := strings.Map(func(r rune) rune {
		switch {
		case r == '-' || unicode.IsSpace(r):
			return -1
		case r == 'x':
			return 'X'
		default:
			return r
		}
	}, input)
	switch len(isbn) {
	case 10:
		if validISBN10(isbn) {
			return isbn, nil
		}
	case 13:
		if validISBN13(isbn) {
			return isbn, nil
		}
	}
	return "", ErrInvalidISBN
}

func validISBN10(isbn string) bool {
	sum := 0
	for i := range len(isbn) {
		switch c := isbn[i]; {
		case c >= '0' && c <= '9':
			sum += int(c-'0') * (10 - i)
		case i == 9 && c == 'X':
			sum += 10
		default:
			return false
		}
	}
	return sum%11 == 0
}

func validISBN13(isbn string) bool {
	if !strings.HasPrefix(isbn, "978") && !strings.HasPrefix(isbn, "979") {
		return false
	}
	if strings.HasPrefix(isbn, "9790") { // Reserved for International Standard Music Numbers.
		return false
	}
	sum := 0
	for i := range len(isbn) {
		c := isbn[i]
		if c < '0' || c > '9' {
			return false
		}
		weight := 1
		if i%2 == 1 {
			weight = 3
		}
		sum += int(c-'0') * weight
	}
	return sum%10 == 0
}
