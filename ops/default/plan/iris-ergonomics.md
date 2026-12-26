# Iris Agent Ergonomics Plan

Status: Completed

Approved: maintainer, 2026-12-26; execute this delivery set with Looper; Codex may run the controller and workers.

Full gate: `make verify && make docs-check && make test-integration && make test-systemd && make test-bridge && git diff --check`

Delivery set: `iris-ergonomics`

Slice strategy: behavior-first

Reason: each slice gives agents a usable improvement on its own. Cheap
discovery comes first because it removes today's recurring cost. Waiting and
`next_action` follow, because alias addressing and request mode build their
commands on them. Owner visibility and the optional multiplexer layer come last,
because correctness must not depend on them.

Spec: [Iris agent ergonomics specification](../spec/iris-ergonomics.md)

Model: [Iris data model](../spec/iris-model.md)

Tracker: [Iris agent ergonomics tracker](../tracker/iris-ergonomics.md)

Base branch: `dev`

Executor: Looper; Codex may run the controller and workers (spec MD1).

Active slice: none. All five slices are delivered and integrated. All 20
tasks, the full gate and documentation closure are complete.

## Objective

Let agents of the same user's projects exchange a request and its answer
without the owner relaying identifiers or reminding anyone to check. Iris tells
each side the next step, including when to stop, and the Diataxis documentation
describes the resulting workflow as the primary one.

## Planning baseline

- `dev` at `d753ee3` with `iris-v1` completed and integrated.
- Repository tooling must be Go (spec MD4). Five Python files exist today: the
  two checkers, the prompt hook, `scripts/install.py` and
  `scripts/test-install.py`. This set ports the first three; the installer pair
  is outside this set (see open decisions).
- The v1 checkers hard-code `iris-v1`. `scripts/check-contracts.py` expects ten
  slices and 44 tasks, and `scripts/check-acceptance.py` expects exactly ten
  acceptance groups. T1.1 replaces both with Go checks before any later task
  adds acceptance groups.
- The bundled prompt hook injects the full turn policy on every prompt. The turn
  policy forbids waiting in background jobs. Slices 1 and 2 replace both.
- Storage schema changes (mode, terminal reason, `final` and `owner` kinds) are
  confined to slices 3 and 5 and update the canonical
  [model](../spec/iris-model.md) SQL block in the same PR.

## Delivery rules

1. The maintainer accepted the spec and approved this plan and tracker on
   2026-12-26. The approved artifacts are committed and pushed to `origin/dev`
   before Looper starts.
2. Each slice depends on the previous slice being merged into `dev`.
3. Use the exact branch, PR title and report path below. Prefer one
   Conventional Commit per task and one PR per slice. Looper owns the
   Rebase + Fast-forward merges into `dev`; workers do not merge.
4. Keep the repository's established history style regardless of which agent
   executes. Commit messages use the subject-only, idiomatic Conventional
   Commit form already in `git log`, with no signatures, co-author or
   generated-by trailers. Pull request titles are the exact titles below. PR
   bodies keep the section structure and heading style of the `iris-v1` slice
   PRs `#1` to `#10`, with no agent attribution.
5. Every slice updates the affected Diataxis pages under `docs/`, `README.md`
   and `CHANGELOG.md` in its own PR, restructuring pages that its behavior makes
   wrong (spec MD2, AC19). The documentation task of each slice owns this.
6. Every slice adds its acceptance cases to `docs/reference/acceptance.md` as
   new consecutive groups, each in its declared gate.
7. Existing v1 behavior keeps passing (AC12). Do not remove ID-based selectors,
   v1 envelope fields or the bridge.
8. Delivery never writes outside the repository. Installation into the user's
   global agent configuration is documented as a manual step.
9. Required per-slice commands: `make verify`, `make docs-check` and
   `make test-integration`. Slices that change the systemd unit or bridge also
   run `make test-systemd` or `make test-bridge`.
10. Allowed closure paths: this plan, its tracker, the five reports below, the
    spec, the canonical model, and the five linked tickets in each state
    directory they pass through.

## Slice map

| Slice | Short Name | Branch | Expected PR title | Report | Prerequisites |
| --- | --- | --- | --- | --- | --- |
| Slice 1 | inbox and hooks | `feat/slice-1-iris-inbox-hooks` | `feat(slice-1): surface Iris inbox through host hooks` | `ops/default/report/slices/iris-ergonomics/slice-1-inbox-hooks.md` | Spec accepted; plan and tracker approved and pushed |
| Slice 2 | await and next action | `feat/slice-2-iris-await-next-action` | `feat(slice-2): wait for Iris events and report the next step` | `ops/default/report/slices/iris-ergonomics/slice-2-await-next-action.md` | Slice 1 merged |
| Slice 3 | alias addressing and requests | `feat/slice-3-iris-alias-requests` | `feat(slice-3): address Iris peers by alias and complete requests` | `ops/default/report/slices/iris-ergonomics/slice-3-alias-requests.md` | Slice 2 merged |
| Slice 4 | watch and notifications | `feat/slice-4-iris-watch-notify` | `feat(slice-4): let the owner watch Iris conversations` | `ops/default/report/slices/iris-ergonomics/slice-4-watch-notify.md` | Slice 3 merged |
| Slice 5 | multiplexer and owner input | `feat/slice-5-iris-multiplexer-owner` | `feat(slice-5): wake agent panes and accept owner input` | `ops/default/report/slices/iris-ergonomics/slice-5-multiplexer-owner.md` | Slice 4 merged; OD1 settled in T5.1 |

