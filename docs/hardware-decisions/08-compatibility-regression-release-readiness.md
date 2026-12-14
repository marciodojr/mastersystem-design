# Milestone 8: Compatibility, Regression, and Release Readiness

**Status:** Architecture and evidence policy for M8; no new compatibility claim or roadmap status change.
**Profile:** North American SMS II / NTSC, 315-5246 VDP, Mode 4, 256x192 active output, standard two-button controllers, and SMS PSG.
**Scope:** Repeatable regression checks, bounded ROM observations, known-issue tracking, and clean build/test/run readiness. This record does not authorize additional hardware profiles, ROM acquisition, or source changes.

## Decision Summary

Keep the approved profile fixed. M8 must not silently add PAL, other Master System revisions, legacy graphics modes, 224/240-line modes, Game Gear/Mark III behavior, or optional peripherals to the compatibility target. Describe compatibility as evidence-backed and specific to the tested behavior, ROM artifact, and host; do not use “SMS compatible” or a launch result as an unqualified claim.

Use the existing synthetic tests as the required, repeatable baseline and run them without ROM files or host devices. Keep authorized ROMs optional, ignored local fixtures. Record each ROM run independently by exact title/release, local filename, SHA-256, command/configuration, procedure, visible/input/audio observations, and limitations. A ROM launch, frame output, input delivery, PCM generation, or queue consumption proves only that observation; none proves general game compatibility. The SMS Test Suite has only reached menu/input smoke, not a completed test routine. Bock's Birthday showed no visible response to input.

For host audio evidence, retain the already approved distinction: human-confirmed audible sound/focus behavior is the accepted M7 evidence mode on the specifically inspected Ubuntu host; sink-monitor loopback remains a failed objective diagnostic. Do not relabel the 0.99 dB active-over-idle measurement as success or require it as a new M8 gate when the approved human mode passed.

No additional hardware decision blocks M8 planning. The Milestone Planner should preserve these evidence limits, make release packaging and test commands explicit, and surface the unresolved product/release choices below rather than broadening the hardware scope.

## What Exists and What Evidence Means

The following distinctions are mandatory in M8 documents and release notes:

| Evidence class | What it establishes | What it does not establish |
| --- | --- | --- |
| Implemented behavior | The referenced source contains the described path/policy. | Correctness on all inputs, hardware equivalence, or ROM compatibility. |
| Synthetic automated test | The named invariant/case passes under controlled test data and the selected project policy. | Physical-chip accuracy, untested paths, or commercial-ROM success. |
| ROM observation | The exact identified image produced the recorded behavior under the stated run conditions. | Full ROM correctness, other revisions/regions, or arbitrary-ROM compatibility. |
| Host acceptance | The documented workflow worked on the named OS/session/device setup. | Support for other machines, drivers, desktop sessions, or platforms. |
| Human audio confirmation | A listener reported audible output under the recorded conditions. | Quantified loopback level, fidelity, or independent instrumented capture. |
| Sink-monitor loopback | Captured signal and measured active/idle levels at the named monitor path. | Physical audibility or audio quality. |

Source implementation and tests are related but separate evidence: a test passing can support a claim only for the behavior it exercises. A checked-in test function, roadmap status, package presence, or decision document alone is not a test result. Use actual command output and dated run records when reporting M8 validation; do not infer fresh results from older records.

## Bounded Compatibility Target

- The only hardware profile under consideration is the previously approved North American SMS II / NTSC machine with a 315-5246 VDP, 192-line Mode 4, 256x192 active pixels, standard SMS controller ports, and mono SMS PSG. Runtime configuration remains explicit; neither host region nor ROM filename changes it.
- Preserve the integer 10,738,635 Hz machine tick domain, 3 ticks per Z80 T-state, 2 ticks per VDP pixel position, 342 positions per line, and 262 lines per raster. CPU instructions and their I/O effects complete before clocked devices advance by aggregate instruction ticks. Correct aggregate T-state totals do not imply bus-cycle accuracy.
- Cartridge support is limited to the implemented raw image size rules and Sega mapper. A valid load or headerless image acceptance is not evidence that every mapper, dump, banking convention, save feature, or commercial ROM works.
- The target display is the native active image with 8:7 aspect metadata; host scaling, windowing, and audio playback remain frontend behavior. M7's Ubuntu observation is limited to the exact Ubuntu 26.04.1 GNOME Wayland/XWayland host and its documented `EGL_PLATFORM=x11` workaround.
- Do not claim PAL, 315-5124/earlier SMS behavior, Japanese/Mark III behavior, Game Gear, legacy TMS9918 modes, 224/240-line output, lightguns, Pause/NMI, FM/YM2413, stereo, or optional peripherals. These are unsupported/deferred, not asserted absent from the hardware.

