# Implementation Plan 08: V/H Counter Reads

## Repository Context and Hardware Decision References

Implement the approved bounded counter-read follow-on for SMS II / NTSC using the 315-5246 VDP in Mode 4 / 192-line mode. The authoritative project decisions are [V/H counter addendum](../hardware-decisions/2026-12-06-vh-counter-reads.md), the follow-on sections in [M4](../milestones/04-vdp-and-video-output.md) and [M5](../milestones/05-controller-input-and-io-ports.md), and the M7 ROM retest prerequisite in [M7](../milestones/07-user-facing-frontend-and-rom-launch.md). The architecture keeps VDP raster state in `internal/vdp`, `$3F` state and effective TH resolution in `internal/input`, and device composition/time ownership in `internal/emulator.Machine`.

Current source has a 342-position by 262-line VDP raster, with `pixel`, `line`, and tick remainder advanced by `VDP.Advance`. `Machine.Step` performs CPU I/O effects before advancing clocked devices. Input owns `$3F` and controller reads, but does not currently report effective TH transitions. Machine reads `$40-$7F` currently fall through to `$FF`; writes already go to PSG. Existing tests cover controller routing, PSG write aliases, and VDP timing.

Hardware decisions versus project policy: the NTSC V sequence is `$00-$DA`, then `$D5-$FF`, wrapping each 262-line raster. H capture on either effective TH level transition, `$00` reset latch, and `pixelPosition >> 1` sampling are selected deterministic project behavior; the latter is an approximation, not cycle-accurate or optical positioning. Port ownership is direction-aware: reads in `$40-$7F` select V on even / H on odd, while every write remains PSG-owned.

## Ordered Implementation Sequence

1. **Add VDP counter state APIs** in `internal/vdp/vdp.go` and `internal/vdp/timing.go`. Expose the V value derived from current raster line, a read of the H latch, and an operation to capture `pixel >> 1`. The zero-value reset policy follows existing `Reset`. Keep one raster source of truth; do not add another clock or alter advancement. Document that capture uses the current instruction-step boundary.
2. **Report effective TH transitions** in `internal/input/ports.go`. Preserve `$3F` ownership and determine each TH line's effective level before and after a valid mirrored `$3F` write, accounting for input direction resolving high and output direction resolving from the output latch. Return whether either effective TH line changed. Writes that only alter a latch while its TH pin is input report no transition.
3. **Wire direction-aware machine I/O** in `internal/emulator/machine.go`. Read `$40-$7F` from the VDP by address parity. Continue routing all writes in that range to PSG. After an input-owned `$3F` write reports an effective TH transition, invoke the VDP latch operation. Preserve `$80-$BF`, `$3F`, `$DC/$DD`, reset, and CPU-before-device aggregate advancement.
4. **Add focused package and integration tests** in `internal/vdp/vdp_test.go`, `internal/input/ports_test.go`, `internal/emulator/machine_input_test.go`, and `internal/emulator/machine_psg_test.go` (or the closest existing machine test where the cases fit). Test public behavior where possible and avoid dependence on internals except for existing direct synthetic raster setup patterns.
5. **Document sampling limits** in this plan and package/API comments where needed. State that reads and TH captures sample at the beginning of `CPU.Step`, with VDP advancement following the instruction; do not claim intra-instruction bus timing, PAL, lightgun optics, or general ROM compatibility.

## Unit/Integration Test Matrix and Verification

| Area | Cases | Test location |
| --- | --- | --- |
| V sequence | Lines 0, 218 (`$DA`), 219 (`$D5`), 261 (`$FF`), then frame wrap to line 0 (`$00`) | `internal/vdp/vdp_test.go` |
| H latch | Reset `$00`; captures at representative positions mapping to `$00`, `$7F`, `$AA`; both rising and falling transitions via either TH line; stable between transitions | `internal/vdp/vdp_test.go`, `internal/input/ports_test.go` |
| TH resolution | Input latch changes do not signal an edge; output direction/latch changes signal only effective level changes; direction changes signal only if resolved TH level changes; both controller TH pins covered | `internal/input/ports_test.go` and machine integration |
| Mirrored direction-aware I/O | All even/odd addresses `$40-$7F` read V/H according to parity; writes through the whole range still reach PSG and do not alter VDP/input counter behavior | `internal/emulator/machine_input_test.go`, `internal/emulator/machine_psg_test.go` |
| Step boundary | Synthetic CPU IN at the end of V line 218 returns `$DA` while aggregate advancement crosses into line 219; synthetic CPU OUT to `$3F` captures the pre-advance H position, then a later odd-port read observes the stable latch | `internal/emulator/machine_input_test.go` |
| Focused suite | `GOTOOLCHAIN=go1.24.0 go test -count=1 ./internal/vdp ./internal/input ./internal/emulator` | Command |
| Repository suite | `GOTOOLCHAIN=go1.24.0 go test -count=1 ./...` | Command |
| Race checks | `GOTOOLCHAIN=go1.24.0 go test -race ./internal/vdp ./internal/input ./internal/emulator` | Command |
| Static/build gates | `GOTOOLCHAIN=go1.24.0 go vet ./...`; `GOTOOLCHAIN=go1.24.0 go build ./cmd/mastersystem` | Commands |

Tests use only synthetic data and generated ROM bytes; no commercial ROM, frontend, window, GPU, or audio device is needed.

## Acceptance Criteria

- V reads follow `$00-$DA` on lines 0-218, `$D5-$FF` on lines 219-261, and return `$00` after frame wrap.
- H latch reset policy is deterministic `$00`; the latch captures current `pixel >> 1` (`$00-$AA`) only on effective TH level transitions and otherwise stays stable.
- Either effective TH transition direction on either controller port is forwarded from input/I/O ownership to VDP latch ownership. Input-mode output-latch changes do not create an effective edge.
- Every `$40-$7F` read mirror selects V for even addresses and H for odd addresses. All writes in the range, including `$7E/$7F`, remain PSG-owned.
- Machine reads and transition captures use the VDP state at the beginning of the CPU instruction step; CPU completion is followed by aggregate VDP advancement as before.
- Focused tests, uncached `go test ./...`, relevant race tests, `go vet ./...`, and the CLI build pass with the selected Go 1.24 toolchain, or any failure is reported without broadening scope.
- Documentation makes clear that H is an instruction-step `pixel >> 1` approximation, not cycle-accurate bus timing or lightgun coordinates. No PAL, optics, or broad ROM compatibility is implemented or claimed.

## Open Questions and Risks

- None block implementation: the hardware decision explicitly selects the NTSC sequence, deterministic latch reset, pixel approximation, effective TH edge rules, port direction ownership, and instruction-boundary sampling.
- H sampling depends on the existing `pixel` raster position convention. Boundary tests must set a known position and prove capture occurs before the current instruction's device advancement.
- A `$3F` write can theoretically change both TH lines at once. The input API only needs to report whether at least one effective level changed because both captures sample the same VDP position and produce the same latch value.
- Existing uncommitted changes include the VDP, machine, tests, and milestone documents. Preserve all unrelated and pre-existing work while applying this follow-on.
- Passing synthetic counter tests establish only this selected deterministic profile; they do not establish arbitrary dumped ROM compatibility or physical H-counter accuracy.