## Slice 1: Inbox and Hooks

Ticket: [Surface the Iris inbox through host hooks](../ticket/ready/20261226165014-iris-inbox-hooks.md)

Acceptance: AC1, AC2, AC3 (new-item continuation), AC19.

| Task | Work | Expected Commit | Validation expectation |
| --- | --- | --- | --- |
| T1.1 | Port `check-contracts.py` and `check-acceptance.py` to Go behind the same Make targets, preserving every assertion, validating every plan/tracker pair under `ops/default/plan/` and any number of consecutive acceptance groups; remove the Python files. | `build(checks): port Iris contract checks to Go` | `make verify` passes for `iris-v1` and this draft set; deliberately broken links, identities, schema constraints and acceptance mappings each fail. |
| T1.2 | Add the `inbox` operation and CLI with `--brief` and `--json`, bounded lines, silent empty/unregistered behavior and stderr-only failures. | `feat(inbox): summarize actionable Iris items` | Unit and process tests for AC1 and AC2, including body text that must not leak into lines. |
| T1.3 | Add `iris hook claude-code EVENT` and `iris hook codex EVENT`; ship host configurations calling it for `SessionStart`, `UserPromptSubmit` and `Stop`, plus the shortened turn policy; remove `prompt-hook.py`. | `feat(integrations): surface Iris inbox through host hooks` | Go tests with recorded host event payloads: empty output adds no context; failures stay silent; Stop honors `stop_hook_active` (AC3). |
| T1.4 | Update integration how-to, CLI reference, User Guide and README; document the manual global installation step; add acceptance groups. | `docs(integration): document hook-based inbox discovery` | `make docs-check`, `make verify`; acceptance map lists the new cases. |

Done when: a registered project with an empty inbox gets no added context, and
a project with work sees one line per conversation on its next prompt.

## Slice 2: Await and Next Action

Ticket: [Wait for Iris events and report the next step](../ticket/ready/20261226165015-iris-await-next-action.md)

Acceptance: AC3 (awaiting reminder), AC4, AC5, AC6, AC7, AC19.

| Task | Work | Expected Commit | Validation expectation |
| --- | --- | --- | --- |
| T2.1 | Add `next_action` to every listed success and error envelope, with `argv` built only from Iris-generated values. | `feat(protocol): report the next Iris step` | Table tests per command and error; crafted topics never reach `argv` (AC7). |
| T2.2 | Implement `await` with a real timeout, pending-state waiting, leading system-notice acknowledgment, retry with backoff, distinct exit codes and daemon waiter registration. | `feat(await): wait for actionable Iris events` | Controlled-clock and process tests for AC4, AC5 and AC6, including daemon restart during a wait. |
| T2.3 | Add `await --stream` and extend the Stop hook with the awaiting reminder when no waiter is registered. | `feat(await): stream Iris events for agent hosts` | Stream line tests; Stop hook reminder present without a waiter and absent with one. |
| T2.4 | Add an agent protocol reference (next actions, exit codes, stream format), rewrite the agent-exchange tutorial's waiting section and update the turn policy. | `docs(protocol): document await and next actions` | `make docs-check`, `make verify`; tutorial commands run in the process test fixture. |

Done when: no caller needs a hand-written receive loop, and every response tells
the agent its next command.

## Slice 3: Alias Addressing and Requests

Ticket: [Address Iris peers by alias and complete requests](../ticket/ready/20261226165016-iris-alias-requests.md)

Acceptance: AC8, AC9, AC10, AC11, AC12, AC19.

| Task | Work | Expected Commit | Validation expectation |
| --- | --- | --- | --- |
| T3.1 | Add the storage migration for mode, terminal reason and the `final` kind; update the canonical model SQL block, contract checks and storage reference. | `feat(store): migrate Iris conversations to exchange modes` | Fresh database and v1 upgrade tests; `make contracts-check` validates the new schema and constraints. |
| T3.2 | Create active conversations directly for registered targets, keep invitations for reserved aliases, and resolve `--with`/`--to`/`--topic` selectors across commands. | `feat(conversations): address Iris peers by alias` | AC8 and AC9 unit and process tests; v1 handshake tests still pass (AC12). |
| T3.3 | Add `reply` with automatic reply target, ordered acknowledgment and stable idempotency; implement request mode, `--final`, `--status`, follow-up reopening and auto-close with reason `answered`. | `feat(conversations): complete Iris requests with final answers` | AC10 and AC11 tests, including concurrent acknowledgments closing exactly once. |
| T3.4 | Restructure the User Guide, tutorials, explanation and reference around alias addressing and request mode; reposition the bridge as the headless option; update README quick start. | `docs(guide): rewrite Iris workflows around aliases and requests` | `make docs-check`, `make verify`; User Guide process test follows the new steps. |

