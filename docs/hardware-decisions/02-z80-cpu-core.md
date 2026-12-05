# Milestone 2: Z80 CPU Core

**Status:** The approved Milestone 2 scope is implemented. The [Roadmap Tracker](../roadmap.md) records Milestone 2 as **Complete**.
**Scope:** CPU execution for the approved North American NTSC SMS II profile. See the [milestone plan](../milestones/02-z80-cpu-core.md) and [implementation plan](../implementation-plans/02-z80-cpu-core.md).

## Decision Summary

The approved scope is a deterministic, instruction-stepped Z80-compatible core for the SMS II / NTSC profile. It covers documented Z80 instructions and their base, CB, ED, DD/FD, and indexed-CB prefix forms, with commonly relied-on NMOS Z80 undocumented behavior bounded as described below. Instruction T-states convert to the approved machine tick domain at three ticks per T-state. This is not bus-cycle timing, and it makes no transistor-level or clone-compatibility claim.

Model the SMS-relevant maskable interrupt as an externally supplied, active-low Z80 `/INT` request. Implement IM 0, IM 1, and IM 2 in the CPU; the SMS VDP is the standard machine interrupt source, and IM 1 is the usual SMS handler path at `$0038`. Keep the IM 0 acknowledge byte explicit at the boundary. For deterministic default behavior, use `$FF` when no acknowledge source is supplied, while treating that value as emulator policy rather than a verified SMS II electrical fact.

No additional scope approval is needed to proceed with these bounded defaults.

## Sourced Z80 and SMS Facts

These describe the processor and target hardware, not implementation status or project policy:

- The SMS CPU is Z80-compatible. For the selected NTSC profile, the system/CPU clock is approximately 3.579545 MHz; the approved machine tick rate is 10.738635 MHz. The resulting integer relation is three machine ticks per Z80 T-state. The small distinction between the nominal NTSC color-derived frequency and measured/rounded oscillator values does not change this approved integer timebase.
- The Z80 instruction set uses the base opcode map and CB, ED, DD, and FD prefixes. CB and ED select instruction groups; DD and FD substitute IX/IY behavior where defined, and DD/FD-CB sequences provide indexed bit operations. The Z80 has main and alternate register sets, IX/IY, I/R, and the maskable interrupt modes IM 0/1/2.
- Z80 `/INT` is active-low and level-sensitive. IM 0 executes an instruction supplied during interrupt acknowledge; IM 1 vectors to `$0038`; IM 2 obtains a handler address from a table selected by I and the acknowledge data byte. `EI` delays acceptance of maskable interrupts until after the following instruction. HALT suspends normal instruction execution until an acceptable interrupt is serviced.
- Z80 reset establishes PC `$0000`, clears the interrupt-enable flip-flops, and selects IM 0. General-purpose register contents are not a portable power-on value and must not be presented as a universal hardware reset guarantee.
- The SMS VDP can request interrupts for frame/vblank and line-counter conditions. VDP enables and pending status control its IRQ output; reading the VDP control/status port clears the relevant pending status. This is a VDP/machine responsibility, not CPU instruction behavior.
- Standard Sega 8-bit hardware commonly uses IM 1 and the `$0038` vector for maskable interrupts. SMS has no standard NMI source in the selected profile. The Z80's `/NMI` behavior is therefore not needed as a wired SMS II signal for this milestone.
- If no device supplies the IM 0/IM 2 acknowledge byte, the Z80 sees a value determined by the electrical data bus. Depending on bus pulls, an undriven bus can read as `$FF` or `$00`; the actual SMS II acknowledge value is not established by the references reviewed here.

## Project Decisions

### CPU and time boundary

- Treat the CPU as a Z80-compatible core at the approved NTSC clock relation. Do not distinguish a speed-grade suffix or clone revision in the API unless later evidence demonstrates an SMS II instruction-semantic difference.
- Retain the separate `z80.Memory` and `z80.IO` boundaries in [the CPU bus contracts](../../internal/cpu/z80/bus.go). Memory transactions use 16-bit addresses; I/O instructions use the existing 8-bit port API. The CPU does not own address decoding, VDP interrupt generation, or machine time.
- Each instruction/interrupt/HALT step reports or accounts for its exact Z80 T-state count. Convert each T-state to three machine ticks without floating point or fractional accumulators. Conditional branches and repeat instructions must report the correct taken/repeating and not-taken/completed totals.
- Apply instruction memory and I/O side effects in the instruction's semantic order, but do not timestamp individual bus accesses within an instruction. Milestone 3 may later schedule device work at CPU timing boundaries without changing this unit or the CPU's T-state totals.

