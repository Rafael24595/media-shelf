# ADR-0032: When an item was added, and when it was consumed

- **Status:** Accepted
- **Date:** 2026-12-29
- **Amends:** the core columns (ADR-0002), the date type

## Context

The collections say whether an item was consumed (`consumed`, watched, played or read) but
not when, nor when the item was added: they can be sorted by neither. The wishlist and the
review queue already note when each of their rows was made (`created`, `YYYY-MM-DD`).

Options considered for the date of consumption:

- **Every time it was consumed** (a list): a history, of little use for what is wanted (to
  sort and to filter by the last time), longer and longer, and a type the schema does not
  have.
- **The last time** (chosen): one date, overwritten when an item is consumed again.

The date is a mark to sort and filter by more than a fact to keep: it must not block. Most
items were consumed long ago, at a time remembered roughly or not at all.

## Decision

1. **`created`**, a new core column, *date*, `YYYY-MM-DD`: when the row was added to the
   collection, as the wishlist's and the queue's `created`. Set by whoever adds the row
   (media-shelf-ui when it saves a new item or applies a proposal that adds one); not
   changed afterwards. Not required: a row without it is valid.
2. **`consumed_on`**, a new core column after `consumed`, *date*, `YYYY`, `YYYY-MM` or
   `YYYY-MM-DD`: when the item was last consumed, the day it went back to the shelf (a game
   when it was set aside for the next one, not when it was started). Not required. Set by
   the owner, never by an agent from a photo, as `consumed` and `rating`.
3. **The date type allows a month** (`YYYY-MM`) where a column says so: `allow_partial`
   allows `YYYY`, `YYYY-MM` and `YYYY-MM-DD`, in that order of the parts only (ISO 8601,
   which sorts as text). `allow_year_only` (`release_date`) is unchanged.
4. **Their checks are warnings, never errors:** `consumed_on` set on an item that is not
   consumed; a `created` or a `consumed_on` that is not a date of its form. A `consumed`
   item without `consumed_on` is valid and not warned of.
5. **What tools do with them** (media-shelf-ui, ADR-0063 there): an item marked consumed
   without a date gets the day it is marked; unmarked, its date is cleared.

### The data as it is

A migration (`scripts/migrations/adr_0032_dates/`) adds both columns, empty, to the five
media files of the data and the template, and fills them:

- `created`: the date of the first commit of the data repository in which the row's id
  appears. The rows of its first commit were imported then from an earlier inventory, all
  together: they get that commit's date, the day they entered this one.
- `consumed_on`: the year of the migration (`2026`), year only, for every consumed row: the
  year marks them as dated by the migration, apart from the days set from now on.

## Consequences

- Items can be sorted and filtered by when they were added and when they were consumed.
- The 781 rows imported on 2026-11-16 share that `created`; the consumed rows share
  `consumed_on` 2026, until it is set to a real date.
- The schema's version becomes ADR-0032; the agents, the reviewers, the cataloguing skill
  and `docs/csv-schema.md` name the two columns.
