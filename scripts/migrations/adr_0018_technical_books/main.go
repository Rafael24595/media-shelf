// Command adr_0018_technical_books migrates a data folder from schema ADR-0017 to ADR-0018:
// it creates technical_books.csv with only its header and sets schema_version in shelf.json.
//
//	go run . <data folder>
//
// Technical books share the columns of books.csv, so the header is checked against the one
// books.csv has; a folder whose books.csv differs, or that already has technical_books.csv,
// is refused. Nothing is written unless every check passes.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	from = "ADR-0017"
	to   = "ADR-0018"
	file = "technical_books.csv"
)

// header is the header of books.csv at ADR-0017, which technical_books.csv shares.
var header = strings.Join([]string{
	"id", "original_title", "edition_title", "synopsis", "genre", "creator", "formats",
	"release_date", "consumed", "condition", "missing_items", "rating", "tags", "notes",
	"reviewed", "countries", "isbn", "publisher", "pages",
}, ",")

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: adr_0018_technical_books <data folder>")
		os.Exit(2)
	}
	if err := migrate(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("migrated to", to)
}

func migrate(dir string) error {
	manifest := filepath.Join(dir, "shelf.json")
	raw, err := os.ReadFile(manifest)
	if err != nil {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return fmt.Errorf("shelf.json: %w", err)
	}
	if m["schema_version"] != from {
		return fmt.Errorf("shelf.json: schema_version is %v, this migration starts from %s", m["schema_version"], from)
	}
	if err := checkBooksHeader(filepath.Join(dir, "books.csv")); err != nil {
		return err
	}
	target := filepath.Join(dir, file)
	if _, err := os.Stat(target); err == nil {
		return fmt.Errorf("%s already exists", file)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	m["schema_version"] = to
	manifestOut, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(target, []byte(header+"\n"), 0o644); err != nil {
		return err
	}
	return os.WriteFile(manifest, append(manifestOut, '\n'), 0o644)
}

// checkBooksHeader makes sure books.csv has the header technical_books.csv will copy.
func checkBooksHeader(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	first, _, _ := strings.Cut(string(data), "\n")
	if first != header {
		return fmt.Errorf("books.csv: header is not the ADR-0017 one, migrate it first:\n  got  %s\n  want %s", first, header)
	}
	return nil
}
