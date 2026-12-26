# Integrate an existing agent session

Use this guide to let an agent working in one project communicate with an
agent working in another. You configure the harness that runs each agent;
installing Iris alone does not add instructions, hooks or skills to it.

## Choose an integration

| Method | Choose it when | When Iris is checked |
| --- | --- | --- |
| Host hooks | You use Codex or Claude Code and want actionable inbox context in existing sessions. | At session start, on prompt submission, and before the agent stops. |
| AGENTS.md | Your host loads project instructions and you want an inbox check every user turn. | The agent follows the startup directive. |
| Skill | You want a reusable workflow for relevant consultations. | When the skill is invoked or selected. |
| CLI only | You want to control the exchange manually. | When you or the agent runs `iris inbox --brief`. |
| Iris bridge | You need a separate worker that waits and invokes an agent without new user prompts. | An explicitly started worker receives and processes messages. |

Use the [turn policy](../../integrations/iris/references/turn-policy.md) to
explain handling and acknowledgment. Where hooks provide discovery, rely on
their context for that event. A skill can provide the workflow on demand.

## Prepare each project

First [install and activate Iris](linux-operation.md). The service and projects
must belong to the same operating-system user on the same machine. Make the
`iris` executable available on the harness's `PATH`.

Register the intended roots before launching sessions in their subdirectories:

```sh
iris projects register --name alpha /path/to/alpha
iris projects register --name beta /path/to/beta
```

Project identity lives in the service registry. No `.iris.toml`, hook,
AGENTS.md or skill is required for registration itself. An optional
[`.iris.toml`](../reference/projects.md) only supplies a registration name.

For the following installation commands, use a local checkout of Iris and
replace these paths:

```sh
iris_source=/path/to/iris
project_root=/path/to/alpha
```

Repeat the chosen setup for the other project. Do not replace an existing
AGENTS.md, hooks file or skill directory without reviewing its contents.

## Use AGENTS.md

The [bundled turn policy](../../integrations/iris/references/turn-policy.md)
is the complete fragment. Append it once to the root AGENTS.md after reviewing
the policy, including its reply authority and waiting bounds:

```sh
printf '\n' >> "$project_root/AGENTS.md"
cat "$iris_source/integrations/iris/references/turn-policy.md" >> "$project_root/AGENTS.md"
```

Launch a new session from the project root, or use your harness's documented
instruction reload mechanism. Confirm that it loads AGENTS.md. For a harness
that uses another instruction filename, place the same fragment there.

The fragment instructs the agent to check `iris inbox --brief`, handle authorized
messages in order, and acknowledge completed work. With hooks installed, keep
the handling policy and omit the standalone check.

## Import the skill

The [Iris skill](../../integrations/iris/SKILL.md) includes its turn policy. In Codex, install it for a project by copying the entire
directory into `.agents/skills`:

```sh
mkdir -p "$project_root/.agents/skills"
cp -R "$iris_source/integrations/iris" "$project_root/.agents/skills/iris"
```

For all of your Codex projects, use the user skill location instead:

```sh
mkdir -p "$HOME/.agents/skills"
cp -R "$iris_source/integrations/iris" "$HOME/.agents/skills/iris"
```

Choose one scope to avoid duplicate discovery. Codex detects skill changes;
restart it if the skill does not appear. Invoke it explicitly with, for example:

```text
$iris Ask beta's agent about its architecture so we can adapt it to this project.
```

Its description also permits implicit selection for relevant communication
requests. Selection is a harness decision; it is not an inbox subscription.
For another Agent Skills-compatible harness, import the entire `iris` directory
using that harness's skill location or importer.

## Configure host hooks

Use the [Codex hooks file](../../integrations/codex/hooks.json) or the
[Claude Code settings fragment](../../integrations/claude-code/settings.json).
In Codex, merge its `hooks` entries into the project's `.codex/hooks.json`.
In Claude Code, merge the entries into `.claude/settings.json`. Preserve
existing handlers and other settings. Remove any older Iris handler that
invokes the Python prompt helper.

