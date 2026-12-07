# Master System Emulator Roadmap

This roadmap tracks implementation of the Sega Master System emulator in this repository. It describes intended milestones, not implemented capabilities. Update status only when the code and its verification support the change.

## Status key

- **Not started**: no implementation work is present.
- **In progress**: some scoped work exists, but exit criteria are incomplete.
- **Blocked**: progress depends on a recorded decision, prerequisite, or external constraint.
- **Complete**: all exit criteria are met and verified.

Status is tracked per milestone based on implementation evidence and verification. A package directory or documentation stub alone does not count as implementation.

## Milestones

| # | Milestone | Depends on | Status |
|---|---|---|---|
| 0 | Hardware scope and core interfaces | None | Complete |
| 1 | Cartridge, memory, and system bus | 0 | Complete |
| 2 | Z80 CPU core | 0, 1 | Complete |
| 3 | Machine lifecycle and shared timing | 1, 2 | Complete |
| 4 | VDP and video output | 3 | Complete |
| 5 | Controller input and I/O ports | 1, 3 | Complete |
| 6 | PSG and audio pipeline | 3 | Complete |
| 7 | User-facing frontend and ROM launch | 4, 5, 6 | Complete |
| 8 | Compatibility, regression, and release readiness | 7 | Complete |

### 0. Hardware scope and core interfaces

**Implementation plan:** [docs/milestones/00-hardware-scope-and-core-interfaces.md](milestones/00-hardware-scope-and-core-interfaces.md)
**Hardware decision record:** [docs/hardware-decisions/00-hardware-scope-and-core-interfaces.md](hardware-decisions/00-hardware-scope-and-core-interfaces.md)
- [x] Record the initial hardware and regional scope, including supported display modes and any deliberate exclusions. See the [hardware decision record](hardware-decisions/00-hardware-scope-and-core-interfaces.md).
- [x] Define package-level contracts for CPU memory/I/O access, clock advancement, device reset, and frontend output. See [CPU bus contracts](../internal/cpu/z80/bus.go), [machine timing and lifecycle](../internal/emulator/machine.go), and [host-independent output contracts](../internal/vdp/frame.go) and [audio batches](../internal/audio/batch.go).
- [x] Keep hardware timing and state independent of host windowing and audio APIs. See [architecture boundaries](architecture.md) and [headless contract tests](../internal/emulator/contracts_test.go).

**Exit criteria:** scope and interface decisions are documented, and the interfaces can be exercised without a frontend.

### 1. Cartridge, memory, and system bus

**Implementation plan:** [docs/milestones/01-cartridge-memory-system-bus.md](milestones/01-cartridge-memory-system-bus.md)
**Hardware decision record:** [docs/hardware-decisions/01-cartridge-memory-system-bus.md](hardware-decisions/01-cartridge-memory-system-bus.md)
- [x] Load and validate ROM bytes with clear errors for invalid or unsupported images. See the [ROM loader](../internal/cartridge/cartridge.go) and [validation tests](../internal/cartridge/cartridge_test.go).
- [x] Implement the initially supported cartridge mapping and document unsupported mapper behavior. See the [Sega mapper](../internal/cartridge/cartridge.go), [banking tests](../internal/cartridge/cartridge_test.go), and [unsupported-case policy](hardware-decisions/01-cartridge-memory-system-bus.md).
- [x] Implement the selected memory map, RAM, and memory-mapped/device access through the bus. See [mirrored RAM](../internal/memory/ram.go), [system bus](../internal/bus/system.go), and [bus tests](../internal/bus/system_test.go).
- [x] Add tests for address boundaries, mirroring/banking where applicable, and malformed input. See [cartridge tests](../internal/cartridge/cartridge_test.go), [RAM tests](../internal/memory/ram_test.go), and [bus tests](../internal/bus/system_test.go).

**Exit criteria:** deterministic unit tests cover supported cartridge parsing and bus/memory behavior without requiring a commercial ROM.

