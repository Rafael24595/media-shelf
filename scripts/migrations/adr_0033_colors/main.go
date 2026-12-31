// Command adr_0033_colors migrates a data folder from schema ADR-0032 to ADR-0033: the schema
// gives each media type a colour (ADR-0033), which is not in the data, so the files do not
// change; it sets schema_version in shelf.json and in the open review requests.
//
//	go run . [-requests <requests folder>] <data folder>
//
// Nothing is written unless every file can be migrated.
package main

import (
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
	from = "ADR-0032"
	to   = "ADR-0033"
)

// open are the statuses of a request still to be worked or applied.
var open = []string{"pending", "in_progress", "proposed"}

func main() {
	requests := flag.String("requests", "", "the review requests folder (.source/requests of media-shelf-data)")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: adr_0033_colors [-requests <requests folder>] <data folder>")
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
