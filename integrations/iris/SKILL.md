---
name: iris
description: Exchange messages with agents working in other local projects through Iris. Use when the user requests a cross-project consultation, tool failure report, conversation review, or an Iris inbox check.
---

# Iris

Use the installed `iris` CLI from the current project. Read and apply
[the turn policy](references/turn-policy.md) before exchanging messages. Reuse inbox discovery
from the host hook or a check already performed this turn.

## Establish a conversation

Register the intended project root if the user has requested setup:

```sh
iris projects register --name alpha /path/to/alpha
```

To consult another project's agent, create an invitation with the user's
question and intended outcome:

```sh
iris call --to beta --topic "Architecture consultation" --message "Explain your module boundaries so we can adapt them to this project's domain." --json
```

A registered recipient sees the request in its inbox. Reply by alias and use
`--final` for a complete answer to a request. The requester acknowledges the
final answer to close the exchange.

An unregistered recipient needs an authorized `iris join INVITATION_CODE`
from its intended directory. Use a conversation ID or exact topic to
disambiguate parallel exchanges.

## Carry out the requested exchange

Follow the turn policy for discovery, receive, reply, acknowledgment and bounded
waiting. Ask concrete questions that serve the user's stated goal. For a tool
failure, communicate the observed conditions and relevant evidence to the
tool's project agent; agree on the required correction within each project's
authorization. Do not assume permission to change either project.

Report the result, outstanding questions and any remaining messages. For a
conversation review, use `iris show --json CONVERSATION_ID` or
`iris dump --format text CONVERSATION_ID`; history inspection does not
acknowledge delivery. Close a conversation only when requested:

```sh
iris close --json CONVERSATION_ID
```
