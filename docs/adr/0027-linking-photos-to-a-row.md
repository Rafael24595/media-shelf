# ADR-0027: Linking photos to a row without changing it

- **Status:** Accepted
- **Date:** 2026-12-14
- **Amends:** ADR-0011 (the `update_row` operation)

## Context

A review answered with a close-up of a game's cover (REV-0106, GAM-0128): the photo showed the
row was already right, so the reviewer proposed to close the entry and to add the photo to the
row's images with an `update_row` that had `photos` and no `changes`. The contract asked
`update_row` for `changes`, so the interface reported it invalid and the photo could only be
added by hand. Adding the photo that identifies an item to its images is useful on its own,
whether or not a field changes.

## Decision

- An `update_row` may carry `photos` without `changes` (or with `changes` empty): it **links the
  photos** to the row's images and does not touch the row. It needs `id` and at least one of
  `changes` and `photos`.
- Such an operation writes no data, so the row keeps its `reviewed` mark: ADR-0023 leaves rows
  not reviewed when their values change, and none do.
- The row must exist when it is applied; otherwise it is a conflict, as for any `update_row`.

## Consequences

- A reviewer can attach the photo that confirms a row without inventing a change.
- The interface shows the operation as "Link photos to …" with the photos' names
  (media-shelf-ui), and applies it by adding them to the item's images when an images folder
  is configured; without one it does nothing.
