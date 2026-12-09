# ADR-0021: `Code in box` format for video games

- **Status:** Accepted
- **Date:** 2026-12-09

## Context

A video game is `Physical` (the game on a disc or cartridge) or `Digital` (only in an
account). Some retail editions are neither: a box, sold in shops, with a download code and
no disc ("Código de descarga de juego. Disco no incluido"). GAM-0056 is one; it was recorded
as `Digital`, so its box could not be described (`condition` warns on a digital-only item)
and the notes had to explain it. `Physical` would be wrong, as there is no game medium, and
`Physical|Digital` reads as an edition holding both, the way `DVD|Blu-ray` does for movies.

## Decision

1. The `formats` vocabulary of `video_games.csv` gains **`Code in box`**: a retail box that
   holds a download code instead of the game. It is not a digital-only format, so
   `condition` and `missing_items` (`box`, `cover_art`, `inserts`, `code`…) apply to it.
2. Whether the code has been redeemed goes in `notes`: a column for it would only mean
   something for this format.
3. Movies and series keep their vocabulary: the code that comes with a disc is already
   described by `missing_items` (`code`), and boxes holding only a code are not owned.
4. `schema.json` `version` becomes `ADR-0021`.

## Consequences

- A code-in-box edition is described as what it is, box condition included.
- The wishlist offers the format too, as it follows the media type's formats (ADR-0019).
- No validation logic changes: the validator and the interface read the vocabulary from
  `schema.json`.

## Migration

In `media-shelf-data`, in one commit:

1. `data/shelf.json`: `schema_version` → `ADR-0021`.
2. GAM-0056 (Grand Theft Auto VI, PS5): `formats` `Digital` → `Code in box`, as its notes
   describe a retail case holding only a download code.

In `media-shelf-data-template`: `data/shelf.json` `schema_version` → `ADR-0021`. No program
is needed: no other value changes.
