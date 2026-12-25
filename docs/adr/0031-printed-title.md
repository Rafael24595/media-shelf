# ADR-0031: `edition_title` renamed `printed_title`

- **Status:** Accepted
- **Date:** 2026-12-25
- **Amends:** ADR-0002 (`edition_title`), ADR-0030 (titles per copy)

## Context

ADR-0002 split the title in two: `original_title`, the work's, and `edition_title`, "as
printed on the owned copy". Since ADR-0030 the column holds the title printed on each copy,
one for all of them or each copy's own, and the row is shown by its `original_title` when
they differ. The name no longer says what it holds: it is neither an edition's title (an
edition is what `edition_types` records, ADR-0024) nor always one title. Every reader of the
schema (the agents, the reviewers, the validator, the interface) meets "edition" in three
columns with three meanings: `edition_title`, `edition_types` and the wishlist's `edition`.

Options considered:

- **Only relabel it in media-shelf-ui:** the interface reads better, but the definition of
  the data, which everything else reads, stays imprecise.
- **`copy_title`:** says whose it is, not where it comes from.
- **`printed_title`** (chosen): says what it is, the title printed on the copy, and holds for
  one copy and for several.

`edition_types` keeps its name: it records the kinds of edition of each copy, which is what
it says. The wishlist's `edition` keeps it too: free text naming the edition wished for.

## Decision

- The column `edition_title` of the five media files is renamed **`printed_title`**, in the
  same position (the third). Its definition, type, rules and per-copy form (ADR-0030) are
  unchanged.
- Everything that names the column follows: `schema.json` (its column and
  `identifying_fields`), `docs/csv-schema.md`, the request contract
  (`docs/review-requests.md`), the agents, the reviewers, `CLAUDE.md`, media-shelf-ui and the
  cataloguing skill.
- Accepted ADRs keep the name they were written with: they record the decision of their
  time.

### Next, not decided here

`isbn` and `publisher` describe a copy too (two editions of a book have different ones), but
are written once per row. No row has several copies of a book with different ones today;
they are left as they are until one does.

## Consequences

- The definition of the data says what each column holds; "edition" is left to the kinds of
  edition (`edition_types`) and the wishlist's wished edition.
- Every tool that reads `edition_title` must change at once: the interface refuses data of
  another `schema_version`, so the data, the schema and the interface move together.
- Open review requests name the column in their proposals; the migration renames it there
  too, or applying them would fail.

## Migration

`scripts/migrations/adr_0031_printed_title`, in Go (ADR-0006):
`go run . [-requests <requests folder>] <data folder>`.

1. Checks that `shelf.json` is at `ADR-0030`.
2. In the header of the five media files, renames `edition_title` to `printed_title`; no
   value changes. It checks that the files are read and written byte for byte otherwise.
3. In the open review requests of the folder given with `-requests` (`.source/requests/` of
   media-shelf-data; the template has none), status `pending`, `in_progress` or
   `proposed`), renames `edition_title` in the `fields` and `changes` of every operation, and
   sets their `schema_version` to `ADR-0031`. Closed requests are a record and stay as they
   were.
4. Sets `schema_version` in `shelf.json` to `ADR-0031`. Nothing is written unless every file
   can be migrated.

It runs on media-shelf-data and on media-shelf-data-template.