### 2. Z80 CPU core

**Milestone plan:** [docs/milestones/02-z80-cpu-core.md](milestones/02-z80-cpu-core.md)
**Implementation plan and verification matrices:** [docs/implementation-plans/02-z80-cpu-core.md](implementation-plans/02-z80-cpu-core.md)
**Hardware decision record:** [docs/hardware-decisions/02-z80-cpu-core.md](hardware-decisions/02-z80-cpu-core.md)
- [x] Implement CPU state, reset behavior, and instruction execution behind a testable memory/I/O boundary. See [CPU state](../internal/cpu/z80/cpu.go) and [reset and execution tests](../internal/cpu/z80/cpu_test.go).
- [x] Implement the instruction set and flags required by the declared compatibility scope. Independent semantic/timing oracles cover base `0x00-0xFF`, every CB/DDCB/FDCB opcode, every ED subopcode, and ordinary DD/FD prefix+suffix pairs with substitutions, ignored prefixes, CB, ED, and repeated-prefix handling. See [base, ED, CB, and DD/FD oracle tests](../internal/cpu/z80/cpu_test.go), [base execution](../internal/cpu/z80/execute.go), and [prefix execution](../internal/cpu/z80/prefix.go).
- [x] Cover cycle counts, interrupt handling, and documented CPU-specific behavior with focused tests. Oracles assert exact T-states/ticks, state and flags, ordered bus effects, conditional and block-repeat paths; focused tests cover IM 0/1/2, EI delay, HALT, reset, immediate-interrupt P/V behavior, and the declared BIT flag policies. See [CPU timing and behavior tests](../internal/cpu/z80/cpu_test.go) and [instruction timing implementation](../internal/cpu/z80/cpu.go).
- [x] Add instruction-level tests using synthetic programs; trusted vectors may supplement them where licensing permits. See [CPU tests](../internal/cpu/z80/cpu_test.go).

**Scope note:** timing is instruction-level; bus-cycle scheduling is excluded. Non-indexed `BIT (HL)` uses the documented operand-derived F3/F5 approximation; MEMPTR/WZ-accurate flags are excluded. These boundaries do not block the approved milestone.

**Verification:** uncached `go test -count=1 ./...` and `go vet ./...` passed.

**Exit criteria:** instruction, flag, cycle, reset, and interrupt tests pass for the declared CPU scope.

### 3. Machine lifecycle and shared timing

**Milestone plan:** [docs/milestones/03-machine-lifecycle-and-shared-timing.md](milestones/03-machine-lifecycle-and-shared-timing.md)
**Hardware decision record:** [docs/hardware-decisions/03-machine-lifecycle-and-shared-timing.md](hardware-decisions/03-machine-lifecycle-and-shared-timing.md)
**Status:** Complete. `internal/emulator/machine.go` constructs a ROM-backed machine, wires the CPU to the cartridge-backed system bus, owns reset and instruction-step timing, and hands device interrupt levels to the CPU. Headless construction, stepping, reset/replay, IRQ, and overflow behavior are covered by [machine contract tests](../internal/emulator/contracts_test.go). Scheduling is instruction-stepped: each complete CPU step runs before devices advance by its reported ticks. `NTSCFrameTicks` is elapsed-time budget only; no VDP frame or frame event is generated.

- [x] Wire CPU, cartridge, memory, and devices into a machine instance. See [machine construction and wiring](../internal/emulator/machine.go), [system bus](../internal/bus/system.go), and [machine integration tests](../internal/emulator/contracts_test.go).
- [x] Coordinate device clocks, reset, interrupts, and tick advancement from the machine. Each instruction completes before device advancement; frame duration remains elapsed ticks only, without frame generation. See [machine lifecycle](../internal/emulator/machine.go), [profile timing](../internal/emulator/profile.go), and the [hardware decision boundary](hardware-decisions/03-machine-lifecycle-and-shared-timing.md).
- [x] Add integration tests for machine startup, deterministic stepping, and CPU/device interaction. See [machine integration tests](../internal/emulator/contracts_test.go).

