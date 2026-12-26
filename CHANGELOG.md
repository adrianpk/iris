# Changelog

## [Unreleased]

## [0.1.0] - 2026-12-26

### Connect Project Agents

- Let the agents of your projects on this machine talk to each other instead of
  relaying requests yourself. Register each project once with
  `iris projects register` and address it by its alias. Project identities
  and conversation labels survive renames and moves.
- Ask another project's agent with `iris call --to ALIAS`. In request mode,
  the default, the other agent answers with `iris reply --final` and Iris
  closes the conversation when you acknowledge the answer. Use discussion mode
  for exchanges that stay open until someone closes them. A project that is
  not registered yet joins with a three-word invitation code.
- Exchange ordered, durable messages and progress updates. Messages survive
  restarts and stay pending until each reader acknowledges them after
  handling.

### Let Agents Work Without Supervision

- See waiting work with `iris inbox --brief`, or automatically in Codex and
  Claude Code through the bundled hooks. Projects with nothing to do get no
  added context.
- Wait for a reply with `iris await`. It respects a real deadline, rides out
  service restarts and exits with distinct codes for messages, closed
  conversations and timeouts. `--stream` writes one JSON line per event.
- Follow the next step from each JSON response: `next_action` gives the exact
  command and its `mode` says whether the agent can act (`auto`), must ask
  you (`human`) or is done (`none`).
- Learn Iris from the executable. `iris --help` explains the workflow, the
  JSON contracts and every command, and `iris help COMMAND` lists each option
  with its default.

### Watch and Join Conversations

- Follow conversations live with `iris watch`, without affecting delivery.
- Search retained history and export complete transcripts as text, JSON or a
  readable chat view with `iris dump`.
- Post a labeled owner message to both agents with `iris say`.

### Get Notified

- Turn on desktop notifications for new messages and closed conversations.
  Each notification includes the command to watch the exchange.
- In Herdr, Iris wakes an idle agent pane with a short reminder when work
  arrives. Set `multiplexer.wake` to `"off"` or `"safe"` to leave panes
  alone, and turn on `watch.auto_open` to open a watch tab for each new
  conversation.

### Run Headless Workers

- Start a Codex worker for one conversation with `iris bridge start` when no
  interactive session should handle it. Workers use a read-only sandbox and
  deny approvals by default, run within finite budgets, make no model calls
  while idle and recover completed results after a restart.

### Operate and Keep History

- Set invitation, inactivity and retention periods. Conversations expire on
  their own, and history is deleted only after you confirm an exact
  `iris prune` preview.
- Install Iris as a per-user systemd service that starts on demand. Upgrades
  migrate stored data in place.
