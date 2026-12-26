---
id: TKT-20261226165016
title: Address Iris peers by alias and complete requests
status: ready
kind: task
severity: unclassified
priority: normal
scope: api
tags: [ergonomics, agents]
source: chat
reported_at: 2026-12-26T16:50:16Z
ready_at: 2026-12-26T16:58:39Z
commits: []
---

# Address Iris peers by alias and complete requests

## Summary

Deliver Slice 3 of the `iris-ergonomics` set: `call --to` creates an active conversation for registered targets, `--with`/`--to` select conversations by alias, and request mode ends with `reply --final` and automatic closure on the requester's acknowledgment.

## Current Behavior

Registered projects still need an invitation code and conversation IDs; nothing tells either side when an exchange is finished.

## Expected Behavior

`call --to` creates an active conversation for registered targets, `--with`/`--to` select conversations by alias, and request mode ends with `reply --final` and automatic closure on the requester's acknowledgment.

## Scope

Owned by Slice 3 of the [plan](../../plan/iris-ergonomics.md); tasks T3.1 to T3.4. Depends on the previous slice being merged into `dev`. Tooling stays in Go (spec MD4). Covers AC8, AC9, AC10, AC11, AC12, AC19.

## Acceptance Criteria

- [ ] Direct active calls for registered targets; invitations kept for reserved aliases (AC8).
- [ ] Alias selection is exact or fails with the list (AC9).
- [ ] Final plus acknowledgment closes with reason `answered`; follow-up reopens (AC10).
- [ ] Invalid finals are rejected; status updates do not end a request (AC11).
- [ ] v1 workflows and migrated data still pass (AC12).
- [ ] User Guide and tutorials restructured around aliases; bridge repositioned (AC19).

## Validation

Planned, not yet run: `make verify`, `make docs-check`, `make test-integration`, plus the task-specific checks listed in the plan.

## References

- [Specification](../../spec/iris-ergonomics.md)
- [Plan, Slice 3](../../plan/iris-ergonomics.md)
- [Tracker](../../tracker/iris-ergonomics.md)
