# ADR-0016: Abandoning stalled review requests

- **Status:** Accepted
- **Date:** 2026-12-02

## Context

A reviewer that stops before writing its answer leaves its request `pending` or
`in_progress` for good. This happens when claude-review is stopped by Ctrl+C or by closing its
window (it now marks the request `failed` itself), and also when it is stopped without a
signal: killed by the notifier's `timeout_seconds` (on Windows, a process killed this way gets
no chance to clean up), a crash or a power cut. Under the contract (ADR-0011,
`docs/review-requests.md`) only the reviewer may close such a request, and open requests can be
neither rejected nor deleted, so the owner had no way out but editing the file by hand.

Time alone cannot tell a slow review from a reviewer that is gone: a short limit flags slow
but live reviews (a less capable model may take long), a long one leaves a dead reviewer
unnoticed for as long (the owner's notifier allows an hour).

## Decision

- **Heartbeat.** A reviewer may write `heartbeat_at` (RFC 3339) while a request is
  `in_progress`; one that does promises to refresh it at least once a minute until it writes
  its answer. claude-review does.
- A request still with its reviewer is **stalled**:
  - `in_progress` with a valid `heartbeat_at`: when the last beat is more than **5 minutes**
    old, however long the review has taken;
  - otherwise (a reviewer that does not beat, or `pending`): when it has been so for longer
    than the notifiers' time limit, the longest `timeout_seconds` of the notifiers that run a
    command (media-shelf-ui's `review_limit_seconds`), counted from `claimed_at` while
    `in_progress` and from `created` while `pending`. A reviewer run by such a notifier has
    been stopped by then. URL notifiers only pass the request on, so they set no limit; with
    no command notifier such a request is never stalled.
- The owner may mark a stalled request **failed**.
- The tool writes `status: failed` and a `failure` that says the owner abandoned it, since
  when (or since the last beat) and the limit; `claimed_by` and `claimed_at` are kept. From there the request is like any
  failed one: it can be retried (`superseded_by`) or deleted.
- The tool refuses a request that is not stalled: the reviewer may still answer.
- A reviewer must read the request again before writing its answer, or a beat, and write only
  if the request is still `in_progress` under its own claim (`claimed_at`); otherwise it leaves
  the request as it is and drops its answer. claude-review then also stops Claude Code, so a
  request the owner gave up on uses no more of the owner's plan.

## Consequences

- A stalled request no longer needs editing by hand; media-shelf-ui shows it as stalled and
  offers "Marcar como fallido".
- With claude-review, a review may take as long as it needs, and a reviewer that is gone
  (killed by the notifier's time limit, crashed, the computer turned off) shows up within
  about 5 minutes instead of after the notifiers' time limit.
- The transition `pending | in_progress → failed` is no longer the reviewer's alone, so
  reviewers must check their claim before writing (claude-review does).
- A reviewer that beats rewrites the request once a minute (a git-ignored file). A beat and the
  owner's "failed" written at the same moment can leave the request `in_progress`: the
  reviewer is alive then, and its next beat or answer proceeds as usual.
- A reviewer that does not beat and is started by hand, outside a notifier, may legitimately
  take longer than the notifiers' limit; if the owner abandons its request, its answer is
  dropped and the request has to be retried. media-shelf-ui warns about this when asking for
  confirmation.

## Migration

None: no data or schema change. `schema_version` is unchanged.
