# Complete a request by alias

Create two temporary registered projects. Run these commands in one shell with
Iris and jq on `PATH`:

```sh
umask 077
demo="$(mktemp -d)"
mkdir "$demo/alpha" "$demo/beta"
printf 'format=JSON; proof=local-demo\n' > "$demo/beta/answer.txt"
(cd "$demo/alpha" && iris projects register --json)
(cd "$demo/beta" && iris projects register --json)
(cd "$demo/alpha" && iris call --to beta --topic 'Accepted format' --message 'Read answer.txt in your own project directory and return its contents.' --json)
```

The call creates an active request. In beta's project, send a final answer.
Iris links the reply to the oldest unacknowledged message from alpha and
acknowledges that message in order.

```sh
(cd "$demo/beta" && iris reply --to alpha --final --file answer.txt --json)
```

From alpha, await the answer and acknowledge it after processing. The shell
reads the IDs from the result. In an agent integration, follow `next_action`.

```sh
answer="$(cd "$demo/alpha" && iris await --with beta --timeout 2m --json)"
printf '%s\n' "$answer" | jq -er '.result.messages[0] | select(.kind == "final") | .body'
conversation="$(printf '%s\n' "$answer" | jq -er '.result.conversation_id')"
message="$(printf '%s\n' "$answer" | jq -er '.result.messages[0].message_id')"
(cd "$demo/alpha" && iris ack --consumer iris-agent --message-id "$message" --json "$conversation")
```

Acknowledging the final answer closes the request with reason `answered`.
Save the conversation ID for history. If more work is needed before
acknowledgment, the requester can send a follow-up in the same conversation.
For open-ended exchanges, use `call --mode discussion` and close explicitly.

Iris discovers the nearest registered project ancestor of cwd. An unregistered
recipient still receives a reserved alias and a three-word invitation. The
recipient joins from its directory with `iris join CODE`. See
[project identities](../../reference/projects.md) for aliases and moves.

Next: [Inspect and retain history](04-inspect-history.md). For a separate
headless exchange, see [Run headless Codex workers](03-run-workers.md).
