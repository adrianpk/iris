# Slice 5: Multiplexer and Owner Input

Status: delivered
Delivery set: iris-ergonomics
Plan: [Iris Agent Ergonomics Plan](../../../plan/iris-ergonomics.md)
Tracker: [Iris Agent Ergonomics Tracker](../../../tracker/iris-ergonomics.md)
Branch: `feat/slice-5-iris-multiplexer-owner`
PR: [#15](https://forge.adrianpk.com/adrianpk/iris/pulls/15)

## Purpose

Let the owner follow and participate in Iris conversations, and give idle agent
panes an optional reminder to check their inbox.

## Delivered Behavior

Herdr 0.9.5 leaves pane input alone by default because it cannot verify an
empty draft. The explicit `multiplexer.wake = "always"` setting submits a fixed
inbox reminder to an idle agent in the addressed registered project, at most
once per conversation and recipient project per 30 seconds. Separately,
`watch.auto_open` opens one unfocused tab named for the pair and its watch
pane exits when the exchange ends. `iris say` sends a labeled owner message to
both participants through ordinary durable delivery.

## Implementation Notes

The installed Herdr is 0.9.5 with private protocol 22. The bounded probes
used owned named servers and discarded test panes. They did not send
input to the running user session.

| Capability | Probe result |
| --- | --- |
| Discover panes and agents | `pane list`, `pane get`, `agent list` and `agent get` expose pane IDs, agent label and lifecycle status, cwd and foreground cwd. The isolated pane reported the intended project path. |
| Insert text | `pane send-text PANE_ID TEXT` inserted literal text into the isolated terminal. The test command remained unsubmitted. |
| Open a tab | `tab create --cwd PATH --label LABEL --no-focus` returned a new root pane and retained the supplied pair title. `pane run` admitted a command in the isolated pane. |
| Detect an unsubmitted draft | The bundled API schema exposes no draft or pending-input field in pane and agent inspection. In the probe, both pane and agent metadata stayed identical across literal draft insertion. |
| Submit an agent prompt | The installed CLI describes `agent prompt` as writing text followed by Enter. Its request schema has no submit-if-empty condition. The isolated shell with a test agent report was rejected as no longer hosting the foreground agent. That rejection does not establish a draft guard for a real agent. |

The probe used a shell with a fixture-only agent lifecycle report, not a live
Codex or Claude Code exchange. A screen snapshot could show the draft in that
shell. Screen text is not an authoritative or atomic draft check for an agent
pane.

## Contracts Added or Changed

On 2026-12-26 the maintainer settled OD1 for the retained Slice 5 proposal at
`d5e4372296a7638b3bb710fbbb325f3af64112fd`. P3, §5.6 and AC15 describe the
safe default and explicit wake opt-in. The fake Herdr process tests exercise
the production adapter for both settings and run the actual watch command
through closure. The no-Herdr fixture requests both options and still receives
desktop notifications.

Schema 6 permits kind `owner` with sender label `owner` and keeps the invoking
project as the membership scope. Both participants receive and acknowledge it.
`send` and `reply` reject creating this kind. The label records provenance
inside the same-user trust boundary.

## Files of Interest

- [OD1 and multiplexer behavior](../../../spec/iris-ergonomics.md)
- [Wake-up layers](../../../../../docs/explanation/wake-up-layers.md)
- [Runtime configuration](../../../../../docs/reference/runtime.md)
- [Trust and authority](../../../../../docs/reference/trust.md)
- [Slice 5 ticket](../../../ticket/ready/20261226165018-iris-multiplexer-owner.md)

## Validation

All five checks passed through Looper at clean PR head
`5f0a75a895f6238bb0874cdd492ab18b1f0314d1`, merged into `dev` through PR #15.

- Pass: `make verify`
- Pass: `make docs-check`
- Pass: `make test-integration`
- Pass: `go test -tags integration ./internal/iris -run '^Test(ProcessHerdr|ProcessSay|ProcessDesktopNotifications$)' -count=1`
- Pass: `git diff --check`

The live AC18 check used Codex 0.178.0 and Claude Code 2.1.337, each in a
separate plain PTY created by `script -qefc './run-agent' /dev/null`. An
owned local daemon used private temporary XDG roots, desktop notifications
enabled and multiplexer wake off. Each session used the fixture build of Iris
and knew only its own working directory and its peer's alias.

Codex started the request with `iris call --to beta` and waited with
`iris await --with beta`. Claude Code discovered the request using the inbox
and replied with `iris reply --to alpha --final`. Codex used the action
returned by Iris to acknowledge the answer. Both CLIs exited 0. The fixture
observed one request with three messages and verified `state=closed` and
`terminal_reason=answered`. The real desktop notifier succeeded once. The
owner supplied no conversation ID, invitation code, or intermediate input.

The controller's [full gate](../../../tracker/iris-ergonomics.md#full-gate)
passed on integrated candidate `979e07f3b747fd1527c942afc97ddc959210a49d`, which includes all five slices.

## Risks and Follow-ups

The opt-in wake prompt can append to and submit an existing pane draft.
Herdr 0.9.5 has no empty-draft guard. The default skips this input, while the
desktop, watch and hook layers retain their own settings.
