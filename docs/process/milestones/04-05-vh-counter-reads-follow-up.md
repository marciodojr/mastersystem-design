# M4/M5 Follow-up: SMS V/H Counter Reads

**Outcome:** The user approved SMS II / NTSC V/H-counter reads after the authorized SMS Test Suite v0.38 exposed the deferred `$7E` startup dependency. The implementation and synthetic tests pass; the suite now reaches its visible main menu and accepts menu navigation. This does not claim general ROM compatibility.
**Roadmap status:** M4 and M5 remain Complete with the approved follow-on implemented and verified; M7 is Complete for the approved Ubuntu 26.04.1 target, with human-audible acceptance and a failed non-blocking loopback diagnostic; M8 is Not Started.

## Sequence followed

1. The authorized SMS Test Suite v0.38 was observed looping on `$7E` before enabling VDP display. M4/M5 had explicitly deferred V/H reads, and the tracker recommended reopening both scopes while preserving the M7 and M8 boundaries.
2. The user explicitly approved V/H-counter reads, with the goal of broader use of dumped ROMs. The approval is interpreted as adding counter-read behavior only; it is not a guarantee that arbitrary ROMs will work.
3. The Master System Architecture Specialist wrote [the V/H-counter decision](../hardware-decisions/2026-12-06-vh-counter-reads.md): V sequence `$00-$DA, $D5-$FF`, H latch on effective TH transitions using the instruction-boundary `pixel >> 1` approximation, direction-aware reads over `$40-$7F`, PSG writes preserved.
4. The Milestone Planner updated the M4/M5 follow-on acceptance and M7 ROM retest criteria.
5. The Master System Go Implementation Specialist wrote [implementation plan 08](../implementation-plans/08-vh-counter-reads.md), then implemented VDP counter state, effective TH transition reporting, VDP latch forwarding, and direction-aware machine I/O. Tests cover counter wrap, latch behavior, mirroring, write ownership, and instruction-step sampling.
6. The coordinator independently ran `GOTOOLCHAIN=go1.24.0 go test -count=1 ./internal/vdp ./internal/input ./internal/emulator`, race tests for those packages, `go test -count=1 ./...`, `go vet ./...`, and `go build -o /tmp/mastersystem-vh-counter ./cmd/mastersystem`; all passed.
7. The SMS Test Suite v0.38 was rerun with `EGL_PLATFORM=x11 MASTERSYSTEM_DIAGNOSTICS=1`. It reached the visible main menu; sampled frames reported 41,186 nonblack pixels and VDP R1 `$60`. With the client window explicitly focused, Down moved the highlight from Video Tests to Audio Tests, Z entered the Audio Tests submenu, and Up was reported as Port 1 ButtonUp. The ROM was terminated after the test. Its individual test routines were not run to completion; audible output was not independently verified during this V/H follow-up. Later M7 focused testing received user confirmation of audible PSG output and focus mute/resume, satisfying the approved human-listening acceptance mode for the target host; objective loopback remained a failed diagnostic.
8. Bock's Birthday 2007 v1.00 remains a separate visible-video/keyboard-delivery smoke fixture; it is a static slideshow and was not used as evidence for game response.

## Artifacts

| Owner | Artifact | Result |
|---|---|---|
| Architecture Specialist | `docs/hardware-decisions/2026-12-06-vh-counter-reads.md` | Recorded counter semantics, read/write ownership, instruction-boundary sampling, and evidence limitations. |
| Milestone Planner | `docs/milestones/04-vdp-and-video-output.md`, `docs/milestones/05-controller-input-and-io-ports.md`, `docs/milestones/07-user-facing-frontend-and-rom-launch.md` | Added counter ownership/acceptance and ROM retest criteria. |
| Go Implementation Specialist | `docs/implementation-plans/08-vh-counter-reads.md` | Recorded ordered implementation and test plan before source changes. |
| Go Implementation Specialist | `internal/vdp/vdp.go`, `internal/vdp/timing.go`, `internal/input/ports.go`, `internal/emulator/machine.go` | Implemented raster-derived V reads, H latch, effective TH transitions, and mirrored direction-aware reads while preserving PSG writes. |
| Go Implementation Specialist | `internal/vdp/vdp_test.go`, `internal/input/ports_test.go`, `internal/emulator/machine_input_test.go`, `internal/emulator/machine_psg_test.go` | Added V/H boundaries, TH latch, routing, PSG write, and step-boundary tests. |
| Orchestrator | `testdata/roms/README.md`, `docs/rom-decisions/2026-12-06-sms-test-suite-v0.38.md`, `docs/runtime-diagnostics/2026-12-06-m7-sms-test-suite-black-screen.md` | Recorded the post-counter boot/menu result and input observations while preserving the original pre-counter failure as history. |

## Validation and limits

- Focused VDP/input/emulator tests passed.
- `GOTOOLCHAIN=go1.24.0 go test -race -count=1 ./internal/vdp ./internal/input ./internal/emulator` passed.
- `GOTOOLCHAIN=go1.24.0 go test -count=1 ./...` passed.
- `GOTOOLCHAIN=go1.24.0 go vet ./...` passed.
- `GOTOOLCHAIN=go1.24.0 go build -o /tmp/mastersystem-vh-counter ./cmd/mastersystem` passed; the temporary executable was removed.
- Runtime launch used `EGL_PLATFORM=x11`; the default Wayland/NVIDIA EGL workaround remains host-specific.
- V/H behavior is sampled at instruction boundaries. H uses the documented `pixel >> 1` approximation; no cycle-accurate bus timing, lightgun optics, PAL behavior, or arbitrary-ROM compatibility is claimed.
- The SMS Test Suite reached its menu and input navigation path, but its full collection of hardware tests was not run. Audio queue consumption/sample generation is not proof of audible output.
