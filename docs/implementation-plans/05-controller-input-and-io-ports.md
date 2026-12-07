# Implementation Plan: Milestone 5 Controller Input and I/O Ports

## Repository Context and Hardware Decision References

Milestone 5 targets the SMS II / NTSC baseline and depends on the existing CPU I/O boundary, ROM-backed machine lifecycle, and mirrored VDP routing. The authoritative scope is [hardware decision 05](../hardware-decisions/05-controller-input-and-io-ports.md) and [milestone 05](../milestones/05-controller-input-and-io-ports.md); this plan does not change either record or the roadmap.

`internal/input/controller.go` already defines `Port`, `Buttons`, `ControllerState`, and `ControllerSink`, but has no emulated state or port behavior. `internal/emulator/machine.go` currently owns the VDP and installs a VDP-only `z80.IO` handler in `bus.System`. The bus already returns `$FF` for absent handlers, and CPU port reads/writes are independent 8-bit transactions. Existing VDP tests exercise mirrored `$80-$BF` data/control/status access.

Implement the input component as host-independent emulated state. Start both controllers released and `$3F` at `$FF`. Construct `$DC/$DD` from high bits and clear only the active-low signal bits for held buttons. Keep `$DD` bits 4/5 high. Resolve TR from Button2 when its direction bit is input, otherwise from its output latch; resolve TH high when input and from its output latch when output. Keep controller state independent from `$3F` state. Decode `$C0-$FF` reads and odd `$01-$3F` writes inside the input component, returning `$FF` or ignoring other accesses.

At the machine boundary, replace the VDP-only handler with a dispatcher that gives `$80-$BF` reads and writes to the existing VDP router and delegates other transactions to the filtered input component. This preserves the VDP protocol and makes ownership direction-aware: low odd-port reads, `$40-$7F` writes, `$7E/$7F` reads, and `$3E` accesses remain deterministic unhandled operations. `Machine` will implement `input.ControllerSink` and reset the input component alongside existing machine devices.

## Ordered Implementation Sequence

1. **Add stateful controller/system-port behavior in `internal/input`.** Add a small port-state type implementing `ControllerSink`, `Reset`, and byte-port reads/writes. Hold two independent logical states and the `$3F` latch. Implement active-low bit composition, exact port mirrors, TR/TH direction and latch resolution, fixed SMS II `$DD` bits, `$FF` read fallback, ignored unimplemented writes, and safe handling of invalid logical port values.
2. **Add focused package tests in `internal/input`.** Verify default/reset state, all six buttons on both controllers, exact bits and polarity, combinations, state independence, all read/write mirrors, `$3F` write-only fallback, all direction/output fields, TR/TH input and output behavior, and independence between button state and control writes.
3. **Compose machine I/O routing in `internal/emulator/machine.go`.** Add a machine-owned dispatcher retaining the current VDP access semantics for `$80-$BF`, and delegate all other address/direction pairs to the input port-state component, whose strict decode leaves unsupported accesses at deterministic defaults.
4. **Expose machine input and reset behavior.** Add `Machine.SetState(port, state)` to satisfy `input.ControllerSink`; initialize and reset the owned input component so both controllers release and `$3F` returns to `$FF`. Preserve existing VDP/device/CPU reset ordering and timing.
5. **Add synthetic machine integration tests in `internal/emulator`.** Test direct I/O boundary accesses and a generated CPU program with `IN`/`OUT`; assert controller state is visible on the next read, `$3F` mirror writes work, VDP aliases/protocol remain unchanged, unimplemented directions remain deterministic, and machine reset clears input/control state.
6. **Run required verification.** Run the focused input/emulator/bus/CPU test command, then `go test ./...`, then `go vet ./...`. Fix only in-scope failures and report each observed result.

## Unit/Integration Test Matrix and Verification Commands

| Area | Cases | Location |
| --- | --- | --- |
| Defaults and reset | Both controllers released; `$DC == $FF`, `$DD == $FF`; `$3F` internal latch reset to `$FF`; repeated reset after held input/control writes | `internal/input` tests and machine tests |
| Active-low mapping | Each of Up, Down, Left, Right, Button1, Button2 independently on Port1 and Port2; exact `$DC/$DD` bits; Port A Right gives `$F7`; representative cross-port combinations | `internal/input` tests |
| Mirrors and direction decode | Every even `$C0-$FE` read equals `$DC`; every odd `$C1-$FF` read equals `$DD`; every odd `$01-$3F` write updates `$3F`; `$3F` reads `$FF`; wrong-direction accesses do not mutate state | `internal/input` tests and machine tests |
| TR/TH | Input TR follows active-low Button2; output TR follows latch; input TH reads high; output TH bits 6/7 follow latches; `$DD` bits 4/5 stay high; control and logical states remain independent | `internal/input` tests |
| Machine I/O ownership | VDP read/write aliases and protocol unchanged; mirrored controller reads and `$3F` writes route; `$3E`, `$40-$7F` writes, `$7E/$7F` reads, and other unclaimed reads/writes stay deterministic | `internal/emulator` tests |
| CPU integration | Generated ROM executes port `IN`/`OUT`; logical input changes between steps appear at the next `IN`; reset and replay are deterministic | `internal/emulator` tests |

Run the requested gates in order:

```sh
go test ./internal/input ./internal/emulator ./internal/bus ./internal/cpu/z80
go test ./...
go vet ./...
```

## Acceptance Criteria

- The existing host-independent controller contract drives two independent logical controller states with the documented active-low `$DC/$DD` mapping.
- `$DC/$DD` mirrors and odd `$3F` write mirrors behave exactly as scoped; `$3F` reads return `$FF`.
- `$3F` starts/resets at `$FF`; direction bits independently control TR/TH input/output resolution, with input TH high, input TR from Button2, and output levels from the matching latch bits.
- `$DD` bits 4/5 remain high, and neither controller updates nor control writes mutate the other state domain.
- `Machine` implements `input.ControllerSink`; reset releases inputs and restores `$3F` while preserving existing device behavior.
- Machine routing preserves VDP `$80-$BF` behavior and routes accesses by both address and direction. Unsupported reads return `$FF`; unsupported writes are ignored.
- Synthetic tests verify package mappings/mirrors/controls and machine routing/reset/CPU observation without frontend, host hardware, or commercial ROMs.
- No Pause/NMI, reset-button, lightgun/VH, PSG, `$3E` gating, electrical contention, host types, or finer-than-instruction timing is implemented or claimed. The roadmap remains unchanged.

## Open Questions and Risks

- No scope or hardware decision is unresolved in the referenced records.
- Bit-order and active-low mistakes are mitigated by asserting each logical button independently on both connectors.
- A broad range-based router could steal accesses from VDP or deferred PSG/counter directions; the dispatcher and tests must decode by transaction direction as well as address.
- Direction bits and output latch bits must remain independent from logical button state, especially where TR shares the Button2 read bit.
- Reset must clear the input component without changing the existing VDP reset, CPU reset, device order, or instruction-step timing.
- `$FF` for unsupported reads is the selected deterministic emulator policy, not a general electrical open-bus claim.