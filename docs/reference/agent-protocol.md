# Agent protocol

`iris --help` is the self-contained guide for agents: the product overview,
the agent workflow, these contracts and every command. `iris help COMMAND`
lists a command's options with their defaults. Both are generated from the
executable's own command catalog, so they describe the installed version.

Iris uses versioned JSON envelopes. The `call`, `join`, `send`, `reply`, `receive`,
`await`, `ack`, `close` and `inbox` commands attach `next_action` to success
and error envelopes. Errors from these commands use stderr. Alias selection can also supply candidate IDs and topics as structured error data.

## Next action

`next_action.action` is one of `wait_for_join`, `await_reply`, `reply`, `ack`,
`close`, `done`, `reopen` or `none`. The `reason` is an Iris-authored
explanation. When available, `argv` is an array of executable arguments:

```json
{"action":"await_reply","mode":"auto","argv":["iris","await","0123456789abcdef0123456789abcdef"],"reason":"Wait for the next addressed message."}
```

`next_action.mode` says who acts next:

| Mode | Meaning | Examples |
| --- | --- | --- |
| `auto` | The agent can take the step itself. | Every action other than `done` and `none`. |
| `human` | Only the owner can resolve it. Report the `reason` to the owner. Any `argv` is the owner's command, not one for the agent. | Unregistered project, unreachable service, executable and database mismatch, pending approval, uncertain worker effects. |
| `none` | Nothing remains. | `done`, and errors without an applicable step. |

Iris does not notify the owner about a `human` action. The agent stops and
reports the reason in its own session; the owner sees it there. See
[wake-up layers](../explanation/wake-up-layers.md#when-the-owner-is-needed).

Pass arguments individually to a process launcher. Use the same project and
consumer as the exchange. A suggested reply contains the literal `<message>`
placeholder for the authorized response. Topics and message bodies never enter
generated arguments. A custom delivery consumer may require supplying the
appropriate consumer explicitly when Iris omits a command.

An action is a workflow hint. Check user authorization before joining, sending,
or closing. Handle delivered messages in sequence and acknowledge them only
after their work is complete.

## Await

```sh
iris await --with beta --timeout 2m --json
```

An ID can select retained history. Alias and exact topic selectors choose open
conversations. The timeout accepts Go durations from `1s` through `24h` and defaults to `30m`.
The default consumer is `iris-agent`. One CLI deadline covers pending
invitations, daemon waits, and retries. The client retries service saturation
and interrupted socket connections with exponential delays from 1 to 30
seconds within that deadline.

| Exit | Result |
| --- | --- |
| 0 | Addressed messages are available to process. |
| 1 | An operating or authorization error occurred. |
| 2 | The command arguments are invalid. |
| 3 | The conversation closed or expired. Follow `done` or `reopen`. |
| 4 | The deadline passed. A pending conversation reports `wait_for_join`. |
| 130 | The process was interrupted. |

A successful envelope can describe a terminal or timeout disposition. Its
`result.outcome` is `messages`, `terminal` or `timeout`. The result includes
the conversation state, consumer, addressed `messages` and any leading system
notices automatically acknowledged in `system_events`. Iris never acknowledges
a human message or status update on behalf of an await client.

## Streaming and waiters

`iris await --stream` writes newline-delimited success envelopes. Each message
record has one item in `result.messages`. The final record has outcome
`terminal` or `timeout` and uses the corresponding exit status above. A stream
advances its read position locally. Durable processing progress still requires
ordered acknowledgment. If the stream fails, its error envelope goes to
stderr and previously written records remain valid.
Leading system events appear with the next emitted record.

`iris inbox --json` exposes the selected consumer's active await subscriptions
in `result.waiters` as conversation IDs. A subscription disappears when the
poll ends or the client disconnects. The `result.awaiting` array lists up to
20 open conversations awaiting a reply. Requests use the latest requester
message and final answer. Discussions use the latest ordinary sender. Entries include `waiter_active` and a generated await action.
Stop hooks use these entries to remind an agent to start a background await
when it has no registered waiter. Status updates do not count as replies.