**Verification:** focused integration/dependency tests passed (3,585 tests); `go test ./...` and `go vet ./...` passed.

**Exit criteria:** a machine can be constructed and stepped deterministically in tests without host UI or audio.

### 4. VDP and video output

**Milestone plan:** [docs/milestones/04-vdp-and-video-output.md](milestones/04-vdp-and-video-output.md)
**Hardware decision record:** [docs/hardware-decisions/04-vdp-and-video-output.md](hardware-decisions/04-vdp-and-video-output.md)
- [x] Implement the 315-5246 Mode 4 registers, VRAM/CRAM, data/control/status ports, and 192-line NTSC raster timing. See [VDP state and port protocol](../internal/vdp/vdp.go), [raster timing](../internal/vdp/timing.go), and [protocol/timing tests](../internal/vdp/vdp_test.go).
- [x] Implement background and sprite rendering, including documented palettes, scroll/left-column behavior, priority, collision, and per-line limits. See [Mode 4 renderer](../internal/vdp/render.go) and [synthetic rendering tests](../internal/vdp/vdp_test.go), including distinct backdrop background/sprite palette entries.
- [x] Implement frame/line IRQ and status-clear behavior, preserving instruction-stepped CPU/device integration. See [VDP timing and IRQ state](../internal/vdp/timing.go), [machine VDP integration](../internal/emulator/machine.go), and [machine integration tests](../internal/emulator/machine_vdp_test.go).
- [x] Produce deterministic 256x192 RGB24 frame snapshots with 8:7 aspect metadata and headless synthetic tests for rendering, timing, interrupts, and buffer ownership. See [frame contract](../internal/vdp/frame.go), [snapshot implementation and tests](../internal/vdp/render.go) and [VDP tests](../internal/vdp/vdp_test.go).
- [x] Implement the approved NTSC V-counter sequence and TH-latched H-counter reads using the selected instruction-step `pixel >> 1` approximation. See [VDP counter state](../internal/vdp/vdp.go), [VDP counter tests](../internal/vdp/vdp_test.go), [machine routing and TH forwarding tests](../internal/emulator/machine_input_test.go), and [PSG write-ownership tests](../internal/emulator/machine_psg_test.go).

**Verification:** `go test ./internal/vdp ./internal/emulator ./internal/bus ./internal/cpu/z80`, uncached `go test -count=1 ./...`, `go vet ./...`, and Go 1.24 race tests for the VDP/input/emulator/frontend packages passed. The focused V/H tests verify the `$00-$DA, $D5-$FF` V sequence, H reset/capture/stability, effective TH transitions, instruction-step sampling, mirrored read parity, and PSG ownership of every `$40-$7F` write. The approved follow-on implementation and its focused/full test, race, vet, and build results are recorded in the [M4/M5 V/H follow-up](process/milestones/04-05-vh-counter-reads-follow-up.md); M4 remains Complete within the bounded profile below.

**Bounded scope:** verified synthetic behavior is limited to SMS II / NTSC 315-5246 Mode 4 at 256x192. H capture uses the selected instruction-step `pixel >> 1` approximation, not cycle-accurate timing or lightgun coordinates. 224/240-line and legacy modes, PAL, specialty peripherals, analog/border output, frontend presentation, commercial-ROM compatibility, and cycle-accurate CPU/VDP races or intra-instruction raster timing remain excluded, as specified by the [hardware decision](hardware-decisions/04-vdp-and-video-output.md), the [milestone plan](milestones/04-vdp-and-video-output.md), and the [V/H addendum](hardware-decisions/2026-12-06-vh-counter-reads.md).

**Exit criteria:** video behavior is tested headlessly and produces stable frame output for synthetic scenes.

### 5. Controller input and I/O ports

