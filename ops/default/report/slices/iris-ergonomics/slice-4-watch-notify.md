# Slice 4: Watch and Notifications

Status: delivered
Delivery set: iris-ergonomics
Plan: [Iris Agent Ergonomics Plan](../../../plan/iris-ergonomics.md)
Tracker: [Iris Agent Ergonomics Tracker](../../../tracker/iris-ergonomics.md)
Branch: `feat/slice-4-iris-watch-notify`
PR: [#14](https://forge.adrianpk.com/adrianpk/iris/pulls/14)

## Purpose

Let the owner follow a conversation while it happens and receive optional
desktop notices for new deliveries.

## Delivered Behavior

`iris watch` follows a conversation by ID or alias. It can follow the current
project's open conversations or all projects, with a history tail of up to
200 messages. A single-conversation watch exits after its terminal event.
Call results provide a copyable watch command, and `dump --format chat`
renders the same escaped message blocks.

When enabled, desktop notices describe addressed messages and terminal events.
Each notice includes project aliases, event kind and a watch command. Iris
coalesces notices per conversation within 10 seconds.

## Implementation Notes

Watch uses conversation-local sequence positions held by the client. A snapshot
defines the initial tail, and bounded pages carry later committed messages.
Watch leaves consumer cursors and conversation activity untouched. Chat
rendering escapes terminal controls in participant text.

OD2 is settled for notifications. The Iris daemon launches `notify-send` as a
bounded child on the Unix user bus allowed by the existing unit. A read-only
bus probe found an owner for the desktop notification service and confirmed
the user manager's session bus environment. Notification work starts after the
database commit. A bounded queue and child timeout keep desktop availability
outside the delivery path. Failures are logged once per daemon.

## Contracts Added or Changed

`watch` adds a read-only follow operation. `call` exposes `watch_argv`, and
`dump` accepts the `chat` format. `notifications.desktop` defaults to false.
Notification text contains aliases and fixed Iris text, without message bodies
or topics.

## Files of Interest

- `internal/iris/watch.go` and `internal/iris/watch_read.go`: snapshot and follow.
- `internal/iris/chat.go`: shared chat rendering.
- `internal/iris/desktop_notify.go`: coalescing and notifier lifecycle.
- [Watching guide](../../../../../docs/how-to/watch-conversations.md)
- [Notification guide](../../../../../docs/how-to/desktop-notifications.md)

## Validation

All six checks passed through Looper at clean PR head
`2d1b8afbd845102af519876c3b3827ce69d015fe`, merged into `dev` through PR #14.

- `make verify`
- `make docs-check`
- `make test-integration`
- `go test ./internal/iris -run '^Test(Watch|Chat|Desktop|MissingDesktop)' -count=1`
- `go test -tags=integration ./internal/iris -run '^TestProcess(Watch|Desktop)' -count=1`
- `git diff --check`

The process fixture executes the copyable watch command, verifies live delivery
and compares its output with a complete chat export. Notification tests use
an isolated executable on PATH and check coalescing, disabled behavior and
delivery after a notifier failure. Unit tests cover rollback, the coalescing
boundary and a missing executable.

## Risks and Follow-ups

The notification fixture verifies the daemon-to-notifier contract. Live
desktop and interactive host acceptance remains scheduled for Slice 5.
