# ADR-0025: Several copies of one format or platform

- **Status:** Accepted
- **Date:** 2026-12-12
- **Amends:** ADR-0022 (copies), ADR-0024 (copies by platform)

## Context

ADR-0022 and ADR-0024 name a row's copies by the values of the media type's `copies_by`
column: formats in movies, series and books, platforms in video games. A value names one copy,
so two copies on the same platform, or in the same format, cannot be told apart. ADR-0024 says
so on purpose ("two copies on the same platform are one copy"), with a PS3 disc and the same
game bought again in a PS3 account in mind: the digital copy has no condition, no pieces and
no edition, so nothing is lost by merging it into the disc.

That does not hold when both copies are physical and differ. GAM-0003 (Fallout 3) has two PS3
copies, a sealed Collector's Edition tin and a used Game of the Year Edition, and a standard
Xbox 360 copy. Today the row can only say `condition: PS3:4|Xbox 360:4` and
`edition_types: PS3:collectors|PS3:goty`: one condition for two PS3 boxes, and two kinds of
edition that read as one copy that is both. The condition and the kind of edition per copy
were the very reason for ADR-0022 and ADR-0024. The same can happen in films (two DVDs of the
same film, a standard one and a special edition).

Options considered:

- **List the value twice** (`platform: PS3|PS3|Xbox 360`): every list in the schema forbids
  repeated values, and the platforms or formats of a row describe the title (what it is owned
  on), not how many boxes there are; filters and counts by platform would count it twice.
- **A row per copy**: breaks "one row per title" (ADR-0001), which the whole collection, the
  duplicates check and the reviewers rely on.
- **A `copies` count column**: says how many, not which copy has which condition or edition.
- **A number on the copy, in the prefixes only** (chosen): the column keeps naming what the
  title is owned on, and only the per-copy values say which copy they belong to.

## Decision

### 1. A second copy of the same values is numbered in the prefixes

- A copy that repeats the values of another copy of the row is written with `#` and its number,
  from 2: `PS3#2`, `DVD#2`, `Blu-ray+4K UHD#2`. The first copy keeps the plain name (`PS3`).
  The number belongs to the whole copy, after all its values.
- Numbered copies appear only in prefixes (`condition`, `missing_items`, `edition_types`, and
  the game `formats`); the `copies_by` column itself lists each value once, as today:

  ```
  platform:      PS3|Xbox 360
  formats:       PS3:Physical|PS3#2:Physical|Xbox 360:Physical
  condition:     PS3:5|PS3#2:4|Xbox 360:4
  edition_types: PS3:collectors|PS3#2:goty
  ```

- A numbered copy exists when any prefixed column of the row names it, and its values must be
  in the `copies_by` column (`PS3#2` needs `PS3` in `platform`). The numbers of a value, over
  all the row's prefixes, run from 2 without gaps: `PS3#3` without `PS3#2` is an error. When prefixes are used, the rules
  of ADR-0022 and ADR-0024 apply to numbered copies as to any other: all or none of a column's
  values are prefixed; the game `formats`, when prefixed, has a value for every copy,
  numbered ones included; copies do not overlap; at most one `condition` per copy.
- Copies are written in the order of the `copies_by` vocabulary, as today, and a numbered copy
  right after the copies it repeats (`PS3`, `PS3#2`, `Xbox 360`).
- A numbered copy exists only while a prefix names it, so it must record something. In video
  games `formats` is written per copy whenever the row has a numbered copy
  (`PS3:Physical|PS3#2:Physical|Xbox 360:Physical`), which keeps it even with nothing else
  noted; in the other media types it needs a condition, missing items or a kind of edition.
- Number copies only when they must be told apart. A PS3 disc and the same game in a PS3
  account stay one copy, `PS3:Physical+Digital`, as ADR-0024 says: the digital one has
  nothing of its own to record.
- Format and platform names may not contain `#`, as they may not contain `:`, `+` or `|`
  (the schema check enforces it for every `copies_by` vocabulary).

### 2. Tools

- The validator accepts `#n` in prefixes with the rules above.
- media-shelf-ui shows each numbered copy as a copy of its own (editor, item view, the
  phone's "Copies") and counts it in the copy counts. Every copy that is not numbered has an
  "Another … copy" button (`Another PS3 copy`, `Another PS4+PS5 copy`), which adds the next
  number; a numbered copy shows its values without choosing them, and a "Remove this copy"
  button, after which the copies of the same values are numbered again. Filters by platform
  or format are unchanged: they look at the column.
- The cataloger, the auditor and the reviewers record a second physical copy on the same
  platform or format as a numbered copy when its condition, pieces or edition differ.

The `platform` column, and `formats` in the media types whose copies they name, do not show
how many copies of a value there are; the collection table shows the column as it is.

### 3. Versions

`schema.json` `version` becomes `ADR-0025`; `docs/csv-schema.md` describes numbered copies.
No data changes: the data repository only moves `schema_version` to `ADR-0025`. GAM-0003 is
then corrected by a proposal.

## Consequences

- Two physical copies of the same title on one platform or format keep their own condition,
  pieces and kind of edition.
- The platform and format columns still say what a title is owned on, so filters, counts by
  platform and the duplicates check do not change.
- Reading a copy name gets one more rule (`#n`), in the validator and in the interface's copy
  editor; tools that split prefixes on `:` and `+` must also strip `#n` to find the values.
- A tool reading an older schema would treat `PS3#2` as an unknown platform: the version
  change makes the interface refuse data newer than its schema, as for any version.
