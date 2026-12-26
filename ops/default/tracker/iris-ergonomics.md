# Iris Agent Ergonomics Tracker

Status: Completed

Approved: maintainer, 2026-12-26; execute this delivery set with Looper; Codex may run the controller and workers.

Delivery set: `iris-ergonomics`

Plan: [Iris agent ergonomics plan](../plan/iris-ergonomics.md)

Spec: [Iris agent ergonomics specification](../spec/iris-ergonomics.md)

Model: [Iris data model](../spec/iris-model.md)

Base branch: `dev`

Active slice: none; all five slice implementations are integrated.

Active tasks: none; the controller's full gate and documentation closure are complete.

Execution gate: authorized by the maintainer on 2026-12-26 for Looper
execution. Startup requires the committed and pushed artifacts and a passing
preflight.

Progress: 5 of 5 slices delivered; 20 of 20 tasks completed.

## Entry conditions

| Condition | State | Evidence or next action |
| --- | --- | --- |
| Baseline delivered | satisfied | `iris-v1` completed; `dev` at `d753ee3`. |
| Spec drafted | satisfied | Draft spec with AC1 to AC19, proposals P1 to P8 and open decisions OD1 and OD2. |
| Spec accepted | satisfied | Maintainer accepted the spec, including P1 to P8, on 2026-12-26. |
| Plan and tracker drafted | satisfied | Five slices, 20 tasks, five linked tickets. |
| Plan approved for Looper execution | satisfied | Maintainer approved on 2026-12-26; Codex may run the controller (MD1). |
| Artifacts committed and pushed to `origin/dev` | satisfied | Planning commit `52407c3` is published on `origin/dev`. |
| Live acceptance environment for AC18 | satisfied | The [Slice 5 report](../report/slices/iris-ergonomics/slice-5-multiplexer-owner.md) records the successful plain-terminal exchange with Codex, Claude Code and one desktop notification. |

## Slice status

| Slice | Short Name | Status | Branch | Expected PR title | PR | Report |
| --- | --- | --- | --- | --- | --- | --- |
| Slice 1 | inbox and hooks | delivered | `feat/slice-1-iris-inbox-hooks` | `feat(slice-1): surface Iris inbox through host hooks` | `#11` | `ops/default/report/slices/iris-ergonomics/slice-1-inbox-hooks.md` |
| Slice 2 | await and next action | delivered | `feat/slice-2-iris-await-next-action` | `feat(slice-2): wait for Iris events and report the next step` | `#12` | `ops/default/report/slices/iris-ergonomics/slice-2-await-next-action.md` |
| Slice 3 | alias addressing and requests | delivered | `feat/slice-3-iris-alias-requests` | `feat(slice-3): address Iris peers by alias and complete requests` | `#13` | `ops/default/report/slices/iris-ergonomics/slice-3-alias-requests.md` |
| Slice 4 | watch and notifications | delivered | `feat/slice-4-iris-watch-notify` | `feat(slice-4): let the owner watch Iris conversations` | `#14` | `ops/default/report/slices/iris-ergonomics/slice-4-watch-notify.md` |
| Slice 5 | multiplexer and owner input | delivered | `feat/slice-5-iris-multiplexer-owner` | `feat(slice-5): wake agent panes and accept owner input` | `#15` | `ops/default/report/slices/iris-ergonomics/slice-5-multiplexer-owner.md` |

## Slice 1 Tasks

| Task | Status | Expected Commit | Commit | Validation |
| --- | --- | --- | --- | --- |
| T1.1 | completed | `build(checks): port Iris contract checks to Go` | `f972a3078877` | Passed on merged PR `#11` head. |
| T1.2 | completed | `feat(inbox): summarize actionable Iris items` | `b7000642fb8e` | Passed on merged PR `#11` head. |
| T1.3 | completed | `feat(integrations): surface Iris inbox through host hooks` | `#11` | not run |
| T1.4 | completed | `docs(integration): document hook-based inbox discovery` | `95cd1fab5e73` | Passed on merged PR `#11` head. |

## Slice 2 Tasks

| Task | Status | Expected Commit | Commit | Validation |
| --- | --- | --- | --- | --- |
| T2.1 | completed | `feat(protocol): report the next Iris step` | `60e36d1f7129` | Passed on merged PR `#12` head. |
| T2.2 | completed | `feat(await): wait for actionable Iris events` | `bc3fe12b9d52` | Passed on merged PR `#12` head. |
| T2.3 | completed | `feat(await): stream Iris events for agent hosts` | `b47b5e006bb0` | Passed on merged PR `#12` head. |
| T2.4 | completed | `docs(protocol): document await and next actions` | `cb90cb0ef2c1` | Passed on merged PR `#12` head. |

## Slice 3 Tasks

| Task | Status | Expected Commit | Commit | Validation |
| --- | --- | --- | --- | --- |
| T3.1 | completed | `feat(store): migrate Iris conversations to exchange modes` | `3795f0e4f7f5` | Passed on merged PR `#13` head. |
| T3.2 | completed | `feat(conversations): address Iris peers by alias` | `560789f8df9c` | Passed on merged PR `#13` head. |
| T3.3 | completed | `feat(conversations): complete Iris requests with final answers` | `54501a8cdc29` | Passed on merged PR `#13` head. |
| T3.4 | completed | `docs(guide): rewrite Iris workflows around aliases and requests` | `1b53c028649e` | Passed on merged PR `#13` head. |

## Slice 4 Tasks

| Task | Status | Expected Commit | Commit | Validation |
| --- | --- | --- | --- | --- |
| T4.1 | completed | `feat(history): follow Iris conversations live` | `ee5351173c83` | Passed on merged PR `#14` head. |
| T4.2 | completed | `feat(history): render Iris transcripts as chat` | `68202633f453` | Passed on merged PR `#14` head. |
| T4.3 | completed | `feat(notify): announce Iris deliveries on the desktop` | `e50a15eeb8c9` | Passed on merged PR `#14` head. |
| T4.4 | completed | `docs(watch): document watching and notifications` | `4b7a5ad70f47` | Passed on merged PR `#14` head. |

## Slice 5 Tasks

| Task | Status | Expected Commit | Commit | Validation |
| --- | --- | --- | --- | --- |
| T5.1 | completed | `docs(multiplexer): verify the herdr adapter contract` | `d5e4372296a7` | Isolated Herdr 0.9.5 probe recorded and OD1 resolved by the maintainer. |
| T5.2 | completed | `feat(multiplexer): wake agent panes through herdr` | `22b9615ac032` | Default, opt-in and desktop fallback passed on merged PR `#15` head. |
| T5.3 | completed | `feat(owner): let the owner post and watch automatically` | `62e39f69bba6` | Owner delivery, watch tab lifecycle and updated schema checks passed on merged PR `#15` head. |
| T5.4 | completed | `test(acceptance): verify an unattended agent request exchange` | `122e71755d22` | AC18 live evidence recorded. Documentation and required checks passed on merged PR `#15` head. |

## Full gate

| Check | State | Evidence or next action |
| --- | --- | --- |
| Full-gate prerequisites | satisfied | The unchanged gate ran with the verified tools, authenticated Codex and isolated user-systemd fixtures. No Iris acceptance units remain loaded. |
| Integrated delivery gate | passed | The controller ran `make verify && make docs-check && make test-integration && make test-systemd && make test-bridge && git diff --check` on immutable candidate `979e07f3b747fd1527c942afc97ddc959210a49d`. Process integration passed in 21.748 seconds, user-systemd in 4.700 seconds and the live Codex bridge exchange and recovery in 43.159 seconds. The subsequent commit records documentation closure. |
