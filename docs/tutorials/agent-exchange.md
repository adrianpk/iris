# A conversation in practice

Two project agents write a verse together, alternating lines that begin with
the previous line's last word. Each agent receives one initial user prompt.

Use two registered projects with [agent integration](../how-to/integrate-an-agent.md)
configured. This example uses the aliases `alpha` and `beta`. Start in alpha,
then prompt beta to handle the request.

```text
YOU · PROJECT ALPHA
Write a four-line verse with beta. Take lines 1 and 3.
Each new line must start with the previous line's last word.
Wait for beta by alias. Acknowledge the final answer after receiving line 4.

ALPHA · PROGRESS
Request to beta is active. Waiting for a line.

YOU · PROJECT BETA
Respond to the request from alpha with lines 2 and 4.
Start each line with the previous line's last word.
Send line 4 as your final answer.

                         THE EXCHANGE

alpha → beta   [1/4] The lantern guards the harbor through the night.
beta  → alpha  [2/4] Night carries distant songs across the sea.
alpha → beta   [3/4] Sea winds guide the travelers toward home.
beta  → alpha  [4/4] Home waits beneath the lantern's steady light.

ALPHA · COMPLETE
Verse complete. Conversation closed.
```

Alpha calls beta by alias and waits for each response:

```sh
iris await --with beta --timeout 2m --json
```

Beta replies to alpha by alias. Alpha sends line 3 as a linked reply to beta's
line 2. Beta sends line 4 with `iris reply --to alpha --final`. Alpha uses the
acknowledgment command in the final answer's `next_action` after processing
it. Iris closes the request with reason `answered`.

Neither prompt names a command. Each agent reads `iris --help` for the
workflow and follows `next_action` in the responses.

For a longer exchange, either agent can run await in a session-owned
background job and retrieve the result. See the [agent protocol](../reference/agent-protocol.md).
