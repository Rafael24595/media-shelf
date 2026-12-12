# ADR-0024: Game copies by platform, and an edition per copy

- **Status:** Accepted
- **Date:** 2026-12-12
- **Amends:** ADR-0022 (copies), ADR-0001 (`formats` of video games)

## Context

ADR-0022 tells a row's copies apart by its formats: `DVD` and `Blu-ray+4K UHD` are two copies
of a film, each with its `condition` and `missing_items`. That works for movies, series and
books, whose formats are what the owner holds. It does not work for video games:

- A game's `formats` is `Physical`, `Code in box` or `Digital`, and its platform is in
  `platform`. The same game on PS3 and Xbox 360 is `formats: Physical`,
  `platform: PS3|Xbox 360`: two copies with the same format, which ADR-0022 cannot tell
  apart. GAM-0003 (Fallout 3) has one `condition` 4 for a sealed PS3 tin and a used Xbox 360
  case, and no way to say which is which. Six games have several platforms.
- What a game is held in is a property of each copy: a PS3 disc and a PS4 game in an account
  are `Physical` and `Digital` of the same row, and `formats: Physical|Digital` cannot say
  which platform is which.

Every media type also has copies of different editions, and `edition_title` holds only one:
Fallout 3 is a Collector's Edition on PS3 and the standard edition on Xbox 360; Red Dead
Redemption is the PS5 edition and the Xbox 360 Classics Game of the Year Edition; a film can
be a standard DVD and a Blu-ray steelbook. Today the differences are written in `notes`, by
hand and in different words each time.

## Decision

### 1. What tells copies apart, per media type

- Each media type in `schema.json` declares the column whose values name its copies,
  `copies_by`: **`platform` for `video_games`**, **`formats` for the others** (also the
  meaning when it is missing, for tools reading an older schema). Everything ADR-0022 says of copies by format holds for copies
  by `copies_by`:
  - a copy is a group of those values owned together, joined by `+` (`PS4+PS5` for one box
    holding both, as `Blu-ray+4K UHD`);
  - `condition` and `missing_items` are prefixed with the copy when the row has several
    (`PS3:5|Xbox 360:3`), all or none of their values;
  - a prefix names values of the row only, each once; copies do not overlap; a value named by
    no prefix is a copy of its own with nothing recorded;
  - copies are written in the order of the column's vocabulary.
- Platform names may not contain `:`, `+` or `|`, as format names (the schema check enforces
  it for every `copies_by` vocabulary).

### 2. `formats` of a game describes its copies

- In `video_games.csv`, `formats` is what each copy is held in, from the same vocabulary
  (`Physical`, `Code in box`, `Digital`):
  - **unprefixed**, its values apply to every copy: `platform: PS3|Xbox 360`,
    `formats: Physical` is a disc on each. This is every game row today;
  - **prefixed**, every copy says its own, the formats of one copy joined by `+`:
    `platform: PS3|PS4`, `formats: PS3:Physical|PS4:Digital`. When prefixed, every copy of
    the row has a value (an error otherwise), as `formats` is required.
- A copy is digital-only when all its formats are digital-only: a `condition` on it is a
  warning, as ADR-0022 says for digital copies.
- Two copies on the same platform are one copy: a PS3 disc and the same game bought again on
  PS3 in an account are `PS3:Physical+Digital`, whose condition is the disc's.
- The wishlist does not change: a wish names the platforms and formats wanted, not copies.

### 3. `editions`: the edition of each copy

- New optional core column **`editions`** (list), the 17th core column, after `countries`,
  in the five data files.
- Its values are always prefixed with a copy, `<copy>:<edition>`:
  `PS3:Collector's Edition|Xbox 360:Standard edition`,
  `DVD:Standard edition|Blu-ray:Steelbook`. A copy without a value has no edition worth
  telling apart. The prefixes follow the rules of section 1; an edition may not contain `|`.
- `edition_title` keeps the title as printed on the owned copy when there is one copy or the
  copies share it; when they differ, it is the title the copies share (`Fallout 3`), and
  `editions` says the rest. Its rules do not otherwise change.
- Editions are free text in English, as written on the box when it has a name ("Game of the
  Year Edition", "Collector's Edition", "Steelbook"), "Standard edition" for the plain one.

### 4. Versions

`schema.json` `version` becomes `ADR-0024`; `docs/csv-schema.md` describes `copies_by`, the
game `formats` per copy and `editions`.

## Consequences

- Each copy of a game has its own state and pieces, and each copy of any title its own
  edition, in fields the validator checks instead of `notes`.
- Most rows do not change: one platform and unprefixed `formats` read as today.
- `formats` means two things: in movies, series and books it names the copies; in games it
  describes them. `copies_by` in the schema says which, and the documentation says it next
  to the column, so that tools and agents do not mix them up.
- The validator and media-shelf-ui gain the rules: the copies come from `copies_by`, the
  game `formats` is checked per copy, and the item form edits copies by platform with their
  format and edition. The collection's format filter must match a game's format whatever
  its copy.
- The cataloger, auditor and reviewer prompts and the cataloguing skill must learn it; until
  they do, unprefixed `formats` and an empty `editions` stay valid.
- A new core column changes every data file's header: a migration program.

## Migration

A Go program, `scripts/migrations/adr_0024_editions` (ADR-0006), in `media-shelf-data`:

1. Adds the empty `editions` column after `countries` in `movies.csv`, `video_games.csv`,
   `books.csv`, `technical_books.csv` and `series.csv`; no other value changes.
2. `data/shelf.json`: `schema_version` → `ADR-0024`.

The six games with several platforms (GAM-0003, GAM-0006, GAM-0012, GAM-0020, GAM-0027,
GAM-0028) keep their unprefixed values, which stay valid. Their copies, conditions and
editions, now in `notes`, are moved to the new fields afterwards as ordinary edits checked by
the owner, not by the program: which copy a condition belongs to is not in the data.

In `media-shelf-data-template`: the same header change, and `schema_version` → `ADR-0024`.
