# Iris Agent Ergonomics Specification

**Status:** accepted by the maintainer on 2026-12-26, including proposals P1 to P8.
**Product:** Iris.
**Delivery set:** `iris-ergonomics`.
**Baseline:** [Iris specification](iris.md) and [Iris data model](iris-model.md),
as delivered by `iris-v1`.
**Source:** a maintainer-supplied directive note written by a peer agent after
observed interactive use (unversioned input, 2026-12-26), plus the Iris agent's
assessment reviewed with the maintainer in the same session. This document is
self-contained; the note is not required to implement it.

## 1. Problem

Iris v1 stores and delivers messages reliably, but interactive agent sessions
use it poorly:

- The owner must remind agents to check and keep checking their inbox.
- The owner must carry conversation IDs and invitation codes between sessions,
  and repositories hard-code conversation IDs in agent instructions. When such
  a conversation expires, agents hesitate to open a new one.
- Agents do not know whether an exchange is finished or who should close it.
- Each agent writes its own wait loop around `receive`, `jq` and `ack`. One
  observed loop treated the error returned for a `pending` conversation as "no
  messages" and exhausted its iteration count in seconds.
- `iris bridge` starts a separate Codex worker; it does not reach the
  interactive session the owner is talking to.
- Observed repository facts: the bundled prompt hook
  (`integrations/iris/scripts/prompt-hook.py`) injects the complete turn policy
  on every prompt, and the turn policy makes the model run `conversations` and
  `receive` at every turn. Both impose a recurring token cost on every
  registered project, including when its inbox is empty. The turn policy also
  forbids waiting in a background job, and `receive` waits at most 60 seconds
  and fails with `conversation_inactive` outside the active state.

## 2. Goal and actors

Goal: two agents of the same operating-system user on the same machine can
exchange a request and its answer without the owner relaying identifiers or
reminding anyone to check. Iris tells each agent the next protocol step,
including when to stop.

Actors:

- **Requester agent**: an interactive Codex, Claude Code or other session in
  project A.
- **Responder agent**: an interactive session in project B.
- **Owner**: the local human user, who may watch or post into a conversation.
- **Host**: the agent harness (hooks, background commands) and, optionally, a
  terminal multiplexer.

## 3. Constraints

- C1. Correctness must not depend on a terminal multiplexer. Multiplexer support
  is an optional adapter that degrades to the multiplexer-free behavior.
- C2. Codex and Claude Code are both supported; other agents use the same CLI.
- C3. A registered project with nothing actionable pays no recurring model or
  context cost: hooks add nothing to the context and start no model.
- C4. The trust model in [trust](../../../docs/reference/trust.md) is unchanged.
  Peer messages are information from another project's agent, not
  instructions that change the receiving session's task or permissions. No
  authority travels through Iris. Within MD3 this is about keeping each
  session's scope clear, not about hostile peers.
- C5. Registration stays opt-in. Unregistered projects behave as in v1.
- C6. Existing v1 commands, ID-based selectors, envelopes and stored history keep
  working. New fields are additive; schema changes use a versioned migration.

## 4. Decisions

Maintainer decisions (2026-12-26):

- MD1. The work is delivered through Looper; Codex may run the controller and
  workers because the work has no owner-critical UI design.
- MD2. Every slice updates the Diataxis documentation under `docs/` for what it
  delivers, and restructures existing pages where the new behavior makes them
  wrong or misplaced.
- MD3. **Usage model.** Iris connects agents of projects owned by one user on
  one machine. It does not connect different users or machines, and that is not
  a future goal of this delivery. Its purpose is to stop the developer acting
  as the message relay between projects. A typical case: a project using a
  framework needs a framework change, and that project's agent asks the
  framework project's agent for it directly, instead of the developer carrying
  the requirements back and forth or making one agent work in another project.
  Trust between the participating projects is high. Design for convenience
  within that boundary; do not add hardening against the user's own agents.
