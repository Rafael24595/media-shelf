// Command adr_0024_edition_types migrates a data folder from schema ADR-0022 to ADR-0024: it
// inserts the empty `edition_types` column after `countries` in the five media files and sets
// schema_version in shelf.json. No value changes: unprefixed values keep their meaning, and
// moving what notes say of copies into the new fields is left to the owner.
//
//	go run . <data folder>
//
// The files are read and written as the data tools do (encoding/csv: minimal quoting, LF);
// before changing anything it checks that this reproduces each file byte for byte, so the
// only difference is the new column. Nothing is written unless every file can be migrated.
package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

const (
	from   = "ADR-0022"
	to     = "ADR-0024"
	column = "edition_types"
	after  = "countries"
)

var files = []string{"movies.csv", "video_games.csv", "books.csv", "technical_books.csv", "series.csv"}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: adr_0024_edition_types <data folder>")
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
	out := map[string][]byte{}
	for _, name := range files {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		migrated, rows, err := migrateFile(data)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fmt.Printf("%s: %s column added to %d row(s)\n", name, column, rows)
		out[name] = migrated
	}
	m["schema_version"] = to
	manifestOut, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	out["shelf.json"] = append(manifestOut, '\n')
	for _, name := range append(slices.Clone(files), "shelf.json") {
		if err := os.WriteFile(filepath.Join(dir, name), out[name], 0o644); err != nil {
			return err
		}
	}
	return nil
}

// migrateFile inserts the column in one file, returning the new file and its number of rows.
func migrateFile(data []byte) ([]byte, int, error) {
	recs, err := read(data)
	if err != nil {
		return nil, 0, err
	}
	if again, err := encode(recs); err != nil || !bytes.Equal(again, data) {
		return nil, 0, errors.New("not written as the data tools write (encoding/csv, LF): migrate it by hand")
	}
	withColumn, err := insertColumn(recs)
	if err != nil {
		return nil, 0, err
	}
	if err := checkMigrated(recs, withColumn); err != nil {
		return nil, 0, err
	}
	out, err := encode(withColumn)
	return out, len(recs) - 1, err
}

func read(data []byte) ([][]string, error) {
	if bytes.Contains(data, []byte("\r")) {
		return nil, errors.New("CR found: the data uses LF line endings")
	}
	recs, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) == 0 {
		return nil, errors.New("no header")
	}
	return recs, nil
}

func encode(recs [][]string) ([]byte, error) {
	var out bytes.Buffer
	w := csv.NewWriter(&out)
	if err := w.WriteAll(recs); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// insertColumn returns a copy of recs with an empty edition_types field after countries.
func insertColumn(recs [][]string) ([][]string, error) {
	header := recs[0]
	if slices.Contains(header, column) {
		return nil, fmt.Errorf("the %s column already exists", column)
	}
	at := slices.Index(header, after)
	if at < 0 {
		return nil, fmt.Errorf("no %s column", after)
	}
	out := make([][]string, len(recs))
	for i, rec := range recs {
		value := ""
		if i == 0 {
			value = column
		}
		out[i] = slices.Insert(slices.Clone(rec), at+1, value)
	}
	return out, nil
}

// checkMigrated verifies the result against the original: same records, every field kept in
// its new place, and the new field empty.
func checkMigrated(before, after [][]string) error {
	if len(after) != len(before) {
		return fmt.Errorf("%d records became %d", len(before), len(after))
	}
	at := slices.Index(after[0], column)
	if at < 0 {
		return errors.New("edition_types column missing")
	}
	for i := range before {
		if len(after[i]) != len(before[i])+1 {
			return fmt.Errorf("record %d: %d fields became %d", i+1, len(before[i]), len(after[i]))
		}
		if i > 0 && after[i][at] != "" {
			return fmt.Errorf("record %d: edition_types is not empty", i+1)
		}
		if !slices.Equal(slices.Delete(slices.Clone(after[i]), at, at+1), before[i]) {
			return fmt.Errorf("record %d changed", i+1)
		}
	}
	return nil
}
