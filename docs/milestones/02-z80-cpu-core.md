# Milestone 2: Z80 CPU Core

**Status:** Complete, as recorded by the authoritative [roadmap](../roadmap.md).
**Hardware decision record:** [Z80 CPU core decisions](../hardware-decisions/02-z80-cpu-core.md)
**Implementation plan:** [Milestone 2 implementation plan](../implementation-plans/02-z80-cpu-core.md)
**CPU test evidence:** [base opcode oracles](../../internal/cpu/z80/cpu_test.go#L820) and [upper base opcodes](../../internal/cpu/z80/cpu_test.go#L1212), [ED map oracle](../../internal/cpu/z80/cpu_test.go#L2047), [CB oracle](../../internal/cpu/z80/cpu_test.go#L2402), [indexed-CB oracle](../../internal/cpu/z80/cpu_test.go#L2455), [ordinary DD/FD suffix oracle](../../internal/cpu/z80/cpu_test.go#L2898) and [indexed substitutions](../../internal/cpu/z80/cpu_test.go#L2998)
**Boundary:** This record summarizes the approved SMS II / NTSC CPU scope and its verified implementation. It does not broaden the hardware profile or claim compatibility beyond the declared limits.

## Completion summary

Milestone 2 is complete. Independent semantic and timing oracles cover every base opcode byte (`0x00-0xFF`), all 256 opcodes in each CB, DDCB, and FDCB map, every ED subopcode, and ordinary DD/FD prefix-plus-suffix pairs. The ordinary DD/FD matrix checks substitutions, ignored prefixes, CB and ED dispatch, and repeated-prefix handling. Tests also cover conditional and block-repeat paths, CPU state and flags, ordered memory/I/O transactions, interrupts, HALT, and exact T-state/tick accounting. The roadmap records uncached `go test -count=1 ./...` and `go vet ./...` as passing.

## Purpose

Implement a deterministic, instruction-stepped Z80-compatible CPU core for the approved SMS II / NTSC profile. The core must execute the complete documented instruction set within the compatibility boundary below, expose exact instruction T-state totals, and remain independently testable with synthetic memory, I/O, interrupt, and acknowledge inputs.

## Scope

- Define CPU state and an execution API in `internal/cpu/z80` that uses the existing 16-bit `Memory` and 8-bit `IO` contracts and accepts interrupt/acknowledge inputs without depending on the machine, bus implementation, devices, or frontend.
- Implement the complete documented base opcode set and the CB, ED, DD, and FD prefix groups, including DD/FD-CB indexed forms, documented prefix interactions, and common NMOS behavior bounded by the hardware decision.
- Implement S, Z, H, P/V, N, and C semantics, including parity versus signed overflow, and preserve the selected instruction-specific behavior of F bits 3 and 5. Include the `LD A,I`/`LD A,R` immediate accepted-`/INT` P/V reset, the deterministic operand-bit approximation for non-indexed `BIT n,(HL)`, and effective-address-high-byte X/Y behavior for indexed BIT. Include IXH/IXL, IYH/IYL, and SLL as specified in the decision record.
- Implement deterministic project reset initialization, DI/EI behavior, IM 0/1/2 maskable interrupt handling, and HALT behavior. Model `/INT` as a logical asserted/deasserted input and keep the IM 0 acknowledge byte injectable with `$FF` as the default policy.
- Account for exact T-states for each instruction, interrupt entry, and HALT step, including conditional and block-repeat paths. Map one T-state to exactly three machine ticks with integer arithmetic; the CPU does not own or advance the machine timeline.
- Apply memory and I/O side effects in semantic instruction order, preserving the separate memory and port boundaries.

## Exclusions

- Per-T-state or per-bus-cycle scheduling, timestamped accesses, wait states, bus contention, refresh-bus electrical behavior, or arbitrary sub-instruction interrupt sampling.
- CPU/VDP race accuracy or coordination with concurrently advancing devices. Machine wiring and shared scheduling belong to Milestone 3.
- NMI signal wiring or acceptance tests for the selected SMS II profile. `RETN` instruction behavior remains in scope.
- VDP-generated interrupt logic, interrupt enable/status behavior, device decoding, and peripheral implementations.
- Transistor-level compatibility, all undocumented silicon/clone quirks, or undefined-opcode errors. Undefined encodings must instead follow a deterministic documented common-NMOS policy.
- MEMPTR/WZ tracking or silicon-accurate F3/F5 behavior for non-indexed `BIT n,(HL)`. The selected operand-bit source is a deterministic project approximation; indexed BIT's effective-address-high-byte X/Y behavior remains in scope.
- Commercial ROM requirements. Synthetic tests are mandatory; trusted redistributable test vectors may supplement them when licensing permits.

## Dependencies

- Depends on Milestone 0 for the SMS II / NTSC profile, package ownership, host-independent boundaries, and the canonical 10.738635 MHz integer machine-tick domain (three machine ticks per Z80 T-state).
- Depends on Milestone 1 for the implemented memory bus and the existing separate `z80.Memory` and `z80.IO` contracts. CPU tests should use fakes where isolation is useful and must not combine memory and port transactions.
- Does not depend on Milestone 3 machine composition or any VDP, PSG, controller, or frontend implementation. Interrupt requests and IM 0 acknowledge data are supplied at the CPU boundary until later machine wiring.

## Implemented scope

1. **Defined CPU state, execution boundary, and reset.** The CPU exposes main and alternate registers, IX/IY, I/R, interrupt flip-flops and mode, HALT/prefix/EI-delay state, and an execution/result API over injected `Memory` and `IO`. Maskable interrupt request and acknowledge input are explicit. Reset sets PC to `$0000`, clears IFF1/IFF2, selects IM 0, initializes other state by project policy, and resets cycle accounting.

   **Deliverable:** A testable CPU shell with documented state and reset semantics; no machine or frontend dependency.

   **Tests:** Reset twice and compare all CPU state; verify PC/IFF/IM and zero initialization, cleared transient state, zero accounting, and default/injected interrupt acknowledge inputs.

2. **Implemented flags and shared arithmetic/bit primitives.** CPU-local operations cover 8- and 16-bit arithmetic, logical operations, compare, DAA, rotates/shifts, BIT/RES/SET, parity, and condition evaluation. Flag behavior distinguishes parity from overflow and follows the selected sources for F bits 3 and 5.

   **Deliverable:** CPU-local flag/ALU operations used consistently by opcode execution.

   **Tests:** Boundary vectors for arithmetic, compare, DAA, rotate/shift, BIT, 16-bit arithmetic, and block operations; exhaust 8-bit operand pairs and carry-in for core add/subtract helpers where practical; explicitly assert parity/overflow and selected F bits 3/5 rules. Assert the operand-bit approximation for non-indexed `BIT n,(HL)` without treating it as silicon-accurate MEMPTR/WZ behavior, and assert indexed BIT X/Y from the effective address high byte.

3. **Implemented the complete base and CB opcode groups.** The core decodes every documented unprefixed opcode, including conditional control flow, stack operations, exchanges, I/O, block transfer/search/I/O, and interrupt control. CB rotate/shift, BIT, RES, and SET operations cover registers and `(HL)`, including SLL. Undefined encodings and ignored prefixes follow deterministic common-NMOS handling.

   **Deliverable:** Base and CB execution with correct next-PC, register/memory/I/O effects, flags, and per-path T-state totals.

   **Tests:** Synthetic instruction programs exercise documented operation families and decode classes, taken/not-taken branches and calls/returns, stack byte order, wrapping, `(HL)` side effects, I/O isolation, flag edge cases, and canonical instruction timings. Independent semantic and timing oracles cover every base opcode byte `0x00-0xFF`, including conditional paths, state and flags, ordered bus transactions, and exact timing. CB, DDCB, and FDCB each have independent full-map matrices; ED subopcodes and prefix dispatch are also covered.

4. **Implemented ED and DD/FD opcode groups, including indexed-CB.** ED covers documented 16-bit transfers/arithmetic, `IN`/`OUT (C)`, block operations, IM selection, RETN, and RETI. DD/FD covers defined IX/IY substitutions, IXH/IXL and IYH/IYL forms, signed displacements, indexed loads/stores and arithmetic, stack/exchange/jump forms, and DDCB/FDCB operations with memory writeback and specified register copies. Prefix timing and interactions, including repeated prefixes and ED after DD/FD, follow the selected common-NMOS policy.

   **Deliverable:** Complete documented ED, DD, FD, DDCB, and FDCB coverage within the declared compatibility boundary.

   **Tests:** Synthetic coverage verifies documented prefix families and interactions, IX/IY displacement boundaries, indexed-CB writeback/copies, prefix consumption, address wrapping, and exact timing. Independent semantic-oracle tests cover all 256 CB, DDCB, and FDCB opcodes and every ED subopcode. Ordinary DD/FD prefix-plus-suffix pairs cover substitutions, ignored prefixes, CB/ED dispatch, and repeated-prefix handling. Undefined encodings follow the selected deterministic policy.

5. **Implemented interrupts, EI delay, HALT, and reset interaction.** Active-low `/INT` is sampled at permitted instruction boundaries. IM 0 executes the supplied acknowledge opcode, IM 1 pushes the post-instruction PC and vectors to `$0038`, and IM 2 reads the little-endian handler pointer from `(I << 8) | acknowledgeByte` before pushing the return PC. IFF state, EI's one-instruction delay, level-sensitive re-acceptance, and repeated 4-T-state HALT steps are covered.

   **Deliverable:** Deterministic maskable-interrupt and HALT transitions with exact entry/step timing; no VDP or NMI wiring.

   **Tests:** IM 0 with multiple supplied opcodes and the `$FF` default; IM 1 vector and IM 2 table/address wrap; stack order and IFF state; held requests; DI/EI delay; for both `LD A,I` and `LD A,R`, assert P/V resets when `/INT` is accepted at the immediately following instruction boundary, and assert the normal IFF2-derived P/V result when no interrupt is accepted; HALT PC advance, repeated cycles, masked request behavior, wakeup, and correct return PC.

6. **Audited timing and conversion across execution paths.** Instructions, accepted interrupts, and HALT steps report exact Z80 T-states, including conditional taken/not-taken and block-repeat/completed cases. Machine time remains outside the CPU; conversion is exactly `machineTicks = tStates * 3` using integer arithmetic.

   **Deliverable:** A complete timing table or equivalent source-level mapping for supported execution paths, plus a single clear integer conversion boundary suitable for later machine scheduling.

   **Tests:** Independent base `0x00-0xFF`, CB/DDCB/FDCB, and ED semantic oracles assert exact timing, including conditional and block-repeat paths. Prefix, interrupt, HALT, and ignored-prefix paths are covered; machine ticks equal exactly three times the reported T-states.

7. **Completed synthetic coverage and documented the compatibility boundary.** Tests cover the documented opcode space, state effects, bus separation, timing, reset, interrupts, and HALT without commercial ROMs. The compatibility boundary records deterministic undefined-encoding policy, bounded `LD A,I`/`LD A,R` interrupt behavior, the non-indexed BIT approximation and its MEMPTR/WZ limitation, and indexed BIT's address-high rule.

   **Deliverable:** Focused CPU tests and documented evidence that maps directly to this milestone's exit criteria.

   **Tests:** Independent semantic and timing oracles cover the declared instruction scope, including path-dependent behavior, full base `0x00-0xFF`, CB/DDCB/FDCB, ED, and prefix dispatch. Synthetic tests require no host devices or commercial ROMs. The roadmap records uncached `go test -count=1 ./...` and `go vet ./...` as passing.

## Risks and boundaries

- Prefix-heavy decoding can silently omit instructions or charge the wrong number of T-states. The independent full-map matrices and DD/FD prefix-dispatch tests cited above verify the declared opcode coverage and interactions.
- Flag bugs often appear only at arithmetic boundaries or in F bits 3/5. Keep flag logic centralized and assert complete F bytes for selected vectors rather than checking only the six named flags. Treat non-indexed `BIT n,(HL)`'s operand-bit source as the explicit deterministic approximation: prior-operation-dependent MEMPTR/WZ fidelity is out of scope, and milestone completion must not claim silicon-accurate flags for this form. Keep indexed BIT's effective-address-high-byte X/Y behavior separately tested in scope.
- The `LD A,I`/`LD A,R` P/V anomaly applies only when an enabled `/INT` is accepted at the immediately following instruction boundary. Test both instructions and non-accepted-interrupt controls; this does not add sub-instruction interrupt sampling.
- EI delay, HALT release, and level-sensitive interrupts interact at instruction boundaries. Test sequences, not only isolated state changes, and keep the acknowledge byte distinct from I/O behavior.
- Instruction-at-once execution cannot establish bus-cycle timing or CPU/VDP race behavior. Preserve deterministic transaction order and aggregate timing without implying sub-instruction accuracy.
- Exact T-state totals can be undermined by duplicated or floating-point clock conversion. Keep CPU accounting in T-states and test the approved integer factor of three separately from machine scheduling.
- Common NMOS undocumented behavior is bounded to the decision record. Document and test the selected policy without claiming clone-wide or transistor-level accuracy.

## Acceptance criteria

- CPU state and deterministic reset behavior are implemented behind the testable memory/I/O boundary.
- Every documented base, CB, ED, DD/FD, and indexed-CB instruction form in the approved scope executes with correct state, flags, and deterministic undefined-encoding behavior.
- Exact instruction, interrupt, and HALT T-state totals are covered, and the approved three machine ticks per T-state conversion is exact.
- Independent semantic and timing oracles cover every base opcode byte `0x00-0xFF`, all CB/DDCB/FDCB opcodes, every ED subopcode, and ordinary DD/FD prefix-plus-suffix pairs, including conditional and path-dependent behavior.
- IM 0/1/2, acknowledge injection/default, `/INT` acceptance, DI/EI delay, HALT, reset, and documented CPU-specific behavior have focused synthetic tests, including P/V reset on immediate accepted interrupt after both `LD A,I` and `LD A,R` and controls without acceptance.
- Tests establish the chosen operand-bit approximation for non-indexed `BIT n,(HL)` and the effective-address-high-byte X/Y behavior for indexed BIT. As bounded by the hardware decision, completion does not claim silicon-accurate non-indexed BIT flags or MEMPTR/WZ fidelity; MEMPTR/WZ tracking remains out of scope.
- The roadmap records uncached `go test -count=1 ./...` and `go vet ./...` as passing; the synthetic CPU tests require no commercial ROM or host device.
- The implementation remains instruction-stepped and does not provide bus-cycle scheduling or device-race accuracy. MEMPTR/WZ tracking and silicon-accurate F3/F5 flags for ordinary non-indexed `BIT n,(HL)` remain deferred; that form uses the documented operand-bit approximation. These limitations are within the approved scope and do not block completion.