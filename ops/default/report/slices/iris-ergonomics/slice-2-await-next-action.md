# Slice 2: Await and Next Action

Status: delivered
Delivery set: iris-ergonomics
Plan: [Iris Agent Ergonomics Plan](../../../plan/iris-ergonomics.md)
Tracker: [Iris Agent Ergonomics Tracker](../../../tracker/iris-ergonomics.md)
Branch: `feat/slice-2-iris-await-next-action`
PR: [#12](https://forge.adrianpk.com/adrianpk/iris/pulls/12)

## Purpose

Let an agent wait for the next event and identify the next action without
writing its own receive and retry loop.

## Delivered Behavior

`iris await` waits through a pending invitation, handles leading system events
in order, and returns addressed messages, terminal state or timeout. One real
deadline covers long polls and retries after a daemon restart. Stream output
emits one JSON envelope per message and one final terminal or timeout envelope.

Exchange envelopes attach generated `next_action` guidance. The inbox exposes
the selected consumer's active waiters. Stop can suggest a background await
for a conversation awaiting a reply and suppresses that reminder during an
active wait.

## Implementation Notes

The daemon registers each blocked await by conversation, project and consumer.
It subscribes before rechecking SQLite so activity during registration can
wake the client. A disconnected client releases its subscription. The CLI
keeps one deadline across bounded daemon polls and exponentially backs off on
transient transport failures.

Await acknowledges leading system notices transactionally with delivery state.
Non-system items remain unacknowledged. Stream position advances within the
process while ordered acknowledgments remain durable.

Before request modes, a conversation is awaiting a reply when its most recent
ordinary message came from the selected project. Status updates do not answer
that message.

## Contracts Added or Changed

`await` accepts a conversation ID, consumer, project selector and a timeout
from 1 second through 24 hours. Terminal and timeout results exit 3 and 4.
Existing JSON envelope fields remain available. Generated argv contains fixed
arguments and validated IDs. Follow-up commands that require a custom consumer
can leave argv unset so callers can supply that consumer explicitly.

## Files of Interest

- `internal/iris/await.go` and `internal/iris/await_delivery.go`: daemon wait and acknowledgment behavior.
- `internal/iris/next_action.go`: structured guidance.
- [Agent protocol](../../../../../docs/reference/agent-protocol.md)
- [Agent exchange tutorial](../../../../../docs/tutorials/agent-exchange.md)

## Validation

All six checks passed through Looper at clean PR head
`c53da18edcdb98ca93e164d7fb65d34b09734989`, merged into `dev` through PR #12.

- `make verify`
- `make docs-check`
- `make test-integration`
- `go test ./internal/iris -run '^Test(Await|NextAction)' -count=1`
- `go test -tags=integration ./internal/iris -run '^TestProcessAwait' -count=1`
- `git diff --check`

The process fixture runs the tutorial's await command, stops and restarts its
own daemon, and checks delivery, independent exit statuses, authorization and
stream framing. Controlled-clock tests check invitation expiry. Host payload
tests check Stop reminders against daemon waiter state.

## Risks and Follow-ups

Alias selectors and explicit request modes are scheduled for Slice 3. Live
host-session acceptance remains scheduled for Slice 5.