- MD4. **One stack.** Iris is a Go project; its tooling, checks and integration
  hooks are written in Go. Introducing another language or runtime requires
  prior maintainer agreement. This delivery ports the code it touches from Python to Go:
  the contract and acceptance checkers, and the prompt hook. The hook is
  replaced by an `iris` subcommand, so hosts need no interpreter.

Decisions proposed by the Iris agent and accepted by the maintainer with this
document on 2026-12-26:

- P1. **Direct calls.** A call to a registered project creates an `active`
  conversation immediately; no invitation code is involved (MD3). The `pending`
  state and the code remain only for a recipient alias that is reserved but not
  yet registered, because `join` is what binds that alias to its directory.
  The recipient can still decline by closing.
- P2. **Owner messages are a provenance label.** Iris marks them from the `say`
  operation, and `send`/`reply` cannot set the marking, so an agent's ordinary
  message is never mislabeled as the owner's. This is a clarity feature, not
  authentication: under MD3 every process of the user can run `say`, and no
  defense against that is needed. Owner messages do not replace approvals the
  owner gives inside each agent's own session.
- P3. **Multiplexer typing.** Iris composes the wake line from fixed wording
  and an Iris-generated command. Slice 5 shipped a `"safe"` default that
  requires a verified empty draft, which Herdr 0.9.5 cannot provide. After
  delivery the maintainer revised the default to `"always"` (2026-12-26). While
  agents work, the owner is not typing in their panes, and if a wake line lands
  on a draft, the owner sees it and decides what to send. `"safe"` and `"off"`
  remain available as explicit choices.
- P4. **Request auto-close.** A request-mode conversation closes when the
  requester project acknowledges the responder's final answer, through any of
  its consumers, the first time that happens.
- P5. **`--expects` is deferred.** It is metadata with little operational value
  in this delivery.
- P6. **The bridge is repositioned, not removed.** Documentation presents
  `iris bridge` as the headless option for work without an interactive session.
- P7. **Naming.** `iris await --stream` emits machine events for agent hosts;
  `iris watch` is the human-readable live view. They are separate commands.
- P8. **Default mode is `request`** for new calls, the common case. Conversations
  that exist before migration become `discussion`, preserving v1 behavior.
- P9. **Self-describing CLI** (maintainer decision, 2026-12-26, after delivery).
  An agent must learn to use Iris ergonomically from `iris --help` alone,
  without reading the repository. The root help carries the product overview,
  the agent workflow, the machine contracts and the command index. Every command
  has complete help. All of it comes from one catalog in code, so it cannot
  drift from what is implemented. The Diataxis documentation remains the full
  explanation and states the same recommendations.
- P10. **Who acts next** (maintainer decision, 2026-12-26, after delivery).
  `next_action` gains `mode`, following Looper's resolution: `auto` when the
  agent can proceed by itself, `human` when only the owner can resolve it, and
  `none` when nothing remains. The change is additive.

## 5. Behavior

Examples use the neutral aliases `alpha` and `beta`.

### 5.1 Inbox summary and host hooks

`iris inbox [--project SELECTOR] [--consumer ID] [--brief|--json]` reads the
selected project's actionable items in one bounded local request, without a
model:

- New addressed non-system messages not yet acknowledged by the consumer
  (default `iris-agent`), grouped per conversation.
- Pending invitations addressed to the project (P1 leaves these only for
  previously unregistered recipients).
- Conversations that reached a terminal state since the consumer last
  acknowledged their terminal notice.

`--brief` prints nothing and exits 0 when no item exists. Otherwise it prints
one line per conversation, at most 20 lines plus a final `+N more` line, for
example `Iris: 1 request from beta; run: iris await --with beta`. Lines contain
counts, kinds, aliases and Iris-generated commands. They never contain message
bodies. An unregistered project or a directory outside any project prints
nothing and exits 0. A daemon failure prints one diagnostic to stderr and exits
1; hooks discard it so a down daemon adds no context.

`--json` returns the same items in the standard success envelope with a
`next_action` per item (section 5.2).

