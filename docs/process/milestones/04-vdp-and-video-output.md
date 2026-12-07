# Milestone 4 Agent Process Record

**Outcome:** Milestone 4 completed for the documented SMS II / NTSC 315-5246 Mode 4 256x192 scope.
**Roadmap status:** Complete.

## Sequence followed

1. The Roadmap Tracker selected Milestone 4 after Milestone 3 completed. Existing `internal/vdp/frame.go` was only a frame contract, not a renderer.
2. The Master System Architecture Specialist researched and wrote the VDP decision record covering ports, VRAM/CRAM, Mode 4 rendering, raster timing, interrupts, frame output, synthetic tests, and deferred hardware behavior.
3. The Milestone Planner wrote the ordered implementation plan and linked the plan and decision record from the roadmap.
4. The Go Implementation Specialist wrote its implementation/test plan before changing source, then implemented deterministic VDP state, port protocol, rendering, sprites, raster timing, IRQ/status behavior, frame snapshots, and machine I/O integration with synthetic tests.
5. The coordinator independently ran the focused VDP/emulator/bus/CPU test packages. The Architecture Specialist audited VDP semantics and found that backdrop register `$07` incorrectly selected the background CRAM palette instead of the sprite palette.
6. The coordinator added a regression distinguishing background CRAM `$02` from sprite CRAM `$12`, changed backdrop indexing to `$10 + (register7 & 0x0F)`, and updated existing backdrop fixtures. The focused VDP tests passed after correction.
7. The coordinator ran uncached `go test -count=1 ./...` and `go vet ./...`; both passed.
8. The Roadmap Tracker marked Milestone 4 Complete with evidence and exclusions. The Milestone Planner refreshed its summary, and the orchestrator wrote this record.

## Artifacts

| Owner | Artifact | Change |
|---|---|---|
| Architecture Specialist | `docs/hardware-decisions/04-vdp-and-video-output.md` | Recorded sourced SMS II VDP facts, selected Mode 4 policy, rendering/timing/IRQ boundaries, and exclusions. |
| Milestone Planner | `docs/milestones/04-vdp-and-video-output.md` | Added ordered implementation plan, synthetic tests, dependencies, and acceptance criteria. |
| Go Implementation Specialist | `docs/implementation-plans/04-vdp-and-video-output.md` | Wrote implementation/test sequence before source changes. |
| Go Implementation Specialist | `internal/vdp/vdp.go`, `internal/vdp/timing.go`, `internal/vdp/render.go` | Implemented reset/register/port state, raster advancement, background/sprite rendering, IRQ/status behavior, and frame snapshots. |
| Go Implementation Specialist | `internal/vdp/vdp_test.go` | Added synthetic protocol, rendering, sprite, timing, IRQ, frame, and snapshot tests. |
| Go Implementation Specialist | `internal/emulator/machine.go` | Added machine-owned VDP lifecycle and narrow mirrored VDP port routing for ROM-backed machines. |
| Go Implementation Specialist | `internal/emulator/machine_vdp_test.go` | Added synthetic-ROM VDP port and instruction-step IRQ/timing integration tests. |
| Architecture Specialist | VDP semantic audit (no files) | Identified backdrop register `$07` sprite-palette indexing defect. |
| Orchestrator | `internal/vdp/render.go`, `internal/vdp/vdp_test.go` | Fixed backdrop CRAM selection and added/updated regressions for fine-scroll and left-column backdrop pixels. |
| Roadmap Tracker | `docs/roadmap.md` | Marked only Milestone 4 Complete with evidence links and bounded scope notes. |
| Milestone Planner | `docs/milestones/04-vdp-and-video-output.md` | Updated summary to match tracker status and implementation evidence. |
| Orchestrator | `docs/process/milestones/04-vdp-and-video-output.md` | Recorded the workflow, correction, and validation. |

## Validation

- `go test ./internal/vdp ./internal/emulator ./internal/bus ./internal/cpu/z80`: passed.
- `go test ./internal/vdp -run 'TestBackdrop(UsesSpritePalette|PaletteFlipsBackdropAndLeftMask)'`: passed after the backdrop correction.
- `go test ./internal/vdp`: passed after the fixture correction.
- `go test -count=1 ./...`: passed.
- `go vet ./...`: passed.
- Workspace diagnostics reported no errors in the changed VDP implementation/tests and milestone documents.

## Scope boundaries

- Completion covers only SMS II / NTSC with the 315-5246 VDP in Mode 4 at 256x192. Extended/legacy modes and PAL remain deferred.
- The VDP advances on the machine's instruction-step boundaries. Bus-cycle timing, intra-instruction CPU/VDP races, and exact sub-scanline event positions are not claimed.
- The output is a deterministic active-area RGB frame contract, not analog/composite video or frontend presentation. No commercial-ROM compatibility claim is made.