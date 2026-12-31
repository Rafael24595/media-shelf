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

const movies = "id,consumed,consumed_on\nMOV-0001,true,2026\nMOV-0002,true,2026-12-30\nMOV-0003,false,\n"

// dataFolder writes a data folder at ADR-0033.
func dataFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0033"}`)
	writeFile(t, dir, "movies.csv", movies)
	for _, f := range []string{"video_games.csv", "books.csv", "technical_books.csv", "series.csv"} {
		writeFile(t, dir, f, "id,consumed,consumed_on\n")
	}
	return dir
}

func TestMigrateWritesWhatTheMigrationMadeUp(t *testing.T) {
	dir := dataFolder(t)
	require.Nil(t, migrate(dir, "", made{"2026", "2026-12-29"}))
	assert.Equal(t, "{\n  \"migrated\": {\n    \"consumed_on\": {\n      \"on\": \"2026-12-29\",\n      \"value\": \"2026\"\n    }\n  },\n  \"schema_version\": \"ADR-0034\"\n}\n", readFile(t, dir, "shelf.json"))
	assert.Equal(t, movies, readFile(t, dir, "movies.csv"), "the data does not change")
}

func TestMigrateWithoutValuesOnlySetsTheVersion(t *testing.T) {
	dir := dataFolder(t)
	require.Nil(t, migrate(dir, "", made{}))
	assert.Equal(t, "{\n  \"schema_version\": \"ADR-0034\"\n}\n", readFile(t, dir, "shelf.json"))
}

func TestMigrateCountsTheRowsWithTheValue(t *testing.T) {
	n, err := countValue(dataFolder(t), "2026")
	require.Nil(t, err)
	assert.Equal(t, 1, n, "consumed, year only, that year")
}

func TestMigrateRefusesWhatIsNoYearOrDay(t *testing.T) {
	for _, m := range []made{{"2026", ""}, {"", "2026-12-29"}, {"26", "2026-12-29"}, {"2026", "2026-12"}, {"2026", "2026-13-01"}} {
		dir := dataFolder(t)
		assert.NotNil(t, migrate(dir, "", m), m.value+" "+m.on)
		assert.Equal(t, `{"schema_version": "ADR-0033"}`, readFile(t, dir, "shelf.json"), "nothing written")
	}
}

func TestMigrateOnlyFromTheVersionBefore(t *testing.T) {
	dir := dataFolder(t)
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0032"}`)
	assert.NotNil(t, migrate(dir, "", made{}))
}

func TestMigrateTheOpenRequestsOnly(t *testing.T) {
	dir, req := dataFolder(t), t.TempDir()
	writeFile(t, req, "a.json", `{"status": "pending", "schema_version": "ADR-0033"}`)
	writeFile(t, req, "b.json", `{"status": "applied", "schema_version": "ADR-0031"}`)
	require.Nil(t, migrate(dir, req, made{}))
	assert.Equal(t, "{\n  \"schema_version\": \"ADR-0034\",\n  \"status\": \"pending\"\n}\n", readFile(t, req, "a.json"))
	assert.Equal(t, `{"status": "applied", "schema_version": "ADR-0031"}`, readFile(t, req, "b.json"))
}
