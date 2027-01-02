# Architecture Decision Records

Every change to the definition of the inventory files (in `media-shelf-data`) — columns, names, order, types,
required flags, vocabularies, scales, file conventions or location — **must** be recorded
in an ADR before it is applied.

## Index

| ADR | Title | Status | Date |
|---|---|---|---|
| [0001](0001-initial-csv-schema.md) | Initial CSV schema | Accepted; amended by 0029 | 2026-11-09 |
| [0002](0002-split-title-into-original-and-edition.md) | Split `title` into `original_title` and `edition_title` | Accepted; amended by 0030, 0031, 0032 | 2026-11-09 |
| [0003](0003-one-file-per-media-type.md) | One CSV file per media type | Accepted; amended by 0033 | 2026-11-09 |
| [0004](0004-review-tracking.md) | Review tracking (`reviewed` flag and review queue) | Accepted; amended by 0023 | 2026-11-09 |
| [0005](0005-data-conventions.md) | Data conventions (platform names, original titles, tags and genres) | Accepted; amended by 0026 | 2026-11-10 |
| [0006](0006-machine-readable-schema-and-go-validator.md) | Machine-readable schema and Go validator | Accepted | 2026-11-10 |
| [0007](0007-rename-to-media-shelf.md) | Rename the project to media-shelf | Accepted | 2026-11-10 |
| [0008](0008-separate-data-repository.md) | Separate data repository with a schema-version manifest | Accepted (partially superseded by ADR-0009); amended by 0034 | 2026-11-10 |
| [0009](0009-self-contained-data-repository.md) | Self-contained data repository without archive copies | Accepted (partially superseded by ADR-0010) | 2026-11-10 |
| [0010](0010-data-folder-and-photo-sources.md) | Data folder and photo sources in the data repository | Accepted | 2026-11-10 |
| [0011](0011-review-requests-and-proposals.md) | Review requests and proposals | Accepted; amended by 0027 | 2026-11-10 |
| [0012](0012-claude-reviewer-adapter-in-go.md) | Claude reviewer adapter in Go | Accepted (partially superseded by ADR-0014) | 2026-11-16 |
| [0013](0013-actors-column.md) | `actors` column for movies, video games and series | Accepted | 2026-11-16 |
| [0014](0014-go-assert-in-go-tests.md) | go-assert in the tests of the Go programs | Accepted | 2026-11-18 |
| [0015](0015-data-repository-template.md) | Template repository for the data | Accepted | 2026-12-02 |
| [0016](0016-abandoning-stalled-requests.md) | Abandoning stalled review requests | Accepted | 2026-12-02 |
| [0017](0017-countries-column.md) | `countries` column for every media type | Accepted | 2026-12-06 |
| [0018](0018-technical-books.md) | Technical books as their own media type | Accepted | 2026-12-07 |
| [0019](0019-wishlist.md) | Wishlist | Accepted | 2026-12-07 |
| [0020](0020-wish-requests.md) | Wish requests | Accepted | 2026-12-07 |
| [0021](0021-code-in-box-format.md) | `Code in box` format for video games | Accepted | 2026-12-09 |
| [0022](0022-condition-and-missing-items-per-copy.md) | Condition and missing items per copy | Accepted; amended by 0024, 0025, 0029, 0030 | 2026-12-10 |
| [0023](0023-changes-not-made-by-hand-reset-reviewed.md) | Any change not made by hand resets `reviewed` | Accepted | 2026-12-12 |
| [0024](0024-game-copies-by-platform-and-editions-per-copy.md) | Game copies by platform, and the kind of edition of each copy | Accepted; amended by 0025, 0030 | 2026-12-12 |
| [0025](0025-several-copies-of-one-format-or-platform.md) | Several copies of one format or platform | Accepted | 2026-12-12 |
| [0026](0026-cantonese-titles-as-on-imdb.md) | Cantonese original titles as on IMDb | Accepted | 2026-12-13 |
| [0027](0027-linking-photos-to-a-row.md) | Linking photos to a row without changing it | Accepted | 2026-12-14 |
| [0028](0028-favorites.md) | Favourites | Accepted | 2026-12-17 |
| [0029](0029-nothing-physical-on-digital-copies.md) | No condition or missing pieces on digital copies | Accepted | 2026-12-17 |
| [0030](0030-edition-titles-per-copy.md) | Edition titles per copy | Accepted; amended by 0031 | 2026-12-25 |
| [0031](0031-printed-title.md) | `edition_title` renamed `printed_title` | Accepted | 2026-12-25 |
| [0032](0032-when-an-item-was-added-and-consumed.md) | When an item was added, and when it was consumed | Accepted; amended by 0034, 0035 | 2026-12-29 |
| [0033](0033-a-colour-per-media-type.md) | A colour per media type | Accepted | 2026-12-31 |
| [0034](0034-what-a-migration-made-up.md) | What a migration made up | Accepted | 2026-12-31 |
| [0035](0035-no-consumed-on-in-the-future.md) | No consumed_on in the future | Accepted | 2027-01-02 |

## Process

1. Copy [`template.md`](template.md) to `NNNN-short-kebab-title.md` with the next number.
2. Fill it in with status **Proposed** and share it for review.
3. Once the owner accepts it, set the status to **Accepted** and, in the same change:
   - update [`docs/csv-schema.md`](../csv-schema.md) (including its "Current version" line)
     and [`schema/schema.json`](../../schema/schema.json) (including `version`);
   - if the change needs new validation logic (not just vocabulary or columns), update the
     validator in the `media-shelf-ui` project, with tests;
   - in `media-shelf-data`, migrate the files as described in the ADR's *Migration* section
     and set `schema_version` in `shelf.json` to the new version (same commit there);
   - in `media-shelf-data-template`, update the headers of the changed files, `shelf.json`
     and, if the rules change, the README (ADR-0015);
   - add the ADR to the index above.
4. Run `media-shelf-ui validate` on the data and on the template — both must report no errors.
5. ADRs are immutable once accepted. To reverse or amend one, write a new ADR and set the
   old one's status to **Superseded by ADR-NNNN**.
6. Rejected proposals are kept with status **Rejected**.

All ADRs are written in English.
