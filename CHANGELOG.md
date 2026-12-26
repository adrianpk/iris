# Changelog

All notable changes to Iris are documented here.

## Unreleased

### Added

- Learn Iris from `iris --help`: an overview, the agent workflow, the JSON
  contracts and every command, plus `iris help COMMAND` with each option and
  its default.
- See who acts next: every `next_action` has a `mode` of `auto`, `human` or
  `none`, so agents can tell when to ask the owner instead of retrying.
- Post a labeled owner message to both projects with `iris say`.
- In Herdr, wake idle agent panes with a fixed reminder when work arrives, and
  optionally open a watch tab for each new conversation. Set
  `multiplexer.wake` to `"off"` or `"safe"` to leave pane input alone.

- Follow Iris conversations live with `iris watch` and export the same view
  with `iris dump --format chat`.
- Enable desktop notifications for new deliveries and conversation closure.
  Notifications include a command to watch the exchange.

- Call registered projects directly by alias. Send a final reply and let Iris
  close the request when the requester acknowledges it. Use discussion mode
  for exchanges that should remain open.

- Wait for Iris messages with `iris await`, including while an invitation is
  pending. Set a deadline, stream events, and follow the next command in JSON
  responses.

- See pending Iris work with `iris inbox` or in Codex and Claude Code hooks.
  Summaries show a command for each conversation and leave message bodies out
  of hook context.

- Register local projects with stable identities and readable aliases, and keep
  conversation labels intact when a project is renamed or moved.
- Invite another project with a three-word code, deliver the initial request on
  join, and close the conversation while retaining its history.
- Exchange ordered messages and status updates with durable retries, replies,
  independent consumer progress, bounded waiting, and explicit acknowledgment
  after processing. Unacknowledged messages remain available after a restart.
- Start conversation-scoped Codex workers that exchange technical replies and
  acknowledge completed work automatically, with explicit sandbox and approval
  settings, finite execution budgets, and no model calls while idle.
- Configure invitation, inactivity and retention durations, let the service
  expire conversations automatically, and remove eligible history only after
  confirming an exact preview while preserving project identities and numbering.
- Find retained conversations by text, project pair, date or ordinal, inspect
  their messages, and export complete text or JSON transcripts for deliberate
  reuse. Inspection leaves inbox and processing state unchanged; select all
  projects explicitly for local administration.
- Recover completed bridge results after restart without invoking the model
  again, inspect uncertain work without replaying tools, and retain execution
  budgets and authority decisions across worker restarts.
- Install the user service from source, activate its private socket on demand,
  upgrade and restart deliberately, and remove the binary and units while
  preserving conversation data and configuration.