**Milestone plan:** [docs/milestones/05-controller-input-and-io-ports.md](milestones/05-controller-input-and-io-ports.md)
**Hardware decision record:** [docs/hardware-decisions/05-controller-input-and-io-ports.md](hardware-decisions/05-controller-input-and-io-ports.md)
- [x] Implement emulated two-controller and `$3F` system I/O port state, preserving the existing VDP route. See [controller/system port state](../internal/input/ports.go), [machine I/O routing](../internal/emulator/machine.go), and the [input contract](../internal/input/controller.go).
- [x] Define a host-independent input API and test active-low reads, mirrored ports, TR/TH behavior, writes, routing, reset, and button transitions using synthetic data. See [input port tests](../internal/input/ports_test.go) and [machine input/routing tests](../internal/emulator/machine_input_test.go).
- [x] Forward effective TH transitions to the VDP H latch and route mirrored `$40-$7F` reads by address parity while keeping every write in that range PSG-owned. See [TH transition tests](../internal/input/ports_test.go), [machine input tests](../internal/emulator/machine_input_test.go), and [machine PSG tests](../internal/emulator/machine_psg_test.go).

**Bounded scope:** the standard SMS II two-controller path, direction-aware `$3F`/VDP routing, effective TH transition forwarding, and V/H counter reads are covered by synthetic tests. The H value is an instruction-step approximation. Pause/NMI, lightgun optics and peripheral behavior, and other optional peripherals remain deferred as specified by the [hardware decision](hardware-decisions/05-controller-input-and-io-ports.md) and [milestone plan](milestones/05-controller-input-and-io-ports.md).

**Verification:** focused `go test -count=1 ./internal/input ./internal/emulator ./internal/bus ./internal/cpu/z80`, uncached `go test -count=1 ./...`, `go vet ./...`, and Go 1.24 race tests for the VDP/input/emulator/frontend packages passed. The [M4/M5 V/H follow-up](process/milestones/04-05-vh-counter-reads-follow-up.md) records the completed counter-read routing/latching implementation and passing focused/full test, race, vet, and build checks; M5 remains Complete within the bounded scope above.

**Exit criteria:** machine tests can set controller state and observe the expected emulated port values. PSG implementation, Pause/NMI, lightgun optics, and optional peripherals remain out of scope; V/H counter reads and TH-triggered H latching are implemented and tested.

### 6. PSG and audio pipeline

**Milestone plan:** [docs/milestones/06-psg-and-audio-pipeline.md](milestones/06-psg-and-audio-pipeline.md)
**Hardware decision record:** [docs/hardware-decisions/06-psg-and-audio-pipeline.md](hardware-decisions/06-psg-and-audio-pipeline.md)
- [x] Implement PSG registers, channel state, and audio sample generation. See [PSG implementation](../internal/psg/psg.go) and [PSG protocol/channel tests](../internal/psg/psg_test.go).
- [x] Keep sample generation deterministic and independent of a host audio device. The PSG emits configured-rate mono PCM16 through the [audio batch contract](../internal/audio/batch.go); integer tick/sample phase and drain behavior are covered by [PSG tests](../internal/psg/psg_test.go).
- [x] Test register writes, channel behavior, and sample timing; document unsupported audio behavior. [Machine PSG tests](../internal/emulator/machine_psg_test.go) cover write mirrors `$40-$7F`, unclaimed reads, instruction-step timing, drain invariance, reset/replay, and machine audio metadata; existing [VDP](../internal/emulator/machine_vdp_test.go) and [controller routing tests](../internal/emulator/machine_input_test.go) continue to pass. Unsupported behavior and policy limits are recorded in the [hardware decision](hardware-decisions/06-psg-and-audio-pipeline.md) and [milestone plan](milestones/06-psg-and-audio-pipeline.md).

**Verification:** focused `go test -count=1 ./internal/psg ./internal/audio ./internal/emulator ./internal/bus ./internal/cpu/z80`, uncached `go test -count=1 ./...`, and `go vet ./...` passed.

