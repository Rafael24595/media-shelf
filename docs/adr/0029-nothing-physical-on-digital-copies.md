# ADR-0029: No condition or missing pieces on digital copies

- **Status:** Accepted
- **Date:** 2026-12-17
- **Amends:** ADR-0001 (`condition`, `missing_items`), ADR-0022 (copies)

## Context

`condition` is physical wear and `missing_items` the pieces of a physical edition, so neither
means anything for a copy that is only digital (`Digital`, `eBook`, `Audiobook`). The schema
already says `condition` is empty for digital-only items, but only as a warning, and nothing
is said of `missing_items`. The owner wants the form to stop offering them on such copies, and
the rule to hold in the data too, so a proposal or an edit by hand cannot break it.

## Decision

- A copy whose formats are all digital has **no `condition`** and **no `missing_items`**: an
  unprefixed value on a row whose formats are all digital, or a value prefixed with such a
  copy, is an **error** (it was a warning for `condition`).
- `Code in box` is physical: its box has a condition and can miss pieces (ADR-0021).
- `edition_types` still applies to digital copies (a digital deluxe edition).

## Consequences

- The validator flags both as errors; media-shelf-ui does not offer the fields on a
  digital-only copy and clears them when a copy becomes one.
- No data had such values when this was decided.

## Migration

None: `schema.json` does not change and no row breaks the rule.
