// Command adr_0019_wishlist migrates a data folder from schema ADR-0018 to ADR-0019: it
// creates wishlist.csv with only its header and sets schema_version in shelf.json.
//
//	go run . <data folder>
//
// A folder at another version, or that already has wishlist.csv, is refused. Nothing is
// written unless every check passes.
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
	from = "ADR-0018"
	to   = "ADR-0019"
	file = "wishlist.csv"
)

// header is the header of wishlist.csv at ADR-0019.
var header = strings.Join([]string{
	"id", "status", "priority", "media_type", "original_title", "creator", "release_date",
	"formats", "platform", "edition", "links", "notes", "created", "closed", "acquired_id",
}, ",")

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: adr_0019_wishlist <data folder>")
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
