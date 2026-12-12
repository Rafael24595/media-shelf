# ADR-0022: Condition and missing items per copy

- **Status:** Accepted; video games' copies by platform and the kind of edition of each copy added by ADR-0024; numbered copies of the same format by ADR-0025
- **Date:** 2026-12-10

## Context

A title owned in several formats is one row with several `formats` (one row per title,
ADR-0001). `condition` then describes the worst copy and `missing_items` lists what is missing
from any of them. That loses what matters when the formats are separate copies: a DVD in fair
condition and a sealed Blu-ray read as "condition 2", and a missing slipcover cannot be
placed. Formats are not always separate either: a Blu-ray + 4K UHD edition is one box, while
the DVD of the same title may be another.

One row per copy was considered and rejected: the title, synopsis, credits, rating and notes
would be duplicated, and every row would have to be kept in step.

## Decision

1. **A copy** is a group of the row's formats owned together: one box (`Blu-ray+4K UHD`) or a
   single format (`DVD`).
2. **Without prefixes nothing changes**: `condition` and `missing_items` apply to the edition
   as a whole. This is the right form for one format, for a pack holding every format, and
   for existing rows.
3. **With several copies, every value carries its copy as a prefix**, `<formats>:<value>`,
   the copy's formats joined by `+`:
   - `condition`: `DVD:3|Blu-ray+4K UHD:5`
   - `missing_items`: `Blu-ray+4K UHD:slipcover|DVD:inserts`
4. Validation rules (errors unless stated):
   - A row's `condition` and `missing_items` are either all prefixed or all unprefixed.
   - A prefix names formats of the row only, each once.
   - The copies of a row do not overlap: a format belongs to one copy, whichever column
     names it. A format of the row named by no prefix is a copy of its own with nothing
     recorded (a digital copy, typically).
   - A copy has at most one `condition`.
   - The existing rules apply to each value after its prefix: the condition scale, the
     `missing_items` vocabulary and the media types it usually applies to (warning), and
     `other` needing an explanation in `notes`.
   - A condition on a copy made only of digital formats is a warning, as it is today for a
     digital-only row.
5. **Format names may not contain `:`, `+` or `|`.** The schema check enforces it for every
   `formats` vocabulary.
6. Writers put the copies in the order of the formats vocabulary, by their first format, and
   the formats inside a copy in that order too. The validator does not enforce this order.
7. `docs/csv-schema.md`: the "One row per title" convention describes copies. `schema.json`
   `version` becomes `ADR-0022`.

## Consequences

- The state of each copy is recorded where it belongs, and existing data stays valid as it is.
- The validator in `media-shelf-ui` gains the rules above. The interface edits copies in the
  item form (a "Copy" section that can be split and joined) and shows them as
  `DVD 3 · Blu-ray + 4K UHD 5`. The missing-items filter matches a piece whatever its copy.
- `condition` and `missing_items` are no longer plain values for tools that read the CSV:
  the agents (cataloger, auditor), the reviewer prompt and the cataloguing skill must learn
  the prefix, or keep writing unprefixed values, which stay valid.
- Two columns must agree on the copies; a single `copies` column would avoid that but would
  break the schema and need a migration.

## Migration

In `media-shelf-data`: `data/shelf.json` `schema_version` → `ADR-0022`. No value changes:
unprefixed values keep their meaning. Rows whose `notes` describe separate copies can be
split by hand later from the interface.

In `media-shelf-data-template`: `data/shelf.json` `schema_version` → `ADR-0022`.