The [initial hardware profile](00-hardware-scope-and-core-interfaces.md), [VDP decision](04-vdp-and-video-output.md), [controller decision](05-controller-input-and-io-ports.md), [PSG decision](06-psg-and-audio-pipeline.md), and [V/H addendum](2026-12-06-vh-counter-reads.md) control these boundaries.

## Current Implementation and Synthetic-Test Evidence

These are source/test surfaces to use as M8 regression anchors, not assertions that M8 release gates have just been run:

- **CPU:** `internal/cpu/z80` implements an instruction-stepped Z80 core and declares opcode/timing coverage in the [CPU decision](02-z80-cpu-core.md). Its [CPU tests](../../internal/cpu/z80/cpu_test.go) compare instruction results, state, transactions, T-states, and machine ticks against test oracles. This is not bus-cycle timing or a physical Z80 silicon certification.
- **Cartridge, memory, bus:** the [cartridge loader](../../internal/cartridge/cartridge.go), [system bus](../../internal/bus/system.go), and [RAM](../../internal/memory/ram.go) have synthetic tests for supported sizes, mapper banking/mirroring, invalid sizes, mappings, reset, and RAM behavior in [cartridge tests](../../internal/cartridge/cartridge_test.go), [bus tests](../../internal/bus/system_test.go), and [RAM tests](../../internal/memory/ram_test.go). Unsupported mapper behavior remains outside the claim.
- **Machine/timing:** [machine integration tests](../../internal/emulator/contracts_test.go) exercise deterministic construction/stepping/reset and device timing contracts; the [profile](../../internal/emulator/profile.go) and [machine](../../internal/emulator/machine.go) implement the selected profile and instruction-step scheduling.
- **VDP and counters:** the [VDP](../../internal/vdp/vdp.go), [timing](../../internal/vdp/timing.go), and [renderer](../../internal/vdp/render.go) implement the selected Mode 4 path. [VDP tests](../../internal/vdp/vdp_test.go) and [machine VDP tests](../../internal/emulator/machine_vdp_test.go) exercise generated scenes, timing, frames, IRQs, and reset. The [machine input tests](../../internal/emulator/machine_input_test.go) cover counter mirrors, TH forwarding, and instruction-boundary sampling. These establish chosen deterministic semantics, not raster races or measured real-chip H-counter accuracy.
- **Input and PSG:** [input port tests](../../internal/input/ports_test.go) and machine I/O tests cover synthetic active-low controller and TH behavior. [PSG tests](../../internal/psg/psg_test.go) and [machine PSG tests](../../internal/emulator/machine_psg_test.go) cover register writes, sample timing, mirrors, draining, and reset/replay. These do not establish analog output fidelity.
- **Frontend and CLI:** [playback tests](../../internal/playback/playback_test.go) exercise fake-machine pacing, fresh-frame handling, focus transitions, input ordering, and audio queue lifecycle without requiring a window. [command tests](../../internal/smsengine/gui/gui_test.go) and [player tests](../../internal/smsengine/gui/play_test.go) cover argument validation, ROM read/construction failures, and frontend startup error propagation. Headless results do not prove interactive graphics/audio.

The roadmap records prior passing full-suite, vet, race, build, and scoped integration runs under Go 1.24. Those are historical results; M8 must run and report its own acceptance commands before claiming release readiness. See [roadmap M0-M7 evidence](../roadmap.md), [README build/run commands](../../README.md), and the specific M7 host record below.

## Authorized ROM Evidence, Per Image

Only the two existing, locally permitted, ignored fixtures are available for this decision. Keep their ROM permission/provenance record separate from emulator results; do not acquire more images as part of this decision.

### SMS Test Suite v0.38

