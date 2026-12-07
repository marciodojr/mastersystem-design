# Implementation Plan 09: Ubuntu Desktop Validation Report

**M7 tracker assessment: Complete for the approved Ubuntu 26.04.1 host.** Audio acceptance permits either user-confirmed audible ROM output with observed focus mute/resume, or an objective sink-monitor active RMS at least 20 dB above idle. The user-confirmed listening mode is met: PSG sound is audible while focused, stops when unfocused, and returns after refocus. The separate objective sink-monitor measurement remains a failed, non-blocking diagnostic, not a loopback pass. The Roadmap Tracker marked M7 complete for this bounded host/ROM evidence; M8 remains Not Started.

## Repository Context and Hardware Decision References

This documentation-only report reconciles the earlier plan with the authoritative [Ubuntu desktop platform decision](../platform-decisions/ubuntu-desktop.md), updated after the target session was validated. The target is **only this Ubuntu 26.04.1 GNOME Wayland/XWayland host with Intel HD Graphics 620 (`i915`) plus NVIDIA GeForce 940MX, driver 580.196.07**. The pinned Ebitengine v2.9.8 frontend uses X11/GLX through XWayland here; the active GLX renderer/version was not measured. This evidence does not establish support for other Ubuntu 26.04 hardware/configurations, other platforms, the full ROM test suite, or arbitrary-ROM compatibility.

The host's inherited `EGL_PLATFORM=wayland` failed at GLFW `glfwCreateWindow` with a cgo SIGSEGV, and the `go run` wrapper exited 1. The host-specific workaround `EGL_PLATFORM=x11` opened the visible SMS Test Suite v0.38 menu. The approved ROM SHA-256 was `edbe62071e94cbd10faa51f9035159f36b1b2fae8e3e4bec2a0f20848d877ebb`. Focused Down/Z menu changes were visible; Up reached Port1 ButtonUp. Alt+Tab focus loss stopped sampled updates; clicking/refocusing resumed updates, and a fresh Down visibly moved selection. Alt+F4 returned `app_exit_code=0`, with no process or window left. The private evidence directory was reviewed and removed. Remote desktop was not used, consistent with the platform decision.

The user confirmed the PSG test sound is audible while the emulator is focused, stops when it is unfocused, and returns when focus is restored. This meets the user-confirmed audible-output and focus mute/resume acceptance mode for this host; it is human-confirmed evidence, not an instrumented capture. The alternative objective mode requires sink-monitor active RMS at least 20 dB above idle. Separately, PipeWire exposed the built-in sink monitor: the idle capture contained 6.144 s and measured -40.42 dBFS RMS; the active PSG channel 0 capture contained 8.192 s and measured -39.43 dBFS RMS with a -30.15 dBFS peak. Active RMS was only 0.99 dB above idle, below the 20 dB objective margin, so that objective mode failed. Preserve it as a diagnostic failure, not a loopback pass; it is not an acceptance blocker because the listening mode was confirmed. The Roadmap Tracker marked M7 Complete for this bounded host/ROM acceptance; M8 remains Not Started. Headless Go gates are separate from interactive evidence and cannot establish audible output. No Go behavior change is needed; existing M7 frontend and lifecycle code/tests are outside this documentation scope.

## Ordered Implementation Sequence with Expected Files and Behavior

1. **Reconcile the report with the authoritative decision.** Record that human listening satisfies audible-output/focus-resume acceptance under the approved fallback, preserve the failed loopback as diagnostic evidence, and state the Roadmap Tracker's M7 Complete assessment for this host. No Go behavior change is needed.
2. **Update `README.md`.** Succinctly state the exact validated host, inherited Wayland EGL failure, host-only X11 workaround, visible ROM/menu and input/focus/close observations, both audio evidence types, and M7 Complete status for this host. Link to the authoritative decision for full evidence and procedure.
3. **Verify the documentation changes.** Run Markdown diagnostics and `git diff --check`. No Go source or tests are in scope for this reconciliation.

No roadmap, platform decision, milestone plan, ROM record, process record, Go source, or test file is in scope.

## Unit/Integration Test Matrix, Edge Cases, and Verification Commands

