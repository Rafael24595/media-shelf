package main

import (
	"errors"
	"maps"
	"slices"
	"strings"
)

// nationalityTags are the tags that stated where a title comes from before ADR-0017, with
// its country code. They move from tags to countries in every file; a tag with no code
// (spanish-director: the director's nationality, not the title's) is only removed. french,
// british and hong-kong-cinema were synonyms of these and appear in no row.
var nationalityTags = map[string]string{
	"mexican-cinema":    "MX",
	"spanish-cinema":    "ES",
	"french-cinema":     "FR",
	"british-cinema":    "GB",
	"japanese-cinema":   "JP",
	"italian-cinema":    "IT",
	"german-cinema":     "DE",
	"korean-cinema":     "KR",
	"norwegian-cinema":  "NO",
	"indonesian-cinema": "ID",
	"spanish-director":  "",
	"french":            "FR",
	"british":           "GB",
	"hong-kong-cinema":  "HK",
}

// movieTags move only in movies.csv: there hong-kong marks Hong Kong productions, while on
// a video game (Sleeping Dogs) it is where the game is set, and stays.
var movieTags = map[string]string{
	"hong-kong": "HK",
}

// tagsOf is the tags that move in a file, with their codes.
func tagsOf(file string) map[string]string {
	out := maps.Clone(nationalityTags)
	if file == "movies.csv" {
		maps.Copy(out, movieTags)
	}
	return out
}

// moveTags moves the nationality tags of every record (header first) to its countries
// field, keeping the order of the tags and adding no code twice. It returns how many records
// changed.
func moveTags(file string, recs [][]string) (int, error) {
	header := recs[0]
	tagsAt, at := slices.Index(header, "tags"), slices.Index(header, column)
	if tagsAt < 0 || at < 0 {
		return 0, errors.New("tags or countries column missing")
	}
	moving := tagsOf(file)
	changed := 0
	for _, rec := range recs[1:] {
		countries := split(rec[at])
		var tags []string
		moved := false
		for _, t := range split(rec[tagsAt]) {
			code, ok := moving[t]
			if !ok {
				tags = append(tags, t)
				continue
			}
			moved = true
			if code != "" && !slices.Contains(countries, code) {
				countries = append(countries, code)
			}
		}
		if !moved {
			continue
		}
		rec[tagsAt], rec[at] = strings.Join(tags, "|"), strings.Join(countries, "|")
		changed++
	}
	return changed, nil
}

// split is the items of a list field; none for an empty one.
func split(v string) []string {
	if v == "" {
		return nil
	}
	return strings.Split(v, "|")
}
