# Slice 5: Multiplexer and Owner Input

Status: drafting
Delivery set: iris-ergonomics
Plan: [Iris Agent Ergonomics Plan](../../../plan/iris-ergonomics.md)
Tracker: [Iris Agent Ergonomics Tracker](../../../tracker/iris-ergonomics.md)
Branch: `feat/slice-5-iris-multiplexer-owner`
PR: pending

## Purpose

Verify the installed Herdr interface for safe automatic pane input and
watch tabs before implementing the multiplexer adapter and owner input.

## Delivered Behavior

T5.1 verified pane and agent discovery, literal text insertion, and named
tab creation in an isolated Herdr session. The required pending-input
guard remains unresolved.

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

The approved acceptance criteria and OD1 remain in force. Adapter typing
requires maintainer agreement before any narrowing of AC15.

## Files of Interest

- [OD1 and multiplexer behavior](../../../spec/iris-ergonomics.md)
- [Slice 5 ticket](../../../ticket/ready/20261226165018-iris-multiplexer-owner.md)

## Validation

- Herdr 0.9.5 bundled schema and bounded named-session probe.
- `make docs-check`
- `make contracts-check`
- `git diff --check`

## Risks and Follow-ups

The installed interface cannot distinguish an idle agent with an empty composer
from one with an owner draft. The maintainer decision is whether to require a
Herdr interface with an empty-draft guard or narrow AC15 so Iris skips automatic
pane input when that guard is unavailable. Desktop and hook discovery can carry
those cases. T5.2 through T5.4 remain pending.
