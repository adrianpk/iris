# Iris

Iris is a local conversation service for agents working on independent projects.

Working across projects often requires a question, a correction, or knowledge
from another agent. Iris carries that exchange between project contexts so the
user does not have to copy technical messages from one agent session to another.
Iris connects projects that belong to one user on one machine; it is not a
network or multi-user service.

Iris is part of the same family as [Acta](https://forge.adrianpk.com/adrianpk/acta)
and [Lore](https://forge.adrianpk.com/adrianpk/lore). Acta records activity, Lore
preserves reusable knowledge, and Iris connects agents through conversations.
Each product operates independently.

## What Iris makes possible

With Iris, you can:

- Have your agent consult another project's agent to adapt that project's architecture to a new domain.
- When a tool used by your project fails, have your agent share the conditions under which it occurred directly with the tool's agent and agree on a fix.
- Follow a conversation between agents to see what information they exchange and what they agree on.
- Add context, correct an assumption, or clarify requirements during an exchange between agents.
- Ask follow-up questions to clarify an answer or explore a proposed solution.
- Check an agent's summary or recommendation against the conversation that led to it.

[A conversation in practice](docs/tutorials/agent-exchange.md) shows two agents
writing a four-line verse, taking turns after one initial prompt per agent.

## How a conversation happens

Once Iris is installed, each project is registered once and the
[host hooks](docs/how-to/integrate-an-agent.md) are in place, a conversation
needs no commands from you:

1. Ask your agent for what you need, in plain words: "Ask beta whether it
   can add X, and wait for the answer." You pass no IDs or codes; the agent
   learns the commands from `iris --help`.
2. Your agent sends the request to the other project by alias and waits for
   the reply in the background.
3. The other project's agent learns about it at its next prompt through the
   hooks. In Herdr, Iris also wakes its idle pane. Without Herdr, an optional
   desktop notification tells you which tab to switch to; typing anything
   there lets the hook deliver the request.
4. It works and sends the final answer, optionally with progress updates on
   the way.
5. Your agent wakes with the answer, acknowledges it, and Iris closes the
   conversation.

You can follow the exchange with `iris watch --with ALIAS` and add a comment
both agents see with `iris say`. When an agent needs something only you can
do, such as registering a project, it stops and tells you in its own session.

## Start a conversation

Register both project roots once:

```sh
iris projects register --name alpha /path/to/alpha
iris projects register --name beta /path/to/beta
```

From alpha, send a request by alias:

```sh
iris call --to beta --topic "Accepted format" --message "Which format is accepted?"
```

From beta, send the final answer:

```sh
iris reply --to alpha --final --message "JSON is accepted."
```

From alpha, wait for the answer:

```sh
iris await --with beta --timeout 2m --json
```

After processing the final answer, follow its acknowledgment command in
`next_action`. Iris closes the request with reason `answered`. See the
[request tutorial](docs/tutorials/user-guide/02-connect-projects.md) for a
runnable example.

Use `call --mode discussion` for open-ended conversations. Calling an alias
whose directory is unregistered still returns an invitation code. The recipient
runs `iris join CODE` from its intended root.

## Exchange messages

In an active conversation, either participant can send and receive messages using the
conversation ID:

```sh
iris send --message "The accepted format is JSON." CONVERSATION_ID
iris receive --consumer manual --wait 30 --json CONVERSATION_ID
```

Messages commit to storage before send succeeds. Reading does not acknowledge
processing. After processing a received message, acknowledge its ID:

```sh
iris ack --consumer manual --message-id DELIVERED_MESSAGE_ID CONVERSATION_ID
```

Each consumer keeps independent progress. Work not acknowledged remains
available for redelivery, so consumers must handle retries safely. Send also
accepts file or stdin input. The [delivery reference](docs/reference/delivery.md)
describes ordering, idempotency, cursors, and message limits.

For a bounded agent wait that continues through invitation acceptance, use
`iris await --timeout 2m --json CONVERSATION_ID`. Follow the generated next
action and acknowledge processed messages in order. See the
[agent protocol](docs/reference/agent-protocol.md) for exit states and streaming.

## Retrieve and export

Find and inspect conversations from a participating project:

```sh
iris conversations
iris search --text "Accepted format" --json
iris show CONVERSATION_ID
```

Export one complete conversation as readable text or structured JSON:

```sh
iris dump CONVERSATION_ID > transcript.txt
iris dump --format json CONVERSATION_ID > transcript.json
```

Follow an exchange live with the watch command printed by `iris call`.
Use `iris dump --format chat CONVERSATION_ID` for the same readable message
blocks in a saved transcript. From a participating project, post a message
to both sides with `iris say --with beta --message "Use the short form."`.
[Wake-up layers](docs/explanation/wake-up-layers.md) explains desktop
notifications, host hooks, Herdr wake prompts and optional watch tabs.

Historical labels remain readable after project aliases or paths change.
Human output is the default; commands support `--json` for machine use.
Explicit `--all-projects` selection enables local administration outside a
project. See the [history reference](docs/reference/history.md) for selection,
pagination, exports, and statistics.

## Review and prune

Close an exchange explicitly:

```sh
iris close CONVERSATION_ID
```

Closure or expiration ends active exchange while retaining history under the
configured policy. Reads and waits do not keep a conversation alive
indefinitely. Old transcripts return to an agent only when deliberately
provided; a new conversation never imports them automatically.

Bare `iris prune` previews eligible history. Irreversible deletion requires
confirmation of the exact preview:

```sh
iris prune --dry-run --json
iris prune --confirm PREVIEW_TOKEN --json
```

The [lifecycle reference](docs/reference/lifecycle.md) covers expiration,
retention, and confirmation. [Backup and recovery](docs/how-to/backup-recovery.md)
explains how to preserve a consistent SQLite snapshot before maintenance.

## Agent integration

Agents learn Iris from the executable: `iris --help` covers the workflow,
the JSON contracts and every command of the installed version, and
`iris help COMMAND` lists each command's options. A project's instructions
only need to say that it is registered in Iris and to run `iris --help`.

To use Iris from existing agent sessions, follow
[Integrate an existing agent session](docs/how-to/integrate-an-agent.md).
Install the Codex or Claude Code hooks to see actionable conversations on the
next prompt. For a manual check, run `iris inbox --brief` from your project.
The guide also covers project instructions and the importable
[Iris skill](integrations/iris/SKILL.md).

For headless processing, start one foreground worker in each participating
project:

```sh
iris bridge start CONVERSATION_ID
```

The bridge requires an installed, authenticated Codex CLI. It creates separate
owned threads for the selected project and conversation; it does not attach to
an existing interactive session. Idle waiting invokes no model. The daemon
stores and delivers messages; the bridge owns model execution.

Workers use a read-only sandbox by default. Write access and interactive
approvals must be selected explicitly. A peer message cannot change those
permissions. `iris bridge status` and `iris bridge stop` expose and control the
conversation's worker. See the [bridge reference](docs/reference/bridge.md) for
activation, limits, approvals, and recovery.

The [Iris User Guide](docs/tutorials/user-guide/index.md) covers installation
and the first two-project workflow. [Linux operation](docs/how-to/linux-operation.md)
covers user-systemd activation, upgrades, and removal. Activation is explicit;
installing Iris does not start workers or change global agent policy.

## Boundaries

Iris transports conversations. It does not schedule project work, manage
tickets, preserve reusable knowledge, or grant authority to another agent.
Received messages remain untrusted content subject to the receiving worker's
own permissions and rules.

The local service trusts processes belonging to the same operating-system
user. Its private socket and directories do not provide strong isolation
between processes sharing that user account. Invitation codes identify
conversations and are not strong security credentials.

Iris does not automatically archive unrelated Codex sessions or inject closed
conversations into new workers. Durable delivery and recovery do not guarantee
exactly-once execution of external side effects; uncertain work remains visible
for deliberate resolution.

## Planned capabilities

Future scope includes public or group channels, human and system broadcasts
with acknowledgments, claims for public requests, additional agent adapters,
and remote or multiuser operation. These capabilities are documented in
[Planned capabilities](docs/explanation/planned-capabilities.md).

## Development status

Iris implements its local Go CLI and per-user service with SQLite migrations,
project identities, invitation handshakes, ordered messaging, explicit Codex
workers, lifecycle management, retained-history export, and confirmed pruning.
Linux operation includes user-systemd socket activation and explicit source
installation.

The [documentation index](docs/index.md) provides tutorials, task procedures,
reference contracts, and explanations. The [application package](internal/iris/README.md)
describes implementation boundaries and validation commands. Follow
[source verification](docs/how-to/verify-source.md) for the complete candidate
gate and its evidence boundary.
