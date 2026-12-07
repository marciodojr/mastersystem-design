# Milestone 5 Agent Process Record

**Outcome:** Milestone 5 completed for the documented two-controller SMS II / NTSC I/O scope.
**Roadmap status:** Complete.

## Sequence followed

1. The Roadmap Tracker selected Milestone 5, “Controller input and I/O ports,” after dependencies Milestones 1 and 3 were complete. Existing `internal/input/controller.go` provided logical button types but no electrical mapping or port behavior.
2. The Master System Architecture Specialist researched and wrote the controller/system I/O decision record, separating sourced active-low bit maps, mirrors, and `$3F` TH/TR behavior from deterministic project defaults and deferred peripherals.
3. The Milestone Planner created the ordered integration plan and linked it and the hardware decision record from the roadmap without changing status.
4. The Go Implementation Specialist wrote the implementation/test plan before changing source. It added stateful controller ports, active-low reads, mirrored `$3F` writes, TH/TR direction/output resolution, machine-level input updates, and direction-aware routing that preserves the VDP.
5. The coordinator reviewed the input maps and machine router, independently ran focused input/emulator/bus/CPU tests, then ran uncached `go test -count=1 ./...` and `go vet ./...`; all passed.
6. The Roadmap Tracker reviewed source and tests and marked Milestone 5 Complete. The Milestone Planner updated the plan summary, and the orchestrator recorded this process.

## Artifacts

| Owner | Artifact | Change |
|---|---|---|
| Architecture Specialist | `docs/hardware-decisions/05-controller-input-and-io-ports.md` | Recorded SMS II controller/system-port facts, project defaults, port routing, tests, and deferred scope. |
| Milestone Planner | `docs/milestones/05-controller-input-and-io-ports.md` | Added ordered implementation plan, dependencies, tests, risks, and acceptance criteria. |
| Go Implementation Specialist | `docs/implementation-plans/05-controller-input-and-io-ports.md` | Wrote implementation/test sequence before source changes. |
| Go Implementation Specialist | `internal/input/ports.go` | Added released controller state, active-low `$DC/$DD` reads, mirror decoding, and `$3F` TR/TH direction/output behavior. |
| Go Implementation Specialist | `internal/input/ports_test.go` | Added button mapping, polarity, mirror, direction/output, independence, fallback, and reset tests. |
| Go Implementation Specialist | `internal/emulator/machine.go` | Added machine-owned I/O composition and exposed `Machine` as the logical `ControllerSink`; reset clears input state. |
| Go Implementation Specialist | `internal/emulator/machine_input_test.go` | Added CPU IN/OUT, mirror/routing, VDP-preservation, reset, and between-step input tests. |
| Roadmap Tracker | `docs/roadmap.md` | Marked only Milestone 5 Complete and linked test/source evidence with deferred scope notes. |
| Milestone Planner | `docs/milestones/05-controller-input-and-io-ports.md` | Updated summary to match verified completion and retain scope limits. |
| Orchestrator | `docs/process/milestones/05-controller-input-and-io-ports.md` | Recorded agent sequence, artifacts, tests, and scope boundaries. |

## Validation

- `go test ./internal/input ./internal/emulator ./internal/bus ./internal/cpu/z80`: passed.
- `go test -count=1 ./...`: passed.
- `go vet ./...`: passed.
- Synthetic data and direct logical controller states were used; no commercial ROM, frontend, host input, or audio device was required.

## Scope boundaries

- Standard two-button controllers and `$3F` TR/TH behavior are covered for the selected SMS II profile. Reads use the documented active-low mapping and mirrored addresses.
- Machine routing is by both address and direction and preserves VDP `$80-$BF` behavior. Unimplemented accesses use deterministic `$FF` reads/ignored writes.
- PSG behavior, Pause/NMI, reset-button variants, lightgun/V/H counter latching, optional peripherals, `$3E` memory gating, electrical contention, host key mapping, and sub-instruction timing remain deferred.