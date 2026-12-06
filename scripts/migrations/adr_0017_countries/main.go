// Command adr_0017_countries migrates a data folder from schema ADR-0013 to ADR-0017: it
// inserts the `countries` column after `reviewed` in the four media files, moves the tags
// that stated a nationality to it (countries.go), and sets schema_version in shelf.json.
//
//	go run . <data folder>
//
// The files are read and written as the data tools do (encoding/csv: minimal quoting, LF);
// before changing anything it checks that this reproduces each file byte for byte, so the
// only differences are the ones made here. Each step is checked (every other field kept,
// only tags and countries changed, no moved tag left), and nothing is written unless every
// file can be migrated.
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
	from   = "ADR-0013"
	to     = "ADR-0017"
	column = "countries"
	after  = "reviewed"
)

var files = []string{"movies.csv", "video_games.csv", "books.csv", "series.csv"}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: adr_0017_countries <data folder>")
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
		migrated, moved, err := migrateFile(name, data)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fmt.Printf("%s: nationality tags moved to countries in %d row(s)\n", name, moved)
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

// migrateFile inserts the column and moves the tags of one file, returning the new file and
// how many records gained countries or lost a tag.
func migrateFile(name string, data []byte) ([]byte, int, error) {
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
	moved, err := moveTags(name, withColumn)
	if err != nil {
		return nil, 0, err
	}
	if err := checkMigrated(name, recs, withColumn); err != nil {
		return nil, 0, err
	}
	out, err := encode(withColumn)
	return out, moved, err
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

// insertColumn returns a copy of recs with an empty countries field after reviewed.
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
// its new place except tags, countries only where a tag was moved, and no moved tag left.
func checkMigrated(name string, before, after [][]string) error {
	if len(after) != len(before) {
		return fmt.Errorf("%d records became %d", len(before), len(after))
	}
	tagsAt := slices.Index(before[0], "tags")
	at := slices.Index(after[0], column)
	if tagsAt < 0 || at < 0 {
		return errors.New("tags or countries column missing")
	}
	moving := tagsOf(name)
	for i := range before {
		if len(after[i]) != len(before[i])+1 {
			return fmt.Errorf("record %d: %d fields became %d", i+1, len(before[i]), len(after[i]))
		}
		kept := slices.Delete(slices.Clone(after[i]), at, at+1)
		for j := range before[i] {
			if j != tagsAt && kept[j] != before[i][j] {
				return fmt.Errorf("record %d, field %d changed", i+1, j+1)
			}
		}
		if i == 0 {
			continue
		}
		for _, t := range split(after[i][tagsAt]) {
			if _, ok := moving[t]; ok {
				return fmt.Errorf("record %d still has the tag %s", i+1, t)
			}
		}
		if after[i][at] != "" && after[i][tagsAt] == before[i][tagsAt] {
			return fmt.Errorf("record %d has countries without a moved tag", i+1)
		}
	}
	return nil
}
