# Command reference

Run `iris --help` for the overview, agent workflow and contracts, and
`iris help COMMAND` or `iris COMMAND --help` for a command's description and
every option with its default. Flags precede
positional operands. Root and command help work without configuration, runtime
roots or a service. Human output is default. Commands that accept `--json`
write one versioned success envelope to stdout; failures leave stdout empty and
write an error to stderr. Usage exits 2, operating failures 1 and interrupted
client calls 130. [Agent protocol](agent-protocol.md) explains the next-action
envelope, await dispositions and streaming output.

`dump --format json` emits the semantic transcript object directly;
`dump --json` emits its success envelope. Text dumps are complete readable
transcripts. See [history](history.md) for both forms.

| Command | Behavior and principal options |
| --- | --- |
| `serve` | Foreground private daemon; no positional arguments. |
| `projects register [directory]` | Optional `--name`; derive alias or read the optional project name file. |
| `projects list` | Registry page with `--limit` and `--cursor`. |
| `projects rename ID` | Required `--name`; keep stable identity and historical labels. |
| `projects relocate ID` | Required `--path`; deliberately bind a moved canonical directory. |
| `call` | Required `--to`, `--topic`; `--message`, `--file` or stdin body; optional `--project`, `--idempotency-key`, `--mode request` or `--mode discussion`. |
| `join CODE` | Accept the intended recipient's invitation; optional `--project`. |
| `close ID` | Close explicitly; also accepts `--with ALIAS` and exact `--topic`. |
| `send ID` | Body input as for call; optional `--project`, `--to`, `--kind`, `--reply-to`, `--correlation-id`, `--idempotency-key`. |
| `reply [ID]` | Select `--to ALIAS` with optional `--topic`, or supply an ID. Use `--final`, `--status`, or an ordinary reply. |
| `say [ID]` | Post kind `owner` to both participants in an active conversation. Requires `--message`. Select an ID or `--with ALIAS` and optional exact `--topic`. |
| `receive ID` | `--project`, `--consumer`, `--wait`, `--limit`, `--cursor`, `--retained`; reading leaves acknowledgments unchanged. |
| `await [ID]` | Select `--with ALIAS` with optional exact `--topic`, or supply an ID. `--timeout`, `--consumer`, `--project`, `--json`, `--stream`; waits for messages, closure or a real deadline. |
| `inbox` | Actionable items for `--project` and `--consumer`; output with `--brief` or `--json`. |
| `hook HOST EVENT` | Read event JSON from stdin and surface the inbox to Codex or Claude Code. |
| `ack ID` | Required `--message-id`, optional `--project` and `--consumer`; ordered processing acknowledgment. |
| `conversations` | Scoped history with common filters below; all lifecycle states by default; `--active` selects pending/active. |
| `search` | Scoped retained history with literal `--text` and common filters. |
| `show [ID]` | Metadata and bounded ordered messages; select ID, `--with ALIAS`, or `--pair` plus `--ordinal`. |
| `watch [ID]` | Follow one conversation by ID or `--with`, open project conversations with `--all`, or all projects with `--everything`. Set `--history` from 0 to 200. |
| `dump [ID]` | Complete frozen text, JSON or chat format; ID or `--pair` plus `--ordinal`; project/all-project scope; also accepts `--with ALIAS` for the current project. |
| `stats` | Project counts or explicit `--all-projects`; logical SQLite page allocation is service-wide. |
| `prune` | Bare or `--dry-run` previews; scope, `--conversation`, `--state` and `--before` select eligible history. |
| `prune --confirm TOKEN` | Confirm the exact preview; cannot add new selection flags. |
| `bridge start ID` | Foreground worker; `--project`, `--sandbox`, `--approvals`, `--model`, `--turn-seconds`, `--total-seconds`, `--max-turns`, `--max-tokens`. |
| `bridge status ID` | Inspect binding, limits, progress, approval and recovery hint for the selected project. |
| `bridge stop ID` | Request only that selected binding's stop. |
| `bridge recover ID` | Deliberately inspect only recorded owned work; persisted options remain fixed. |

