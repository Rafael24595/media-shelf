# ADR-0028: Favourites

- **Status:** Accepted
- **Date:** 2026-12-17

## Context

The owner wants to mark the titles he likes most and find them again. `rating` does not say
it: a favourite is a personal attachment, not a grade, and something generally judged poor can
be a favourite of his (and a 10 need not be one). A favourite may also have no rating, or not
be consumed yet.

## Decision

- A new core column, **`favorite`**, boolean, **optional**, in every media file, after
  `edition_types` (new core columns go at the end of the core ones, as `countries` and
  `edition_types` did; the type-specific columns follow).
- **`true`** marks a favourite. **`false`** or **empty** is not one: empty is what a row
  that was never marked has (no room taken, nothing to migrate), and `false` is accepted too,
  meaning the same. Tools read anything but `true` as not a favourite.
- It is a **personal field**: only the owner sets it. Cataloguers and reviewers leave it
  empty unless the owner's note says it. Like any field, changed by a proposal or by Claude
  it resets `reviewed` (ADR-0023); the owner changing it in media-shelf-ui does not (it is his
  own change).
- No relation to other columns: a favourite needs no `rating` and may have `consumed=false`.

## Consequences

- The owner can mark and filter favourites (media-shelf-ui ADR-0040).
- Every media file gains a column. Since it is empty unless set, each row grows by one comma.
- Tools that check booleans must accept the empty value for this column only, as `false`.

## Migration

`scripts/migrations/adr_0028_favorite/` inserts the empty `favorite` column after
`edition_types` in the five media files and sets `schema_version` to `ADR-0028` in
`shelf.json`. No value changes.
