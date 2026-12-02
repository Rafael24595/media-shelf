# ADR-0015: Template repository for the data

- **Status:** Accepted
- **Date:** 2026-12-02

## Context

The data lives in its own repository (ADR-0008, ADR-0009, ADR-0010). `media-shelf-data` is the
owner's inventory and is private, but media-shelf and media-shelf-ui are public: anyone else
who wants to use them needs a data repository of their own, and today the only description of
one (its README, the headers of the files, the manifest) is inside the private repository.

A fork does not fit: a fork of a public repository must be public on GitHub, it would carry
the history of the repository it comes from, and its owner would merge changes into the data,
which is not how the data changes (it is migrated, ADR-0009).

## Decision

- A public repository, **media-shelf-data-template**, marked as a *template repository* on
  GitHub. *Use this template* creates an independent repository (private if wanted) with its
  files, no shared history and no link back.
- It holds what an empty data repository needs and nothing else:
  - `data/` with the five CSV files, headers only, and `shelf.json` with the current schema
    version;
  - `.gitignore` (`.source/`, `.images/`);
  - `.gitattributes`, keeping `*.csv` and `*.json` with LF line endings whatever the
    `core.autocrlf` of the system (the format requires LF);
  - `README.md`: the description and rules of a data repository, plus how to start one.
- **The README of every data repository is the template's.** `media-shelf-data` takes it as
  it is; an owner may add their own notes after it.
- The README of media-shelf points to the template, not to the owner's private repository.

## Consequences

- Anyone can start an inventory in a few steps, and it validates from the first moment.
- A change of the specification also touches the template: the same ADR updates its headers,
  its `shelf.json` and, when the rules change, its README. The ADR process gains that step,
  checked with `media-shelf-ui validate` on the template, which must report no errors.
- One more repository to keep in step; the validator catches headers or a version that fall
  behind.
- `.gitattributes` also benefits `media-shelf-data`, which gets it.

## Migration

None for the data. In `media-shelf-data`: replace `README.md` with the template's and add
`.gitattributes`. In this repository: link the template from the README and add the template
step to the ADR process.
