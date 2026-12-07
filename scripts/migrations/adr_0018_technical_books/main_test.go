package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Rafael24595/go-assert/assert"
	"github.com/Rafael24595/go-assert/require"
)

const book = "BOK-0001,Dune,Dune,,science-fiction,Frank Herbert,Paperback,1965,true,4,,4,,,true,US,,,\n"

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

// dataFolder writes a data folder with the given schema version and books.csv.
func dataFolder(t *testing.T, version, books string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "shelf.json", "{\n  \"schema_version\": \""+version+"\"\n}\n")
	writeFile(t, dir, "books.csv", books)
	return dir
}

func TestMigrate(t *testing.T) {
	dir := dataFolder(t, from, header+"\n"+book)

	require.Nil(t, migrate(dir))

	assert.Equal(t, header+"\n", readFile(t, dir, file))
	assert.Equal(t, "{\n  \"schema_version\": \"ADR-0018\"\n}\n", readFile(t, dir, "shelf.json"))
	assert.Equal(t, header+"\n"+book, readFile(t, dir, "books.csv"))
}

func TestMigrateKeepsOtherManifestKeys(t *testing.T) {
	dir := dataFolder(t, from, header+"\n")
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0017", "name": "home"}`)

	require.Nil(t, migrate(dir))

	assert.Equal(t, "{\n  \"name\": \"home\",\n  \"schema_version\": \"ADR-0018\"\n}\n", readFile(t, dir, "shelf.json"))
}

func TestMigrateRefusesOtherVersions(t *testing.T) {
	for _, version := range []string{"ADR-0013", "ADR-0018"} {
		dir := dataFolder(t, version, header+"\n")

		err := migrate(dir)

		require.NotNil(t, err)
		assert.Inside(t, "this migration starts from ADR-0017", err.Error())
		assertUntouched(t, dir, version)
	}
}

func TestMigrateRefusesExistingFile(t *testing.T) {
	dir := dataFolder(t, from, header+"\n")
	writeFile(t, dir, file, "keep me\n")

	err := migrate(dir)

	require.NotNil(t, err)
	assert.Inside(t, "already exists", err.Error())
	assert.Equal(t, "keep me\n", readFile(t, dir, file))
	assert.Inside(t, from, readFile(t, dir, "shelf.json"))
}

func TestMigrateRefusesDifferentBooksHeader(t *testing.T) {
	dir := dataFolder(t, from, "id,original_title,reviewed,isbn,publisher,pages\n")

	err := migrate(dir)

	require.NotNil(t, err)
	assert.Inside(t, "books.csv: header is not the ADR-0017 one", err.Error())
	assertUntouched(t, dir, from)
}

func TestMigrateRefusesMissingBooks(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0017"}`)

	require.NotNil(t, migrate(dir))
	assertUntouched(t, dir, from)
}

func TestMigrateRefusesBadManifest(t *testing.T) {
	dir := dataFolder(t, from, header+"\n")
	writeFile(t, dir, "shelf.json", "{")

	err := migrate(dir)

	require.NotNil(t, err)
	assert.Inside(t, "shelf.json", err.Error())
	_, statErr := os.Stat(filepath.Join(dir, file))
	assert.True(t, os.IsNotExist(statErr))
}

// assertUntouched checks that no file was created and the version was kept.
func assertUntouched(t *testing.T, dir, version string) {
	t.Helper()
	_, err := os.Stat(filepath.Join(dir, file))
	assert.True(t, os.IsNotExist(err))
	assert.Inside(t, version, readFile(t, dir, "shelf.json"))
}