Project-facing commands accept `--project` where listed. Registry commands
operate on explicit directory/ID operands or the global registry. `conversations`,
`search` and `show` support `--project` or explicit `--all-projects`, `--state`,
`--active`, `--all`, `--conversation`, `--pair first,second`, `--ordinal`,
`--text`, `--since`, `--until`, `--limit` and `--cursor`, subject to each command's
selection rules. Times use RFC3339. Cursor filters/scope must match the page
that issued them. `show` and `dump` cannot guess an ordinal without a pair.

The private operation groups are `projects.register`, `projects.list`,
`projects.rename`, `projects.relocate`, `call`, `join`, `close`, `send`, `reply`, `say`, `receive`,
`ack`, `await`, `inbox`, `conversations`, `search`, `show`, `watch`, `stats`, `dump.open`, `dump.page`,
`dump.close`, `prune.preview` and `prune.confirm`. Bridge owner RPCs are an
internal authority boundary: `bridge.claim`, `bridge.status`, `bridge.stop`,
`bridge.renew`, `bridge.checkpoint`, `bridge.receive`, `bridge.record`,
`bridge.complete` and `bridge.recover`. Use the public CLI for worker lifecycle;
owner tokens and pending result bodies are not public status fields.

See [projects](projects.md), [delivery](delivery.md), [history](history.md),
[lifecycle](lifecycle.md), [bridge](bridge.md), and [runtime](runtime.md) for typed
parameters, defaults, bounds, durability and error behavior.

## Alias selection

`await`, `close`, `show`, `dump`, `watch` and `say` accept `--with ALIAS`. Use `reply --to
ALIAS` to select the same scope when sending a reply. The alias always names
the other project, seen from the selected project: from alpha's directory a
conversation with beta is `--with beta`, and from beta's directory the same
conversation is `--with alpha`. Iris selects the current project from the
working directory. Outside a registered project, add `--project SELECTOR` or
use the conversation ID. All select the open
conversation for that registered project and peer. `--topic` narrows the
selection by exact, case-sensitive equality. Ambiguity returns
`ambiguous_conversation` with IDs, pair ordinals and topics under
`error.candidates`. A missing match returns `no_conversation` with a
`reopen` action. Use an ID to select retained history.

## Inbox and host events

`iris inbox` defaults to `--brief` and consumer `iris-agent`. It reads pending
invitations for the registered recipient, unacknowledged addressed messages
including owner messages and status updates, and unacknowledged terminal notices for joined
participants. It leaves delivery, acknowledgment and activity state unchanged.

Brief output has one body-free line per conversation, newest activity first,
up to 20 lines plus `+N more` when needed. Empty and unregistered scopes produce
no brief output and exit 0. If the service is unreachable, the command exits 1
with a diagnostic on stderr. JSON returns a success envelope with
`result.schema_version`, an `items` array and a `more` count. Each item has
`conversation_id`, `peer_alias`, `messages`, `statuses`, `invitation`, an
optional `terminal_state` and a `next_action` with `action`, `argv` and
`reason`. Generated receive commands use the default consumer. When checking
with a custom consumer, set that same consumer on the follow-up receive and ack.

For terminal items, `receive --retained --wait 0` delivers unread addressed
history and its terminal notice to a joined participant using the same
ordering and acknowledgment rules. Ordinary receive continues to reject closed
or expired conversations.

`iris hook claude-code EVENT` and `iris hook codex EVENT` accept
`SessionStart`, `UserPromptSubmit` and `Stop`. The hook scopes its read to the
event's working directory. Start and prompt responses use
`hookSpecificOutput.additionalContext`. Stop returns `decision: block` with
the brief lines as the reason only when the event sets `stop_hook_active` to
false and there is work or a conversation awaiting a reply without a registered
waiter. Empty, guarded and failed checks exit 0 with no output. See the [installation procedure](../how-to/integrate-an-agent.md).
