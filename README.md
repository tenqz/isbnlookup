<p align="center">
  <img src="assets/isbnlookup.svg" width="128" height="128" alt="A book with a barcode on its cover">
</p>
<h1 align="center">isbnlookup</h1>
<p align="center">Find a book’s title, authors, and publication details by ISBN, in Go or from the terminal.</p>
<p align="center">
  <a href="go.mod"><img alt="Go 1.26.4" src="https://img.shields.io/badge/Go-1.26.4-00ADD8?logo=go&amp;logoColor=white"></a>
  <a href="#usage"><img alt="Supports ISBN-10 and ISBN-13" src="https://img.shields.io/badge/ISBN-10%20%7C%2013-628b84"></a>
  <a href="https://openlibrary.org/dev/docs/api/books#isbn-api"><img alt="Catalog: Open Library" src="https://img.shields.io/badge/catalog-Open%20Library-665995"></a>
  <a href=".github/workflows/tests.yml"><img alt="CI runs go test with the race detector" src="https://img.shields.io/badge/CI-go%20test%20--race-416385"></a>
</p>

<p align="center">
  <img src="assets/isbn-title.gif" width="720" alt="The isbn CLI prints the title, author, and JSON metadata including page count, language, and cover URL for Fantastic Mr. Fox">
</p>

## Installation

From the repository root, install the CLI with Go 1.26.4 or later.

```sh
go install ./cmd/isbn
```

Go installs the executable in `GOBIN`, or in `$(go env GOPATH)/bin` by default. Include that directory in your `PATH` to run `isbn` from any folder.

To try the library from another Go module using a local checkout, run these commands from that module. Replace the example path with the directory containing this README.

```sh
go mod edit -replace github.com/tenqz/isbnlookup=/absolute/path/to/isbnlookup
go get github.com/tenqz/isbnlookup
```

## Usage

### From the terminal

```console
$ isbn 9780140328721
Fantastic Mr. Fox
$ isbn --author 9780140328721
Roald Dahl
$ isbn --json 9780140328721
{"isbn":"9780140328721","title":"Fantastic Mr. Fox","authors":["Roald Dahl"],"publishers":["Puffin"],"publish_date":"October 1, 1988","pages":96,"languages":["eng"],"cover_url":"https://covers.openlibrary.org/b/id/15152634-L.jpg?default=false"}
```

Pass just the ISBN to print the title, or use the explicit `--title` flag. `--author` prints one name per line in catalog order. It prints nothing when the edition has no known authors. `--json` writes one JSON object. The `authors` and `publishers` fields are always arrays. The optional `publish_date` string keeps the precision supplied by the catalog, including year-only dates.

The following fields appear when the edition supplies usable values.

| JSON field | Value |
| --- | --- |
| `pages` | Positive page count recorded for this edition. |
| `languages` | Open Library’s three-letter language codes in catalog order, such as `eng` or `fre`. |
| `cover_url` | Large JPEG URL for the first available cover ID listed on the edition. |

These fields come from the edition record and require no additional HTTP requests.

Errors go to standard error. Run `isbn --help` for usage, and quote an ISBN containing spaces.

### From Go

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/tenqz/isbnlookup"
)

func main() {
    book, err := isbnlookup.Lookup(context.Background(), "978-0-14-032872-1")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(book.Title, book.Authors)
}
```

Use `isbnlookup.Title(ctx, isbn)` for a title-only request or `isbnlookup.Authors(ctx, isbn)` for author names.

ISBN-10 works too. For example, `0140328726` identifies the same edition. Spaces and hyphens are accepted, as is a final `X` or `x` in an ISBN-10.

## Catalog and errors

Each lookup validates the ISBN and fetches its edition from Open Library without an API key. Title-only requests stop there. For author names, the library resolves the edition’s author records. If none are available, it checks the linked works for author credits. Publication details always come from the edition. The default timeout is ten seconds per HTTP request. Pass a context deadline to limit the entire lookup. [Open Library ISBN API](https://openlibrary.org/dev/docs/api/books#isbn-api)

| Result | Go API | CLI exit |
| --- | --- | --- |
| Edition found | Requested data and `nil` | `0` |
| Invalid ISBN | `isbnlookup.ErrInvalidISBN` | `2` |
| Edition missing from the catalog | `isbnlookup.ErrNotFound` | `1` |
| Timeout, rate limit, or catalog failure | Request or response error | `1` |

Use `errors.Is` for the two named errors. For tests or a private catalog, wrap a lookup function in `isbnlookup.Source` and call its `Title` method. The function receives a normalized ISBN and the caller’s context.

## Development

```sh
go test -race ./...
go vet ./...
golangci-lint run ./...
```

The tests use an in-process HTTP server and run offline. The GitHub Actions workflow checks formatting, runs `go vet`, and runs the tests with the race detector. [Tests workflow](.github/workflows/tests.yml)