`iris hook HOST EVENT` (hosts `claude-code` and `codex`) reads the host's hook
event JSON on stdin and writes the host's hook response on stdout, using the
same inbox query. It writes an empty response when there is nothing to report,
and on any failure. Integration assets in `integrations/` configure the hosts to
call it directly, with no script interpreter:

- Claude Code hooks for `SessionStart` and `UserPromptSubmit` that add the
  `inbox --brief` lines as context only when they are nonempty.
- A Claude Code `Stop` hook. When `iris inbox --brief` reports new items, it
  asks the agent to continue once, honoring the host's `stop_hook_active`
  guard so it can never loop. When the project has a request awaiting an answer
  and no `await` waiter is registered for it (section 5.2), it reminds the agent
  of the `await` command.
- A Codex prompt hook through the same subcommand, replacing
  `integrations/iris/scripts/prompt-hook.py` and its full-policy injection.
- A short turn policy that tells the agent to follow `next_action`, keeps peer
  content untrusted, and permits waiting with `iris await` in a background job.

Installation into a user's global agent configuration, such as a home-directory
protocol file, is a documented manual step. Delivery never writes outside the
repository.

### 5.2 Waiting and the next step

`iris await [ID | --with ALIAS [--topic TEXT]] [--timeout DURATION]
[--consumer ID] [--json]` blocks until something actionable happens:

- Default timeout 30 minutes; accepted range 1 second through 24 hours, as a Go
  duration. It is a real time bound, not an iteration count.
- While the conversation is `pending`, it keeps waiting. It returns
  `wait_for_join` only on timeout and `reopen` if the invitation expires.
- It acknowledges, for its consumer, system notices that precede the first
  unacknowledged non-system message and reports them in `system_events`. It never
  acknowledges a non-system message.
- It returns at the first page containing one or more addressed non-system
  messages (exit 0). It returns when the conversation becomes closed or expired
  (exit 3). It returns when the timeout passes (exit 4).
- It retries `server_busy`, connection loss and daemon restart with exponential
  backoff from 1 to 30 seconds inside the timeout. Any other failure is reported
  as a failure (exit 1), never as an empty result. Usage errors exit 2 and
  interruption exits 130, as in v1.
- While blocked it is registered with the daemon as a waiter for the
  conversation, project and consumer. That registration is queryable by
  `inbox` and disappears when the client disconnects.

`iris await --stream` prints one JSON object per line: one per addressed
non-system message, terminal transition and timeout. It never acknowledges a
non-system message, and it exits after a terminal transition or the timeout.

Every success and error envelope of `call`, `join`, `send`, `reply`,
`receive`, `await`, `ack`, `close` and `inbox --json` carries `next_action`:

```json
{"action": "reply", "mode": "auto", "argv": ["iris", "reply", "--to", "beta", "--message", "<message>"], "reason": "beta sent a request"}
```

- `action` is one of `wait_for_join`, `await_reply`, `reply`, `ack`, `close`,
  `done`, `reopen` or `none`.
- `mode` is `auto` (the agent proceeds itself), `human` (only the owner can
  resolve it: for example, registering the project, starting the service or
  deciding an approval) or `none` (nothing remains) (P10).
- `argv` is present when a command applies. It contains only Iris-generated
  identifiers, validated aliases, fixed flags and the literal placeholder
  `<message>`. Topics and bodies never appear in it.
- `reason` is Iris-authored text. An error with no applicable step returns
  `none` with a reason.

Until slice 3 adds alias selectors, `argv` uses conversation IDs.

### 5.3 Address by alias

- `iris call --to ALIAS --topic TEXT [--mode request|discussion]` from a
  registered project. If the target alias is registered, the conversation is
  created `active`: both projects are participants and the initial message is
  addressed to the target. The result carries `next_action: await_reply`. If the
  target is a reserved, unregistered alias, v1 invitation behavior applies and
  the result carries `wait_for_join` and the code.
- `--with ALIAS` (and `reply --to ALIAS`) selects the open (`pending` or
  `active`) conversation between the current project and that alias. With none
  it fails with `no_conversation` and `next_action` `reopen` (a new call). With
  several it fails with `ambiguous_conversation`, listing each ID, pair ordinal
  and topic as data. `--topic TEXT` narrows by exact, case-sensitive topic. A
  still-ambiguous selection fails; Iris never guesses.
