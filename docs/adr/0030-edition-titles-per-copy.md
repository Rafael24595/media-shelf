# ADR-0030: Edition titles per copy

- **Status:** Accepted; the column renamed `printed_title` by ADR-0031
- **Date:** 2026-12-25
- **Amends:** ADR-0002 (`edition_title`), ADR-0022 (copies), ADR-0024 (editions per copy)

## Context

`edition_title` is the title as printed on the owned copy, one per row. With several copies
the rule is the title they share (ADR-0024), which holds while the copies only differ in
format or kind of edition: a DVD and a Blu-ray of *Los puentes de Madison* carry the same
title. It does not hold when the copies are in different languages, or are releases printed
under different names.

MOV-0809 is *The Polar Express*: the owned Blu-ray is the German edition, *Der Polarexpress*,
and a Spanish one may follow. The row can only hold one title, so the owner wrote the original
English one, which is printed on neither copy; that the copy is German is recorded nowhere.

Options considered:

- **A row per copy, or per language:** breaks "one row per title" (ADR-0001), as ADR-0025
  already found; what belongs to the work (whether it was watched, its rating, its synopsis,
  its cast) would be kept twice and drift apart, and counts and filters would count the work
  twice.
- **`edition_title` only per copy:** every view, search, sort and check needs one title for
  the row, so one would have to be picked among the copies' anyway.
- **A new column for the copies' titles, beside the row's:** two places to read a title from,
  and the row's title would still have no rule when the copies differ.
- **`edition_title` per copy only when the copies differ** (chosen): written as `condition`
  is, unprefixed when the copies share the title, prefixed with each copy when they do not;
  the row's title is then the original one.

## Decision

### 1. `edition_title` can be written per copy

- **Unprefixed,** as today: the title printed on every copy of the row. Every existing row is
  written so.
- **Prefixed,** `<copy>:<title>` for each copy, joined by `|`, only when the copies' printed
  titles are not all the same:

  ```
  original_title: The Polar Express
  formats:        Blu-ray
  condition:      Blu-ray:4|Blu-ray#2:5
  edition_title:  Blu-ray:Der Polarexpress|Blu-ray#2:Polar Express
  ```

  (a German Blu-ray and a Spanish one, the second numbered as ADR-0025 says.)

- The copies are those of [Copies](../csv-schema.md#copies) (ADR-0022, ADR-0024, ADR-0025):
  the same prefixes as `condition`, `missing_items` and `edition_types`, which must not
  disagree with them (copies do not overlap).
- Rules, checked by the validator as errors:
  - all values prefixed or none;
  - prefixed, **every copy of the row has exactly one title**, a copy named by no other
    field included;
  - prefixed, **at least two titles differ**: titles all the same are written once,
    unprefixed;
  - a row with a single copy is never prefixed;
  - a title never contains `|`.
- **Reading a prefix:** a value is prefixed when the text before its first `:` is a copy of
  the row (its `copies_by` values joined by `+`, with `#n` if numbered). Format and platform
  names never contain `:` (ADR-0022), so a title's own colon (*Gladiator: El gladiador*) is
  never taken for a prefix, prefixed or not.
- The other rules of `edition_title` stay: standard capitalization, without the kind of
  edition that `edition_types` records, a version's own name kept (ADR-0024).

### 2. The title a row is shown and sorted by

- Unprefixed `edition_title`: that title.
- Prefixed: **`original_title`**, the one title the copies have in common. The copies' own
  titles are shown with each copy.
- A search by title looks in `original_title` and in every copy's `edition_title`.

### 3. Finding whether an item is already owned

The work is identified by its **`original_title` and `release_date`** (the year, and the
`creator` when that is not enough: remakes share an original title). Cataloguing a new item
from a translated title printed on its cover means finding its original title first, then
looking for a row with it:

- no row: a new row;
- a row: the item is **another copy** of it, unless one of its copies is that very one
  (same format or platform, kind of edition and printed title): then it is a duplicate. A new
  copy is added to the row (ADR-0022, ADR-0025), and if its printed title differs from the
  row's, `edition_title` becomes prefixed.

`edition_title` alone no longer identifies a row: two rows can share it (two works published
under one translated title) and one row can have several.

## Consequences

- *The Polar Express* can say what its copy is: `edition_title: Der Polarexpress` today, and
  each copy's title once a Spanish one is added; the row then shows *The Polar Express*.
- The validator gains the per-copy rules of `edition_title`; media-shelf-ui shows the row's
  title by section 2, searches the copies' titles, and edits a title per copy when they
  differ.
- The cataloguing agents and the reviewers look for duplicates by `original_title` and year
  first, and add copies to an existing row (CLAUDE.md, `agents/`, `tools/reviewers/`).
- A row whose copies differ only in title shows the original title, which may be in another
  script, romanized (*Jui kuen II*): that is the title the copies share.
- A field of free text now carries prefixes; a tool that reads `edition_title` as plain text
  must split it first (`schema.json` describes it).

## Migration

No row changes: every `edition_title` is unprefixed, which keeps its meaning. `schema.json`
goes to `ADR-0030`, and so does `schema_version` in `shelf.json` of media-shelf-data and of
media-shelf-data-template. MOV-0809 is corrected by hand afterwards, with its printed title.
