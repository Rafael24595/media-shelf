package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Rafael24595/go-assert/assert"
	"github.com/Rafael24595/go-assert/require"
)

// writeFile writes one data file of a test.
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

// dataFolder writes a data folder at ADR-0013 with the given movies.csv.
func dataFolder(t *testing.T, movies string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0013"}`)
	writeFile(t, dir, "movies.csv", movies)
	writeFile(t, dir, "video_games.csv", "id,tags,reviewed,platform,actors\nGAM-0019,hong-kong|open-world,false,PS3,\n")
	writeFile(t, dir, "books.csv", "id,tags,reviewed,isbn,publisher,pages\nBOK-0001,classic,true,,,\n")
	writeFile(t, dir, "series.csv", "id,tags,reviewed,series_type,seasons,actors\n")
	return dir
}

func TestMigrate(t *testing.T) {
	dir := dataFolder(t, "id,notes,tags,reviewed,actors\n"+
		"MOV-0001,\"two\nlines, \"\"quoted\"\"\",spanish-cinema|comedy,true,A|B\n"+
		"MOV-0002,,hong-kong|mexican-cinema|hong-kong-cinema,false,\n"+
		"MOV-0003,,hollywood|anime|nordic-noir,false,\n"+
		"MOV-0004,,spanish-director,false,\n")
	require.Nil(t, migrate(dir))

	assert.Equal(t, "id,notes,tags,reviewed,countries,actors\n"+
		"MOV-0001,\"two\nlines, \"\"quoted\"\"\",comedy,true,ES,A|B\n"+
		"MOV-0002,,,false,HK|MX,\n"+ // in the order of the tags, HK once
		"MOV-0003,,hollywood|anime|nordic-noir,false,,\n"+ // not nationalities
		"MOV-0004,,,false,,\n", // removed without a country
		readFile(t, dir, "movies.csv"))
	assert.Equal(t, "id,tags,reviewed,countries,platform,actors\nGAM-0019,hong-kong|open-world,false,,PS3,\n",
		readFile(t, dir, "video_games.csv"), "hong-kong stays on a game, where it is the setting")
	assert.Equal(t, "id,tags,reviewed,countries,isbn,publisher,pages\nBOK-0001,classic,true,,,,\n", readFile(t, dir, "books.csv"))
	assert.Equal(t, "id,tags,reviewed,countries,series_type,seasons,actors\n", readFile(t, dir, "series.csv"))
	assert.Equal(t, "{\n  \"schema_version\": \"ADR-0017\"\n}\n", readFile(t, dir, "shelf.json"))

	err := migrate(dir)
	require.NotNil(t, err)
	assert.Inside(t, "starts from ADR-0013", err.Error(), "a second run refuses")
}

func TestMigrateWritesNothingWhenAFileFails(t *testing.T) {
	cases := map[string]string{
		"id,tags,reviewed\r\nMOV-0001,,false\r\n":        "CR found",
		"id,tags,reviewed,countries\nMOV-0001,,false,\n": "already exists",
		"id,tags\nMOV-0001,\n":                           "no reviewed column",
		"id,tags,reviewed\nMOV-0001,\"x\",false\n":       "not written as the data tools write",
		"id,tags,reviewed\nMOV-0001,\"open,false\n":      "quote",
	}
	for movies, want := range cases {
		dir := dataFolder(t, movies)
		err := migrate(dir)
		require.NotNil(t, err, movies)
		assert.Inside(t, want, err.Error(), movies)
		assert.Equal(t, movies, readFile(t, dir, "movies.csv"), "unchanged")
		assert.Equal(t, `{"schema_version": "ADR-0013"}`, readFile(t, dir, "shelf.json"), "unchanged")
		assert.Equal(t, "id,tags,reviewed,isbn,publisher,pages\nBOK-0001,classic,true,,,\n", readFile(t, dir, "books.csv"), "the other files too")
	}
}

func TestMigrateRefusesAnotherVersion(t *testing.T) {
	dir := dataFolder(t, "id,tags,reviewed\n")
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0008"}`)
	err := migrate(dir)
	require.NotNil(t, err)
	assert.Inside(t, "schema_version is ADR-0008", err.Error())
}

func TestCheckMigratedCatchesWhatItShould(t *testing.T) {
	before := [][]string{{"id", "tags", "reviewed"}, {"MOV-0001", "drama", "false"}}
	good := [][]string{{"id", "tags", "reviewed", "countries"}, {"MOV-0001", "drama", "false", ""}}
	assert.Nil(t, checkMigrated("movies.csv", before, good))

	for what, after := range map[string][][]string{
		"field 1 changed":          {{"id", "tags", "reviewed", "countries"}, {"MOV-0002", "drama", "false", ""}},
		"still has the tag":        {{"id", "tags", "reviewed", "countries"}, {"MOV-0001", "drama|french-cinema", "false", "FR"}},
		"without a moved tag":      {{"id", "tags", "reviewed", "countries"}, {"MOV-0001", "drama", "false", "US"}},
		"2 records became 1":       {{"id", "tags", "reviewed", "countries"}},
		"3 fields became 3":        {{"id", "tags", "reviewed", "countries"}, {"MOV-0001", "drama", "false"}},
		"countries column missing": {{"id", "tags", "reviewed", "x"}, {"MOV-0001", "drama", "false", ""}},
	} {
		err := checkMigrated("movies.csv", before, after)
		require.NotNil(t, err, what)
		assert.Inside(t, what, err.Error())
	}
}

func TestEveryMovedTagHasAValidCode(t *testing.T) {
	for _, file := range files {
		for tag, code := range tagsOf(file) {
			if code == "" {
				assert.Equal(t, "spanish-director", tag, "only spanish-director moves without a country")
				continue
			}
			assert.True(t, len(code) == 2 && code[0] >= 'A' && code[0] <= 'Z' && code[1] >= 'A' && code[1] <= 'Z', "%s: %q", tag, code)
		}
	}
	_, onGames := tagsOf("video_games.csv")["hong-kong"]
	assert.False(t, onGames)
}
