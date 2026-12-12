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

// dataFolder writes a data folder at ADR-0022 with the given video_games.csv.
func dataFolder(t *testing.T, games string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0022"}`)
	writeFile(t, dir, "movies.csv", "id,notes,countries,actors\nMOV-0001,\"two\nlines, \"\"quoted\"\"\",US,A|B\n")
	writeFile(t, dir, "video_games.csv", games)
	writeFile(t, dir, "books.csv", "id,countries,isbn,publisher,pages\nBOK-0001,US,,,\n")
	writeFile(t, dir, "technical_books.csv", "id,countries,isbn,publisher,pages\n")
	writeFile(t, dir, "series.csv", "id,countries,series_type,seasons,actors\nSER-0001,,series,1,\n")
	return dir
}

func TestMigrate(t *testing.T) {
	dir := dataFolder(t, "id,platform,condition,countries,platform2\nGAM-0003,PS3|Xbox 360,4,US,x\n")
	require.Nil(t, migrate(dir))

	assert.Equal(t, "id,notes,countries,edition_types,actors\nMOV-0001,\"two\nlines, \"\"quoted\"\"\",US,,A|B\n", readFile(t, dir, "movies.csv"))
	assert.Equal(t, "id,platform,condition,countries,edition_types,platform2\nGAM-0003,PS3|Xbox 360,4,US,,x\n",
		readFile(t, dir, "video_games.csv"), "no value changes, not even of the games with several platforms")
	assert.Equal(t, "id,countries,edition_types,isbn,publisher,pages\nBOK-0001,US,,,,\n", readFile(t, dir, "books.csv"))
	assert.Equal(t, "id,countries,edition_types,isbn,publisher,pages\n", readFile(t, dir, "technical_books.csv"))
	assert.Equal(t, "id,countries,edition_types,series_type,seasons,actors\nSER-0001,,,series,1,\n", readFile(t, dir, "series.csv"))
	assert.Equal(t, "{\n  \"schema_version\": \"ADR-0024\"\n}\n", readFile(t, dir, "shelf.json"))

	err := migrate(dir)
	require.NotNil(t, err)
	assert.Inside(t, "starts from ADR-0022", err.Error(), "a second run refuses")
}

func TestMigrateWritesNothingWhenAFileFails(t *testing.T) {
	cases := map[string]string{
		"id,countries\r\nGAM-0001,US\r\n":       "CR found",
		"id,countries,edition_types\nGAM-0001,US,\n": "already exists",
		"id,platform\nGAM-0001,PS3\n":           "no countries column",
		"id,countries\nGAM-0001,\"US\"\n":       "not written as the data tools write",
		"id,countries\nGAM-0001,\"open,US\n":    "quote",
	}
	for games, want := range cases {
		dir := dataFolder(t, games)
		err := migrate(dir)
		require.NotNil(t, err, games)
		assert.Inside(t, want, err.Error(), games)
		assert.Equal(t, games, readFile(t, dir, "video_games.csv"), "unchanged")
		assert.Equal(t, `{"schema_version": "ADR-0022"}`, readFile(t, dir, "shelf.json"), "unchanged")
		assert.Equal(t, "id,countries,isbn,publisher,pages\nBOK-0001,US,,,\n", readFile(t, dir, "books.csv"), "the other files too")
	}
}
