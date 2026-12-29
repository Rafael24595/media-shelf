package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Rafael24595/go-assert/assert"
	"github.com/Rafael24595/go-assert/require"
)

func writeFile(t *testing.T, dir, name, body string) {
	t.Helper()
	require.Nil(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755))
	require.Nil(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644))
}

func readFile(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	require.Nil(t, err)
	return string(b)
}

const header = "id,original_title,consumed,favorite,actors\n"

// dataFolder writes a data folder at ADR-0031 with the given movies.csv.
func dataFolder(t *testing.T, dir, movies string) string {
	t.Helper()
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0031"}`)
	writeFile(t, dir, "movies.csv", movies)
	writeFile(t, dir, "video_games.csv", "id,original_title,consumed,favorite,platform\nGAM-0001,X,false,false,PS3\n")
	writeFile(t, dir, "books.csv", "id,original_title,consumed,favorite\n")
	writeFile(t, dir, "technical_books.csv", "id,original_title,consumed,favorite\n")
	writeFile(t, dir, "series.csv", "id,original_title,consumed,favorite\n")
	return dir
}

func TestMigrate(t *testing.T) {
	dir := dataFolder(t, t.TempDir(), header+"MOV-0001,Heat,true,false,Al Pacino\nMOV-0002,\"Two\nlines, \"\"quoted\"\"\",false,true,\n")
	writeFile(t, dir, "requests/REQ-0001.json", `{"id": "REQ-0001", "status": "proposed", "schema_version": "ADR-0031"}`)
	writeFile(t, dir, "requests/REQ-0002.json", `{"id": "REQ-0002", "status": "applied", "schema_version": "ADR-0030"}`)
	require.Nil(t, migrate(dir, filepath.Join(dir, "requests"), 2026, map[string]string{"MOV-0001": "2026-11-16", "GAM-0001": "2026-12-09"}))

	assert.Equal(t, "id,original_title,consumed,consumed_on,favorite,created,actors\n"+
		"MOV-0001,Heat,true,2026,false,2026-11-16,Al Pacino\n"+
		"MOV-0002,\"Two\nlines, \"\"quoted\"\"\",false,,true,,\n", readFile(t, dir, "movies.csv"),
		"after consumed and after favorite; the year for a consumed row; the first date seen; nothing else changed")
	assert.Equal(t, "id,original_title,consumed,consumed_on,favorite,created,platform\nGAM-0001,X,false,,false,2026-12-09,PS3\n", readFile(t, dir, "video_games.csv"))
	assert.Equal(t, "id,original_title,consumed,consumed_on,favorite,created\n", readFile(t, dir, "books.csv"))
	assert.Inside(t, `"schema_version": "ADR-0032"`, readFile(t, dir, "shelf.json"))
	assert.Inside(t, `"schema_version": "ADR-0032"`, readFile(t, dir, "requests/REQ-0001.json"), "an open request")
	assert.Equal(t, `{"id": "REQ-0002", "status": "applied", "schema_version": "ADR-0030"}`, readFile(t, dir, "requests/REQ-0002.json"), "a closed one is a record")
}

func TestMigrateOnlyFromTheSchemaBefore(t *testing.T) {
	dir := dataFolder(t, t.TempDir(), header)
	require.Nil(t, migrate(dir, "", 2026, nil))
	assert.NotNil(t, migrate(dir, "", 2026, nil), "not twice")
}

func TestMigrateWritesNothingWhenAFileFails(t *testing.T) {
	dir := dataFolder(t, t.TempDir(), header+"MOV-0001,Heat,true,false,Al Pacino\n")
	writeFile(t, dir, "series.csv", "id,original_title,consumed,favorite\r\nSER-0001,Y,true,false\r\n") // CRLF
	before := readFile(t, dir, "movies.csv")
	assert.NotNil(t, migrate(dir, "", 2026, nil))
	assert.Equal(t, before, readFile(t, dir, "movies.csv"))
	assert.Inside(t, "ADR-0031", readFile(t, dir, "shelf.json"))
}

func TestMigrateRefusesAColumnThatExists(t *testing.T) {
	dir := dataFolder(t, t.TempDir(), "id,original_title,consumed,consumed_on,favorite\n")
	err := migrate(dir, "", 2026, nil)
	require.NotNil(t, err)
	assert.Inside(t, "consumed_on", err.Error())
}

// The first commit each id appears in, from a real repository: the data in a subfolder, rows
// added over three commits, one removed and added again (its first date stands).
func TestFirstSeenFromTheHistory(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	repo := t.TempDir()
	git := func(date string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date+"T12:00:00Z", "GIT_COMMITTER_DATE="+date+"T12:00:00Z",
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		require.Nil(t, err, string(out))
	}
	git("2026-11-16", "init", "-q")
	data := filepath.Join(repo, "data")
	commit := func(date, movies string) {
		dataFolder(t, data, movies)
		git(date, "add", "-A")
		git(date, "commit", "-q", "-m", date)
	}
	commit("2026-11-16", header+"MOV-0001,Heat,true,false,\n")
	commit("2026-12-09", header+"MOV-0001,Heat,true,false,\nMOV-0002,Alien,false,false,\n")
	commit("2026-12-12", header+"MOV-0002,Alien,false,false,\n")                            // MOV-0001 removed
	commit("2026-12-14", header+"MOV-0002,Alien,false,false,\nMOV-0001,Heat,true,false,\n") // and back
	writeFile(t, repo, "README.md", "not data")
	git("2026-12-20", "add", "-A")
	git("2026-12-20", "commit", "-q", "-m", "docs")

	firsts, err := firstSeen(data)
	require.Nil(t, err)
	assert.Equal(t, "2026-11-16", firsts["MOV-0001"])
	assert.Equal(t, "2026-12-09", firsts["MOV-0002"])
	assert.Equal(t, "2026-11-16", firsts["GAM-0001"], "every media file")
	assert.Equal(t, 3, len(firsts))

	none, err := firstSeen(t.TempDir())
	require.Nil(t, err, "not a repository: no dates, not an error")
	assert.Equal(t, 0, len(none))
}
