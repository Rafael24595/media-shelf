# ADR-0024: Game copies by platform, and the kind of edition of each copy

- **Status:** Accepted; two copies on the same platform told apart by ADR-0025; edition titles per copy by ADR-0030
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
hand and in different words each time ("Collector's", "coleccionista", "Collector's Ed."), so
they can be neither checked, filtered nor counted.

A first draft of this ADR gave each copy a free-text `editions` value. It was changed before
any data used it: what the owner wants to tell apart and look for is the *kind* of edition
(collector's, steelbook, Game of the Year…), from a fixed list; the edition's exact name is
already on the box, in `edition_title`. Putting the kinds in `formats` was also considered and
rejected: in movies, series and books `formats` names the copies, so a steelbook Blu-ray would
become two copies, and the digital-only rules and the format counts would mix media and
editions. A `definitive` kind was dropped before any data used it, too: a Definitive Edition
or a remaster has its own name and content, like *Assassin's Creed IV* and its remaster, so it
is another version of the game, not a kind of edition; `complete` keeps the case of the same
game sold with all its add-ons.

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

### 3. `edition_types`: the kind of edition of each copy

- New optional core column **`edition_types`** (list), the 17th core column, after
  `countries`, in the five data files, with the vocabulary `edition_types` of `schema.json`.
  Like `missing_items`, each value says the media types it usually applies to (other media
  types get a warning):

  | Value | Meaning | Applies to |
  |---|---|---|
  | `collectors` | Collector's edition | all |
  | `limited` | Limited edition | all |
  | `special` | Special edition (Deluxe, Ultimate, Premium…) | all |
  | `steelbook` | Metal case | movies, series, video games |
  | `goty` | Game of the Year edition | video games |
  | `complete` | The same game with all its add-ons (Complete, Ultimate with every DLC…) | video games |
  | `budget` | Budget re-release (Platinum, Classics, Essentials, Player's Choice…) | movies, series, video games |
  | `other` | Another kind, explained in `notes` | all |

  No value is a standard edition. A copy can have several (`limited` and `steelbook`).
- **As `missing_items`**: unprefixed, the values are the whole edition's, so every copy's;
  with several copies, either every value is prefixed with its copy or none is:
  `PS3:collectors`, `Blu-ray+4K UHD:limited|Blu-ray+4K UHD:steelbook`. The prefixes follow
  the rules of section 1. This all-or-none is the column's own: a row may have a condition
  for the whole edition and kinds per copy, as rows migrated from ADR-0022 will.
- `other` needs an explanation in `notes`.
- `edition_title` is the title as printed without the kind of edition that `edition_types`
  records (`Borderlands 2`, not *Borderlands 2: Game of the Year Edition*), so with copies of
  different editions it is the title they share (`Fallout 3`). Its rules do not otherwise
  change.
- A **version** with its own name and content (a remaster, a remake, a Definitive Edition: *Sleeping
  Dogs: Definitive Edition*, *Doom 3: BFG Edition*) is not a kind of edition: it is its own
  row, with its own `original_title` and `release_date`, and its name stays in the title.
- A new kind is a vocabulary change: an ADR, as for any vocabulary.

### 4. Versions

`schema.json` `version` becomes `ADR-0024`; `docs/csv-schema.md` describes `copies_by`, the
game `formats` per copy and `edition_types`.

## Consequences

- Each copy of a game has its own state and pieces, and each copy of any title its kind of
  edition, from a list the validator checks instead of `notes`, which the collection can be
  filtered by ("my steelbooks").
- Most rows do not change: one platform and unprefixed `formats` read as today.
- `formats` means two things: in movies, series and books it names the copies; in games it
  describes them. `copies_by` in the schema says which, and the documentation says it next
  to the column, so that tools and agents do not mix them up.
- The validator and media-shelf-ui gain the rules: the copies come from `copies_by`, the
  game `formats` and `edition_types` are checked per copy, and the item form edits copies by
  platform with their format and kinds of edition (chips, as the missing items). The collection's format filter must match a game's format whatever
  its copy.
- The cataloger, auditor and reviewer prompts and the cataloguing skill must learn it; until
  they do, unprefixed `formats` and an empty `edition_types` stay valid.
- A new core column changes every data file's header: a migration program.

## Migration

A Go program, `scripts/migrations/adr_0024_edition_types` (ADR-0006), in `media-shelf-data`:

1. Adds the empty `edition_types` column after `countries` in `movies.csv`, `video_games.csv`,
   `books.csv`, `technical_books.csv` and `series.csv`; no other value changes.
2. `data/shelf.json`: `schema_version` → `ADR-0024`.

The six games with several platforms (GAM-0003, GAM-0006, GAM-0012, GAM-0020, GAM-0027,
GAM-0028) keep their unprefixed values, which stay valid. Their copies, conditions and kinds
of edition, now in `notes`, are moved to the new fields afterwards as ordinary edits checked by
the owner, not by the program: which copy a condition belongs to is not in the data.

In `media-shelf-data-template`: the same header change, and `schema_version` → `ADR-0024`.
