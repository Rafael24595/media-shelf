package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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

// dataFolder writes a data folder with the given schema version.
func dataFolder(t *testing.T, version string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "shelf.json", "{\n  \"schema_version\": \""+version+"\"\n}\n")
	return dir
}

func TestHeaderIsTheSchemaOne(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "schema", "schema.json"))
	require.Nil(t, err)
	var s struct {
		Wishlist struct {
			File    string `json:"file"`
			Columns []struct {
				Name string `json:"name"`
			} `json:"columns"`
		} `json:"wishlist"`
	}
	require.Nil(t, json.Unmarshal(raw, &s))
	var names []string
	for _, c := range s.Wishlist.Columns {
		names = append(names, c.Name)
	}
	assert.Equal(t, file, s.Wishlist.File)
	assert.Equal(t, strings.Join(names, ","), header)
}

func TestMigrate(t *testing.T) {
	dir := dataFolder(t, from)

	require.Nil(t, migrate(dir))

	assert.Equal(t, header+"\n", readFile(t, dir, file))
	assert.Equal(t, "{\n  \"schema_version\": \"ADR-0019\"\n}\n", readFile(t, dir, "shelf.json"))
}

func TestMigrateKeepsOtherManifestKeys(t *testing.T) {
	dir := dataFolder(t, from)
	writeFile(t, dir, "shelf.json", `{"schema_version": "ADR-0018", "name": "home"}`)

	require.Nil(t, migrate(dir))

	assert.Equal(t, "{\n  \"name\": \"home\",\n  \"schema_version\": \"ADR-0019\"\n}\n", readFile(t, dir, "shelf.json"))
}

func TestMigrateRefusesOtherVersions(t *testing.T) {
	for _, version := range []string{"ADR-0017", "ADR-0019"} {
		dir := dataFolder(t, version)

		err := migrate(dir)

		require.NotNil(t, err)
		assert.Inside(t, "this migration starts from ADR-0018", err.Error())
		assertUntouched(t, dir, version)
	}
}

func TestMigrateRefusesExistingFile(t *testing.T) {
	dir := dataFolder(t, from)
	writeFile(t, dir, file, "keep me\n")

	err := migrate(dir)

	require.NotNil(t, err)
	assert.Inside(t, "already exists", err.Error())
	assert.Equal(t, "keep me\n", readFile(t, dir, file))
	assert.Inside(t, from, readFile(t, dir, "shelf.json"))
}

func TestMigrateRefusesMissingManifest(t *testing.T) {
	dir := t.TempDir()

	require.NotNil(t, migrate(dir))
	_, err := os.Stat(filepath.Join(dir, file))
	assert.True(t, os.IsNotExist(err))
}

func TestMigrateRefusesBadManifest(t *testing.T) {
	dir := dataFolder(t, from)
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
