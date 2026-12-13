# ADR-0026: Cantonese original titles as on IMDb

- **Status:** Accepted
- **Date:** 2026-12-13
- **Amends:** ADR-0005 (original titles)

## Context

ADR-0005 romanizes the original titles of Hong Kong productions "as listed by the Hong Kong
Movie Database / Hong Kong Film Archive (usually as on IMDb)". In practice that source cannot be
checked: the Hong Kong Movie Database is often unreachable, and its English view shows the
English title, not the romanized Cantonese one. REV-0090 was left open for that reason, with
five films whose titles could not be confirmed.

IMDb is reachable and gives an "Original title" for every film, but it is not always a
Cantonese romanization of the Chinese title:

- most are (`Seong lung wui` for 雙龍會, *Twin Dragons*; `Ngo si seoi` for 我是誰, *Who Am I?*);
- some films shot in Mandarin get Pinyin (`Xiao quan guai zhao` for 笑拳怪招, *The Fearless
  Hyena*), which is right by the Mandarin rule;
- some romanize another Chinese title of the film (`'A' gai wak 2`, for the alias A計劃2,
  where the film's title is A計劃續集, *Project A II*).

## Decision

The Cantonese row of the romanization table in ADR-0005 becomes:

| Language | Romanization |
|---|---|
| Cantonese (Hong Kong productions) | The original title as IMDb gives it; when IMDb gives none, or romanizes another title of the film, Jyutping without tones of the Chinese title |

- A film's language is its original language: a Hong Kong production shot in Mandarin follows
  the Mandarin rule (Hanyu Pinyin), as IMDb usually does.
- The Chinese title is the one of the original Hong Kong release (the Hong Kong Movie Database
  lists it), not an alias.
- Jyutping without tones: syllables separated by spaces, lower case except the first letter
  and proper names (`A gai waak juk jaap`).

The other rows of ADR-0005 do not change.

## Consequences

- Cantonese titles can be checked against a source that is reachable, and the exceptions have a
  rule of their own instead of a review entry each.
- IMDb's spelling is not always the most correct Jyutping (`Fai caan che` for 快餐車, where
  Jyutping gives `Faai caan ce`); it is followed anyway, since being checkable matters more than
  the spelling, as ADR-0005 already chose for other non-Latin scripts.
- No validator, skill or schema rule changes: `schema.json` and its `version` stay as they are.

## Migration

None. The titles of REV-0090 are corrected by a proposal; other Cantonese titles are corrected
when they are next reviewed.
