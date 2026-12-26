---
id: TKT-20261226165018
title: Wake agent panes and accept owner input
status: ready
kind: task
severity: unclassified
priority: normal
scope: api
tags: [ergonomics, agents]
source: chat
reported_at: 2026-12-26T16:50:18Z
ready_at: 2026-12-26T16:58:39Z
commits: []
---

# Wake agent panes and accept owner input

## Summary

Deliver Slice 5 of the `iris-ergonomics` set: a runtime-detected herdr adapter types a fixed wake line into the target agent pane and can auto-open watch panes; `iris say` posts labeled owner messages; a live Codex and Claude Code exchange is verified.

## Current Behavior

Without the owner switching tabs, an idle agent in a multiplexer pane does not learn that a message arrived, and the owner cannot post into a conversation.

## Expected Behavior

A runtime-detected herdr adapter types a fixed wake line into the target agent pane and can auto-open watch panes; `iris say` posts labeled owner messages; a live Codex and Claude Code exchange is verified.

## Scope

Owned by Slice 5 of the [plan](../../plan/iris-ergonomics.md); tasks T5.1 to T5.4. Depends on the previous slice being merged into `dev`. Tooling stays in Go (spec MD4). Covers AC15, AC16, AC17, AC18, AC19.

## Acceptance Criteria

- [ ] Wake line reaches only the target agent pane; no multiplexer falls back cleanly (AC15).
- [ ] Owner messages are labeled by the `say` operation only (AC16).
- [ ] Auto-open watch pane follows the conversation lifecycle (AC17).
- [ ] Live plain-terminal Codex and Claude Code request exchange recorded (AC18).
- [ ] Wake-up layers explanation and trust reference updated (AC19).

## Validation

Planned, not yet run: `make verify`, `make docs-check`, `make test-integration`, plus the task-specific checks listed in the plan.

## References

- [Specification](../../spec/iris-ergonomics.md)
- [Plan, Slice 5](../../plan/iris-ergonomics.md)
- [Tracker](../../tracker/iris-ergonomics.md)
