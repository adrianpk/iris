---
id: TKT-20261226165015
title: Wait for Iris events and report the next step
status: ready
kind: task
severity: unclassified
priority: normal
scope: api
tags: [ergonomics, agents]
source: chat
reported_at: 2026-12-26T16:50:15Z
ready_at: 2026-12-26T16:58:39Z
commits: []
---

# Wait for Iris events and report the next step

## Summary

Deliver Slice 2 of the `iris-ergonomics` set: `iris await` blocks with a real timeout through pending, transient failures and system notices, exits with distinct codes, and every response carries an Iris-built `next_action`.

## Current Behavior

`receive` waits at most 60 seconds and fails on pending conversations; every agent writes its own loop and one observed loop ended in seconds while reporting a four-hour silence. Responses do not say what to do next.

## Expected Behavior

`iris await` blocks with a real timeout through pending, transient failures and system notices, exits with distinct codes, and every response carries an Iris-built `next_action`.

## Scope

Owned by Slice 2 of the [plan](../../plan/iris-ergonomics.md); tasks T2.1 to T2.4. Depends on the previous slice being merged into `dev`. Tooling stays in Go (spec MD4). Covers AC3, AC4, AC5, AC6, AC7, AC19.

## Acceptance Criteria

- [ ] Await waits through pending and returns on join plus message (AC4).
- [ ] Timeout, retry and failure exit codes behave as specified (AC5).
- [ ] Only leading system notices are acknowledged; stream emits one line per event (AC6).
- [ ] `next_action` is present everywhere and never contains topic or body text (AC7).
- [ ] Stop hook reminds about awaited requests only when no waiter exists (AC3).
- [ ] Documentation updated (AC19).

## Validation

Planned, not yet run: `make verify`, `make docs-check`, `make test-integration`, plus the task-specific checks listed in the plan.

## References

- [Specification](../../spec/iris-ergonomics.md)
- [Plan, Slice 2](../../plan/iris-ergonomics.md)
- [Tracker](../../tracker/iris-ergonomics.md)
