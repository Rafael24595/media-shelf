# ADR-0019: Wishlist

- **Status:** Accepted
- **Date:** 2026-12-07

## Context

The owner wants to keep a list of the titles they would like to buy, with links to the shops
that sell them, in the same place as the inventory.

Every data file describes copies the owner has: `edition_title` is read from the copy,
`formats`, `condition` and `missing_items` describe it, and `reviewed` means "checked against
the copy". Marking wished titles with a column in those files (say `owned=false`) would need
an exception to most of those rules, would mix wishes into every count of the summary, and
could lead the cataloging agents to treat a wish as an owned item.

A separate file avoids all of that. It follows the pattern of `review_queue.csv`: its own
columns and id prefix, entries that are closed instead of deleted, and a reference to the
item they led to.

What the owner wants is usually a work, sometimes a particular edition of it ("in 4K", "the
steelbook", "for PS5"). The file records the work, with the edition as optional preferences.

Prices and where a title was bought are left out. A price changes daily and is wrong without
its date. Checking prices would mean scraping shops, which is fragile and often forbidden.
Where and for how much something was bought describes the acquisition, not the wish, and
applies just as much to what is bought without having been wished. If it is wanted, it
belongs in the data files, in an ADR of its own.

## Decision

A new file, `wishlist.csv`, with ids `WSH-`. It is not a media type: it has its own definition
in `schema/schema.json` (key `wishlist`), next to `review_queue`.

```csv
id,status,priority,media_type,original_title,creator,release_date,formats,platform,edition,links,notes,created,closed,acquired_id
```

| # | Field | Type | Required | Rules |
|---|---|---|---|---|
| 1 | `id` | text | Yes | `WSH-NNNN`, sequential, never reused. |
| 2 | `status` | enum | Yes | `wanted`, `acquired` (bought; see `acquired_id`) or `discarded` (no longer wanted). |
| 3 | `priority` | enum | Yes | `high`, `normal`, `low`. |
| 4 | `media_type` | enum | Yes | A key of `media_types`: `movie`, `video_game`, `book`, `technical_book`, `series`. |
| 5 | `original_title` | text | Yes | The title of the work, by the rules of the data files (original language, romanized) as far as it is known. |
| 6 | `creator` | list | No | As in the data files for that media type (director, developer studio, author, creator). |
| 7 | `release_date` | date | No | Of the original release: `YYYY-MM-DD` or `YYYY`. |
| 8 | `formats` | list | No | The formats that would do, from that media type's `formats`. Several means any of them; empty means any. |
| 9 | `platform` | list | No | Video games only, from the `platforms` vocabulary; empty for other media types. Several means any of them. |
| 10 | `edition` | text | No | A particular edition, in free text (`Steelbook 4K`, `Collector's edition`). Not `edition_title`, which is read from a copy. |
| 11 | `links` | list | No | Pages where it can be bought or looked at: absolute `http://` or `https://` URLs, `\|`-separated. A URL that contains `\|` is written with it encoded (`%7C`). |
| 12 | `notes` | text | No | Free text. |
| 13 | `created` | date | Yes | When the wish was noted, `YYYY-MM-DD`. |
| 14 | `closed` | date | When closed | When it became `acquired` or `discarded`, `YYYY-MM-DD`; empty while `wanted`. |
| 15 | `acquired_id` | text | When acquired | The id of the item bought (`MOV-0731`), in the data file of `media_type`; empty otherwise. |

- **Entries are never deleted**: a wish is closed as `acquired` or `discarded`, as review-queue
  entries are. The history of what was wanted and when it was bought stays.
- **One row per work**: two editions of the same title that would both do go in one row
  (`formats` or `edition`); two that are wanted separately are two rows.
- **Duplicates are warnings, not errors**: a `wanted` wish whose `media_type` and
  `original_title` (ignoring case) match an item already owned, or another `wanted` wish.
  Wanting a second edition of something owned is legitimate, so the owner decides.
- **No prices, no purchase data** (see *Context*).
- The data repository's definition widens from "what is owned" to "what is owned and what is
  wanted"; its README says so.

## Consequences

- The summary, the counts and the cataloging rules are not affected: wishes are not items.
- Each tool that reads the data learns one more file: the validator (the rules above), the
  interface (a tab and the "bought it" flow, in an ADR of media-shelf-ui) and the agents.
- The cataloging agent, when an item it catalogs matches a `wanted` wish, says so in its
  report, so that the wish is closed with the new id instead of staying open by mistake.
- Asking the configured reviewer to fill in a wish from a few words or a picture is not part
  of this ADR; it needs a new kind of request and new operations in the request contract
  (ADR-0011), and will be a later ADR.
- A wish only refers to the item it led to (`acquired_id`); the item keeps no trace of the
  wish. Reclassifying or renumbering an item means updating that reference, as for
  `related_ids` in the review queue.

## Migration

In `media-shelf-data`, with `shelf.json` at `ADR-0018`: create `data/wishlist.csv` with the
header above and no rows, and set `schema_version` to `ADR-0019`. No existing row changes.
The same in `media-shelf-data-template`. The program in
`scripts/migrations/adr_0019_wishlist/` does it, and refuses a folder at another version or
one that already has `wishlist.csv`:

```text
cd scripts/migrations/adr_0019_wishlist && go run . <media-shelf-data>/data
```
