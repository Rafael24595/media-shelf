# ADR-0020: Wish requests

- **Status:** Accepted
- **Date:** 2026-12-07

## Context

ADR-0019 added the wishlist, filled in by hand. Noting a wish is often a few words or a
picture: a screenshot of a shop's page, a photo taken in a shop, "the 4K steelbook of Dune
Part Two". Turning that into a wish that follows the rules (the original title, the creator,
the year, the media type's formats) is the kind of work the review requests of ADR-0011
already hand to a reviewer, with the owner approving the result.

The request contract (`media-shelf-request/1`) has three kinds of request (`catalog`,
`review`, `other`) and four operations, none of which writes the wishlist. A catalog request
also cannot close the wish of an item it catalogs, which the cataloging agent already notices
(ADR-0019).

## Decision

1. **A new kind of request, `wish`**: the owner wants something. The `note` says what, in
   any words, with the links the owner has; `photos` are optional pictures of it; `entries`
   may list existing wishes to complete or correct (`WSH-0004`) instead of new ones.
2. **Two new operations**, like the review queue's:
   - `add_wish` (`fields`; `ref` allowed): a new wish; the id, `created` and, unless given,
     `status` (`wanted`) and `priority` (`normal`) are filled in when applied.
   - `update_wish` (`id`, `changes` with `from` and `to`): changes fields of a wish, including
     closing it.

   Any kind of request may use them. In a `catalog` request, a row that matches a `wanted`
   wish comes with an `update_wish` that closes it: `status` `wanted` → `acquired` and
   `acquired_id` → `${ref}` of the `add_row` (the closing date is filled in when applied).
3. **The contract stays `media-shelf-request/1`.** The change only adds a kind and two
   operations; a tool that does not know them shows the operation as invalid instead of
   applying it, which is safe. `docs/review-requests.md` documents them.
4. **Pictures of wishes go in `.source/wishlist/`**, a new folder of the photo layout of
   ADR-0010; they move to `.source/wishlist/processed/` once their request is applied or
   rejected, like the photos of a catalog request. They are evidence for the reviewer, not
   part of the wish: the wishlist has no photo column, and the picture of a wish is not kept
   with it.
5. **What the reviewer does** (`tools/reviewers/review-prompt.md`):
   - identifies the work from the note and pictures, and fills in the wish by the rules of
     `docs/csv-schema.md`: original title, creator, release date, media type, and the formats,
     platform and edition the owner asks for;
   - copies only the links the owner gave, or the shop page a picture shows; it does not go
     looking for shops;
   - never writes prices, even when a picture shows one, and leaves `priority` as `normal`
     unless the note says otherwise;
   - checks the data and the wishlist first: if the title is already owned it proposes no
     wish and says so in the `summary` (unless the note asks for another edition); if it is
     already wanted, it proposes an `update_wish` of that wish instead of a second one.

## Consequences

- A wish can be noted with a sentence or a picture; the owner approves the result as any
  proposal.
- Buying something can go through the reviewer too: a catalog request of the copy bought
  adds its row and closes its wish in the same proposal.
- Tools that apply proposals (media-shelf-ui) learn two operations and a photo folder; the
  `claude-review` adapter needs no change, since it hands the whole request and the
  instructions to Claude Code.
- The duplicate check of the reviewer is better than the tools' (same media type and title):
  it can recognise a translated or shortened title.

## Migration

None: no data file changes and the schema version stays `ADR-0019`. `.source/` is
git-ignored, so the tools create `.source/wishlist/` when they first store a picture there.