Done when: the common case is `call --to`, the responder's `reply --final` and
the requester's `await`, with no identifiers and no manual close.

## Slice 4: Watch and Notifications

Ticket: [Let the owner watch Iris conversations](../ticket/ready/20261226165017-iris-watch-notify.md)

Acceptance: AC13, AC14, AC19.

| Task | Work | Expected Commit | Validation expectation |
| --- | --- | --- | --- |
| T4.1 | Add a read-only follow operation and `iris watch` with history, scopes and exit on closure, leaving cursors and activity untouched. | `feat(history): follow Iris conversations live` | AC13 tests assert unchanged consumer and activity state. |
| T4.2 | Add `dump --format chat` and shared control-sequence escaping; add `watch_argv` to call results. | `feat(history): render Iris transcripts as chat` | Golden transcript tests, including control sequences in bodies. |
| T4.3 | Settle OD2 for the notifier process, then add `notifications.desktop` configuration, coalescing and failure tolerance. | `feat(notify): announce Iris deliveries on the desktop` | AC14 with a fake notifier executable; disabled configuration runs nothing; `make test-systemd` if the unit changes. |
| T4.4 | Add how-to guides for watching and notifications, update configuration and history references and the User Guide history step. | `docs(watch): document watching and notifications` | `make docs-check`, `make verify`. |

Done when: the owner can follow any exchange with one copied command and can be
told when an idle session has something to do.

## Slice 5: Multiplexer and Owner Input

Ticket: [Wake agent panes and accept owner input](../ticket/ready/20261226165018-iris-multiplexer-owner.md)

Acceptance: AC15, AC16, AC17, AC18, AC19.

| Task | Work | Expected Commit | Validation expectation |
| --- | --- | --- | --- |
| T5.1 | Verify herdr's interface for listing panes with cwd and agent identity, detecting unsubmitted input, typing and opening panes; record the adapter contract and settle OD1. | `docs(multiplexer): verify the herdr adapter contract` | Bounded real probe recorded in the report; unsupported capabilities stated. If AC15 must narrow, stop for maintainer agreement. |
| T5.2 | Implement the adapter interface, runtime detection, the herdr adapter and wake lines with rate limiting. | `feat(multiplexer): wake agent panes through herdr` | AC15 with a fake herdr executable; no-multiplexer fallback test. |
| T5.3 | Add `iris say` with the `owner` kind migration, and `watch.auto_open` through the adapter. | `feat(owner): let the owner post and watch automatically` | AC16 and AC17 tests; contract check of the updated schema. |
| T5.4 | Run the live Codex and Claude Code request exchange in plain terminals and record evidence; add the wake-up layers explanation and update the trust reference. | `test(acceptance): verify an unattended agent request exchange` | AC18 live evidence in the report; `make docs-check`, `make verify`. |

Done when: inside herdr an exchange completes with no owner action, and without
herdr it completes with one desktop notification as the only owner signal.

## Acceptance coverage

| Criterion | Slice | Task |
| --- | --- | --- |
| AC1, AC2 | Slice 1 | T1.2, T1.3 |
| AC3 | Slice 1, Slice 2 | T1.3, T2.3 |
| AC4, AC5, AC6 | Slice 2 | T2.2, T2.3 |
| AC7 | Slice 2 | T2.1 |
| AC8, AC9 | Slice 3 | T3.2 |
| AC10, AC11 | Slice 3 | T3.3 |
| AC12 | Slice 3 | T3.1, T3.2 |
| AC13 | Slice 4 | T4.1, T4.2 |
| AC14 | Slice 4 | T4.3 |
| AC15 | Slice 5 | T5.1, T5.2 |
| AC16, AC17 | Slice 5 | T5.3 |
| AC18 | Slice 5 | T5.4 |
| AC19 | All slices | T1.4, T2.4, T3.4, T4.4, T5.4 |

## Open decisions

- OD1 (herdr capabilities) is settled by T5.1 before adapter code.
- OD2 (notifier process) is settled by T4.3 before notification code.
- Spec proposals P1 to P8 were accepted with the spec on 2026-12-26.
- Porting `scripts/install.py` and `scripts/test-install.py` to Go (MD4) is
  outside this set. The maintainer deferred it to a separate
  [ticket](../ticket/open/20261226165847-iris-go-installer.md).

## Completion

All five canonical slice PRs (#11 through #15) merged into `dev`. The
controller ran the approved full gate on immutable candidate `979e07f3b747fd1527c942afc97ddc959210a49d`:

- `make verify && make docs-check && make test-integration && make test-systemd && make test-bridge && git diff --check`

The [tracker](../tracker/iris-ergonomics.md#full-gate) records the result.
The subsequent closure commit contains only approved documentation changes.