### Instruction and prefix coverage

Implement every documented Z80 instruction, including:

- The complete unprefixed base set, including conditional and stack operations, exchanges, block transfer/search/I/O, interrupt control, and I/O instructions.
- All CB operations: rotate/shift, BIT, RES, and SET for registers and `(HL)`.
- All documented ED operations, including 16-bit arithmetic/transfers, `IN`/`OUT (C)`, block operations, `IM`, `RETN`, and `RETI`.
- IX and IY forms selected by DD/FD, including signed displacements, indexed loads/stores, arithmetic, stack, exchange, and indirect jump forms.
- DDCB/FDCB indexed rotate/shift/bit operations, including memory writeback and register copies where the opcode form specifies them.
- Correct prefix consumption and timing, including prefixes that do not alter the following instruction, DD/FD selection, and ED behavior after an index prefix. Treat repeated prefixes deterministically according to the common NMOS Z80 decode behavior.

Also include common NMOS Z80 undocumented behavior likely to be visible to software and useful in CPU validation: IXH/IXL and IYH/IYL register forms, SLL (also called SLA-with-set-bit) in CB and indexed-CB groups, and the documented-by-observation behavior of F bits 3 and 5. For remaining undefined encodings, use deterministic common NMOS behavior rather than returning an execution error; document and test the chosen encoding/timing behavior. This is not a promise to reproduce every undocumented silicon or clone quirk.

### Flags and hidden state

- Implement S, Z, H, P/V, N, and C according to each instruction's Z80 semantics, including the distinction between parity and signed overflow.
- Preserve the commonly observed NMOS behavior for the two undocumented flag bits 3 and 5, including instruction-specific result/operand/address sources where the behavior is established by the selected compatibility references and test vectors. Add internal hidden state only where needed to reproduce those established outcomes; do not claim broad hidden-state or silicon-level accuracy.
- Include the common NMOS `LD A,I` and `LD A,R` interrupt interaction: when an enabled `/INT` is accepted at the instruction boundary immediately following either instruction, P/V is reset rather than retaining the IFF2-derived value. This bounded behavior is in scope; it does not imply sub-instruction interrupt sampling. Verify with separate `LD A,I` and `LD A,R` sequences that set IFF2, enable interrupts, and assert `/INT` for the immediately following boundary; assert accepted interrupt entry and P/V clear. Control cases with no accepted interrupt must retain the instruction's normal IFF2-derived P/V result.
- For non-indexed `BIT n,(HL)`, silicon-observed F3/F5 come from the high byte of hidden MEMPTR/WZ state, whose value depends on prior operations. The current core's operand-bit source is a deterministic approximation, not the NMOS source. Keep that approximation as Milestone 2 policy and test it explicitly; defer MEMPTR/WZ tracking and do not claim silicon-accurate F3/F5 for this case. This exception is limited to non-indexed `(HL)` BIT.
- Keep indexed `BIT n,(IX/IY+d)` separate: within the selected common-NMOS behavior, F3/F5 come from the high byte of the effective indexed address. This address-high rule remains in scope and does not establish a general MEMPTR/WZ model.
- Do not normalize F to only the six named flags. Tests must compare all eight bits for instructions whose results are specified by the chosen policy.

### Reset state

Use the hardware-defined reset effects for PC `$0000`, IFF1/IFF2 disabled, and IM 0. For deterministic tests and repeatable machine startup, initialize all other visible CPU registers (main and alternate sets, IX/IY, SP, I, and R), internal prefix/HALT/EI-delay state, and any implementation-only state to zero/clear on the project `Reset` operation. This deterministic initialization is an emulator contract, not a claim that physical SMS II RAM/register power-on contents are zero. Reset instruction-cycle accounting to zero as well.

