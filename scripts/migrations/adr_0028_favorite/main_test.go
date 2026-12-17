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
	require.Nil(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644))
}

func readFile(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	require.Nil(t, err)
	return string(b)
}

// dataFolder writes a data folder at ADR-0025 with the given video_games.csv.
func dataFolder(t *testing.T, games string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0025"}`)
	writeFile(t, dir, "movies.csv", "id,notes,edition_types,actors\nMOV-0001,\"two\nlines, \"\"quoted\"\"\",steelbook,A|B\n")
	writeFile(t, dir, "video_games.csv", games)
	writeFile(t, dir, "books.csv", "id,edition_types,isbn,publisher,pages\nBOK-0001,,,,\n")
	writeFile(t, dir, "technical_books.csv", "id,edition_types,isbn,publisher,pages\n")
	writeFile(t, dir, "series.csv", "id,edition_types,series_type,seasons,actors\nSER-0001,,series,1,\n")
	return dir
}

func TestMigrate(t *testing.T) {
	dir := dataFolder(t, "id,platform,edition_types,platform2\nGAM-0003,PS3|Xbox 360,PS3:collectors,x\n")
	require.Nil(t, migrate(dir))

	assert.Equal(t, "id,notes,edition_types,favorite,actors\nMOV-0001,\"two\nlines, \"\"quoted\"\"\",steelbook,,A|B\n", readFile(t, dir, "movies.csv"))
	assert.Equal(t, "id,platform,edition_types,favorite,platform2\nGAM-0003,PS3|Xbox 360,PS3:collectors,,x\n", readFile(t, dir, "video_games.csv"))
	assert.Equal(t, "id,edition_types,favorite,isbn,publisher,pages\nBOK-0001,,,,,\n", readFile(t, dir, "books.csv"))
	assert.Equal(t, "id,edition_types,favorite,isbn,publisher,pages\n", readFile(t, dir, "technical_books.csv"))
	assert.Equal(t, "id,edition_types,favorite,series_type,seasons,actors\nSER-0001,,,series,1,\n", readFile(t, dir, "series.csv"))
	assert.Equal(t, "{\n  \"schema_version\": \"ADR-0028\"\n}\n", readFile(t, dir, "shelf.json"))

	err := migrate(dir)
	require.NotNil(t, err)
	assert.Inside(t, "starts from ADR-0025", err.Error(), "a second run refuses")
}

func TestMigrateWritesNothingWhenAFileFails(t *testing.T) {
	cases := map[string]string{
		"id,edition_types\r\nGAM-0001,\r\n":       "CR found",
		"id,edition_types,favorite\nGAM-0001,,\n": "already exists",
		"id,platform\nGAM-0001,PS3\n":             "no edition_types column",
		"id,edition_types\nGAM-0001,\"x\"\n":      "not written as the data tools write",
		"id,edition_types\nGAM-0001,\"open,x\n":   "quote",
	}
	for games, want := range cases {
		dir := dataFolder(t, games)
		err := migrate(dir)
		require.NotNil(t, err, games)
		assert.Inside(t, want, err.Error(), games)
		assert.Equal(t, games, readFile(t, dir, "video_games.csv"), "unchanged")
		assert.Equal(t, `{"schema_version": "ADR-0025"}`, readFile(t, dir, "shelf.json"), "unchanged")
		assert.Equal(t, "id,edition_types,isbn,publisher,pages\nBOK-0001,,,,\n", readFile(t, dir, "books.csv"), "the other files too")
	}
}
