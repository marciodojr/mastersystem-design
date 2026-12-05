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
| 4 | VDP and video output | 3 | Not started |
| 5 | Controller input and I/O ports | 1, 3 | Not started |
| 6 | PSG and audio pipeline | 3 | Not started |
| 7 | User-facing frontend and ROM launch | 4, 5, 6 | Not started |
| 8 | Compatibility, regression, and release readiness | 7 | Not started |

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
- [ ] Implement the 315-5246 Mode 4 registers, VRAM/CRAM, data/control/status ports, and 192-line NTSC raster timing.
- [ ] Implement background and sprite rendering, including documented palettes, scroll/left-column behavior, priority, collision, and per-line limits.
- [ ] Implement frame/line IRQ and status-clear behavior, preserving instruction-stepped CPU/device integration.
- [ ] Produce deterministic 256x192 RGB24 frame snapshots with 8:7 aspect metadata and headless synthetic tests for rendering, timing, interrupts, and buffer ownership.

**Exit criteria:** video behavior is tested headlessly and produces stable frame output for synthetic scenes.

### 5. Controller input and I/O ports

- [ ] Implement emulated controller and system I/O port state.
- [ ] Define a host-independent input API and test reads, writes, and button transitions.

**Exit criteria:** machine tests can set controller state and observe the expected emulated port values.

### 6. PSG and audio pipeline

- [ ] Implement PSG registers, channel state, and audio sample generation.
- [ ] Keep sample generation deterministic and independent of a host audio device.
- [ ] Test register writes, channel behavior, and sample timing; document unsupported audio behavior.

**Exit criteria:** deterministic audio samples can be generated and tested headlessly; host playback is isolated behind an output boundary.

### 7. User-facing frontend and ROM launch

- [ ] Add command-line ROM selection and actionable startup/runtime errors.
- [ ] Integrate frame presentation, controller input, and audio playback without driving emulated timing from rendering.
- [ ] Document build/run steps and verify behavior on supported host platforms.

**Exit criteria:** a user can launch a supported, legally obtained ROM and interact with it through the frontend.

### 8. Compatibility, regression, and release readiness

- [ ] Run automated CPU/device tests and legally distributable compatibility test ROMs where available.
- [ ] Track known inaccuracies and unsupported features with reproducible cases.
- [ ] Add regression coverage for fixed issues and document compatibility claims with test evidence.
- [ ] Verify clean build, test, and run instructions from the README.

**Exit criteria:** compatibility claims are bounded by recorded evidence, regressions are covered, and the documented verification workflow passes.

## Updating this roadmap

When changing a status or checklist item, cite the relevant implementation and test in the change description. Mark a milestone **Complete** only when every listed task and its exit criteria are satisfied. If work cannot proceed, mark it **Blocked** and record the specific blocker next to the milestone; do not treat planned or stub code as completed work.