// Command adr_0034_migrated migrates a data folder from schema ADR-0033 to ADR-0034: it writes
// in shelf.json what the ADR-0032 migration gave the consumed rows (migrated.consumed_on, the
// value and the day it ran, ADR-0034), and sets schema_version there and in the open review
// requests. The data files do not change.
//
//	go run . [-requests <requests folder>] [-consumed-on <year> -on <YYYY-MM-DD>] <data folder>
//
// Without -consumed-on and -on (a folder that had no rows when migrated, as the template) it
// writes no migrated. It says how many consumed rows have that value, as a check; nothing is
// written unless every file can be migrated.
package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

const (
	from = "ADR-0033"
	to   = "ADR-0034"
)

var (
	files  = []string{"movies.csv", "video_games.csv", "books.csv", "technical_books.csv", "series.csv"}
	yearRe = regexp.MustCompile(`^\d{4}$`)
	dayRe  = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`)
)

// made is what the ADR-0032 migration wrote: the value and the day; empty, nothing.
type made struct{ value, on string }

// open are the statuses of a request still to be worked or applied.
var open = []string{"pending", "in_progress", "proposed"}

func main() {
	requests := flag.String("requests", "", "the review requests folder (.source/requests of media-shelf-data)")
	value := flag.String("consumed-on", "", "the year the ADR-0032 migration gave the consumed rows")
	on := flag.String("on", "", "the day the ADR-0032 migration ran, YYYY-MM-DD")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: adr_0034_migrated [-requests <requests folder>] [-consumed-on <year> -on <YYYY-MM-DD>] <data folder>")
		os.Exit(2)
	}
	if err := migrate(flag.Arg(0), *requests, made{*value, *on}); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("migrated to", to)
}

func migrate(dir, requestsDir string, mig made) error {
	if (mig.value == "") != (mig.on == "") {
		return errors.New("-consumed-on and -on go together")
	}
	if mig.value != "" && !yearRe.MatchString(mig.value) {
		return fmt.Errorf("-consumed-on %q is no year (YYYY)", mig.value)
	}
	if mig.on != "" && !dayRe.MatchString(mig.on) {
		return fmt.Errorf("-on %q is no day (YYYY-MM-DD)", mig.on)
	}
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
	if mig.value != "" {
		n, err := countValue(dir, mig.value)
		if err != nil {
			return err
		}
		fmt.Printf("%d consumed row(s) with consumed_on %s\n", n, mig.value)
		m["migrated"] = map[string]any{"consumed_on": map[string]string{"value": mig.value, "on": mig.on}}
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

// migrateRequests sets schema_version in the open requests of dir, returning the new content
// of each one it changes. A folder that does not exist has none.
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
		var req map[string]any
		if err := json.Unmarshal(raw, &req); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		if status, _ := req["status"].(string); !slices.Contains(open, status) {
			continue // a closed request is a record
		}
		req["schema_version"] = to
		b, err := json.MarshalIndent(req, "", "  ")
		if err != nil {
			return nil, err
		}
		out[path] = append(b, '\n')
	}
	return out, nil
}

// countValue counts the consumed rows of the media files whose consumed_on is value.
func countValue(dir, value string) (int, error) {
	n := 0
	for _, f := range files {
		raw, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			return 0, err
		}
		recs, err := csv.NewReader(strings.NewReader(string(raw))).ReadAll()
		if err != nil {
			return 0, fmt.Errorf("%s: %w", f, err)
		}
		if len(recs) == 0 {
			continue
		}
		on, consumed := slices.Index(recs[0], "consumed_on"), slices.Index(recs[0], "consumed")
		if on < 0 || consumed < 0 {
			return 0, fmt.Errorf("%s: no consumed or consumed_on column", f)
		}
		for _, r := range recs[1:] {
			if r[consumed] == "true" && r[on] == value {
				n++
			}
		}
	}
	return n, nil
}
