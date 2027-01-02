# Inventory CSV schema

This document is the human-readable definition of the inventory files, which live in the
`media-shelf-data` repository (ADR-0008); its
machine-readable twin is [`schema/schema.json`](../schema/schema.json), which every tool reads
(ADR-0006). Both state the same rules, reflect every accepted ADR in
[`docs/adr/`](adr/README.md) and are only changed together, through an accepted ADR (see
[ADR process](adr/README.md#process)).

Current version: **ADR-0032** (2026-12-29)

## Files

All files sit in the `data/` folder of the data repository (`media-shelf-data/data/`, the
*data folder*, ADR-0010). One file per media type; every file must exist, with at least its
header.

| File | Media type | `id` prefix | Colour | Type-specific columns |
|---|---|---|---|---|
| `movies.csv` | Movies | `MOV-` | `petrol` | `actors` |
| `video_games.csv` | Video games | `GAM-` | `ochre` | `platform`, `actors` |
| `books.csv` | Books | `BOK-` | `terracotta` | `isbn`, `publisher`, `pages` |
| `technical_books.csv` | Technical books (ADR-0018) | `TEC-` | `plum` | `isbn`, `publisher`, `pages` |
| `series.csv` | TV series and miniseries | `SER-` | `slate` | `series_type`, `seasons`, `actors` |
| `review_queue.csv` | Items pending manual review (not media rows) | `REV-` | — | see [Review queue](#review-queue) |
| `wishlist.csv` | Titles the owner wants (not media rows, ADR-0019) | `WSH-` | — | see [Wishlist](#wishlist) |
| `shelf.json` | Manifest: the schema version the data conforms to | — | — | see [Manifest](#manifest) |

Each media type has a colour (`color` in `schema.json`, a name of the [`colors`
vocabulary](#colors-vocabulary), ADR-0033): the tools mark what an item is by it.

Photos are not part of the data. They live in the repository's git-ignored `.source/` folder
(ADR-0010): `.source/pending/` for new photos to catalog (`processed/` once cataloged) and
`.source/review/` for photos that answer review-queue entries (`processed/` once their entries
are closed). The repository keeps no archive copies: the state before a migration is its
previous commit (ADR-0009).

## File conventions

| Rule | Value |
|---|---|
| Encoding | UTF-8, no BOM |
| Delimiter | `,` (comma) |
| Quoting | Fields containing commas, double quotes or line breaks are wrapped in double quotes; inner double quotes are doubled (`""`). |
| Multi-value separator | `\|` (pipe), no surrounding spaces, no empty items. |
| Header | Mandatory, exactly as defined below, in this order. |
| One row per title | The same title owned in several editions/formats is a single row with several `formats` (in video games, several `platform`s); the work is identified by `original_title` and `release_date` (see [Finding a row](#finding-a-row), ADR-0030). Without prefixes, `condition` and `missing_items` describe the edition as a whole (for separate copies, the worst copy and what is missing from any of them); with [copies](#copies), each value carries its copy (ADR-0022), and `edition_types` tells the kind of edition of each copy (ADR-0024). |

## Headers

```csv
# movies.csv
id,original_title,printed_title,synopsis,genre,creator,formats,release_date,consumed,consumed_on,condition,missing_items,rating,tags,notes,reviewed,countries,edition_types,favorite,created,actors

# video_games.csv
id,original_title,printed_title,synopsis,genre,creator,formats,release_date,consumed,consumed_on,condition,missing_items,rating,tags,notes,reviewed,countries,edition_types,favorite,created,platform,actors

# books.csv
id,original_title,printed_title,synopsis,genre,creator,formats,release_date,consumed,consumed_on,condition,missing_items,rating,tags,notes,reviewed,countries,edition_types,favorite,created,isbn,publisher,pages

# technical_books.csv
id,original_title,printed_title,synopsis,genre,creator,formats,release_date,consumed,consumed_on,condition,missing_items,rating,tags,notes,reviewed,countries,edition_types,favorite,created,isbn,publisher,pages

# series.csv
id,original_title,printed_title,synopsis,genre,creator,formats,release_date,consumed,consumed_on,condition,missing_items,rating,tags,notes,reviewed,countries,edition_types,favorite,created,series_type,seasons,actors
```

## Common core columns (all files)

| # | Field | Type | Required | Rules |
|---|---|---|---|---|
| 1 | `id` | text | Yes | `<PREFIX>-<NNNN>` (prefix of the file, four digits, zero-padded), e.g. `MOV-0001`. Sequential per file, unique across all files. Never reused or renumbered. |
| 2 | `original_title` | text | Yes | Title of the original release **in its original language** — never an English or other international title for a non-English work. Non-Latin scripts are romanized (see [Original titles](#original-titles)). |
| 3 | `printed_title` | text | Yes | Title as printed on the owned copy (named `edition_title` until ADR-0031), with standard capitalization (as in the Spanish distributor/FilmAffinity listing, not ALL CAPS). Equal to `original_title` when they match. For an item inside a box set whose own title is not visible, the box-set title. Without the kind of edition that [`edition_types`](#edition_types-vocabulary) records (`Borderlands 2`, not *Borderlands 2: Game of the Year Edition*), so with copies of different editions it is the title they share (`Fallout 3`); a version's own name stays (*Mafia: Edición definitiva*), see [Versions and editions](#versions-and-editions) (ADR-0024). Unprefixed when every copy carries the same title; when they do not, each copy's own, prefixed with it (`Blu-ray:Der Polarexpress\|Blu-ray#2:Polar Express`), and the row is then shown by its `original_title` (see [Copies](#copies), ADR-0030). Never contains `\|`. |
| 4 | `synopsis` | text | No | 1–2 sentences, in English, written in our own words (never copied). |
| 5 | `genre` | list | No | English, lowercase, hyphens instead of spaces, e.g. `sci-fi\|martial-arts`. Canonical forms only (see [Tags and genres](#tags-and-genres)). |
| 6 | `creator` | list | No | Movies: director. Video games: developer studio. Books and technical books: author. Series: creator/showrunner. |
| 7 | `formats` | list | Yes | Owned formats, from the file's [formats vocabulary](#formats-vocabulary). In movies, series and books they name the copies; in video games the platforms do, and `formats` says what each copy is held in, unprefixed for every copy or prefixed per copy (see [Copies](#copies), ADR-0024). |
| 8 | `release_date` | date | No | Original first release: `YYYY-MM-DD`, or `YYYY` if only the year is known. |
| 9 | `consumed` | boolean | Yes | `true` = watched/played/read; `false` = pending (default when unknown). |
| 10 | `consumed_on` | date | No | When it was last consumed: the day it went back to the shelf (a game when set aside for the next one, not when it was started). `YYYY`, `YYYY-MM` or `YYYY-MM-DD`, the parts in that order only. Only when `consumed` is `true`: otherwise a warning, never an error. Not after today, to its own precision (this year or month is not, the next is): otherwise a warning (ADR-0035). Personal: only the owner sets it, cataloguers and reviewers leave it empty; media-shelf-ui sets it to the day an item is marked consumed and clears it when unmarked (ADR-0032). |
| 11 | `condition` | integer 1–5 | No | Physical wear (see [scale](#condition-scale)). Never on a digital-only item or copy (ADR-0029). Per copy with a prefix, see [Copies](#copies). |
| 12 | `missing_items` | list | No | Missing pieces from the [vocabulary](#missing_items-vocabulary). Empty = complete. Never on a digital-only item or copy (ADR-0029). Per copy with a prefix, see [Copies](#copies). |
| 13 | `rating` | integer 1–10 | No | Personal rating. Only when `consumed` is `true`. |
| 14 | `tags` | list | No | Free tags, English, lowercase, hyphens instead of spaces, e.g. `cyberpunk\|oscar-winner`. Canonical forms only; never repeat a genre of the same row (see [Tags and genres](#tags-and-genres)). |
| 15 | `notes` | text | No | Free notes, in English. |
| 16 | `reviewed` | boolean | Yes | `true` = the owner confirmed the row's identification and data against the owned copy; `false` = not confirmed (default for new rows). Only the owner sets `true` (in media-shelf-ui, or telling Claude explicitly). Any change to the row not made by the owner by hand (a proposal applied, a change by Claude) resets it to `false`, whatever the field (ADR-0023). |
| 17 | `countries` | list | No | Where the title comes from, as [country codes](#countries-vocabulary), the main one first, no repeats (ADR-0017). Movies and series: the production countries, as in the credits or the title's Wikipedia article. Video games: the country of the developer studio (`creator`), not of the publisher. Books and technical books: the author's country (with several authors, theirs in the order of `creator`). "Hollywood" is not a country: American films are `US`. Empty = unknown. Like any field, changed by a proposal or by Claude it resets `reviewed` (ADR-0023). |
| 18 | `edition_types` | list | No | The kind of edition, from the [vocabulary](#edition_types-vocabulary): empty = a standard edition. Unprefixed for the whole edition, or per copy with a prefix (`PS3:collectors`), see [Copies](#copies) (ADR-0024). `other` requires an explanation in `notes`. |
| 19 | `favorite` | boolean | No | `true` = one of the owner's favourites, whatever the `rating` (a personal attachment, not a grade; it needs no rating and may be unconsumed). `false` or empty = not a favourite: empty counts as `false` (ADR-0028). Personal: only the owner sets it, cataloguers and reviewers leave it empty. |
| 20 | `created` | date | No | When the row was added, `YYYY-MM-DD`, as the wishlist's and the queue's `created`. Set by whoever adds the row (media-shelf-ui, when it saves a new item or applies a proposal that adds one), never changed afterwards. Not a date: a warning (ADR-0032). |

## Type-specific columns

### `actors` (`movies.csv`, `video_games.csv`, `series.csv`)

| Field | Type | Required | Rules |
|---|---|---|---|
| `actors` | list | No | Main original cast in billing order (up to about eight), full names as credited, romanized like `original_title` for non-Latin scripts. In animation and video games, the original voice actors. Original performances only: no dubbing actors (ADR-0013). A person known under another name is listed under both, the credited one first (`Dwayne Johnson\|The Rock`, `Elliot Page\|Ellen Page`); accents need no second form, since searches ignore them. Like any field, changed by a proposal or by Claude it resets `reviewed` (ADR-0023). |

It is the last column of each of these files, after their other type-specific columns.

### `video_games.csv`

| Field | Type | Required | Rules |
|---|---|---|---|
| `platform` | list | Yes | Values from the [platform vocabulary](#platform-vocabulary). The same game on several platforms is one row, and its platforms are its [copies](#copies) (ADR-0024). |

### `books.csv` and `technical_books.csv`

| Field | Type | Required | Rules |
|---|---|---|---|
| `isbn` | text | No | ISBN-10 or ISBN-13 of the owned edition, digits only (final `X` allowed in ISBN-10). |
| `publisher` | text | No | Publisher of the owned edition. |
| `pages` | integer | No | Page count of the owned edition, positive. |

**Which file a book goes in** (ADR-0018): `technical_books.csv` holds books written to learn or
practise a technical or professional discipline: computing and software, engineering,
mathematics and the sciences as taught, architecture, design, and the like (manuals,
textbooks, references, professional books). Popular science, essays, history, biography, art
books and fiction go in `books.csv`. When in doubt, `books.csv`. The subjects of a technical
book go in `genre` (`software-architecture|design-patterns`, `java|concurrency`). Both files
follow the same rules; moving a title from one to the other gives it a new id.

### `series.csv`

| Field | Type | Required | Rules |
|---|---|---|---|
| `series_type` | enum | Yes | `series` or `miniseries`. |
| `seasons` | list | No | Owned season numbers, positive integers, e.g. `1\|2`. Empty for miniseries. |

## Data language

Documentation and all free-text data (`synopsis`, `genre`, `tags`, `notes`) are in **English**.
Titles are kept as published: `original_title` in the original language and `printed_title`
as printed on the owned copies, without the kind of edition (ADR-0024), each copy's own when
they differ (ADR-0030).

## Vocabularies

### `colors` vocabulary

The colours a media type may have (ADR-0033): `petrol`, `ochre`, `terracotta`, `plum`,
`slate`, `olive`, `rose`, `sand`. A name, not a code: each tool draws it as its themes do. Two
types should not share one; a new type takes one not yet taken.

### `formats` vocabulary

| File | Allowed values |
|---|---|
| `movies.csv`, `series.csv` | `DVD`, `Blu-ray`, `4K UHD`, `VHS`, `Digital` |
| `video_games.csv` | `Physical`, `Code in box`, `Digital` |
| `books.csv`, `technical_books.csv` | `Paperback`, `Hardcover`, `eBook`, `Audiobook` |

Digital-only formats: `Digital`, `eBook`, `Audiobook`.

`Code in box` is a retail box holding a download code instead of the game (ADR-0021): its
box has a condition and can miss pieces like any physical edition; whether the code was
redeemed goes in `notes`.

### Platform vocabulary

`PS1`, `PS2`, `PS3`, `PS4`, `PS5`, `PSP`, `PS Vita`, `Xbox`, `Xbox 360`, `Xbox One`, `Xbox Series X/S`, `NES`, `SNES`, `N64`, `GameCube`, `Wii`, `Wii U`, `Switch`, `Switch 2`, `Game Boy`, `Game Boy Color`, `Game Boy Advance`, `DS`, `3DS`, `Master System`, `Mega Drive`, `Saturn`, `Dreamcast`, `PC`, `Mac`.

A value never contains `|`; where a vendor name does, `/` is used instead (`Xbox Series X/S`).

### `countries` vocabulary

The 249 officially assigned ISO 3166-1 alpha-2 codes, in capitals (`ES`, `US`, `MX`, `GB`,
`FR`, `JP`, `PL`…); the full list is in `schema/schema.json`. Territories with their own code
are used as such (`HK`, `PR`). Codes no longer assigned (`SU`, `YU`, `DD`, `CS`) are not
allowed: a title from a state that no longer exists gets the present-day country where it was
made (a Soviet film shot by Mosfilm is `RU`). Interfaces show the codes by their names.

### `condition` scale

| Value | Meaning |
|---|---|
| 5 | New / sealed |
| 4 | Like new |
| 3 | Good (light wear) |
| 2 | Fair (visible wear, complete) |
| 1 | Poor (damaged or incomplete) |

### `missing_items` vocabulary

| Value | Meaning | Applies to |
|---|---|---|
| `box` | Original box/case | movies, series, video games |
| `manual` | Instruction manual | video games |
| `cover_art` | Cover / inner artwork | movies, series, video games |
| `disc` | Disc or cartridge (case only) | movies, series, video games |
| `extra_disc` | Bonus disc | movies, series, video games |
| `slipcover` | Cardboard slipcover | movies, series, video games |
| `inserts` | Leaflets, maps, posters, stickers | movies, series, video games |
| `code` | Download/DLC code (missing or redeemed) | video games |
| `dust_jacket` | Dust jacket | books, technical books |
| `pages` | Loose or torn pages | books, technical books |
| `other` | Anything else (must be detailed in `notes`) | all |

### `edition_types` vocabulary

The kind of edition of a copy (ADR-0024). No value is a standard edition; a copy can have
several. A value outside the media types it applies to is a warning.

| Value | Meaning | Applies to |
|---|---|---|
| `collectors` | Collector's edition | all |
| `limited` | Limited edition | all |
| `special` | Special edition (Deluxe, Ultimate, Premium…) | all |
| `steelbook` | Metal case | movies, series, video games |
| `goty` | Game of the Year edition | video games |
| `complete` | The same game with all its add-ons (Complete, Ultimate with every DLC…); a remaster or a Definitive Edition is another version, see [Versions](#versions-and-editions) | video games |
| `budget` | Budget re-release: Platinum, Classics, Essentials, Player's Choice… in video games; newspaper and kiosk collections, low-price lines in movies and series | movies, series, video games |
| `other` | Another kind, explained in `notes` | all |

### Copies

A copy is a group of what the owner holds together, named by the values of the media type's
`copies_by` column (`schema.json`, ADR-0024): **`formats`** in movies, series, books and
technical books, **`platform`** in video games. One box (`Blu-ray+4K UHD`, `PS4+PS5`) or a
single value (`DVD`, `PS3`) (ADR-0022). When a row has several copies, every value of
`condition` and `missing_items` is prefixed with its copy, `<copy>:<value>`, the values of a
copy joined by `+`:

```
formats:       DVD|Blu-ray|4K UHD
condition:     DVD:3|Blu-ray+4K UHD:5
missing_items: Blu-ray+4K UHD:slipcover
edition_types: Blu-ray+4K UHD:limited|Blu-ray+4K UHD:steelbook

platform:      PS3|Xbox 360
formats:       Physical
condition:     PS3:5|Xbox 360:3
edition_types: PS3:collectors
```

- Without prefixes `condition` and `missing_items` apply to the edition as a whole: one copy,
  a pack holding every copy, or (for older rows) the worst copy.
- A row's `condition` and `missing_items` values are all prefixed or all unprefixed.
- A prefix names copy values of the row only, each once; copies do not overlap. A value named
  by no prefix is a copy of its own with nothing recorded (a digital copy, typically).
- A copy has at most one `condition`. A copy that is only digital has no `condition` and no
  `missing_items` (ADR-0029).
- Copies are written in the order of the vocabulary of `copies_by`, by their first value, and
  the values inside a copy in that order too.
- Format and platform names never contain `:`, `+`, `#` or `|`.

**A second copy of the same values** (ADR-0025) is numbered with `#`, from 2, in the prefixes
only: two PS3 copies are `PS3` and `PS3#2`, two DVDs `DVD` and `DVD#2`, a second box of
`Blu-ray+4K UHD` is `Blu-ray+4K UHD#2`. The `copies_by` column lists each value once:

```
platform:      PS3|Xbox 360
formats:       PS3:Physical|PS3#2:Physical|Xbox 360:Physical
condition:     PS3:5|PS3#2:4|Xbox 360:4
edition_types: PS3:collectors|PS3#2:goty
```

- A numbered copy repeats values of the row, so "copies do not overlap" does not apply to it;
  its values must be in the `copies_by` column.
- The numbers of a copy run from 2 without gaps over all the row's prefixes (`PS3#3` needs
  `PS3#2`). A numbered copy comes right after the copy it repeats.
- A numbered copy exists only while a prefix names it, so it must record something: in video
  games `formats` is written per copy whenever there is one; elsewhere it needs a condition,
  missing items or a kind of edition.
- Number copies only when they must be told apart: a disc and the same game bought again in
  that platform's account stay one copy, `PS3:Physical+Digital`.

**Video games: `formats` per copy.** The platforms name the copies, and `formats` says what
each is held in (`Physical`, `Code in box`, `Digital`):

- unprefixed, its values apply to every copy: `platform: PS3|Xbox 360`, `formats: Physical`;
- prefixed, every copy has its own, a copy's formats joined by `+`:
  `platform: PS3|PS4`, `formats: PS3:Physical|PS4:Digital`. Prefixed, every copy needs one.
- The same game twice on one platform is one copy when one of them is digital:
  `PS3:Physical+Digital`, whose condition is the disc's; two physical copies are numbered
  (below, ADR-0025).
- A copy is digital-only when all its formats are digital-only.

**`edition_types`** (ADR-0024) are the kinds of edition, like `missing_items`: unprefixed
for the whole edition (every copy), or every value prefixed with its copy. That all-or-none is
the column's own: a condition for the whole edition beside kinds per copy is valid.
`printed_title` never repeats a kind recorded here: it is the title the copies share.

**`printed_title`** (ADR-0030) is unprefixed when every copy carries the same printed title,
and prefixed, `<copy>:<title>`, when they do not, as copies in other languages or releases
printed under other names:

```
original_title: The Polar Express
formats:        Blu-ray
condition:      Blu-ray:4|Blu-ray#2:5
printed_title:  Blu-ray:Der Polarexpress|Blu-ray#2:Polar Express
```

- All values prefixed or none. Prefixed, every copy of the row has exactly one title, a copy
  named by no other field included, and at least two titles differ: titles all the same are
  written once, unprefixed. A row with a single copy is never prefixed.
- A value is prefixed when the text before its first `:` is a copy of the row; format and
  platform names never contain `:`, so a title's own colon (*Gladiator: El gladiador*) is
  never taken for one. A title never contains `|`.
- Its prefixes are copies as those of the other columns, and must not disagree with them.
- **The title a row is shown and sorted by** is its unprefixed `printed_title`, or, when
  prefixed, its `original_title`: the title its copies share. A search by title looks in
  `original_title` and in every copy's `printed_title`.

### Finding a row

The work is identified by its `original_title` and `release_date` (the year; the `creator`
too when that is not enough, as remakes share an original title), not by `printed_title`: two
rows can share a translated title, and one row can have several (ADR-0030). An item whose
cover shows a translated title is looked for by its original title:

- no row has it: a new row;
- a row has it: the item is another copy of that row, unless one of its copies is that very
  one (same format or platform, kind of edition and printed title), which makes it a
  duplicate. A new copy is added to the row (ADR-0022, ADR-0025); if its printed title
  differs from the row's, `printed_title` becomes prefixed.

## Original titles

`original_title` is the title of the original release in its original language. Non-Latin
scripts use the standard romanization of that title:

| Language | Romanization |
|---|---|
| Japanese | Modified Hepburn (macrons allowed: *Rashōmon*) |
| Mandarin | Hanyu Pinyin |
| Cantonese (Hong Kong productions) | The original title as IMDb gives it; when IMDb gives none, or romanizes another title of the film, Jyutping without tones of the Chinese title of the original release (ADR-0026). A Hong Kong film shot in Mandarin follows the Mandarin rule |
| Korean | Revised Romanization |
| Other (Russian, Thai…) | The romanized form used by IMDb / Wikipedia |

Video games keep the title of their first release in its original market (Western games keep
their English title).

### Versions and editions

A **version** is another release of a work with its own name and content: a remaster, a remake,
a Definitive Edition, a director's cut… (*Sleeping Dogs: Definitive Edition*, *Doom 3: BFG
Edition*, *Bully: Scholarship Edition*). It is its own row, with its own `original_title` and
the `release_date` of that version, even beside a row for the original.

An **edition** is the same work in another package or with its add-ons: Game of the Year,
Complete, Collector's, steelbook, budget re-release… It is a copy of the same row, recorded in
`edition_types`, and `printed_title` does not repeat it (ADR-0024).

When in doubt: if the box names a version that changes the game itself, it is a version; if it
only adds packaging, extras or the existing add-ons, it is an edition.

## Tags and genres

- Canonical forms only: the synonyms below are validation errors.
- People are tagged with their full name in kebab case (`steven-spielberg`), except actors: the
  cast goes in `actors`, never in `tags` (ADR-0013).
- Decades are written `1980s`, `1990s`…
- A tag never repeats one of the row's genres.
- Nationalities are not tags: where a title comes from goes in `countries` (ADR-0017). Tags
  about a place a title is *about* or *set in* are fine (`hong-kong` on a game set there,
  `hollywood` on a film about it), as are styles that carry a country in their name (`anime`,
  `nordic-noir`, `italian-exploitation`).
- Forbidden tags: `box-set` (box-set membership goes in `printed_title`/`notes`), and the tags
  that named actors before ADR-0013 (`adam-sandler`, `al-pacino`, `arnold-schwarzenegger`, `bill-murray`, `bob-odenkirk`, `brad-pitt`, `bruce-willis`, `bud-spencer`, `cantinflas`, `charlie-chaplin`, `charlie-sheen`, `charlton-heston`, `christian-bale`, `christopher-lee`, `clint-eastwood`, `daniel-day-lewis`, `dean-martin`, `denzel-washington`, `eddie-murphy`, `jackie-chan`, `jerry-lewis`, `jet-li`, `jim-carrey`, `john-wayne`, `julia-roberts`, `keanu-reeves`, `kevin-costner`, `kurt-russell`, `leslie-nielsen`, `martin-lawrence`, `mel-gibson`, `michael-douglas`, `nicolas-cage`, `rob-schneider`, `robert-de-niro`, `robin-williams`, `ryan-gosling`, `sacha-baron-cohen`, `sean-connery`, `stephen-chow`, `sylvester-stallone`, `terence-hill`, `tom-cruise`, `tom-hanks`, `van-damme`, `viggo-mortensen`, `vin-diesel`, `will-ferrell`): those people go in `actors`; and the nationality tags moved to `countries` by ADR-0017 (`mexican-cinema`, `spanish-cinema`, `french-cinema`, `british-cinema`, `japanese-cinema`, `italian-cinema`, `german-cinema`, `korean-cinema`, `norwegian-cinema`, `indonesian-cinema`, `spanish-director`, `french`, `british`, `hong-kong-cinema`).

The canonical tables live in `schema/schema.json` (`vocabularies`); new synonyms found later are
added there and here through an ADR.

| Genre synonym | Canonical |
|---|---|
| `action-role-playing` | `action-rpg` |
| `history` | `historical` |
| `sport` | `sports` |

| Tag synonym | Canonical |
|---|---|
| `50s` | `1950s` |
| `60s` | `1960s` |
| `70s` | `1970s` |
| `80s` | `1980s` |
| `90s` | `1990s` |
| `90s-action` | `1990s` |
| `alien` | `aliens` |
| `antihero` | `anti-hero` |
| `asimov` | `isaac-asimov` |
| `assassin` | `assassins` |
| `based-on-true-events` | `based-on-true-story` |
| `biographical` | `biopic` |
| `biography` | `biopic` |
| `comic-book` | `comic-adaptation` |
| `con-artist` | `con-artists` |
| `creature` | `monsters` |
| `creatures` | `monsters` |
| `cult-classic` | `cult` |
| `dc-comics` | `dc` |
| `dickens` | `charles-dickens` |
| `dumas` | `alexandre-dumas` |
| `ensemble` | `ensemble-cast` |
| `gangster` | `gangsters` |
| `kubrick` | `stanley-kubrick` |
| `lovecraft` | `h-p-lovecraft` |
| `lovecraftian` | `h-p-lovecraft` |
| `monster` | `monsters` |
| `nolan` | `christopher-nolan` |
| `palme-d'or` | `palme-d-or` |
| `period` | `period-piece` |
| `spielberg` | `steven-spielberg` |
| `spoof` | `parody` |
| `stevenson` | `robert-louis-stevenson` |
| `tarantino` | `quentin-tarantino` |
| `tolkien` | `j-r-r-tolkien` |
| `true-story` | `based-on-true-story` |
| `wwii` | `world-war-ii` |

## Examples

```csv
# movies.csv
id,original_title,printed_title,synopsis,genre,creator,formats,release_date,consumed,consumed_on,condition,missing_items,rating,tags,notes,reviewed,countries,edition_types,favorite,created,actors
MOV-0001,Blade Runner,Blade Runner,"A blade runner must hunt down four replicants who have returned to Earth.",sci-fi|noir,Ridley Scott,Blu-ray,1982-06-25,true,4,slipcover,9,cyberpunk|classic,"Final Cut edition",true,US,,true,Harrison Ford|Rutger Hauer|Sean Young

# video_games.csv
id,original_title,printed_title,synopsis,genre,creator,formats,release_date,consumed,consumed_on,condition,missing_items,rating,tags,notes,reviewed,countries,edition_types,favorite,created,platform,actors
GAM-0001,Zelda no Densetsu: Toki no Ocarina,The Legend of Zelda: Ocarina of Time,"Link travels through time to stop Ganondorf.",action-adventure,Nintendo EAD,Physical,1998-11-21,true,3,box|manual,10,nintendo|retro,"Loose cartridge",true,JP,,,N64,
GAM-0002,Fallout 3,Fallout 3,"A vault dweller leaves the shelter to search for his father in post-nuclear Washington.",action-rpg,Bethesda Game Studios,Physical,2008-10-28,false,PS3:5|Xbox 360:3,Xbox 360:manual,,post-apocalyptic,,false,US,PS3:collectors,,PS3|Xbox 360,

# books.csv
id,original_title,printed_title,synopsis,genre,creator,formats,release_date,consumed,consumed_on,condition,missing_items,rating,tags,notes,reviewed,countries,edition_types,favorite,created,isbn,publisher,pages
BOK-0001,Dune,Dune,"Paul Atreides and his family take control of the desert planet Arrakis.",sci-fi,Frank Herbert,Hardcover,1965-08-01,false,4,dust_jacket,,classic|saga,,false,US,,,,,

# technical_books.csv
id,original_title,printed_title,synopsis,genre,creator,formats,release_date,consumed,consumed_on,condition,missing_items,rating,tags,notes,reviewed,countries,edition_types,favorite,created,isbn,publisher,pages
TEC-0001,Clean Code: A Handbook of Agile Software Craftsmanship,Clean Code,"Principles and practices for writing readable, maintainable code.",software-craftsmanship|refactoring,Robert C. Martin,Paperback,2008,false,4,,,,,false,US,,,9780132350884,Prentice Hall,

# series.csv
id,original_title,printed_title,synopsis,genre,creator,formats,release_date,consumed,consumed_on,condition,missing_items,rating,tags,notes,reviewed,countries,edition_types,favorite,created,series_type,seasons,actors
SER-0001,The Walking Dead,The Walking Dead: Primera temporada,"A sheriff's deputy wakes from a coma into a world overrun by the dead.",horror|drama,Frank Darabont,DVD,2010,false,,,,zombies|post-apocalyptic,,false,US,,,series,1,Andrew Lincoln|Jon Bernthal|Sarah Wayne Callies
```

## Review queue

`review_queue.csv` lists things the owner must check by hand: items that could not be
identified, ambiguous versions, box sets with unknown contents, inferred data, schema gaps and
shelves that need a new photo. Entries are never deleted; they are closed as `resolved` or
`discarded`.

```csv
id,status,reason,media_type,description,question,candidates,photo,location,related_ids,created,resolved,resolution,notes
```

| # | Field | Type | Required | Rules |
|---|---|---|---|---|
| 1 | `id` | text | Yes | `REV-NNNN`, sequential, never reused. |
| 2 | `status` | enum | Yes | `open`, `resolved`, `discarded`. |
| 3 | `reason` | enum | Yes | `unidentified`, `ambiguous`, `box_set_contents`, `needs_check`, `schema_gap`, `needs_photo` (see below). |
| 4 | `media_type` | enum | No | `movie`, `video_game`, `book`, `technical_book`, `series`; empty if unknown. |
| 5 | `description` | text | Yes | What is visible or known (spine text, label, distributor…). |
| 6 | `question` | text | Yes | What the owner must check or decide. |
| 7 | `candidates` | list | No | Possible identifications, `\|`-separated. |
| 8 | `photo` | list | No | File names (not paths) of the photos where the item appears and of those taken to answer the entry; found by name anywhere under `.source/` (ADR-0010). |
| 9 | `location` | text | No | Position in the photo (shelf, row, neighbours). |
| 10 | `related_ids` | list | No | Ids of affected data rows (e.g. `MOV-0123`). Each must exist. |
| 11 | `created` | date | Yes | `YYYY-MM-DD`. |
| 12 | `resolved` | date | No | `YYYY-MM-DD`; required when `status` is not `open`. |
| 13 | `resolution` | text | No | What was decided / which rows were added or changed; required when `status` is not `open`. |
| 15 | `notes` | text | No | Free notes. |

| `reason` | Meaning |
|---|---|
| `unidentified` | Cannot tell what the item is. |
| `ambiguous` | Several candidates (e.g. original vs remake). |
| `box_set_contents` | The contents of a set are not visible. |
| `needs_check` | A row's data is inferred and must be confirmed on the physical item. |
| `schema_gap` | Does not fit the schema; needs an ADR. |
| `needs_photo` | Not visible enough; needs a new photo. |

## Wishlist

`wishlist.csv` lists the titles the owner wants (ADR-0019). It is not a media file: wishes are
not counted as items and none of the rules about owned copies applies to them. Entries are
never deleted; they are closed as `acquired` or `discarded`.

```csv
id,status,priority,media_type,original_title,creator,release_date,formats,platform,edition,links,notes,created,closed,acquired_id
```

| # | Field | Type | Required | Rules |
|---|---|---|---|---|
| 1 | `id` | text | Yes | `WSH-NNNN`, sequential, never reused. |
| 2 | `status` | enum | Yes | `wanted`, `acquired` (bought; see `acquired_id`), `discarded` (no longer wanted). |
| 3 | `priority` | enum | Yes | `high`, `normal`, `low`. |
| 4 | `media_type` | enum | Yes | `movie`, `video_game`, `book`, `technical_book`, `series`. |
| 5 | `original_title` | text | Yes | The title of the work, by the rules of the data files (original language, romanized) as far as it is known. |
| 6 | `creator` | list | No | As in the data files for that media type. |
| 7 | `release_date` | date | No | Of the original release: `YYYY-MM-DD` or `YYYY`. |
| 8 | `formats` | list | No | Formats that would do, from that media type's formats; several means any of them, empty means any. |
| 9 | `platform` | list | No | Video games only, from the platforms vocabulary; empty for other media types. Several means any of them. |
| 10 | `edition` | text | No | A particular edition, free text (`Steelbook 4K`). Not `printed_title`, which is read from a copy. |
| 11 | `links` | list | No | Absolute `http://` or `https://` URLs, `\|`-separated; a URL containing `\|` is written with it encoded (`%7C`). |
| 13 | `notes` | text | No | Free text. |
| 13 | `created` | date | Yes | When the wish was noted, `YYYY-MM-DD`. |
| 14 | `closed` | date | No | `YYYY-MM-DD`; required when `status` is not `wanted`, empty when it is. |
| 15 | `acquired_id` | text | No | Id of the item bought (`MOV-0731`); it must exist in the data file of `media_type`. Required when `status` is `acquired`, empty otherwise. |

- **One row per work**: editions that would all do go in one row (`formats`, `platform`,
  `edition`); editions wanted separately are separate rows.
- **Duplicates are warnings**: a `wanted` wish whose `media_type` and `original_title`
  (ignoring case) match an owned item, or another `wanted` wish. Wanting a second edition of
  something owned is legitimate.
- **No prices and no purchase data** (ADR-0019).

```csv
WSH-0001,wanted,high,movie,Dune: Part Two,Denis Villeneuve,2024,4K UHD,,Steelbook,https://www.example.com/dune-part-two-4k,,2026-12-07,,
```

## Manifest

`shelf.json`, in the data folder next to the CSV files (ADR-0010), declares the version of this schema the data
conforms to (ADR-0008):

```json
{ "schema_version": "ADR-0013" }
```

It is required. The validator reports an error when it is missing, invalid, or when
`schema_version` differs from `version` in `schema/schema.json`; while they differ, tools must
not write data. A schema change is completed by migrating the data and updating this file in
the data repository.

It may also say what a migration wrote in place of what the data did not know (`migrated`,
ADR-0034), so the tools can tell it from what was set:

```json
{ "schema_version": "ADR-0034", "migrated": { "consumed_on": { "value": "2026", "on": "2026-12-29" } } }
```

`consumed_on` is the value the ADR-0032 migration gave every consumed row, a year, and the day
it ran: a row whose `consumed_on` equals that value was consumed before that day, when is not
known. The tools count it apart from what was consumed in that year. A folder that had no rows
when migrated has no `migrated`. A malformed `migrated` is a warning.

## Validation

`media-shelf-ui validate` (repository `media-shelf-ui`) checks every file of the data
repository, including the review queue and the manifest, against `schema/schema.json`. Errors
make it exit with code 1; warnings do not.

Where the data folder and this schema are is configuration of `media-shelf-ui`
(its ADR-0002), not a convention:

| Where | Command |
|---|---|
| Windows (configured with `media-shelf-ui init`) | `media-shelf-ui.exe validate` |
| Any system, explicit paths (run from `media-shelf-data`) | `media-shelf-ui validate -data data -schema <media-shelf>/schema/schema.json` |
| From the Go source | `go run ./cmd/media-shelf-ui validate -data <data folder> -schema <schema.json>` |
