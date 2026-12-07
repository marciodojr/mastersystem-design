# Runtime Diagnostics Decision: M7 SMS Test Suite Black Screen

**Date:** 2026-12-06<br>
**Status:** Instrumentation added; root cause isolated to a deferred hardware read; no hardware behavior changed.

## Symptom and hypothesis

The authorized SMS Test Suite v0.38 creates the Ebitengine window under `EGL_PLATFORM=x11`, but the captured display remains black. The initial hypothesis was either that the frontend was not advancing/presenting frames or that the ROM was waiting before it configured the VDP.

## Instrumentation decision

Use the opt-in environment variable `MASTERSYSTEM_DIAGNOSTICS=1`, leaving normal runs silent. Emit one startup event and one bounded snapshot per 60 coordinator updates to stderr. Capture frontend update/focus/player state, machine ticks/frame, CPU PC/halt state, selected VDP registers and nonblack-pixel count, logical controller states/transitions, and generated/queued/consumed audio counters. Keep audio-reader instrumentation to nonblocking counters; do not log per instruction, poll, frame, sample, or callback.

## Observed evidence

- A four-second bounded run emitted snapshots at updates 60, 120, and 180. Frame production/presentation advanced, the player remained active, and audio samples were generated and consumed from the queue.
- No keyboard/gamepad input was sent; the logical controller states had no changes. Queue reads establish that samples were consumed, not that sound was audible.
- CPU PC remained at `0x746A`, not halted. VDP R1 remained `0x00`, and the completed frame had zero nonblack pixels.
- ROM bytes at `0x746A` are `DB 7E D6 B0 20 FA DB 7E D6 C8 20 FA`: `IN A,(0x7E)`, subtract/check for `$B0`, loop if unequal, then wait similarly for `$C8`.
- `$7E` reads are currently routed to input ports and return `$FF`. V/H-counter reads are explicitly deferred by [hardware decisions 04](../hardware-decisions/04-vdp-and-video-output.md) and [05](../hardware-decisions/05-controller-input-and-io-ports.md). The ROM therefore never reaches its VDP display setup.

## Decision and limits

The evidence rules out a simple failure to create the window or advance the frontend loop, but it does not demonstrate visible rendering, controller interaction, or audible output. Do not change `$7E/$7F` behavior within M7 without an explicit scope decision. Prefer an authorized ROM that boots within the current feature scope; otherwise record the V/H-counter expansion as a deliberate future scope change. See the [M7 process record](../process/milestones/07-user-facing-frontend-and-rom-launch.md) and [ROM acquisition decision](../rom-decisions/2026-12-06-sms-test-suite-v0.38.md).

## Validation

- `GOTOOLCHAIN=go1.24.0 go test -count=1 ./...`
- `GOTOOLCHAIN=go1.24.0 go test -race -count=1 ./internal/frontend ./internal/emulator`
- `GOTOOLCHAIN=go1.24.0 go vet ./...`
- `GOTOOLCHAIN=go1.24.0 go build ./cmd/mastersystem`
- `MASTERSYSTEM_DIAGNOSTICS=1 EGL_PLATFORM=x11 timeout 4s /tmp/mastersystem-diagnostics testdata/roms/SMSTestSuite-v0.38.sms`

All Go checks passed. The bounded pre-counter runtime command reached its timeout with diagnostic snapshots and no crash; the ROM remained visually black for the scope reason above.

## Follow-up After Approved V/H Reads

After the user approved V/H-counter reads and the follow-on was implemented, the same ROM reached its main menu with `EGL_PLATFORM=x11`. Sampled frames had 41,186 nonblack pixels and VDP R1 was `$60`. With the emulator focused, Down moved the selection to Audio Tests, Z entered that submenu, and Up appeared as Port 1 ButtonUp in diagnostics. The audio test path generated samples that were consumed by the player queue; audibility was not measured, and the suite's individual tests were not run to completion. The earlier black-screen diagnosis remains the explanation for the pre-counter run, not the current behavior. See the [ROM decision](../rom-decisions/2026-12-06-sms-test-suite-v0.38.md), [counter decision](../hardware-decisions/2026-12-06-vh-counter-reads.md), and [M7 process record](../process/milestones/07-user-facing-frontend-and-rom-launch.md).