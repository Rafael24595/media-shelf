# ADR-0035: No consumed_on in the future

- **Status:** Accepted
- **Date:** 2027-01-02
- **Amends:** ADR-0032

## Context

`consumed_on` is when an item was last consumed: a day not yet come cannot be it. Nothing said
so; media-shelf-ui's calendar offered any day, and the validator took any date.

## Decision

1. **A `consumed_on` after today is a warning**, to its own precision: this year and this month
   are not after today, the next ones are (`2027` and `2027-01` are fine on 2027-01-02,
   `2027-02` and `2028` are not). A warning and not an error, as the other checks of
   `consumed_on` (ADR-0032): the data can still be read and written.
2. **Today is the validating tool's local date.**
3. **The tools that set it offer no later day**: media-shelf-ui's calendar stops at today, and
   its form does not save a later one typed (media-shelf-ui ADR-0077).
4. This is a check of the data, not of its structure: `schema.json` does not change, and so
   neither does the schema's version, nor the data. `csv-schema.md` says it; the description
   of `consumed_on` in `schema.json` does not list this check, as it lists not every other.

## Consequences

- A date typed in the future by hand in a CSV is warned of, not lost.
