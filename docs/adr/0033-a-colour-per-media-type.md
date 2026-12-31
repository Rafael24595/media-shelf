# ADR-0033: A colour per media type

- **Status:** Accepted
- **Date:** 2026-12-31
- **Amends:** the media types (ADR-0003), the vocabularies

## Context

media-shelf-ui marks what an item is by a colour of its media type: the parts of its
summary's month bars and their key, a collection's dot, the outline of a missing cover
(media-shelf-ui ADR-0070). It gave each type the colour of its place in this schema: reordering
the types, or adding one between others, changed the colours of the rest. A type's colour is
part of what the type is, as its label: it belongs here.

Options considered:

- **A colour code** (`#0e6b6b`): one value, where every theme needs its own tone (a light
  one, a dark one) and some none at all; the schema would hold the UI's presentation.
- **A colour name** (chosen): the schema says which colour a type is; each tool draws that
  name as its themes do.

## Decision

1. **`color`** in each media type: a name of the `colors` vocabulary. `movie` is `petrol`,
   `video_game` `ochre`, `book` `terracotta`, `technical_book` `plum`, `series` `slate`.
2. **The `colors` vocabulary**: `petrol`, `ochre`, `terracotta`, `plum`, `slate`, `olive`,
   `rose`, `sand`. A new media type takes one not yet taken; more names, when needed, are an
   ADR.
3. **It is not checked as data**: a type without a colour, with a name outside the
   vocabulary, or with another type's colour is a mistake of the schema, warned of by the
   tools that read it (media-shelf-ui); they draw such a type in a neutral colour.
4. The data does not change; its manifest and the open review requests move to this version
   (migration `adr_0033_colors`).

## Consequences

- A type keeps its colour whatever its place in the schema.
- media-shelf-ui reads the colour from here, and names its themes' tones by these names.
