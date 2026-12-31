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

const movies = "id,original_title,consumed,consumed_on\nMOV-0001,\"Heat, the film\",true,2026\n"

func TestMigrateSetsTheVersionAndLeavesTheData(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0032"}`)
	writeFile(t, dir, "movies.csv", movies)
	require.Nil(t, migrate(dir, ""))
	assert.Equal(t, "{\n  \"schema_version\": \"ADR-0033\"\n}\n", readFile(t, dir, "shelf.json"))
	assert.Equal(t, movies, readFile(t, dir, "movies.csv"), "the data does not change")
}

func TestMigrateOnlyFromTheVersionBefore(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0031"}`)
	err := migrate(dir, "")
	assert.NotNil(t, err)
	assert.Equal(t, `{"schema_version": "ADR-0031"}`, readFile(t, dir, "shelf.json"), "nothing written")
}

func TestMigrateTheOpenRequestsOnly(t *testing.T) {
	dir, req := t.TempDir(), t.TempDir()
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0032"}`)
	writeFile(t, req, "a.json", `{"status": "pending", "schema_version": "ADR-0032"}`)
	writeFile(t, req, "b.json", `{"status": "applied", "schema_version": "ADR-0031"}`)
	require.Nil(t, migrate(dir, req))
	assert.Equal(t, "{\n  \"schema_version\": \"ADR-0033\",\n  \"status\": \"pending\"\n}\n", readFile(t, req, "a.json"))
	assert.Equal(t, `{"status": "applied", "schema_version": "ADR-0031"}`, readFile(t, req, "b.json"), "a closed request is a record")
}

func TestMigrateWithoutARequestsFolder(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0032"}`)
	assert.Nil(t, migrate(dir, filepath.Join(dir, "missing")))
}

func TestMigrateABrokenRequestWritesNothing(t *testing.T) {
	dir, req := t.TempDir(), t.TempDir()
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0032"}`)
	writeFile(t, req, "a.json", `{"status": `)
	assert.NotNil(t, migrate(dir, req))
	assert.Equal(t, `{"schema_version": "ADR-0032"}`, readFile(t, dir, "shelf.json"))
}