### Interrupt modes and HALT

- Expose a maskable interrupt request as a logical asserted/deasserted input corresponding to the Z80 `/INT` pin. Sample it at instruction boundaries. The CPU does not synthesize a VDP interrupt; the machine/device layer will connect the VDP's pending/enabled IRQ state in a later milestone.
- Implement IM 0 by executing the supplied acknowledge opcode, IM 1 by pushing the post-instruction PC and setting PC to `$0038`, and IM 2 by reading the little-endian handler address at `(I << 8) | acknowledgeByte`, then pushing the post-instruction PC. Interrupt entry updates IFF state and consumes the correct T-states.
- Keep the acknowledge byte a distinct, replaceable input to interrupt acceptance. Use `$FF` as the deterministic default policy for this profile because it produces the common `RST $38` IM 0 path; tests must be able to supply other bytes. Do not derive it from unmapped I/O behavior or claim that `$FF` has been measured on every SMS II board.
- Implement DI immediately, EI's one-instruction acceptance delay, and level-sensitive re-acceptance while `/INT` remains asserted and interrupts are enabled. HALT consumes repeated 4-T-state halt cycles without executing subsequent program opcodes. An accepted interrupt releases HALT and services the saved next-instruction PC; a masked request is not serviced and does not make normal program execution resume.
- Do not wire NMI into the SMS II machine profile. `RETN` remains part of the documented opcode implementation; NMI signal generation and NMI acceptance tests are outside this SMS milestone boundary.

### Timing fidelity boundary

Instruction-level timing is required by Milestone 2 because the roadmap explicitly requires cycle counts and the approved machine uses an integer CPU tick relationship. Bus-cycle-accurate timing is not required: do not promise per-memory-read/write T-state offsets, interrupt sampling at arbitrary sub-instruction points, wait states, bus contention, refresh-bus electrical behavior, or exact interaction with a concurrently advancing VDP. Preserve instruction T-state totals and deterministic transaction order so later machine scheduling has a sound foundation.

## Deterministic Synthetic Test Plan

Use an in-memory fake implementing the existing memory and I/O contracts plus a controllable interrupt input/acknowledge byte. Keep tests independent of commercial ROMs and host devices. Tests should include:

- **Reset and state:** verify PC/IFF/IM hardware-defined reset effects and the project zero-initialization policy for all other registers; reset twice and prove identical state and zero cycle accounting.
- **Instruction coverage:** execute synthetic one- or few-instruction programs for every documented opcode family and prefix group. Exercise all prefix interactions, IX/IY signed displacement boundaries, PC/SP/address wrapping, little-endian word accesses, and indexed-CB memory/register result behavior. Assert exact state, memory/I/O effects, next PC, and T-state totals.
- **Flags:** use boundary input values for arithmetic, compare, DAA, rotates/shifts, BIT, 16-bit arithmetic, and block operations. Exhaust 8-bit operand pairs and carry-in for core add/subtract flag helpers where practical; verify P/V parity-versus-overflow cases and F bits 3/5 source rules explicitly. For `LD A,I` and `LD A,R`, test both the immediate accepted-`/INT` case (P/V reset) and a control without accepted interrupt (P/V from IFF2). For non-indexed `BIT n,(HL)`, assert the declared operand-bit approximation; separately assert indexed BIT F3/F5 from effective-address high byte.
- **Timing:** check canonical T-state totals and machine-tick conversion for each instruction class, taken/not-taken branches and calls/returns, prefixed/indexed operations, block-repeat iterations, interrupt entry, and repeated HALT steps. Verify `ticks == 3 * tStates` without rounding.
- **Interrupts:** test IM 0 with multiple supplied acknowledge opcodes, IM 1 vectoring to `$0038`, IM 2 table lookup including address wrap, stack byte order, IFF clearing, a held level request, DI/EI plus the one-instruction delay, and interrupt acceptance at the next permitted instruction boundary.
- **HALT:** verify the HALT instruction advances PC once, normal instructions do not execute while halted, halt steps consume the selected repeated-cycle count, a masked request is not serviced, and an enabled request wakes the CPU with the correct return PC.
- **Bus separation:** exercise `IN` and `OUT` through the I/O fake only, and memory instructions through the memory fake only. Assert the existing 8-bit port contract is used and that CPU core tests make no assumptions about device decode or sub-instruction access timestamps.

