// Command adr_0031_printed_title migrates a data folder from schema ADR-0030 to ADR-0031: it
// renames the edition_title column of the five media files to printed_title, in the open
// review requests' proposals too, and sets schema_version in shelf.json. No value changes.
//
//	go run . [-requests <requests folder>] <data folder>
//
// The files are read and written as the data tools do (encoding/csv: minimal quoting, LF);
// before changing anything it checks that this reproduces each file byte for byte, so the
// only difference is the header. The open requests (pending, in_progress, proposed) name the
// column in the fields and changes of their operations, and take the new schema_version; a
// closed request is a record and stays as it is. Nothing is written unless every file can be
// migrated.
package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

const (
	from = "ADR-0030"
	to   = "ADR-0031"
	old  = "edition_title"
	name = "printed_title"
)

var files = []string{"movies.csv", "video_games.csv", "books.csv", "technical_books.csv", "series.csv"}

// open are the statuses of a request still to be worked or applied.
var open = []string{"pending", "in_progress", "proposed"}

func main() {
	requests := flag.String("requests", "", "the review requests folder (.source/requests of media-shelf-data)")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: adr_0031_printed_title [-requests <requests folder>] <data folder>")
		os.Exit(2)
	}
	if err := migrate(flag.Arg(0), *requests); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("migrated to", to)
}

func migrate(dir, requestsDir string) error {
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
	out := map[string][]byte{} // path -> new content
	for _, f := range files {
		path := filepath.Join(dir, f)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		migrated, rows, err := migrateFile(data)
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		fmt.Printf("%s: %s renamed %s, %d row(s)\n", f, old, name, rows)
		out[path] = migrated
	}
	if requestsDir != "" {
		changed, err := migrateRequests(requestsDir)
		if err != nil {
			return err
		}
		for path, b := range changed {
			out[path] = b
		}
		fmt.Printf("%d open request(s) migrated\n", len(changed))
	}
	m["schema_version"] = to
	manifestOut, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	out[manifest] = append(manifestOut, '\n')
	paths := make([]string, 0, len(out))
	for p := range out {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if err := os.WriteFile(p, out[p], 0o644); err != nil {
			return err
		}
	}
	return nil
}

// migrateFile renames the column in one file, returning the new file and its number of rows.
func migrateFile(data []byte) ([]byte, int, error) {
	recs, err := read(data)
	if err != nil {
		return nil, 0, err
	}
	if again, err := encode(recs); err != nil || !bytes.Equal(again, data) {
		return nil, 0, errors.New("not written as the data tools write (encoding/csv, LF): migrate it by hand")
	}
	header := recs[0]
	if slices.Contains(header, name) {
		return nil, 0, fmt.Errorf("the %s column already exists", name)
	}
	at := slices.Index(header, old)
	if at < 0 {
		return nil, 0, fmt.Errorf("no %s column", old)
	}
	header[at] = name
	b, err := encode(recs)
	return b, len(recs) - 1, err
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

// migrateRequests renames the column in the operations of the open requests of dir, returning
// the new content of each request it changes. A folder that does not exist has none.
func migrateRequests(dir string) (map[string][]byte, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		b, changed, err := migrateRequest(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		if changed {
			out[path] = b
		}
	}
	return out, nil
}

// migrateRequest renames the column in the fields and changes of an open request's
// operations and sets its schema_version; a closed one is left as it is.
func migrateRequest(raw []byte) ([]byte, bool, error) {
	var req map[string]any
	if err := json.Unmarshal(raw, &req); err != nil {
		return nil, false, err
	}
	status, _ := req["status"].(string)
	if !slices.Contains(open, status) {
		return nil, false, nil
	}
	if proposal, ok := req["proposal"].(map[string]any); ok {
		ops, _ := proposal["operations"].([]any)
		for i, op := range ops {
			o, ok := op.(map[string]any)
			if !ok {
				return nil, false, fmt.Errorf("operation %d is not an object", i+1)
			}
			for _, key := range []string{"fields", "changes"} {
				fields, ok := o[key].(map[string]any)
				if !ok {
					continue
				}
				if v, ok := fields[old]; ok {
					if _, both := fields[name]; both {
						return nil, false, fmt.Errorf("operation %d names both %s and %s", i+1, old, name)
					}
					fields[name] = v
					delete(fields, old)
				}
			}
		}
	}
	req["schema_version"] = to
	b, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		return nil, false, err
	}
	return append(b, '\n'), true, nil
}
