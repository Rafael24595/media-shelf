// Command adr_0032_dates migrates a data folder from schema ADR-0031 to ADR-0032: it adds the
// columns consumed_on (after consumed) and created (after favorite) to the five media files,
// fills them, and sets schema_version in shelf.json and in the open review requests.
//
//	go run . [-requests <requests folder>] [-year <year>] <data folder>
//
// created is the date of the first commit of the data's git repository in which the row's
// id appears; without a repository (a template, a copy) it stays empty. consumed_on is the
// year (this one unless -year says another) for every consumed row, year only, so the
// migration's dates stand apart from the days set from now on; a row not consumed has none.
//
// The files are read and written as the data tools do (encoding/csv: minimal quoting, LF);
// before changing anything it checks that this reproduces each file byte for byte. Nothing is
// written unless every file can be migrated.
package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	from     = "ADR-0031"
	to       = "ADR-0032"
	consumed = "consumed"
	on       = "consumed_on"
	favorite = "favorite"
	created  = "created"
)

var files = []string{"movies.csv", "video_games.csv", "books.csv", "technical_books.csv", "series.csv"}

// open are the statuses of a request still to be worked or applied.
var open = []string{"pending", "in_progress", "proposed"}

func main() {
	requests := flag.String("requests", "", "the review requests folder (.source/requests of media-shelf-data)")
	year := flag.Int("year", time.Now().Year(), "the year given to the consumed rows")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: adr_0032_dates [-requests <requests folder>] [-year <year>] <data folder>")
		os.Exit(2)
	}
	firsts, err := firstSeen(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if err := migrate(flag.Arg(0), *requests, *year, firsts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("migrated to", to)
}

func migrate(dir, requestsDir string, year int, firsts map[string]string) error {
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
		migrated, s, err := migrateFile(data, strconv.Itoa(year), firsts)
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		fmt.Printf("%s: %d row(s), %d with created, %d consumed given %d\n", f, s.rows, s.created, s.consumed, year)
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

type stats struct{ rows, created, consumed int }

// migrateFile adds and fills the two columns in one file.
func migrateFile(data []byte, year string, firsts map[string]string) ([]byte, stats, error) {
	var s stats
	recs, err := read(data)
	if err != nil {
		return nil, s, err
	}
	if again, err := encode(recs); err != nil || !bytes.Equal(again, data) {
		return nil, s, errors.New("not written as the data tools write (encoding/csv, LF): migrate it by hand")
	}
	header := recs[0]
	for _, c := range []string{on, created} {
		if slices.Contains(header, c) {
			return nil, s, fmt.Errorf("the %s column already exists", c)
		}
	}
	at, fav, id := slices.Index(header, consumed), slices.Index(header, favorite), slices.Index(header, "id")
	if at < 0 || fav < 0 || id < 0 {
		return nil, s, fmt.Errorf("no %s, %s or id column", consumed, favorite)
	}
	for i, rec := range recs {
		onValue, createdValue := on, created
		if i > 0 {
			s.rows++
			onValue, createdValue = "", firsts[rec[id]]
			if rec[at] == "true" {
				onValue = year
				s.consumed++
			}
			if createdValue != "" {
				s.created++
			}
		}
		// created after favorite, then consumed_on after consumed (before it, so favorite's
		// index still holds)
		rec = slices.Insert(rec, fav+1, createdValue)
		recs[i] = slices.Insert(rec, at+1, onValue)
	}
	b, err := encode(recs)
	return b, s, err
}

// idPattern is an item's id, as the first field of a row.
var idPattern = regexp.MustCompile(`^[A-Z]{3}-[0-9]{4,}$`)

// firstSeen is, for each id in the five media files of the history of dir's git repository,
// the date (YYYY-MM-DD, of the commit's author) of the first commit in which it appears. Not
// a repository, or no git: none, and created stays empty.
func firstSeen(dir string) (map[string]string, error) {
	root, err := gitOut(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		fmt.Println("no git history: created stays empty")
		return map[string]string{}, nil
	}
	root = strings.TrimSpace(root)
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return nil, err
	}
	commits, err := gitOut(root, "log", "--reverse", "--format=%H %ad", "--date=short", "--", rel)
	if err != nil {
		return nil, err
	}
	firsts := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(commits), "\n") {
		hash, date, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		for _, f := range files {
			content, err := gitOut(root, "show", hash+":"+filepath.ToSlash(filepath.Join(rel, f)))
			if err != nil {
				continue // not in that commit
			}
			firstsOf(content, date, firsts)
		}
	}
	return firsts, nil
}

// firstsOf notes date for each id of a file's content not seen before.
func firstsOf(content, date string, firsts map[string]string) {
	recs, err := csv.NewReader(strings.NewReader(content)).ReadAll()
	if err != nil || len(recs) == 0 {
		return
	}
	id := slices.Index(recs[0], "id")
	if id < 0 {
		return
	}
	for _, rec := range recs[1:] {
		if id < len(rec) && idPattern.MatchString(rec[id]) {
			if _, seen := firsts[rec[id]]; !seen {
				firsts[rec[id]] = date
			}
		}
	}
}

func gitOut(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out.String(), nil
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

// migrateRequests sets schema_version in the open requests of dir, returning the new content
// of each one it changes. A folder that does not exist has none. Their operations need no
// change: a proposal that adds a row gets its created when applied (media-shelf-ui).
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
