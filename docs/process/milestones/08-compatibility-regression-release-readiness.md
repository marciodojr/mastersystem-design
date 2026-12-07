# Milestone 8 Process Record: Compatibility, Regression, and Release Readiness

**Date:** 2026-12-06<br>
**Roadmap status:** Complete, as recorded by the Roadmap Tracker.<br>
**Scope:** Existing North American SMS II / NTSC profile only. No new ROM binaries, hardware profiles, platform claims, or release artifacts were introduced.

## Outcome

M8 fresh Go gates pass on Go 1.27.4, and the known-accuracy record maps synthetic behavior to test anchors and names uncovered limits. Both existing, authorized local ROM fixtures were hash/ignore-checked before optional launch attempts. One SMS Test Suite interaction attempt exceeded its wrapper, but the user subsequently confirmed the planned visible-menu/input smoke behaved as expected; no suite routine or pass oracle was completed. The user also confirmed Bock's Birthday behaved as expected under its smoke procedure; its expected scope is visible title/pattern and controller-state response, not visible gameplay from the static slideshow. The SMS process exit was reported as 0, and the current terminal reports Bock's exit code as 0. No screenshots were retained and no fresh M8 audio result is claimed. No new source defect or fix was identified. README commands and exact-host workaround guidance were checked without finding a mismatch. The Roadmap Tracker assessed the M8 checklist and exit criteria and marked M8 Complete with these evidence limits.

## Sequence and Artifacts

1. The Roadmap Tracker confirmed M8 was next and changed its status to In progress because compatibility/regression evidence existed but M8 exit criteria were incomplete.
2. The Architecture Specialist created [the M8 compatibility and evidence decision](../../hardware-decisions/08-compatibility-regression-release-readiness.md), limiting claims to tested behavior, ROM artifact, and host; no hardware scope expansion was approved.
3. The Milestone Planner created [the M8 implementation and verification plan](../../milestones/08-compatibility-regression-release-readiness.md) and linked the plan and decision from the roadmap.
4. The Legal ROM Curator created [the M8 fixture permission review](../../rom-decisions/2026-12-06-m8-existing-rom-fixtures.md). Both existing files were present, ignored by Git, and matched their expected SHA-256 values. Local testing is authorized; no new ROM was searched for, acquired, extracted, or redistributed.
5. The Go Implementation Specialist ran fresh synthetic gates from the repository root on Linux/amd64 with `go version go1.27.4 linux/amd64`:

   | Command | Result |
   | --- | --- |
   | `go test -count=1 ./...` | Passed; `internal/audio` has no test files. |
   | `go vet ./...` | Passed. |
   | `go build ./cmd/mastersystem` | Passed; temporary executable removed. |
   | `go test -count=1 ./internal/cpu/z80 ./internal/cartridge ./internal/bus ./internal/memory ./internal/emulator ./internal/vdp ./internal/input ./internal/psg ./internal/audio ./internal/frontend ./cmd/mastersystem` | Passed; `internal/audio` has no test files. |
   | `go test -race -count=1 ./internal/vdp ./internal/input ./internal/emulator ./internal/frontend` | Passed. |

6. The Go Implementation Specialist created [the M8 known-accuracy and test evidence record](../../compatibility/known-issues.md), including the claim-to-test matrix, boundaries, and historical M7 observations. No source or test files changed; no new confirmed M8 defect or fix is recorded.
7. Optional host runs used the documented `EGL_PLATFORM=x11 MASTERSYSTEM_DIAGNOSTICS=1` workaround on the inspected Ubuntu 26.04.1 GNOME Wayland/XWayland host. Before launch, both local fixtures were rechecked against their expected hashes and Git-ignore status. The SMS Test Suite full-interaction attempt exceeded its 120-second wrapper and ended with status 137; subsequent attempts exited 0 after clean close. The user separately reported an SMS Test Suite run with redirected output and `app_exit_code=0`, then confirmed that the planned visible-menu/Down/Z smoke behaved as expected. No individual suite routine or pass oracle was completed. The user also confirmed Bock's Birthday behaved as expected under the planned visible-pattern and controlled-key smoke; the current terminal reports exit code 0. No screenshots were retained, and no new audio observation was made. These are bounded user-reported ROM smoke observations, not a full suite result or general compatibility claim.
8. The Go Implementation Specialist reviewed README build/test/run instructions against the toolchain, CLI, Linux prerequisites, diagnostics option, and host-specific workaround. The documented Go gates passed freshly, the launch syntax was exercised, and no README correction was needed.
9. The Orchestrator recorded this sequence, and the Roadmap Tracker performed a fresh assessment against every M8 checklist item and exit criterion and marked M8 Complete.

## Evidence Boundaries and Open Work

- The fresh Go gates establish only the behaviors covered by their named synthetic tests. The claim-to-test matrix and untested boundaries are in [known-issues.md](../../compatibility/known-issues.md).
- The M8 user-reported SMS Test Suite smoke confirms the visible menu and planned focused navigation behaved as expected. It remains menu/input smoke only; no individual routine or pass oracle was completed.
- The M8 user-reported Bock's Birthday smoke confirms the static title/pattern and controlled-key procedure behaved as expected. This does not claim visible gameplay response or interactive-game compatibility.
- User-confirmed audible PSG output and focus mute/resume, and the separate failed 0.99 dB sink-monitor delta, are M7 evidence for the exact inspected host. No fresh M8 human-audible or objective audio result was captured; the loopback result is not a pass.
- No emulator source changes, regression tests, ROM changes, desktop screenshots, or release artifacts were produced during M8 planning/verification. No general SMS compatibility or other-platform claim is made.
- M8 is Complete as recorded by the Roadmap Tracker. Completion is limited to the bounded SMS II / NTSC profile, named synthetic tests, user-reported smoke behavior for the two authorized fixtures, and the README workflow; it does not imply full SMS Test Suite completion, visible Bock gameplay response, fresh M8 audio evidence, arbitrary-ROM compatibility, or support for other hosts.