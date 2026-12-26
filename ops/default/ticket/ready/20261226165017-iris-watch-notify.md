---
id: TKT-20261226165017
title: Let the owner watch Iris conversations
status: ready
kind: task
severity: unclassified
priority: normal
scope: api
tags: [ergonomics, agents]
source: chat
reported_at: 2026-12-26T16:50:17Z
ready_at: 2026-12-26T16:58:39Z
commits: []
---

# Let the owner watch Iris conversations

## Summary

Deliver Slice 4 of the `iris-ergonomics` set: `iris watch` follows conversations read-only, `dump --format chat` renders readable transcripts, and optional desktop notifications announce deliveries.

## Current Behavior

Exchanges are invisible to the owner unless they read `dump` output or the database, and an idle session gives no signal that work arrived.

## Expected Behavior

`iris watch` follows conversations read-only, `dump --format chat` renders readable transcripts, and optional desktop notifications announce deliveries.

## Scope

Owned by Slice 4 of the [plan](../../plan/iris-ergonomics.md); tasks T4.1 to T4.4. Depends on the previous slice being merged into `dev`. Tooling stays in Go (spec MD4). Covers AC13, AC14, AC19.

## Acceptance Criteria

- [ ] Watch changes no cursor or activity, escapes control sequences and exits on closure (AC13).
- [ ] Desktop notification runs only when enabled and never fails delivery (AC14).
- [ ] Watch and notification how-to guides and references added (AC19).

## Validation

Planned, not yet run: `make verify`, `make docs-check`, `make test-integration`, plus the task-specific checks listed in the plan.

## References

- [Specification](../../spec/iris-ergonomics.md)
- [Plan, Slice 4](../../plan/iris-ergonomics.md)
- [Tracker](../../tracker/iris-ergonomics.md)
