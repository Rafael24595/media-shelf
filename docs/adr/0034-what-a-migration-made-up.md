# ADR-0034: What a migration made up

- **Status:** Accepted
- **Date:** 2026-12-31
- **Amends:** the manifest (ADR-0008), ADR-0032

## Context

The ADR-0032 migration gave every row already consumed the year it ran in (`consumed_on` =
`2026`), year only, so that they stood apart from the days set afterwards. Nothing in the data
says so: the tools see a thousand rows consumed in 2026, and count them so (media-shelf-ui
summed them as watched, played and read this year), or guess from how many dates have the year
only. What the migration made up is a fact of the data, and must be written with it.

Options considered:

- **Empty `consumed_on` for those rows** ("when is unknown"): truer to the data, but ADR-0032
  warns of a consumed row without a date: a thousand warnings, or that rule changed.
- **The app's configuration**: but it is a fact of a data folder, not of how a tool is set up;
  each data folder has its own, and it must travel with the data.
- **The manifest** (chosen): `shelf.json` says what the migration wrote and when.

## Decision

1. **`migrated`** in `shelf.json`, optional: `consumed_on: {value, on}`, the value the ADR-0032
   migration gave the consumed rows (`2026`) and the day it ran (`2026-12-29` for
   media-shelf-data).
2. **A `consumed_on` equal to `value` was consumed before `on`, when is unknown.** The tools
   count such rows apart, not as consumed in that year. A date set afterwards has a day
   (media-shelf-ui sets it), and so is never mistaken for one.
3. **A folder that had no rows when migrated has none** (media-shelf-data-template).
4. **Malformed, it is a warning**: a `value` that is no year, an `on` that is no day.
5. The data files do not change; the migration `adr_0034_migrated` writes the manifest, given
   the value and the day.

## Consequences

- The tools can tell the migration's years from real ones, without guessing.
- A `consumed_on` of that year typed by hand, year only, would be read as the migration's: the
  form sets the day.
