# ADR-0017: `countries` column for every media type

- **Status:** Proposed
- **Date:** 2026-12-06

## Context

The owner wants to know where each title comes from: Spanish or Mexican cinema, American
films, English literature, Polish or Spanish video games. Today this lives only in `tags`
(ADR-0005), which has three problems:

- it is free text: the forms differ (`mexican-cinema`, `french-cinema`, but `hong-kong` for
  Hong Kong cinema, `spanish-director` for a director's nationality) and nothing checks them;
- it is one country per tag, so co-productions cannot be said properly;
- it exists only for movies: no video game or book has such a tag.

About 70 movie rows carry one. Some tags that look like nationalities are about something
else: `hollywood` marks three films *about* Hollywood (*Bowfinger*, *Tropic Thunder*, *Once
Upon a Time in Hollywood*), and `hong-kong` on *Sleeping Dogs* is where the game is set, not
where it was made (United Front Games, Canada).

## Decision

A new optional **core** column `countries` (type `list`, `|`-separated), in every file, after
`reviewed` and before the type-specific columns:

- **values:** ISO 3166-1 alpha-2 codes in capitals (`ES`, `US`, `MX`, `GB`, `PL`, `JP`, `HK`),
  from a new vocabulary `countries` with the officially assigned codes. Territories with
  their own code count as such (`HK`, `PR`). Codes, not names: they are short, stable,
  checkable and independent of the language; the interface shows them by name.
- **meaning, by media type:**
  - movies and series: the production countries, as in the credits or the title's
    Wikipedia article;
  - video games: the country of the developer studio (`creator`), not of the publisher;
  - books: the author's country (for several authors, theirs in the order of `creator`).
    The language of the work is a different question, not recorded here.
- **order:** the main country first; no repeats. "Hollywood" is not a country: American films
  are `US`.
- **empty** means unknown. Filling it is a cataloging task, not a requirement.
- It is not an identifying field: changing it does not reset `reviewed`.

**Nationalities are no longer tags.** A tag that only says where a title comes from is
forbidden from now on; tags about places a title is *about* or *set in* stay (`hong-kong` on
a game set there, `hollywood` on a film about it), as do styles and genres that carry a
country in their name (`anime`, `nordic-noir`, `italian-exploitation`). Concretely:

- these tags move to `countries` and become forbidden: `mexican-cinema` → `MX`,
  `spanish-cinema` → `ES`, `french-cinema` → `FR`, `british-cinema` → `GB`,
  `japanese-cinema` → `JP`, `italian-cinema` → `IT`, `german-cinema` → `DE`,
  `korean-cinema` → `KR`, `norwegian-cinema` → `NO`, `indonesian-cinema` → `ID`;
- `spanish-director` (on *A Monster Calls*) is removed and forbidden without a value: it was
  the director's nationality, not the film's, which is left to be catalogued;
- `hong-kong` moves to `countries` (`HK`) on the eleven movies that carry it, all Hong Kong
  productions; it stays on *Sleeping Dogs*, as a setting;
- the synonyms that pointed to the moved tags (`french`, `british`, `hong-kong-cinema`) are
  removed, and `french`, `british` and `hong-kong-cinema` become forbidden too.

## Consequences

- Titles can be filtered by country across every media type, co-productions included.
- The interface searches and filters by the column as it does by any list column (it reads
  the schema); showing the codes by their Spanish names and accepting either in its filters
  is a change of the interface, recorded there.
- After the migration about 70 movies have a country, each with the one its tag said; the
  other partners of a co-production, and every other row, are completed by cataloging
  (review requests). The cataloging and review agents look the countries up along with the
  rest of a title's data.
- The forbidden list knows the moved tags only; for any other nationality the rule is kept by
  the catalogers, not checked.
- The vocabulary has about 250 codes; it changes only if ISO assigns or withdraws one.

## Migration

In `media-shelf-data`, with `shelf.json` at `ADR-0013`:

```sh
cd scripts/migrations/adr_0017_countries && go run . <media-shelf-data>/data
```

It inserts the `countries` column after `reviewed` in the four files, empty in every record,
then moves the tags listed above (`countries.go`: the tag → code table; `hong-kong` only in
`movies.csv`, so *Sleeping Dogs* keeps it), encoding the files as the data tools do (`encoding/csv`). Each step is
checked: only `tags` and `countries` may change, and no forbidden tag may remain. It sets
`schema_version` to `ADR-0017` and writes nothing unless all four files can be migrated.
