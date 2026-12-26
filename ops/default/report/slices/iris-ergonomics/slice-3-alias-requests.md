# Slice 3: Alias Addressing and Requests

Status: delivered
Delivery set: iris-ergonomics
Plan: [Iris Agent Ergonomics Plan](../../../plan/iris-ergonomics.md)
Tracker: [Iris Agent Ergonomics Tracker](../../../tracker/iris-ergonomics.md)
Branch: `feat/slice-3-iris-alias-requests`
PR: [#13](https://forge.adrianpk.com/adrianpk/iris/pulls/13)

## Purpose

Let registered projects start and complete an exchange by alias. Preserve
invitation-based registration and retained v1 conversations.

## Delivered Behavior

A call to a registered peer creates an active request by default. Discussions
remain open until explicitly closed. Unregistered aliases retain their
three-word invitations. Alias selectors operate on open conversations and
return candidate IDs, ordinals and topics when the selection is ambiguous.

`reply` links to the oldest unacknowledged message from the peer by default.
A reply continues to stand when an earlier delivery prevents acknowledging
its target. A responder can publish progress updates and one final answer per
request. The requester can follow up before acknowledgment to continue the
same conversation. Acknowledging the latest final closes the request once
with reason `answered`.

## Implementation Notes

Schema 5 adds modes and terminal reasons, backfills v1 conversations as
discussions and extends the message-kind constraint. The migration preserves
message sequences, reply links, recipients, delivery cursors and bridge
bindings. Alias selectors narrow by exact, case-sensitive topic within the
current project pair.

Final-answer acknowledgment and closure share one SQLite transaction. Status
updates use payload-specific stable retry keys so several updates can refer to
one request. To retry a reply when other deliveries may arrive, keep the same
conversation ID, explicit message target, kind and payload.

## Contracts Added or Changed

`call --mode request` is the default for new exchanges. Direct calls retain the
v1 response shape with an empty invitation code. Existing v1 call keys can
still retrieve their original exchanges. `await`, `show`, `dump` and `close`
accept `--with`, and `reply` accepts `--to`. All existing ID forms continue
to work.

Answered requests return `next_action: done` on retained ID-based waits.
Expired or otherwise closed conversations guide callers to a new call.
Ordered acknowledgment applies across consumers, including bridge workers.

## Files of Interest

- `internal/iris/migrations/005_exchange_modes.sql`
- `internal/iris/conversation_select.go`
- `internal/iris/reply.go` and `internal/iris/request_mode.go`
- [Request tutorial](../../../../../docs/tutorials/user-guide/02-connect-projects.md)
- [Acceptance coverage](../../../../../docs/reference/acceptance.md)

## Validation

All seven checks passed through Looper at clean PR head
`24e04e350ac5db66c90adee67ca792d83354c285`, merged into `dev` through PR #13.

- `make verify`
- `make docs-check`
- `make test-integration`
- `make test-bridge`
- `go test ./internal/iris -run '^Test(ExchangeMigration|Request|Reply)' -count=1`
- `go test -tags=integration ./internal/iris -run '^TestProcess(Alias|UserGuide)' -count=1`
- `git diff --check`

The process fixture runs the published User Guide and checks alias ambiguity,
terminal actions and ordered processing. The migration fixture upgrades a
schema 1 database. Concurrent acknowledgment tests assert one terminal event.

## Risks and Follow-ups

The bridge remains the headless discussion workflow in the User Guide. Live
interactive host acceptance remains scheduled for Slice 5.