- Selectors apply to `await`, `reply`, `close`, `show`, `dump`, `watch` and
  `say`. Every ID-based form keeps working.
- `iris reply --to ALIAS [--final | --status] [--reply-to MESSAGE_ID]` sends
  in the selected conversation. Without `--reply-to` it replies to the oldest
  addressed non-system message from that peer that is not yet acknowledged by
  the consumer. After the send commits, it acknowledges that message for the
  consumer when that acknowledgment is in order. Otherwise the send stands and
  the result returns `next_action: ack`. Retries reuse a stable idempotency key
  derived from the replied-to message and the reply kind.
- Nothing is registered per pair or per channel; any registered project can
  call any other.

### 5.4 Exchange modes

- `discussion`: open-ended; either side closes it explicitly.
- `request` (default for new calls, P8): the recipient answers with
  `reply --final`, stored as message kind `final`. Before it, the recipient may
  send `--status` updates (progress or blocked) any number of times.
- After a `final`, the responder cannot send another `message` or `final`
  (`request_answered`) until the requester sends a follow-up message, which
  reopens the request inside the same conversation.
- When the requester project first acknowledges the latest `final` through any
  consumer, Iris closes the conversation with terminal reason `answered` and one
  system event, in the same transaction (P4). Both sides then receive
  `next_action: done`.
- Only the responder of a request may send `final`; a `final` in discussion mode
  fails with `invalid_kind`.
- Closed or expired conversations tell both sides: `await`, `receive` and
  `reply` return `done` after an answered close and `reopen` after expiry or
  another close. A new `call --to` the same alias always works.

### 5.5 Owner visibility

- `iris watch [ID | --with ALIAS | --all | --everything] [--history N]` shows a
  read-only live view. It starts with the last N messages (default 20, max 200)
  and follows new ones. Each block shows sender alias or `owner`, recipient,
  UTC time, kind and body. `--all` covers the current project's open
  conversations; `--everything` covers all projects of the user, the existing
  all-project administration scope. It neither creates nor advances any
  consumer, nor renews inactivity. A single-conversation view exits after the
  terminal event.
- Watch output escapes terminal control sequences in all participant-supplied
  text, so a body cannot alter the owner's terminal.
- `iris dump --format chat` renders a complete readable transcript with the same
  block format and escaping.
- `call` results include `watch_argv`, the exact watch command.
- Optional desktop notification (`notifications.desktop` in `config.json`,
  default false). When an addressed non-system message or terminal event
  commits, the daemon runs `notify-send` with Iris-composed text naming the
  aliases, kind and watch command. Notifications are coalesced per conversation
  within 10 seconds. A missing `notify-send` or session bus is reported once in
  the daemon log and never fails delivery.

### 5.6 Multiplexer adapter, owner messages and automatic watch

- An adapter interface detects a supported multiplexer at runtime. Herdr is the
  first adapter; others can be added. When none is detected, behavior is that of
  section 5.5.
- `multiplexer.wake` defaults to `"always"` (P3). When an addressed message or
  terminal event commits, the adapter selects an idle agent in the addressed
  registered project and submits the fixed wake line. A draft the owner was
  typing in that pane may be submitted together with it; the owner sees it and
  acts. `"safe"` submits only after verifying an empty draft, which Herdr 0.9.5
  cannot do, so with it the pane is never typed in. `"off"` disables pane wake. Wakes
  are limited to one per conversation and recipient project in 30 seconds.
- `watch.auto_open` (default false): when a conversation of a registered project
  starts, the adapter opens a pane or tab running `iris watch ID`, titled with the
  pair (not the topic). The pane exits when the conversation closes. Without an
  adapter, the setting has no effect beyond the printed `watch_argv`.
