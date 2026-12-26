# How agents learn Iris

An agent working in one project should be able to use Iris well without
anyone pointing it at this repository. Iris therefore describes itself in
three places, each with its own role.

The executable's help is the first and live reference. `iris --help` gives
the purpose of Iris, the request workflow, the JSON envelopes, `next_action`
with its actions and modes, alias selection and exit codes, followed by an
index of every command. `iris help COMMAND` adds each option with its default.
The help is generated from the same command catalog the executable
dispatches, and tests fail when a command, option, action or mode is missing,
so it always matches the installed version. That is why project instructions
can be two lines: the agent reads the rest from the tool it is about to use.

Responses carry the next step. Each `--json` envelope includes `next_action`,
so an agent follows the exchange instead of reconstructing the protocol from
prose. Its `mode` separates steps the agent takes itself from conditions only
the owner can resolve, such as registering a project or starting the service.
This mirrors how Looper reports its resolutions.

These Diataxis pages are the complete explanation for people and for agents
that need depth: the [User Guide](../tutorials/user-guide/index.md),
[integration guide](../how-to/integrate-an-agent.md), the
[agent protocol](../reference/agent-protocol.md) and the explanations of
[conversations](conversations.md) and [wake-up layers](wake-up-layers.md).
They state the same recommendations as the help: request mode for one answer,
`await` in a background job, `reply --final`, acknowledgment after handling,
and `next_action` as the guide.
