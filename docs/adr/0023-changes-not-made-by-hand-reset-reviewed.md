# ADR-0023: Any change not made by hand resets `reviewed`

- **Status:** Accepted
- **Date:** 2026-12-12
- **Amends:** ADR-0004, decision 1 (when `reviewed` goes back to `false`)

## Context

`reviewed=true` says the owner confirmed a row against the copy on the shelf (ADR-0004). It
goes back to `false` only when one of the identifying fields (`original_title`,
`edition_title`, `creator`, `release_date`, `formats`) changes without the owner dictating it,
and a reviewer may propose `reviewed=true` when the owner's note says so
(`tools/reviewers/review-prompt.md`).

A change to any other field can be wrong too: countries, actors, genres, notes, the copies'
condition (ADR-0022). A reviewer researching an entry, or Claude updating a row, can bring
details that are not right or that deserve a look. A row that still says reviewed after such
a change claims a check that was never made on what it now says.

## Decision

1. **Any change to a row that the owner does not make by hand leaves it `reviewed=false`**:
   a proposal applied (ADR-0011), whatever field it changes and whatever it says of
   `reviewed`, and a change Claude makes to the files, also when the owner asked for it.
   "By hand" is the owner editing the row in media-shelf-ui.
2. **Only the owner sets `true`**: in media-shelf-ui, or by telling Claude explicitly to mark
   given rows as reviewed. A proposal never sets it, even when the request's note says the
   owner checked the item: the owner marks it after the proposal is applied.
3. New rows keep `reviewed=false` (ADR-0004).
4. The schema does not change: `identifying_fields` stays, but no longer decides when the
   mark is reset.

## Consequences

- After a review or an update by Claude, the rows touched show up again among the rows to
  review, and the reviewed percentage drops until the owner checks them.
- The reviewer prompt and the rules for Claude stop offering `reviewed=true` and say that
  changed rows lose the mark; media-shelf-ui applies it to every proposal (its ADR-0036).
- A change made directly in the CSV files outside both cannot be detected; the rule binds the
  skills and agents that edit them.

## Migration

None: no column, type or value changes, and `schema_version` stays.