Where a trusted, redistributable Z80 test-vector set is later adopted, it can supplement these tests; it must not replace the synthetic tests or silently expand the compatibility claim.

## Consequences and Open Points

- This scope is useful without a further approval choice: it covers normal SMS execution, standard VDP-driven IM 1 interrupts, and the Z80's complete documented instruction behavior while preserving deterministic T-state accounting.
- The NMOS interrupt interaction after `LD A,I`/`LD A,R` and the indexed BIT address-high rule are bounded undocumented behaviors selected for compatibility. The non-indexed `BIT n,(HL)` operand-bit approximation intentionally differs from the observed hidden-MEMPTR/WZ source; exact prior-operation-dependent behavior remains deferred and must not be presented as verified silicon behavior.
- The explicit `$FF` IM 0 acknowledge default is only a project default. The precise SMS II data-bus value during interrupt acknowledge remains an evidence gap; keep the source injectable so later board-specific evidence can revise the policy without changing instruction execution.
- The current 8-bit I/O boundary intentionally does not model every higher address-bus detail of Z80 I/O cycles. SMS device aliasing/decode belongs to the system bus and device milestones.
- Instruction-at-once execution cannot provide pixel-accurate CPU/VDP races or bus-cycle timing. Those are outside this milestone and must not be inferred from correct aggregate T-state totals.
- The [milestone plan](../milestones/02-z80-cpu-core.md) and [implementation plan](../implementation-plans/02-z80-cpu-core.md) document the approved scope and verification work; the [Roadmap Tracker](../roadmap.md) records Milestone 2 as **Complete**.

## References

### Hardware and CPU references

- [Zilog Z80 CPU User Manual, UM0080](https://www.zilog.com/docs/z80/um0080.pdf) — manufacturer instruction, reset, interrupt, and timing reference. The original Zilog URL currently redirects following the company acquisition; the document identifier is retained for citation.
- [Sean Young, The Undocumented Z80 Documented](https://www.z80.info/zip/z80-documented.pdf) — technical reference for observed undocumented NMOS behavior, including `LD A,I`/`LD A,R` interrupt interaction and BIT flag sources. These observations are not a guarantee across all Z80 revisions or clones.
- [SMS Power: Clock Rate](https://www.smspower.org/Development/ClockRate) — NTSC/PAL system clock derivation and relation to the master clock.
- [SMS Power: Z80 Instruction Set](https://www.smspower.org/Development/InstructionSet) — instruction encodings, prefix forms, representative T-state counts, and flags summary. Community technical reference; useful for SMS programming, not a manufacturer specification.
- [SMS Power: Flags](https://www.smspower.org/Development/Flags) — flag meanings, including bits 3 and 5.
- [SMS Power: Interrupt Mechanism](https://www.smspower.org/Development/InterruptMechanism) — `/INT` and `/NMI`, IM 0/1/2 behavior, interrupt acknowledge data, and handler conventions.
- [SMS Power: Interrupt Vectors](https://www.smspower.org/Development/InterruptVectors) — common Sega 8-bit IM 1 vector usage at `$0038` and vector locations.
- [Sega Master System VDP documentation by Charles MacDonald](https://www.smspower.org/uploads/Development/msvdp-20021112.txt) — reverse-engineered VDP interrupt enables, pending status, and control-port clearing; not an official Sega specification.

### Project references reviewed

- [Roadmap](../roadmap.md) — Milestone 2 requirements, dependencies, and status policy.
- [Architecture](../architecture.md) — approved NTSC integer tick domain and subsystem responsibilities.
- [Milestone 0 hardware decision](00-hardware-scope-and-core-interfaces.md) — approved SMS II profile and clock relationship.
- [Milestone 1 hardware decision](01-cartridge-memory-system-bus.md) — separate memory/I/O boundary and deterministic bus policy.
- [CPU memory and I/O contracts](../../internal/cpu/z80/bus.go) — 16-bit memory and 8-bit port interfaces used by the CPU core.