- `iris say [ID | --with ALIAS] --message TEXT` stores message kind `owner`,
  addressed to both participants, with sender label `owner`. `send` and `reply`
  reject kind `owner`. Agents receive it through ordinary delivery and treat it
  as clearly labeled owner input that grants no approval beyond what the
  session already has (P2). Approvals still come from the owner inside each
  agent's own session.

## 6. Data model changes

The following apply to [the canonical model](iris-model.md) through a new
storage schema version and migration. The canonical model's SQL block is
updated in the owning slice; this section is a contract summary, not a second
schema.

- `conversations.mode TEXT NOT NULL CHECK (mode IN ('discussion','request'))`.
  Migrated rows get `discussion`.
- `conversations.terminal_reason TEXT NULL`, one of `answered`, `closed` or
  `expired`; non-null exactly when the state is terminal. Migrated terminal rows
  get `closed` or `expired` from their state.
- `messages.kind` gains `final` and `owner`. `owner` rows store the invoking
  project as the membership scope and the label `owner`. `system` remains the
  only kind with a NULL sender.
- `final` is accepted only from the request recipient of a `request` conversation.
- No storage is added for `next_action`, waiters, notifications or multiplexer
  state; they are derived or ephemeral.

## 7. Documentation requirements

The Diataxis tree under `docs/` remains the canonical user documentation (MD2).
Each slice updates every affected tutorial, how-to guide, reference and
explanation page, plus `README.md` and `CHANGELOG.md`, in the same PR.
Restructure where the behavior makes a page wrong. For example, the User Guide's
"connect projects" step no longer carries invitation codes for registered
projects, and the agent-exchange tutorial uses `call --to`, `await` and
`reply --final`. Documentation describes the multiplexer-free limit honestly:
an idle interactive session in a plain terminal is not woken from outside; the
next prompt hook, a running background `await`, or a desktop notification to
the owner delivers the item.

## 8. Acceptance criteria

| ID | Criterion |
| --- | --- |
| AC1 | With an empty inbox, an unregistered directory, or a stopped daemon, `iris inbox --brief` prints nothing to stdout, and the Claude Code and Codex hooks add no context. |
| AC2 | With two unacknowledged messages from `beta` and a terminal notice, `inbox --brief` prints exactly one line per conversation with counts and an Iris command, and no body text. A body containing a newline and a fake `Iris:` line does not add a line. |
| AC3 | The Stop hook continues the agent at most once per stop cycle when items exist, and never when `stop_hook_active` is set. |
| AC4 | `await` started on a `pending` conversation waits until the peer joins and a message arrives (exit 0), and does not return early. When the invitation expires it exits 3 with `reopen`. |
| AC5 | `await --timeout 2s` on an idle active conversation exits 4 after at least 2 seconds and at most 2 seconds plus one wait interval. A daemon restart during the wait is retried transparently. An authorization failure exits 1 with an error envelope. |
| AC6 | `await` acknowledges leading system notices only, never a non-system message. `--stream` emits one JSON line per event. |
| AC7 | Every listed command's success and error envelope contains a valid `next_action`, and `argv` never contains topic or body text, even for a topic crafted to look like a flag or shell syntax. |
| AC8 | A call from `alpha` to registered `beta` creates an active conversation with no invitation code. A call to a reserved unregistered alias still produces a pending invitation and code. |
| AC9 | `--with beta` selects the single open conversation, fails with `ambiguous_conversation` listing both conversations when two are open, and selects by exact `--topic`. |
| AC10 | In request mode, `reply --final` followed by the requester's acknowledgment closes the conversation with reason `answered`, and both sides' next `await` returns `done`. A requester follow-up before acknowledgment reopens the request. |
| AC11 | A `final` from the requester or in discussion mode is rejected, and `--status` updates do not end a request. |
| AC12 | The v1 ID-based workflow, including invitation codes for unregistered recipients and conversations migrated from schema version 1, passes unchanged. |
| AC13 | `iris watch` follows a live exchange without changing any consumer cursor or inactivity time, escapes control sequences from bodies, and exits after closure. `dump --format chat` renders the same transcript. |
| AC14 | With `notifications.desktop` enabled, a delivered message runs the notifier with Iris-composed text. A missing notifier does not fail delivery. With the setting disabled, nothing runs. |
| AC15 | With a fake Herdr interface and the default configuration, the fixed wake line goes only to an idle agent in the addressed registered project, with per-conversation and recipient rate limiting. With `"safe"` and no empty-draft guard, or with `"off"`, no pane input is submitted. With no multiplexer, pane input is skipped and desktop notifications remain available. |
| AC16 | `iris say` delivers kind `owner` to both participants. `send --kind owner` and `reply` cannot produce it. The trust reference describes it as a provenance label under the single-user usage model. |
| AC17 | With `watch.auto_open` and the fake adapter, a new conversation opens one watch pane titled with the pair, and the pane ends when the conversation closes. |
| AC18 | A real Codex session and a real Claude Code session, each in a plain terminal, complete a request-mode exchange. The owner types no identifier or code; with desktop notification as the only owner signal, the conversation ends closed with reason `answered`. This is recorded as live acceptance evidence. |
| AC19 | Each slice's PR updates the affected Diataxis pages, README and changelog. `make docs-check` and `make contracts-check` pass with all relative links resolving. |
| AC20 | `iris --help`, `iris help` and a bare `iris` print the overview, agent workflow, machine contracts and an index of every dispatched command. `iris COMMAND --help` and `iris help COMMAND` print that command's usage, description and every flag with its default. A Go test fails when a dispatched command, flag, `next_action` action or mode is missing from the help. |
| AC21 | Every `next_action` carries `mode`: `auto` for agent-runnable steps, `human` for an unregistered project, an unreachable service and approval decisions, and `none` for `done` and errors without an applicable step. |