- Exact local filename: `testdata/roms/SMSTestSuite-v0.38.sms`.
- SHA-256: `edbe62071e94cbd10faa51f9035159f36b1b2fae8e3e4bec2a0f20848d877ebb`.
- Permission/provenance: rights-holder-published v0.38 release supports local testing; redistribution permission is not stated. See the [ROM decision](../rom-decisions/2026-12-06-sms-test-suite-v0.38.md) and [ROM ledger](../../testdata/roms/README.md).
- Observed: before counter support it stalled at `$7E` reads before display setup; after approved V/H implementation it reached a visible main menu. On the named Ubuntu host it displayed 41,186 sampled nonblack pixels; focused Down moved selection to Audio Tests, Z opened that submenu, and Up was reported as Port 1 ButtonUp.
- Limit: this is menu/input smoke only. The suite's individual tests/routines were not completed. It does not show that the suite passes or establish general compatibility.
- Audio: human confirmation reports audible PSG sound while focused, silence while unfocused, and return after refocus. Separately, sink-monitor RMS was -40.42 dBFS idle and -39.43 dBFS active, a 0.99 dB increase below the 20 dB objective threshold. The loopback criterion failed; it is not a pass and does not override the distinct human evidence.

### Bock's Birthday 2007 v1.00

- Exact local filename: `testdata/roms/BocksBirthday2007-SMS-1.00.sms`.
- SHA-256: `aabf0681d0291a7ce772ecec99ac05b2497b40dd403815b766a75b75902e7a56`.
- Permission/provenance: rights-holder source and MIT notice support local testing of the covered software; preserve attribution/notice if distributing a covered copy. See the [ROM decision](../rom-decisions/2026-12-06-m7-visible-boot-rom.md) and [ROM ledger](../../testdata/roms/README.md).
- Observed: title/pattern video and continuous frame presentation; a controlled Z press/release produced Port 1 state transitions in diagnostics.
- Limit: the slideshow did not visibly respond to input, consistent with its static content; visible video and host input delivery do not demonstrate interactive compatibility. Audio samples were generated/consumed, but audibility was not checked.

Never collapse these outcomes into a single “ROMs work” statement. M7's black-screen pre-counter result is historical and was superseded for the Test Suite's menu boot only; it remains useful as a regression case for the specific V-counter startup requirement.

## Repeatable Compatibility and Regression Strategy

1. **Always-run synthetic gates:** run `go test -count=1 ./...`, `go vet ./...`, and `go build ./cmd/mastersystem` from the repository root with Go 1.24 or newer. Run the existing focused `go test -count=1` slices for CPU, cartridge/bus/memory, VDP/input/emulator, PSG/audio, frontend, and CLI while fixing a subsystem regression. Run the established race-test slices for VDP/input/emulator/frontend when concurrency-sensitive code changes. A failure is reported as a failure; unrelated test repairs or scope expansion are not part of this hardware decision.
2. **ROM checks remain optional and manual:** before each local run, verify the expected filename and SHA-256 against the ROM ledger. Use the documented M7 interactive procedure, named host/configuration, and local input/audio evidence; preserve the ROM as ignored data. Do not make ordinary tests, CI, or builds depend on either local image being present.
3. **Record exact reproduction:** for each confirmed defect, capture a minimal synthetic test where practical (opcode/program/input/tick sequence and expected/actual result), add it beside the owning package, then rerun the focused test and full gates. If only a ROM exposes it, record ROM hash, setup, repeatable steps, expected/observed behavior, host, and whether the issue is fixed or deferred. A ROM observation alone is not an automated regression test.
4. **Claims require a matrix, not a headline:** state which exact synthetic tests ran, which exact ROM behaviors were observed, and which host was exercised. Distinguish tested menu/input, game interaction, complete test routine, audible output, and objective loopback as separate results. Keep failures and unavailable checks visible.
5. **Clean release path:** verify the README's supported Go version, Linux prerequisites, standard test/vet/build commands, one-ROM launch syntax, lack of bundled ROMs, and host-specific workaround wording. Test launch instructions with a user-authorized ROM only; no fixture is required for build/test. Before distributing binaries, verify third-party license/NOTICE obligations for Ebitengine and dependencies and the redistribution rights of all included assets. The two local ROMs are not release assets.

The minimum M8 evidence package should therefore contain current synthetic command results, a regression record for any fixed issue, and per-ROM/host observations with hashes. Missing a local ROM or physical audio device is not a synthetic-test failure; instead, clearly mark ROM or audio evidence unavailable. Do not count the previously failed loopback as an objective pass.

## Known Inaccuracies and Deferred Features

Compatibility and release statements must carry the following caveats where relevant:

- **CPU timing/flags:** execution is instruction-stepped; no per-bus-cycle transaction timing, mid-instruction interrupt sampling, wait states, or exact CPU/VDP races. Non-indexed `BIT n,(HL)` uses an operand-derived F3/F5 approximation instead of hidden MEMPTR/WZ state. The `$FF` IM 0 acknowledge default is deterministic emulator policy, not a measured electrical SMS II value.
- **VDP/raster:** only selected 315-5246 Mode 4 192-line NTSC active output is targeted. Instruction-step H capture uses `pixel >> 1` and is not cycle-accurate or lightgun coordinates. Exact intra-scanline IRQ/counter/register effects, VRAM contention, analog/composite output, borders/sync, CRT calibration, and physical reset values are not modeled/claimed. Other VDP/model/region/mode behavior is excluded.
- **Input/peripherals:** Pause/NMI, lightguns/optics, 3D glasses, sports controllers, cartridge CONT, electrical contention/open-bus behavior, and original-model reset semantics are deferred. The implemented controller path is standard two-pad SMS II input, not a peripheral compatibility guarantee.
- **PSG/audio:** output is deterministic digital mono PCM, not analog SMS II output-stage fidelity; the reported high-volume clipping is not modeled. No YM2413/FM, Game Gear stereo, alternate PSG variants, host-independent acoustic quality, or cycle-timed writes are claimed.
- **Cartridge/software:** supported size/mapper policy is narrower than all commercial and homebrew software. Accepted raw image parsing does not imply checksum/header validation, every dump convention, mapper, or game compatibility.
- **Frontend/platform:** headless tests do not establish GUI startup or audible output. The known inherited-Wayland EGL crash and `EGL_PLATFORM=x11` workaround are specific to the inspected Ubuntu 26.04.1 machine. Other drivers, Ubuntu versions, operating systems, and audio configurations remain unverified.

These are tracked known limits, not permission to hide a newly discovered defect. M8 should add a reproducible case and explicit disposition for any newly confirmed issue; do not promise to eliminate every deferred hardware difference as a release criterion.

## Decisions for the Milestone Planner

1. Preserve the target and feature boundary above; there is no approved expansion of model, region, display mode, or peripheral scope.
2. Treat full test-suite routines as unverified. If a planner proposes completing selected routines, name each routine, run conditions, pass oracle, and evidence artifact; do not infer completion from entering a menu. No new ROM acquisition is approved here.
3. Keep objective sink-monitor validation distinct from the M7 human-listening acceptance. The known 0.99 dB loopback delta is a diagnostic failure; M7 accepted the separate human mode on the exact host.
4. Decide and document release artifact/version and supported distribution platforms only if M8 includes an actual release. The current record approves neither a new platform matrix nor bundling ROM content.
5. M8 completion still requires current code/test/document evidence and successful documented verification, as defined by the [roadmap exit criteria](../roadmap.md). This decision record itself does not mark M8 complete.

## Project References

- [Roadmap and M8 criteria](../roadmap.md), [architecture](../architecture.md), and [README](../../README.md).
- [CPU](02-z80-cpu-core.md), [machine timing](03-machine-lifecycle-and-shared-timing.md), [VDP](04-vdp-and-video-output.md), [input](05-controller-input-and-io-ports.md), [PSG/audio](06-psg-and-audio-pipeline.md), [frontend](07-frontend-and-rom-launch.md), and [V/H counter addendum](2026-12-06-vh-counter-reads.md).
- [SMS Test Suite ROM decision](../rom-decisions/2026-12-06-sms-test-suite-v0.38.md), [Bock's Birthday ROM decision](../rom-decisions/2026-12-06-m7-visible-boot-rom.md), [ROM provenance ledger](../../testdata/roms/README.md), [M7 runtime diagnosis](../runtime-diagnostics/2026-12-06-m7-sms-test-suite-black-screen.md), and [Ubuntu host acceptance](../platform-decisions/ubuntu-desktop.md).
- Test anchors: [CPU](../../internal/cpu/z80/cpu_test.go), [cartridge](../../internal/cartridge/cartridge_test.go), [bus](../../internal/bus/system_test.go), [RAM](../../internal/memory/ram_test.go), [machine contracts](../../internal/emulator/contracts_test.go), [VDP](../../internal/vdp/vdp_test.go), [machine VDP](../../internal/emulator/machine_vdp_test.go), [input ports](../../internal/input/ports_test.go), [machine input](../../internal/emulator/machine_input_test.go), [PSG](../../internal/psg/psg_test.go), [machine PSG](../../internal/emulator/machine_psg_test.go), [frontend](../../internal/playback/playback_test.go), and [CLI](../../internal/smsengine/gui/play_test.go).