**Bounded scope:** deterministic SMS II / NTSC digital PCM behavior follows the selected register, divider, LFSR, attenuation, and sampling policies. Writes take effect at the existing instruction-step boundary. Host playback, analog output fidelity, exact intra-instruction timing, other PSG variants, stereo/Game Gear, YM2413/FM, and commercial-ROM compatibility are not implemented or claimed, as specified by the [hardware decision](hardware-decisions/06-psg-and-audio-pipeline.md) and [milestone plan](milestones/06-psg-and-audio-pipeline.md).

**Exit criteria:** deterministic audio samples can be generated and tested headlessly; host playback is isolated behind an output boundary.

### 7. User-facing frontend and ROM launch

**Milestone plan:** [User-facing frontend and ROM launch](milestones/07-user-facing-frontend-and-rom-launch.md)
**Hardware decision record:** [Frontend and ROM launch decisions](hardware-decisions/07-frontend-and-rom-launch.md)
- [x] Add command-line ROM selection and actionable startup/runtime errors. See [CLI startup](../cmd/mastersystem/main.go) and [CLI tests](../cmd/mastersystem/main_test.go), covering exact argument count, help, contextual errors, machine construction before frontend startup, and startup error propagation.
- [x] Integrate frame presentation, controller input, and audio playback without driving emulated timing from rendering. See [frontend orchestration](../internal/frontend/orchestrator.go), [Ebitengine adapters](../internal/frontend/ebiten.go), [frame sequence API](../internal/vdp/timing.go) and [machine frame API](../internal/emulator/machine.go), with [headless frontend tests](../internal/frontend/frontend_test.go) for rational pacing, fresh-frame metadata/conversion/aspect, logical input, focus lifecycle, PCM queue bounds/concurrency, and callback independence.
- [x] Document build/run steps and verify behavior on the selected Ubuntu 26.04.1 GNOME Wayland/XWayland host. See the [README](../README.md), [platform decision](platform-decisions/ubuntu-desktop.md), and bounded evidence below.

**Verification:** Go 1.24 with Ebitengine v2.9.8 is selected. The uncached full test suite, focused V/H and frontend/CLI tests, VDP/input/emulator/frontend race tests, `go vet ./...`, and CLI build pass; `go test ./...` was rerun for this assessment and passed. On this Ubuntu 26.04.1 GNOME Wayland/XWayland host, inherited `EGL_PLATFORM=wayland` crashes during EGL startup; `EGL_PLATFORM=x11` allowed the emulator to open through XWayland. With the window focused, the locally authorized [SMS Test Suite v0.38](rom-decisions/2026-12-06-sms-test-suite-v0.38.md) reached its visible main menu (41,186 sampled nonblack pixels; VDP R1 `$60`), Down visibly moved selection to Audio Tests, Z opened that submenu, and Up appeared as Port 1 ButtonUp in diagnostics. The user confirms PSG tone is audible while focused, stops when unfocused, and returns after refocus; this satisfies the human-confirmed audio evidence mode for this host. Separately, sink-monitor loopback measured active RMS -39.43 dBFS versus idle -40.42 dBFS, a 0.99 dB increase below the 20 dB threshold; objective loopback failed and remains a failed diagnostic, not a pass or blocker. Focus/update/input resumption and clean close were demonstrated. The full suite routines and other platforms remain unverified. The `EGL_PLATFORM=x11` workaround is specific to this host's reproduced inherited-Wayland failure, not a universal Ubuntu launch requirement. The [Bock's Birthday 2007 v1.00](rom-decisions/2026-12-06-m7-visible-boot-rom.md) observation is static visible video and controller delivery only, with no visible input response. These named-ROM observations do not establish arbitrary-ROM compatibility.

