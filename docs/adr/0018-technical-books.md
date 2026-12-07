# ADR-0018: Technical books as their own media type

- **Status:** Accepted
- **Date:** 2026-12-07

## Context

The owner wants to keep technical books apart from the rest: in their own tab of the
interface and with their own figures in its summary. They are books like any other in what
is recorded about them (author, publisher, ISBN, pages), so the question is how to tell them
apart.

A column on `books.csv` (say `category`) would keep one definition and make moving a book
between groups a one-field edit, but the interface builds its tabs and summary from the media
types (ADR-0006): getting a tab and a summary from a column would mean a second, parallel
notion of "type" in it (tabs defined as a type plus a filter). A media type gives both as
they already work for movies, video games, books and series.

Its costs are a repeated definition of the three book columns and, because the type is part
of the id (ADR-0003), that moving a title from one type to the other changes its id. There
are no books in the inventory yet, so nothing has to move now.

Many technical books are not about one technology (software architecture, design patterns),
so a `technology` column was not added: the subjects go in `genre`, which is already a free
list (`software-architecture|design-patterns`, `java|concurrency`).

## Decision

A new media type `technical_book`:

| File | Label | ID prefix | Type-specific columns |
|---|---|---|---|
| `technical_books.csv` | Technical books | `TEC-` | `isbn`, `publisher`, `pages` |

- **Columns:** the core columns, then `isbn`, `publisher` and `pages` with exactly the rules of
  `books.csv`.
- **Formats:** those of books (`Paperback`, `Hardcover`, `eBook`, `Audiobook`); `eBook` and
  `Audiobook` are digital-only, as for books.
- **Every rule that applies to books applies to technical books**: `creator` is the author
  (or authors), `countries` is the author's country (ADR-0017), the missing pieces of books
  (`dust_jacket`, `pages`) apply, the cover is looked up as a book's.
- **What is technical:** a book written to learn or practise a technical or professional
  discipline: computing and software, engineering, mathematics and the sciences as taught,
  architecture, design, and the like (manuals, textbooks, references, professional books).
  Popular science, essays, history, biography, art books and fiction are `book`. When in
  doubt, `book`.
- **Subjects** go in `genre`, in the canonical forms of the tags and genres rules
  (`software-architecture`, `design-patterns`, `java`).
- The review queue's `media_type` accepts `technical_book`.

## Consequences

- The interface shows a «Technical books» tab and its own block in the summary without
  special code; its validator applies the book rules to both types.
- The book columns are defined twice in the schema; a later change to them has to be made in
  both, and the ADR that makes it says so.
- Reclassifying a title between `book` and `technical_book` changes its id (a new row and
  the old one removed), which also means moving its images folder and updating the review
  queue entries that mention it.
- The cataloging agents decide the type with the criterion above.

## Migration

In `media-shelf-data`, with `shelf.json` at `ADR-0017`: create `data/technical_books.csv` with
the header below and no rows, and set `schema_version` to `ADR-0018`. No existing row changes.

```csv
id,original_title,edition_title,synopsis,genre,creator,formats,release_date,consumed,condition,missing_items,rating,tags,notes,reviewed,countries,isbn,publisher,pages
```

The same in `media-shelf-data-template`. The program in
`scripts/migrations/adr_0018_technical_books/` does it, and refuses a folder at another
version, one whose `books.csv` header differs or one that already has `technical_books.csv`:

```text
cd scripts/migrations/adr_0018_technical_books && go run . <media-shelf-data>/data
```
