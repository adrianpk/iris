# Slice 1: Inbox and Hooks

Status: delivered
Delivery set: iris-ergonomics
Plan: [Iris Agent Ergonomics Plan](../../../plan/iris-ergonomics.md)
Tracker: [Iris Agent Ergonomics Tracker](../../../tracker/iris-ergonomics.md)
Branch: `feat/slice-1-iris-inbox-hooks`
PR: [#11](https://forge.adrianpk.com/adrianpk/iris/pulls/11)

## Purpose

Give interactive agents a bounded inbox check at host lifecycle events. Replace
the static prompt injection and make source verification cover every delivery
plan and tracker.

## Delivered Behavior

`iris inbox` reports pending invitations, unread addressed messages and status
updates, and unacknowledged terminal notices for joined participants. Brief
output is silent for empty or unregistered scopes. Each actionable conversation
gets one body-free line, with at most 20 lines and an overflow count.

Codex and Claude Code use the same local inbox query at session start, prompt
submission and Stop. Empty and failed checks add no context. Stop asks for one
continuation when work is waiting and honors the host's continuation flag.

## Implementation Notes

The inbox uses a single scoped query over durable acknowledgment positions.
Discovery creates no cursors and does not extend conversation activity.
`receive --retained --wait 0` lets joined participants process outstanding
deliveries through the terminal notice with ordered acknowledgment.

The Go checkers cover current plan/tracker pairs, documentation links, operation
and storage references, eleven SQLite rejection cases, rollback and retention,
and consecutive acceptance groups with their actual gate selectors. Regression
tests break a link, delivery identity, schema constraint and acceptance mapping.
The existing transport test now asserts the cancelled request result required
by strict lint.

## Contracts Added or Changed

The v1 service accepts the `inbox` operation and opt-in retained delivery.
`inbox --json` returns a bounded result and a generated next action per item.
Generated follow-up commands use the default consumer. With a custom consumer,
use its ID again when receiving and acknowledging.

The host commands use JSON event input and the host's context or continuation
response. Installation into host configuration is manual.

## Files of Interest

- `internal/iris/inbox.go`: bounded summaries and generated actions.
- `internal/iris/hook_cli.go`: host event handling and the Stop guard.
- `scripts/iris-check/`: contract and acceptance map checks.
- [Integration guide](../../../../../docs/how-to/integrate-an-agent.md)
- [Acceptance coverage](../../../../../docs/reference/acceptance.md)

## Validation

All six checks passed through Looper at clean PR head
`6cbfa8757c54a52bcdead825d5579c8eb1897cc3`, merged into `dev` through PR #11.

- `make verify`
- `make docs-check`
- `make test-integration`
- `go test ./scripts/iris-check -count=1`
- `go test ./internal/iris -run '^Test(Inbox|Hook)' -count=1`
- `git diff --check`

The process fixture uses the actual Iris executable and its owned daemon.
Host tests exercise both hook payload shapes over a real local socket. The
controller owns validation of the integrated delivery set.

## Risks and Follow-ups

Real host session acceptance is scheduled in Slice 5.