**Host verification and scope:** The selected target is Ubuntu 26.04 LTS Desktop (amd64); acceptance evidence is from this Ubuntu 26.04.1 GNOME Wayland/XWayland host using `EGL_PLATFORM=x11` for its reproduced inherited-`EGL_PLATFORM=wayland` startup crash. The legible suite menu was captured and reviewed; Down/Z menu transitions, input response after focus loss/refocus, user-confirmed audible sound/focus mute-resume, and clean window/process exit within 10 seconds are documented with the environment, ROM hash, command, diagnostics, and evidence in the [Ubuntu platform decision](platform-decisions/ubuntu-desktop.md). Audio acceptance permits either (1) user-confirmed audible ROM sound while focused, stopping while unfocused and returning on refocus, or (2) sink-monitor active RMS at least 20 dB above idle. Mode 1 is confirmed for this host. Mode 2 measured -39.43 dBFS active versus -40.42 dBFS idle (0.99 dB delta), failed, and remains a failed diagnostic rather than a pass or blocker. The complete SMS Test Suite routines and other platforms remain unverified; this evidence is limited to the named ROMs and tested host/configuration, not arbitrary-ROM compatibility.

- [x] **Exit criteria:** demonstrate launch and interaction with the named, locally authorized SMS Test Suite v0.38 on the Ubuntu 26.04.1 GNOME Wayland/XWayland host using `EGL_PLATFORM=x11` because the inherited Wayland EGL setting crashes; capture the legible menu and visible Down/Z navigation; verify visible/input response resumes after focus loss; satisfy audio through either user-confirmed audible sound while focused that stops while unfocused and returns on refocus, or objective sink-monitor active RMS at least 20 dB above idle; and confirm clean window-close/process exit within 10 seconds. Human-confirmed audio mode passed. The separate objective loopback measured 0.99 dB above idle (-39.43 dBFS active versus -40.42 dBFS idle), failed, and remains recorded as a diagnostic failure, not a pass or blocker. The environment, ROM hash, screenshot, bounded diagnostics, audio evidence, focus/resume result, and shutdown result are documented in the [Ubuntu platform decision](platform-decisions/ubuntu-desktop.md). The full suite routines and other platforms remain unverified; this named-ROM check does not imply arbitrary-ROM compatibility.

### 8. Compatibility, regression, and release readiness

**Milestone plan:** [Compatibility, regression, and release readiness](milestones/08-compatibility-regression-release-readiness.md)
**Hardware decision record:** [Compatibility, regression, and release-readiness decisions](hardware-decisions/08-compatibility-regression-release-readiness.md)
- [x] Run automated CPU/device tests and legally distributable compatibility test ROMs where available. Fresh Go 1.27.4 full/focused/race tests, vet, and CLI build passed. The two authorized local fixtures received their planned Ubuntu-host smoke procedures with expected user-reported results and clean exits; the SMS menu navigation is not a suite-routine result, and Bock's static title/controller check is not gameplay compatibility. See the [M8 evidence record](compatibility/known-issues.md) and [process record](process/milestones/08-compatibility-regression-release-readiness.md).
- [x] Track known inaccuracies and unsupported features with reproducible cases. See the [M8 known-accuracy and test evidence record](compatibility/known-issues.md), including named synthetic test anchors and explicit untested boundaries.
- [x] Add regression coverage for fixed issues and document compatibility claims with test evidence. The current record maps claims to the passing synthetic tests; no new confirmed M8 source defect or fix was identified.
- [x] Verify clean build, test, and run instructions from the README. Fresh Go 1.27.4 full/focused/race tests, vet, and CLI build passed; README commands and authorized-ROM launch syntax were checked. The M8 ROM records establish only the bounded menu/input and static-title/controller smoke observations described above, not suite-routine completion or arbitrary-ROM compatibility.

**Exit criteria:** compatibility claims are bounded by recorded evidence, regressions are covered, and the documented verification workflow passes.

## Updating this roadmap

When changing a status or checklist item, cite the relevant implementation and test in the change description. Mark a milestone **Complete** only when every listed task and its exit criteria are satisfied. If work cannot proceed, mark it **Blocked** and record the specific blocker next to the milestone; do not treat planned or stub code as completed work.