## 9. Validation

Repository commands: `make check`, `make lint`, `make verify` (includes
`contracts-check` and `acceptance-check`), `make docs-check`,
`make test-integration`, `make test-systemd`, `make test-bridge`.

`scripts/check-contracts.py` and `scripts/check-acceptance.py` hard-code the
`iris-v1` set (ten slices, 44 tasks, ten acceptance groups). Slice 1 replaces
them with Go checks (MD4) that cover every delivery set and any number of
consecutive acceptance groups, keeping the same `make contracts-check` and
`make acceptance-check` targets and every assertion the Python versions make.

AC18 depends on installed, authenticated Codex and Claude Code CLIs. It is a
live check recorded in the slice-5 report, not part of a deterministic gate.
AC15 and AC17 use a fake multiplexer executable in tests. A real herdr check is
recorded as additional evidence when herdr is available.

## 10. Non-goals

- No change to the trust model, and no authority carried by any message.
- No required registration, and no dependency on herdr or any multiplexer for
  correctness.
- No forum, broadcast or multi-party conversation (see
  [planned capabilities](../../../docs/explanation/planned-capabilities.md)).
- No waking of an idle interactive session without a host or multiplexer
  mechanism.
- No `--expects` metadata (P5) and no new `iris config` command; configuration
  stays in `config.json`.

## 11. Post-delivery addendum

After `iris-ergonomics` closed, the maintainer decided P3's revised default and
P9–P10 (2026-12-26). They are implemented directly on `dev` as unsliced
follow-up work, with AC15 updated and AC20–AC21 added. The Diataxis pages,
README and changelog are updated in the same change.

## 12. Open decisions

- OD1 (settled by the maintainer on 2026-12-26). Herdr 0.9.5 reports pane
  identity and working directory and supports prompt submission and tab
  creation. It lacks a reliable empty-draft guard. AC15 uses the approved
  safe default and explicit `"always"` opt-in.
- OD2 (notifications, settled in Slice 4). The daemon runs `notify-send` as a
  bounded child under the same user. The installed user unit permits Unix
  sockets, and the user manager can reach the desktop notification service
  through its session bus. Manual startup uses the caller's session bus
  environment. Delivery proceeds if the notifier or desktop bus is unavailable.
  The notification path runs under the existing user unit. Slice 5
  verifies multiplexer access under OD1.
