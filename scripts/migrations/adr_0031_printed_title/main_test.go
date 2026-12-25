package main

import (
	"os"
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

// dataFolder writes a data folder at ADR-0030 with the given movies.csv.
func dataFolder(t *testing.T, movies string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0030"}`)
	writeFile(t, dir, "movies.csv", movies)
	writeFile(t, dir, "video_games.csv", "id,original_title,edition_title,platform\nGAM-0001,X,PS3:A|PS4:B,PS3|PS4\n")
	writeFile(t, dir, "books.csv", "id,original_title,edition_title\n")
	writeFile(t, dir, "technical_books.csv", "id,original_title,edition_title\n")
	writeFile(t, dir, "series.csv", "id,original_title,edition_title\nSER-0001,Y,Y\n")
	return dir
}

const polar = "id,original_title,edition_title,notes\nMOV-0001,The Polar Express,Blu-ray:Der Polarexpress|Blu-ray#2:Polar Express,\"two\nlines, \"\"quoted\"\"\"\n"

func TestMigrate(t *testing.T) {
	dir := dataFolder(t, polar)
	reqs := t.TempDir()
	writeFile(t, reqs, "REQ-1.json", `{"id":"REQ-1","status":"proposed","schema_version":"ADR-0030","proposal":{"operations":[
		{"op":"add_row","media":"movie","fields":{"original_title":"Tremors","edition_title":"Temblores"}},
		{"op":"update_row","media":"movie","id":"MOV-0001","changes":{"edition_title":{"from":"A","to":"B"}}},
		{"op":"add_entry","fields":{"reason":"needs_check"}}]}}`)
	closed := `{"id":"REQ-2","status":"applied","proposal":{"operations":[{"op":"add_row","fields":{"edition_title":"Old"}}]}}`
	writeFile(t, reqs, "REQ-2.json", closed)
	writeFile(t, reqs, "notes.txt", "not a request")
	require.Nil(t, migrate(dir, reqs))

	assert.Equal(t, "id,original_title,printed_title,notes\nMOV-0001,The Polar Express,Blu-ray:Der Polarexpress|Blu-ray#2:Polar Express,\"two\nlines, \"\"quoted\"\"\"\n", readFile(t, dir, "movies.csv"), "only the header changes")
	assert.Equal(t, "id,original_title,printed_title,platform\nGAM-0001,X,PS3:A|PS4:B,PS3|PS4\n", readFile(t, dir, "video_games.csv"))
	assert.Equal(t, "id,original_title,printed_title\n", readFile(t, dir, "books.csv"))
	assert.Equal(t, "{\n  \"schema_version\": \"ADR-0031\"\n}\n", readFile(t, dir, "shelf.json"))

	req := readFile(t, reqs, "REQ-1.json")
	assert.Inside(t, `"printed_title": "Temblores"`, req)
	assert.Inside(t, `"printed_title": {`, req)
	assert.Inside(t, `"schema_version": "ADR-0031"`, req)
	assert.NotInside(t, "edition_title", req)
	assert.Equal(t, closed, readFile(t, reqs, "REQ-2.json"), "a closed request is a record")

	err := migrate(dir, reqs)
	require.NotNil(t, err)
	assert.Inside(t, "starts from ADR-0030", err.Error(), "a second run refuses")
}

func TestMigrateWithoutRequests(t *testing.T) {
	dir := dataFolder(t, polar)
	require.Nil(t, migrate(dir, filepath.Join(t.TempDir(), "none")), "a requests folder that does not exist has none")
	require.Nil(t, migrate(dataFolder(t, polar), ""), "no requests folder given")
}

func TestMigrateWritesNothingWhenAFileFails(t *testing.T) {
	cases := map[string]string{
		"id,edition_title\r\nMOV-0001,A\r\n":    "CR found",
		"id,printed_title\nMOV-0001,A\n":        "already exists",
		"id,original_title\nMOV-0001,A\n":       "no edition_title column",
		"id,edition_title\nMOV-0001,\"A\"\n":    "not written as the data tools write",
		"id,edition_title\nMOV-0001,\"open,x\n": "quote",
	}
	for movies, want := range cases {
		dir := dataFolder(t, movies)
		err := migrate(dir, "")
		require.NotNil(t, err, want)
		assert.Inside(t, want, err.Error())
		assert.Equal(t, movies, readFile(t, dir, "movies.csv"), "unchanged: "+want)
		assert.Equal(t, "id,original_title,edition_title,platform\nGAM-0001,X,PS3:A|PS4:B,PS3|PS4\n", readFile(t, dir, "video_games.csv"), "the others unchanged too: "+want)
		assert.Equal(t, `{"schema_version": "ADR-0030"}`, readFile(t, dir, "shelf.json"))
	}

	dir := dataFolder(t, polar)
	reqs := t.TempDir()
	writeFile(t, reqs, "REQ-1.json", `{"status":"pending","proposal":{"operations":[{"fields":{"edition_title":"A","printed_title":"B"}}]}}`)
	err := migrate(dir, reqs)
	require.NotNil(t, err)
	assert.Inside(t, "names both", err.Error())
	assert.Equal(t, polar, readFile(t, dir, "movies.csv"), "a request that fails stops the whole migration")
}