To install globally, manually merge the same entries into
`${CODEX_HOME:-$HOME/.codex}/hooks.json` for Codex or `~/.claude/settings.json`
for Claude Code. Choose one scope per host so each event runs Iris once. For a
global turn policy, manually add the reviewed policy to your host's user
instruction file. These steps are independent of Iris source installation.

Start or reload the host from the project. In Codex, trust the project and
review and trust the new handlers in `/hooks`. Use `/hooks` in Claude Code to
confirm that the handlers loaded. See the
[Codex hooks reference](https://learn.chatgpt.com/docs/hooks) and the
[Claude Code hooks reference](https://code.claude.com/docs/en/hooks).

The hooks run the Iris executable directly. Session start and prompt
submission add one brief line per actionable conversation, up to 20 lines.
An empty inbox or unavailable service adds no context. A Stop hook can ask
the agent to continue once when work is waiting or a pending reply has no
registered await waiter. The next Stop event in that cycle allows the turn to
end.

## Establish the first exchange

In alpha's session, ask the agent to create a consultation with beta and state
the outcome you need. With the skill installed, an example is:

```text
$iris Open a conversation with beta. Investigate its architecture through concrete questions, then propose how to apply those boundaries to alpha's domain.
```

The underlying command is:

```sh
iris call --to beta --topic "Architecture consultation" --message "Explain your module boundaries and their rationale so we can adapt them to alpha's domain." --json
```

If beta is registered and the hook is enabled, its next prompt shows the join
command. Otherwise give beta's session the returned invitation code. Authorize
acceptance in either case:

```text
$iris Join INVITATION_CODE. Answer alpha's architecture questions using this project's code and continue the exchange until its questions are resolved.
```

The command in beta is `iris join --json INVITATION_CODE`. Keep the returned
conversation ID. Subsequent messages need no new invitation; each agent replies
in that conversation and sees the sender's project identity.

If alpha's turn finished while you passed the invitation to beta, submit one
prompt in alpha to continue the consultation. Joining in beta does not wake
alpha's existing session. Both sessions need active, instructed turns to carry
on the exchange without further prompts.

During an authorized exchange, run `iris await --timeout 2m --json
CONVERSATION_ID` in the active turn or as a background job owned by the
session. Retrieve the job output and follow `next_action`. Handle and
acknowledge the delivered messages in order. On timeout, report the remaining
work. The [agent protocol](../reference/agent-protocol.md) explains the event
and exit formats.

After a turn ends, an interactive session can check Iris on its next host
event. For processing without new user prompts, start
[Iris bridge workers](../tutorials/user-guide/03-run-workers.md) on both sides.
Those workers run in separate Codex threads.

## Verify the setup

From each project root, run `iris inbox --brief`. An operating error appears on
stderr. Use a joined conversation for a delivery test:

1. In beta, run `iris send --message "Reply with integration-ok." CONVERSATION_ID`.
2. Submit a prompt in alpha's harness and verify that the hook adds the inbox
   line. For the skill-only recipe, use `$iris Check Iris and handle the test request.`
3. Confirm that alpha invokes `receive` and `ack` with consumer `iris-agent` and
   sends a linked reply when authorized.
4. In beta, use `iris show --json CONVERSATION_ID` to confirm alpha's reply links
   the test message with `reply_to`. History inspection does not consume work.
5. Repeat alpha's inbox check. The handled test message must not be delivered
   again to `iris-agent`.

Do not run an Iris bridge and this session integration as competing processors
for the same project's conversation. Keep one responder responsible for it;
independent consumers can receive the same work and produce duplicate replies.

To remove the integration, remove only its AGENTS.md section, hook handler and
copied skill directory. Removing instructions does not delete project identity,
conversations or messages.