| Area | Cases | Verification |
| --- | --- | --- |
| Report/README accuracy | Exact host, EGL failure and workaround, ROM hash, observed visible interaction/focus/close, user-confirmed audible/focus-resume behavior, failed objective loopback margin, host-only scope | Review both docs against the [platform decision](../platform-decisions/ubuntu-desktop.md) |
| Documentation quality | Markdown diagnostics and whitespace/conflict checks | VS Code diagnostics; `git diff --check` |
| Full Go suite | Headless tests using Go 1.24 | `GOTOOLCHAIN=go1.24.0 go test -count=1 ./...` |
| Frontend/emulator concurrency | Race tests for the host lifecycle and machine coordination | `GOTOOLCHAIN=go1.24.0 go test -race -count=1 ./internal/frontend ./internal/emulator` |
| Static analysis and CLI | Vet all packages and build the CLI | `GOTOOLCHAIN=go1.24.0 go vet ./...`; `GOTOOLCHAIN=go1.24.0 go build -o /tmp/mastersystem-go124-check ./cmd/mastersystem` |
| Human audio observation | Listen to the PSG test while focused, then unfocus and restore focus | **User-confirmed:** sound is physically audible while focused, stops while unfocused, and returns after refocus. This is human audible/focus-resume evidence, not an instrumented capture |
| Objective PipeWire sink-monitor diagnostic | Capture the sink monitor during idle and active PSG channel 0 test | **Failed diagnostic:** idle 6.144 s at -40.42 dBFS RMS; active 8.192 s at -39.43 dBFS RMS and -30.15 dBFS peak. Active is 0.99 dB above idle, below the 20 dB margin. Do not claim a loopback pass; this is not a blocker under the user-approved human-listening fallback |

The host run's visible menu, input response, focus recovery, human-confirmed PSG audibility/focus-resume, and clean close are completed observations, not claims about other machines. Human listening satisfies audible-output and focus mute/resume acceptance under the approved fallback. The separate objective loopback measurement failed and remains a diagnostic only; M7 is Complete for this host. Headless Go checks do not replace interactive acceptance or establish arbitrary-ROM compatibility.

## Acceptance Criteria

- [x] This report and README describe only the validated Ubuntu 26.04.1 GNOME Wayland/XWayland host with Intel HD Graphics 620 plus NVIDIA GeForce 940MX driver 580.196.07; they do not generalize to other Ubuntu 26.04 configurations or platforms.
- [x] Record inherited `EGL_PLATFORM=wayland` failure at GLFW `glfwCreateWindow` (cgo SIGSEGV, `go run` exit 1), and the host-only `EGL_PLATFORM=x11` workaround that opened the visible SMS Test Suite v0.38 menu.
- [x] Include ROM SHA-256 `edbe62071e94cbd10faa51f9035159f36b1b2fae8e3e4bec2a0f20848d877ebb`; visible focused Down/Z menu changes; Up as Port1 ButtonUp; Alt+Tab update stop and click/refocus resume with fresh Down selection movement; and Alt+F4 `app_exit_code=0` with no remaining process/window.
- [x] Record the user's physical listening confirmation: PSG sound is audible while focused, stops when unfocused, and returns when focus is restored. Under the approved human-listening fallback, this satisfies audible-output and focus mute/resume acceptance for this host; it is not an instrumented capture.
- [x] Preserve the objective PipeWire sink-monitor result as a failed diagnostic: active PSG channel 0 RMS is only 0.99 dB above idle (idle 6.144 s, -40.42 dBFS RMS; active 8.192 s, -39.43 dBFS RMS, -30.15 dBFS peak), below the 20 dB margin. This is not a loopback pass and is not a blocker under the approved fallback.
- [x] State that private evidence was reviewed and removed and remote desktop was not used.
- [x] Prior documentation diagnostics reported no errors and `git diff --check` passed. With Go 1.24, `go test -count=1 ./...`, `go test -race -count=1 ./internal/frontend ./internal/emulator`, `go vet ./...`, and `go build -o /tmp/mastersystem-go124-check ./cmd/mastersystem` all passed. Passing headless gates do not establish audio acceptance; the human-listening fallback is the evidence for audible output and focus mute/resume.
- [x] Keep other Ubuntu 26.04 hardware/configurations, other platforms, full ROM suite tests, and arbitrary-ROM compatibility unclaimed. Make no changes outside this report and README.

## Open Questions and Risks

- The objective loopback measurement remains below the 20 dB-over-idle threshold and is a failed diagnostic, not a loopback pass. It does not block host audible-output acceptance under the approved human-listening fallback. M7 is Complete for this host; M8 remains Not Started.
- The platform decision's observations are specific to the inspected Ubuntu 26.04.1 hybrid Intel/NVIDIA host and its current driver/session/environment. No active GLX renderer/version was measured.
- The full SMS Test Suite was not run. The visible menu and focused controls provide a limited interactive smoke check only; no claim is made for other ROMs or arbitrary dumps.
- The implementation-plan filename remains unchanged for continuity, but this content is a completed-run report and verification record, not a request to repeat the desktop run.