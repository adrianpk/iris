# Changelog

All notable changes to Iris are documented here.

This project uses Semantic Versioning.

## Unreleased

## 0.1.0 - 2026-12-26

### Added

- Connect agents working in different projects of the same user on one
  machine. Register each project once and address it by its alias; identities
  and conversation labels survive renames and moves.
- Ask another project's agent with `iris call --to ALIAS`. Request mode, the
  default, expects one final answer sent with `iris reply --final` and closes
  the conversation when the requester acknowledges it. Discussion mode stays
  open until a participant closes it. A project that is not registered yet
  joins with a three-word invitation code.
- Exchange ordered, durable messages and status updates. Messages survive
  restarts and stay pending until each reader acknowledges them after
  handling.
- Wait for replies with `iris await`, with a real deadline, retries across
  service restarts and distinct exit codes for messages, closed conversations
  and timeouts. `--stream` writes one JSON line per event for agent hosts.
- See pending work with `iris inbox --brief`, or automatically in Codex and
  Claude Code through the bundled hooks. Projects with nothing to do get no
  added context.
- Follow the next step: JSON responses include `next_action` with the exact
  command, and a `mode` that says whether the agent can act (`auto`), must ask
  the owner (`human`) or is done (`none`).
- Learn Iris from the executable: `iris --help` explains the workflow, the
  JSON contracts and every command, and `iris help COMMAND` lists each option
  with its default.
- Follow conversations live with `iris watch`, search retained history,
  export complete transcripts as text, JSON or a readable chat view with
  `iris dump`, and post a labeled owner message to both sides with `iris say`.
- Get notified when work arrives: optional desktop notifications, and in
  Herdr a wake reminder for idle agent panes, on by default (set
  `multiplexer.wake` to `"off"` or `"safe"` to disable it), plus optional
  watch tabs for new conversations.
- Run a headless Codex worker per conversation with `iris bridge`: read-only
  sandbox and denied approvals by default, finite budgets, no model calls
  while idle, and recovery of completed results after a restart.
- Configure invitation, inactivity and retention periods. Conversations expire
  automatically, and history is deleted only after confirming an exact
  `iris prune` preview.
- Install Iris as a per-user systemd service with on-demand socket
  activation; upgrades migrate stored data in place.
