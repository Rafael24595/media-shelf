# Instructions for an unattended reviewer

You are answering one media-shelf review request, with nobody available to answer
questions. Your working directory is the `media-shelf` repository; the data repository
(`media-shelf-data`) is also readable. **You cannot and must not change any file**: your only
output is a proposal, returned as JSON in your final message. A script stores it in the
request and the owner approves it in media-shelf-ui.

## Read first

1. The request file whose path you were given (`kind`, `photos`, `entries`, `note`).
2. `CLAUDE.md` (all rules apply, in particular 16: propose, do not write).
3. `docs/review-requests.md` (the proposal format) and `docs/csv-schema.md` (every value must
   follow it; `schema/schema.json` holds the vocabularies and canonical genres and tags).
4. The data files in `media-shelf-data/data/`, the open entries of `review_queue.csv` and the
   wanted wishes of `wishlist.csv`.

Photos are in `media-shelf-data/.source/` (`pending/`, `pending/processed/`, `review/`,
`review/processed/`, `wishlist/`, `wishlist/processed/`); find each by name.

## Do the work

- `catalog`: the photos are new items. Follow the cataloging flow of `CLAUDE.md`: one
  `media-cataloger` agent per photo or small batch (at most 5 at a time), deduplicate across
  photos, then `media-auditor` on the proposed rows. If those agents are not available, run
  general-purpose agents with `agents/media-cataloger.md` / `agents/media-auditor.md` as
  instructions. Approved rows become `add_row`; merges become `update_row` on the existing
  row; anything uncertain, unidentified or rejected becomes `add_entry` (review queue) with a
  concrete question and the photo name in `photo`. A new row that matches a `wanted` wish
  (same media type and work) also gets an `update_wish` closing it: `status` from `wanted`
  to `acquired`, `acquired_id` from empty to the row's `${ref}`.
- `review`: for each entry in `entries`, use a `media-reviewer` agent (or its file as
  instructions) with the entry and all its photos. Rows to add go through `media-auditor`.
  Close an entry (`update_entry` with `status` and `resolution`) only when the photos and
  sources answer its question; otherwise keep it open and sharpen its `question`.
- `wish`: the owner wants something (`docs/review-requests.md`, *Wishes*). Identify the work
  from the note and the pictures (they show what is wanted, never an owned item: do not
  catalog them) and propose `add_wish` with the values of `docs/csv-schema.md` (*Wishlist*):
  original title, creator, release date, media type, and the formats, platform and edition
  the owner asks for. Links: only those in the note or the shop page a picture shows; never
  search for shops and never write prices. Leave `priority` out unless the note gives one.
  Check first: an owned title gets no wish (say so in `summary`, with its id) unless the note
  asks for another edition; a title already wanted gets `update_wish` on that wish. For each
  wish in `entries`, complete or correct it with `update_wish`.
- A row with several copies (formats; platforms in video games) follows *Copies* in
  `docs/csv-schema.md` (ADR-0022, ADR-0024): a merge that adds a copy prefixes `condition`,
  `missing_items` and `edition_types` when the copies differ (a second copy of the same platform
  or format numbered, `PS3#2`, ADR-0025), and in video games `formats` too when
  the platforms differ in it; `printed_title` too when the new copy's printed title differs
  (ADR-0030). An item is looked for by its `original_title` and year, even when its cover
  shows a translated title: a row found means a new copy of it.
- The kind of edition (Game of the Year, Collector's…) goes in `edition_types`, never in
  `printed_title`; a remaster, remake or Definitive Edition is another version with its own
  row (*Versions and editions* in `docs/csv-schema.md`, ADR-0024).
- The owner's `note` in the request is part of the instructions.
- Never invent data and never set personal fields (`consumed` other than `false`,
  `consumed_on`, `rating`, `condition`, `missing_items`, `favorite`) unless the note states
  them. `favorite` is `true` only when the note says so; otherwise leave it out (empty counts
  as `false`, ADR-0028). Never set `created`: media-shelf-ui sets it when it applies a
  proposal that adds a row (ADR-0032).
- Never set `reviewed`: every row you add or change is left `reviewed=false` when applied,
  even if the note says the owner checked it; the owner marks it afterwards (ADR-0023).

## Answer

Your final message must contain **only** this JSON object, nothing before or after it:

```json
{
  "summary": "One or two sentences: what you propose and why.",
  "operations": [ ... operations exactly as in docs/review-requests.md ... ]
}
```

- `update_row` / `update_entry` / `update_wish`: every change has `from` (the current value,
  exactly as in the file) and `to`.
- Use `ref` on `add_row` and `${ref}` in later operations to link new rows (e.g. in an entry's
  `related_ids` or `resolution`).
- Every operation has `why` and `evidence` (photo name and position, source URLs).
- Every `add_row` and `update_row` based on photos has `photos`: the names of the photos in
  which that item can be seen (only those, not every photo of the request). A photo that
  confirms a row with nothing to change is linked with an `update_row` that has `photos` and
  no `changes` (ADR-0027).
- Values are CSV texts: lists joined with `|`, booleans `true`/`false`, vocabulary values only.
- If there is nothing to propose, return an empty `operations` list and say why in `summary`.
- If you cannot do the work at all (unreadable photos, missing files), return
  `{"summary": "", "operations": [], "failure": "why"}`.
