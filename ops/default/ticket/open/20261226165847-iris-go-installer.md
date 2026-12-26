---
id: TKT-20261226165847
title: Port the Iris installer and its test to Go
status: open
kind: cleanup
severity: low
priority: low
scope: infra
tags: [tooling, go]
source: chat
reported_at: 2026-12-26T16:58:47Z
commits: []
---

# Port the Iris installer and its test to Go

## Summary

Remove the remaining Python dependency from the Iris build by porting
`scripts/install.py` and `scripts/test-install.py` to Go behind the same
`make install`, `make uninstall` and `make test-install` targets.

## Current Behavior

The Makefile runs both scripts through `python3`. Iris is a Go project, and
the maintainer does not want Python tooling in Go projects (spec MD4).

## Expected Behavior

Installation, removal and the installation test run from Go code with the same
observable results, and no repository target needs a Python interpreter.

## Scope

Deferred by the maintainer on 2026-12-26; not part of the `iris-ergonomics`
set, which ports the contract checkers and prompt hook. Schedule separately.

## Acceptance Criteria

- [ ] `make install`, `make uninstall` and `make test-install` behave as
  before with no `python3` invocation.
- [ ] `git ls-files '*.py'` returns nothing once `iris-ergonomics` Slice 1 has
  also landed.

## Validation

Planned, not yet run: `make verify` and `make test-install`.

## References

- [Ergonomics specification, MD4](../../spec/iris-ergonomics.md)
