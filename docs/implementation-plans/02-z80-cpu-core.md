# Implementation Plan: Milestone 2 Z80 CPU Core

## Repository context and hardware decision references

The Roadmap Tracker records Milestone 2 complete, supported by independent semantic and timing oracle coverage for every base opcode (`0x00-0xFF`), all CB/DDCB/FDCB opcodes, every ED subopcode, and ordinary DD/FD prefix+suffix maps. It also records successful uncached `go test -count=1 ./...` and `go vet ./...` runs. The CPU behavior remains bounded by the clarified NMOS `LD A,I`/`LD A,R` interrupt interaction and the approved BIT flag-source policies. This plan follows [the Z80 hardware decision record](../hardware-decisions/02-z80-cpu-core.md), [the Milestone 2 scope and acceptance criteria](../milestones/02-z80-cpu-core.md), and the existing [CPU bus contracts](../../internal/cpu/z80/bus.go); this summary does not broaden those policies. Timing remains instruction-level, not bus-cycle timing. Non-indexed `BIT n,(HL)` uses the deterministic operand-derived F3/F5 approximation, not MEMPTR/WZ-accurate flags; indexed BIT derives F3/F5 from the effective-address high byte. The roadmap, hardware decision, milestone plan, architecture, and process records are outside this plan's edit scope.

Keep the change within `internal/cpu/z80` and this implementation plan. `/INT` is sampled at instruction boundaries in `CPU.step`; an interrupt accepted at the boundary immediately after `LD A,I` or `LD A,R` clears P/V. If no interrupt is accepted at that immediate boundary, the special condition expires and the instruction's normal IFF2-derived P/V remains. Non-indexed `BIT n,(HL)` continues to derive F3/F5 from operand bits as the selected deterministic approximation. Indexed BIT continues to derive them from the effective address high byte. Do not add MEMPTR/WZ tracking or imply silicon-accurate non-indexed BIT flags.

For CB and DDCB/FDCB verification, expected values are computed in test-only code from opcode fields and seeded input state, not by calling production ALU, flag, or prefix helpers. The matrix pins operand results, full F bytes, memory writeback, indexed register copies, and instruction T-states.

## Base Opcode Verification Addendum: 0x00-0x3F

This addendum expands independent semantic and timing verification of the lower base-opcode region without changing the declared CPU scope. Work stays in `internal/cpu/z80/cpu_test.go` and this plan unless a new case demonstrates a production defect; any such fix must remain limited to `internal/cpu/z80`. Do not edit the roadmap, hardware decision, milestone, architecture, or process records.

### Ordered implementation sequence

1. Add test-only state snapshots and an oracle for the `x=0` base opcode fields. Derive pair/register selection, arithmetic, flag bits, signed relative targets, and expected timing from opcode fields and seeded inputs; do not call production decoders, ALU/flag helpers, pair accessors, or register accessors to calculate expectations.
2. Generate table-driven cases for every encoding from `0x00` through `0x3F`. Cover NOP, EX AF,AF', DJNZ, JR, JR cc, LD rr,nn, ADD HL,rr, indirect A loads/stores, 16-bit INC/DEC, 8-bit INC/DEC including `(HL)`, LD r,n including `(HL),n`, and all accumulator rotate/DAA/CPL/SCF/CCF operations. Run both taken and not-taken paths for DJNZ and each JR cc encoding.
3. Assert the complete affected/preserved main and alternate registers, full F byte, exact ordered memory reads and writes with addresses and values, PC, SP, HALT state, T-states, and machine ticks. Use signed positive/negative displacements and PC wrap; memory-address wrap for indirect loads/stores; 8/16-bit overflow, half-carry, and carry-preservation cases. For DAA, independently derive correction and flags from the pre-instruction A/F inputs.
4. If a case fails, retain it as a regression and make the smallest production correction in the owning base execution path. Run focused CPU tests after each source/test change, then run `go test ./...`.

### Independent semantic and timing matrix

Every opcode row is generated from the encoded `x/y/z/p/q` fields. Test setup uses distinct values for register pairs and memory, snapshots all visible main and alternate registers before execution, and records the exact ordered memory trace including opcode/immediate fetches. The expected formulas below are test-only and use integer arithmetic on seeded values, not production helpers.

| Opcode encoding | Independent expected state and flags | Memory behavior | PC/SP and timing |
| --- | --- | --- | --- |
| `0x00` NOP | All registers and F preserved. | Fetch opcode only. | PC +1; SP unchanged; 4 T-states. |
| `0x08` EX AF,AF' | Exchange A with A' and F with F'; all other registers preserved. | Fetch opcode only. | PC +1; SP unchanged; 4 T-states. |
| `0x10` DJNZ e | Decrement B modulo 256; branch using signed 8-bit e iff new B is nonzero; flags preserved. | Fetch opcode and displacement. | PC becomes sequential PC plus signed e when taken, otherwise sequential PC; SP unchanged; 13/8 T-states. Test both outcomes and 16-bit PC wrap. |
| `0x18` JR e | Add signed 8-bit e to sequential PC; all registers/F preserved. | Fetch opcode and displacement. | PC is relative target; SP unchanged; 12 T-states. Test positive/negative displacement and wrap. |
| `0x20-0x38`, `y=4..7` JR cc,e | Evaluate NZ/Z/NC/C/PO/PE/P/M from seeded F; preserve all registers/F. | Fetch opcode and displacement on either path. | Taken target or sequential PC; SP unchanged; 12/7 T-states. Exercise both paths for every condition code. |
| `0x01/11/21/31` LD rr,nn | Set BC/DE/HL/SP respectively to little-endian immediate; flags and unrelated state preserved. | Opcode and two immediate reads; no data write. | PC +3; SP is loaded only for `LD SP,nn`; 10 T-states. Include immediate fetch across `$FFFF`. |
| `0x09/19/29/39` ADD HL,rr | `HL := (HL + rr) mod 65536`; preserve S/Z/PV, set H from bit-11 carry, X/Y from result high byte, and C from bit-15 carry; clear N. | Fetch opcode only. | PC +1; SP unchanged; 11 T-states. Include 16-bit overflow and half-carry. |
| `0x02/12`, `0x0A/1A` indirect A through BC/DE | Store A or load A at the pre-instruction BC/DE address; all other registers and F preserved. | Fetch opcode plus one data write or one data read at the selected pair address. Include `$FFFF` address. | PC +1; SP unchanged; 7 T-states. |
| `0x22/2A` indirect HL through nn | Store/load little-endian HL at nn and nn+1, with 16-bit address wrap; flags and unrelated state preserved. | Fetch opcode and nn low/high; then two ordered writes or reads at nn, nn+1. | PC +3; SP unchanged; 16 T-states. |
| `0x32/3A` indirect A through nn | Store/load A at nn; flags and unrelated state preserved. | Fetch opcode and nn low/high; then one write or read at nn. | PC +3; SP unchanged; 13 T-states. |
| `0x03/13/23/33`, `0x0B/1B/2B/3B` INC/DEC rr | Increment/decrement BC/DE/HL/SP modulo 65536; all other registers and F preserved. | Fetch opcode only. | PC +1; SP changes only for its own pair encoding; 6 T-states. Include wrap at 16-bit boundaries. |
| `0x04-0x3C` with `z=4/5` INC/DEC r | Increment/decrement B/C/D/E/H/L/A modulo 256; preserve C; set S/Z/X/Y from result, H on nibble carry/borrow, PV on `7F->80` / `80->7F`, N only for DEC. | Fetch opcode only; `(HL)` variants read and then write exactly once at the original HL address. | PC +1; SP unchanged; 4 T-states for registers, 11 for `(HL)`. Include byte wrap and H/PV boundaries. |
| `0x06-0x3E` with `z=6` LD r,n | Load immediate into B/C/D/E/H/L/A; flags preserved. For `(HL),n`, store immediate without changing flags/registers. | Fetch opcode and immediate; `(HL),n` then writes once at pre-instruction HL. No data read. | PC +2; SP unchanged; 7 T-states for registers, 10 for `(HL),n`. |
| `0x07/0F/17/1F` RLCA/RRCA/RLA/RRA | Rotate A as encoded; preserve S/Z/PV, set X/Y from result, update C from shifted bit, clear H/N. Through-carry forms use initial C. | Fetch opcode only. | PC +1; SP unchanged; 4 T-states. Include carry-in preservation and carry-out. |
| `0x27` DAA | Apply independently computed add/subtract correction from pre-instruction A, H, N, and C; set S/Z/X/Y/parity from adjusted A, preserve N, derive H from bit-4 transition, and set resulting C per decimal correction. | Fetch opcode only. | PC +1; SP unchanged; 4 T-states. Cover add and subtract states, both correction nibbles, carry, and half-carry. |
| `0x2F` CPL | Complement A; preserve S/Z/PV/C; set H/N; X/Y from complemented A. | Fetch opcode only. | PC +1; SP unchanged; 4 T-states. |
| `0x37` SCF | Preserve S/Z/PV; set C, clear H/N; X/Y from A. | Fetch opcode only. | PC +1; SP unchanged; 4 T-states. |
| `0x3F` CCF | Preserve S/Z/PV; new C is old H when old C is set, otherwise set C; new H is old C; clear N; X/Y from A. | Fetch opcode only. | PC +1; SP unchanged; 4 T-states. Exercise both incoming carry states. |

For all cases, verify the expected read/write count, order, address, and value rather than only final memory. Branch tests use explicit condition-state pairs; INC/DEC and ADD HL profiles distinguish preserved flags from flags recomputed by the instruction. Register tests seed alternate registers and SP so accidental mutation is visible. The test matrix must retain all 64 encodings even where a semantic class is represented by generated field combinations.

## Base Opcode Verification Addendum: 0x40-0xBF

This addendum expands the independent semantic verification of the base map without broadening the CPU implementation scope. Work stays in `internal/cpu/z80/cpu_test.go` and this plan unless a new case demonstrates a production defect; any such fix must remain limited to `internal/cpu/z80`. Do not edit the roadmap, hardware decision, milestone, architecture, or process records.

### Ordered implementation sequence

1. Add read-address tracking to the existing test memory fake and add test-only helpers that snapshot/set base 8-bit registers and independently calculate ALU result/F from opcode fields and seeded inputs. Do not call production `readRegister`, `writeRegister`, `alu`, or flag helpers from the new oracle.
2. Add table-driven cases for all 64 encodings in `0x40-0x7F`. Cover every register-to-register mapping, all `(HL)`-to-register and register-to-`(HL)` combinations, and the special `0x76` HALT encoding. Assert all affected/preserved registers, exact memory reads/writes and addresses, unchanged flags, PC, HALT state, and 4/7 T-states.
3. Add table-driven cases for all 64 encodings in `0x80-0xBF`: each of ADD, ADC, SUB, SBC, AND, XOR, OR, and CP against B, C, D, E, H, L, `(HL)`, and A. Seed distinct register values, a distinct `(HL)` marker, and varied incoming flags; assert the full general-register state, complete F byte, read/write behavior, PC, and 4/7 T-states. CP must preserve A and never write memory.
4. If a case fails, retain it as a regression and make the smallest production correction in the owning base execution path. Run focused CPU tests after each source/test change, then run `go test ./...`.

### Independent expected-state and timing matrix

The opcode's `y` and `z` fields determine destination and source respectively for LD, and operation and source respectively for ALU. Register codes are B, C, D, E, H, L, `(HL)`, A. Each row is generated from every field combination, not from a production decoder. The synthetic memory uses a fixed, distinct HL address and a marker distinct from every seeded register value. The expected bus trace includes the opcode fetch at PC and, only when selected, one operand read or one destination write at HL.

| Opcode range / encoding | Independent expected state | Memory behavior | Flags | PC and timing |
| --- | --- | --- | --- | --- |
| `0x40-0x7F`, `y != 6`, `z != 6` | Destination register `y` becomes the seeded value of source `z`; every other 8-bit register is unchanged. | Opcode fetch only; no HL access or write. | Preserve the complete seeded F byte. | PC advances 1; 4 T-states. |
| `0x40-0x7F`, `y != 6`, `z == 6` | Destination register `y` becomes the distinct byte at HL; other registers unchanged. | Opcode fetch plus one HL read; no write. | Preserve the complete seeded F byte. | PC advances 1; 7 T-states. |
| `0x40-0x7F`, `y == 6`, `z != 6` | All registers unchanged. | Opcode fetch plus one write of source `z` to HL; no HL read. | Preserve the complete seeded F byte. | PC advances 1; 7 T-states. |
| `0x76` HALT | All registers unchanged and `Halted` becomes true. | Opcode fetch only; no HL operand access. | Preserve the complete seeded F byte. | PC advances 1; 4 T-states. |
| `0x80-0xBF`, operation `y=0..7`, source `z != 6` | Independently compute A and flags for ADD, ADC, SUB, SBC, AND, XOR, OR, CP; preserve all other registers. CP leaves A unchanged. | Opcode fetch only; no write. | Compare all eight F bits against a test-only arithmetic/logic formula, including incoming carry for ADC/SBC and operand-derived X/Y for CP. | PC advances 1; 4 T-states. |
| `0x80-0xBF`, operation `y=0..7`, source `z == 6` | Same operation oracle using the byte at HL; CP leaves A unchanged. | Opcode fetch plus one HL read; no write for every operation including CP. | Compare complete independently calculated F byte. | PC advances 1; 7 T-states. |

Each of the eight ALU operations is crossed with all eight operand encodings. Seed patterns must distinguish register selection, include contrasting A/operand and carry conditions, and vary values to exercise zero, sign, half-carry, overflow/parity, and carry outcomes; the existing exhaustive arithmetic-helper tests remain unchanged and retained.

## Ordered implementation sequence with expected files and behavior

1. **Record the boundary behavior — this implementation plan.** Keep the change limited to immediate accepted-interrupt behavior after `LD A,I`/`LD A,R`, explicit tests for non-indexed BIT's operand-bit approximation and indexed BIT's effective-address-high-byte source, and the required test commands. State that MEMPTR/WZ remains deferred.
2. **Add the CB semantic oracle and matrix — `internal/cpu/z80/cpu_test.go`.** For every byte opcode, execute its encoded register operand; when `z=6`, execute `(HL)` and assert memory behavior. Independently derive operation, result, flags, and T-states from `x/y/z` and seeded state. Cover all rotate/shift, BIT, RES, and SET operation and bit-index fields.
3. **Add the indexed-CB semantic matrix — `internal/cpu/z80/cpu_test.go`.** Run every opcode under both DD and FD with a signed displacement and distinct IX/IY effective-address high byte. Assert result and full F, memory writeback, register-copy destination/value (including no copy for `z=6`), BIT's no-write/no-copy behavior, PC consumption, and timing.
4. **Preserve and validate the approved BIT policies.** Keep non-indexed `BIT n,(HL)` X/Y from operand bits and indexed BIT X/Y from the effective-address high byte. Do not add MEMPTR/WZ state or alter production behavior unless a new regression demonstrates an actual defect.
5. **Validate the scoped package, then the repository.** Run `go test ./internal/cpu/z80`, followed by `go test ./...`. Fix only failures caused by this scoped change and report exact command outcomes.

## Unit/integration test matrix, edge cases, and verification commands

| Area | Synthetic cases and assertions |
| --- | --- |
| Base opcodes `0x00-0x3F` | Independently enumerate all 64 encodings; cover both paths for DJNZ and each JR cc, plus positive/negative/wrapped displacements, pair and memory address wrap, 8/16-bit overflow, half-carry, and preserved carry/flags. Assert main/alternate registers, full F, ordered memory reads/writes and values, PC, SP, and exact T-states/ticks. |
| Base opcodes `0x40-0xBF` | Independently enumerate every LD r,r encoding including HALT and every ALU operation/source encoding. Use distinct register and `(HL)` markers; assert full 8-bit register state, complete F where applicable, exact read/write addresses and counts, CP's unchanged A/no-write behavior, PC, and exact 4/7-T timing. |
| CB opcode semantics | Iterate all 256 opcodes. Exercise each encoded register target and each `z=6` `(HL)` form; independently assert rotate/shift result and S/Z/X/Y/PV/C, BIT flags and unchanged operand, RES/SET result with unchanged flags, memory writes, and 8/12/15-T timing. Seed carry both clear and set, and use values covering carry-out, sign, zero, even/odd parity, set/reset bits, and bit indices 0 through 7. |
| DDCB/FDCB indexed-CB semantics | For each prefix and all 256 opcodes, use signed displacement, wrapped 16-bit addressing cases, varied operand/carry seeds, and distinct source register sentinels. Assert all result/flag/writeback/copy semantics; BIT uses address-high X/Y and performs neither writeback nor register copy. Assert 20-T BIT and 23-T other indexed-CB timing, and four-byte instruction consumption. |
| Independent semantic oracle | Expected opcode results and flags are derived by test-only formulas directly from input bytes, carry, bit number, and effective address. No production helpers are used to calculate expectations. |
| Accepted `/INT` after LD | For each of `LD A,I` and `LD A,R`, run an EI-enabled sequence with IFF2 set, assert `/INT` after the instruction, and verify IM 1 entry plus P/V clear. A no-request control for each verifies P/V remains IFF2-derived. The special condition applies only at the immediately following boundary. |
- Every CB opcode has independent semantic assertions across its encoded register target, with `(HL)` behavior covered for memory-target encodings; every DDCB and FDCB opcode is checked against an independent result/flags/writeback/register-copy/timing oracle.
- CB/indexed-CB test inputs exercise set/reset, carry-in and carry-out, sign, zero, parity, and bit indices 0 through 7. Test expectations do not call production helpers.
- The tests retain the non-indexed BIT operand-bit X/Y approximation and indexed BIT effective-address-high-byte X/Y rule.
| Non-indexed BIT | Execute `BIT 0,(HL)` against an operand with F3/F5 set and bit 0 clear; compare the complete F byte to prove the chosen operand-bit approximation. Do not describe this result as MEMPTR/WZ-accurate. |
| Indexed BIT | Execute indexed `BIT 0,(IX/IY+d)` with operand X/Y differing from the effective address high byte; compare the complete F byte to prove the address-high source is retained. |
| Existing CPU regression suite | Run all package tests to ensure the added one-boundary state does not change interrupt, EI-delay, HALT, prefix, flag, or timing behavior. |
| Repository regression suite | Run `go test ./...` after the focused CPU package succeeds; no commercial ROM or host device is required. |

Run the requested checks after implementation:

```sh
go test ./internal/cpu/z80
go test ./...
```

## Acceptance criteria

- The immediately following accepted `/INT` after either `LD A,I` or `LD A,R` clears P/V; separate no-acceptance controls preserve the instruction's IFF2-derived P/V.
- Tests pin full F-byte behavior for operand-derived X/Y on non-indexed `BIT n,(HL)` and effective-address-high-byte-derived X/Y on indexed BIT.
- Every encoding in base opcode groups `0x00-0x3F` is checked against the independent semantic/timing matrix, including both conditional branch paths, immediate and indirect memory effects, full flags, PC/SP, and arithmetic/address boundary profiles.
- Every encoding in base opcode groups `0x40-0xBF` is checked against an independent expected-state and timing matrix, including all LD source/destination forms, HALT, all eight ALU operations and operands, and CP's no-write behavior.
- MEMPTR/WZ tracking and silicon-accurate non-indexed BIT X/Y remain explicitly deferred; no source or documentation claims otherwise.
- Only `internal/cpu/z80` source/tests and this implementation plan are changed. The roadmap status and governing scope documents remain untouched.
- Both `go test ./internal/cpu/z80` and `go test ./...` pass; results are reported as observed.

## Open questions and risks

- The one-boundary marker must be consumed on the next step whether or not an interrupt is accepted; otherwise a later interrupt could incorrectly clear P/V.
- Test sequencing must account for EI's one-instruction delay so acceptance really occurs immediately after the LD instruction.
- Choose BIT test data so operand and address-high X/Y differ; otherwise the tests would not distinguish the policies.
- This change does not establish MEMPTR/WZ behavior, general interrupt sampling accuracy, bus-cycle timing, or broader silicon/clone compatibility.

## Base Opcode Verification Addendum: 0xC0-0xFF

This historical addendum records the independent oracle design for the upper unprefixed base map. Work stays in `internal/cpu/z80` and this implementation plan unless a case demonstrates a production defect; any fix must remain limited to `internal/cpu/z80`. Do not edit the roadmap, hardware decision, milestone, architecture, or process records.

### Ordered implementation sequence

1. Extend test-only state snapshots and expectations in `internal/cpu/z80/cpu_test.go` to cover main and alternate registers, PC, SP, HALT, IFF1/IFF2, IM, and exact ordered memory/I/O traces. Derive pair selection, conditions, stack byte order, opcode classification, expected flags, and timing solely from test-side field tables and integer formulas; do not call production decoding, register/pair, condition, stack, ALU, or timing helpers.
2. Generate table-driven cases for all 64 first-byte encodings `0xC0-0xFF`. Cover conditional RET/JP/CALL in all eight condition codes, and execute each conditional opcode in both a taken and a not-taken profile. Cover unconditional RET/CALL/JP, POP/PUSH (including AF), EXX, JP (HL), LD SP,HL, EX (SP),HL, EX DE,HL, immediate IN/OUT, DI/EI, all immediate ALU operations, and all eight RST vectors. Handle CB/ED/DD/FD as prefix dispatch entries rather than incorrectly classifying them as undefined base instructions; use deterministic suffixes to verify their dispatch, state, and timing.
3. Assert all affected and preserved main/alternate registers, full F wherever an instruction changes or preserves flags, ordered opcode/immediate/stack/data reads and writes, separate ordered I/O transactions, PC/SP, HALT/IFF/IM state, and exact T-states/ticks. Exercise stack byte order and wrap at `$0000`/`$FFFF`, target and immediate fetch wrapping, each condition with varied flag combinations, and distinct values for all register pairs.
4. Verify representative undefined ED encodings retain the documented deterministic 8-T-state no-op behavior, without treating this focused sample as ED-map oracle coverage. If a matrix case exposes a defect, retain the failing case and make the smallest correction in the owning production path.
5. Run `go test ./internal/cpu/z80`, then `go test ./...`; report observed coverage. The full ED-map oracle is specified in the later ED addendum.

### Independent semantic and timing matrix

Cases are generated from the encoded `x/y/z/p/q` fields. The expected model uses explicit test-side register/condition lookup tables and independently computes little-endian values, stack addresses, target PCs, and timing. Opcode/immediate fetches are included in the memory trace. Seed main and alternate registers with distinct sentinels, and keep memory, stack, and I/O values distinct so wrong source selection is observable.

| Opcode encoding | Independent expected state and flags | Ordered transactions | PC/SP and timing |
| --- | --- | --- | --- |
| `0xC0/08/10/18/20/28/30/38` RET cc | Pop the little-endian return address only when the corresponding NZ/Z/NC/C/PO/PE/P/M predicate from the original F is true; preserve every register and F. | Opcode fetch; if taken, read low byte at initial SP then high byte at wrapped `SP+1`; no writes or I/O. | Taken: PC=word, SP+=2, 11 T. Not taken: PC+=1, SP unchanged, 5 T. Test both outcomes for every encoding. |
| `0xC9` RET | Pop little-endian PC; preserve all registers/F. | Opcode fetch, stack low read, stack high read. | SP+=2, 10 T. Include wrap. |
| `0xC1/D1/E1/F1` POP qq | Load BC/DE/HL/AF respectively from little-endian stack data; AF loads all eight F bits. Preserve other state. | Opcode fetch, low read at SP, high read at wrapped SP+1; no writes/I/O. | SP+=2, PC+=1, 10 T. |
| `0xC5/D5/E5/F5` PUSH qq | Preserve pair and all other registers; push BC/DE/HL/AF, with F as the low byte of AF. | Opcode fetch, write high byte at `SP-1`, then low byte at `SP-2`, both modulo 65536. | SP-=2, PC+=1, 11 T. Include stack wrap in both directions. |
| `0xC2/0A/12/1A/22/2A/32/3A` JP cc,nn | Evaluate the original F condition; preserve all registers/F. Read target regardless of condition. | Opcode fetch, immediate low then high; no stack or I/O access. | Taken: PC=nn; not taken: PC+=3; SP unchanged; 10 T both paths. Test both for each condition. |
| `0xC3` JP nn | Load PC from little-endian immediate; preserve registers/F/SP. | Opcode fetch, immediate low then high. | PC=nn, 10 T; include immediate fetch across `$FFFF`. |
| `0xC4/0C/14/1C/24/2C/34/3C` CALL cc,nn | Evaluate original F; both paths consume target; only taken path pushes the post-immediate PC. Preserve registers/F. | Opcode and immediate low/high reads; if taken, write return high then low at descending wrapped stack addresses. | Taken: PC=nn, SP-=2, 17 T. Not taken: PC=sequential, SP unchanged, 10 T. Both paths for every condition. |
| `0xCD` CALL nn | Push post-immediate PC high then low and jump to nn; preserve registers/F. | Opcode and immediate low/high reads, then stack high/low writes. | PC=nn, SP-=2, 17 T. |
| `0xD9` EXX | Exchange BC/DE/HL with alternate BC'/DE'/HL'; preserve AF/AF', IX/IY, SP, and F. | Opcode fetch only. | PC+=1, SP unchanged, 4 T. |
| `0xE9` JP (HL) | PC becomes pre-instruction HL; all other state preserved. | Opcode fetch only. | SP unchanged, 4 T. |
| `0xF9` LD SP,HL | SP becomes pre-instruction HL; all registers/F otherwise preserved. | Opcode fetch only. | PC+=1, 6 T. |
| `0xE3` EX (SP),HL | Exchange HL with little-endian word at SP; preserve flags and other registers. | Opcode fetch, low/high reads at SP/SP+1, then low/high writes of old HL at SP/SP+1. | PC+=1, SP unchanged, 19 T. Include SP wrap. |
| `0xEB` EX DE,HL | Exchange DE and HL; preserve all remaining main/alternate registers and F. | Opcode fetch only. | PC+=1, SP unchanged, 4 T. |
| `0xD3` OUT (n),A / `0xDB` IN A,(n) | OUT preserves all CPU state; IN changes only A and preserves F. | Opcode fetch then immediate-port fetch; exactly one I/O write `(n,A)` or read `n`, with no memory data access. | PC+=2, SP unchanged, 11 T. Assert I/O order and memory/I/O separation. |
| `0xF3` DI / `0xFB` EI | DI clears IFF1/IFF2 immediately; EI sets both immediately and applies the existing one-instruction acceptance delay. Preserve registers/F. | Opcode fetch only; no I/O. | PC+=1, SP unchanged, 4 T. Assert interrupt state after the step and retain a sequence check for EI delay. |
| `0xC6/CE/D6/DE/E6/EE/F6/FE` immediate ALU | Independently calculate ADD/ADC/SUB/SBC/AND/XOR/OR/CP from initial A/F and immediate byte; CP preserves A and sources X/Y from operand. Compare the entire resulting F byte; preserve other registers. | Opcode fetch, immediate fetch; no data write or I/O. | PC+=2, SP unchanged, 7 T. Profiles distinguish carry-in, half-carry, signed overflow, zero, parity, borrow, and CP. |
| `0xC7/CF/D7/DF/E7/EF/F7/FF` RST | Push sequential PC and set PC to `y*8`; preserve registers/F. | Opcode fetch then return-address high and low writes at descending wrapped stack addresses. | SP-=2, vector PC, 11 T. Check all eight vectors and wrap. |
| Prefix bytes `0xCB/DD/ED/FD` | Do not call these undefined. Use deterministic suffixes: CB rotate-register, DD/FD ignored-prefix NOP, and ED representative undefined sub-opcode. Assert the resulting affected/preserved state independently. | Assert each prefix/suffix fetch in order; no unintended data/I/O transactions. | Check prefix consumption and exact documented deterministic timing for selected suffixes. |
| Representative undefined ED sub-opcodes | Preserve all visible state except normal PC/R fetch effects; undefined ED policy is an 8-T-state no-op. | ED and sub-opcode fetches only. | PC+=2, SP unchanged, 8 T. This is representative policy coverage, not a full ED oracle. |

For all condition-code families, seed F to make the named condition true and false, including preservation checks for unrelated flag bits. Use boundary profiles for stack addresses (`SP` at 0, 1, and `$FFFF` as appropriate), immediate reads near `$FFFF`, and return/jump targets near both ends of the address space. Assert total machine ticks equal exactly three times the expected T-states. Prefix-byte tests are included in the 64 first-byte cases. This historical base-map section distinguishes representative ED dispatch checks from the full ED-map oracle specified below.

## Unit/integration test matrix addendum: base opcodes 0xC0-0xFF

| Area | Synthetic cases and assertions |
| --- | --- |
| Base `0xC0-0xFF` | Independently enumerate all 64 first-byte values; cover each operation family and each RST vector. Conditional RET/JP/CALL gets taken and not-taken profiles for every condition code. Assert complete main/alternate state, full F when applicable, PC/SP, HALT/IFF/IM state, ordered memory and I/O transactions, and exact timing. |
| Stack/control flow | POP/PUSH AF and register pairs, RET/CALL/RST, and conditional variants; assert little-endian stack values, high-then-low writes, low-then-high reads, wrap at both stack boundaries, and consumed immediate bytes on both conditional paths. |
| I/O and flags | Immediate IN/OUT use only the I/O fake after opcode/immediate memory fetches. IN changes A but not F; OUT changes no CPU state. Immediate ALU uses independent formulas and complete F comparisons; DI/EI state and EI delay are checked. |
| Prefix and undefined policy | Include CB/DD/ED/FD in the 64-byte enumeration as prefix dispatch, not undefined base opcodes. Verify deterministic representative suffix behavior and sample undefined ED no-op encodings; the later ED addendum specifies full-map coverage. |
| Verification commands | Run `go test ./internal/cpu/z80` then `go test ./...`; report exact outcomes. |

## Acceptance criteria addendum

- All 64 first-byte encodings in `0xC0-0xFF` have independent semantic and timing assertions, including prefix dispatch bytes.
- Every conditional RET/JP/CALL condition is checked on both taken and not-taken paths; all specified state, flags, stack/memory/I/O ordering, wrap behavior, and exact T-states are asserted.
- Expected state and timing come only from test-only calculations/tables, not production decode or register/condition/stack helpers.
- Deterministic undefined-ED behavior has representative regression coverage but remains explicitly distinct from full ED semantic/timing coverage.
- Focused CPU tests and `go test ./...` pass; report exact outcomes and distinguish representative undefined-ED checks from full-map oracle coverage.

## Open questions and risks addendum

- Prefix bytes occupy encodings in this first-byte range; the matrix must test their actual prefix dispatch behavior and not falsely label them undefined.
- Ensure conditional CALL/RET tests distinguish transaction absence on the not-taken path from a final-state coincidence, and include each conditional family's both paths.
- Stack reads/writes cross the 16-bit boundary independently; test-side address arithmetic must wrap explicitly and must not reuse production `push`/`pop` helpers.

## ED Opcode Verification Addendum: Full 0x00-0xFF Semantic and Timing Oracle

This historical addendum records the full ED-map oracle design without changing the approved CPU compatibility boundary. Source and test edits for this work stay in `internal/cpu/z80`; this plan is the only documentation file in scope. Expected state, flags, transactions, and T-states must be derived by test-only formulas and tables, never by calling production ED, ALU, flag, pair, block-I/O, or timing helpers.

### Repository context and hardware decision references

The ED decoder and block-operation implementation live in `internal/cpu/z80/prefix.go`; instruction fetch, refresh-register updates, cumulative T-state accounting, and the 3-tick conversion live in `cpu.go`. The CPU test fakes already record the globally ordered memory and I/O transactions. Existing ED tests are examples, not a full oracle. Follow the [Z80 hardware decision record](../hardware-decisions/02-z80-cpu-core.md), particularly its instruction/T-state boundary, undocumented flag policy, and deterministic undefined-encoding policy. No changes are made to that decision, the milestone document, the roadmap, architecture, or process records.

The policy boundaries for this oracle are explicit: `CP` means the Z80 compare operation, whose F3/F5 are expected from the compared operand; MEMPTR/WZ is not modeled. The separate approved approximation for non-indexed `BIT n,(HL)` remains operand-derived, and indexed BIT remains effective-address-high-byte-derived. ED tests must not imply any general hidden MEMPTR/WZ tracking or silicon-accurate hidden-state behavior.

### Ordered implementation sequence

1. **Add independent test-side state and transaction helpers in `internal/cpu/z80/cpu_test.go`.** Snapshot every visible main/alternate register, IX/IY, I/R, PC/SP, IFF1/IFF2, IM, HALT, and cumulative T-states. Use the existing transaction trace to compare every memory/I/O event in order, including opcode/subopcode/immediate fetches, addresses, values, and absence of unintended transactions. Keep all expected calculations independent from production helpers.
2. **Enumerate and classify all 256 ED subopcode bytes.** Iterate `0x00-0xFF` and derive `x/y/z/p/q` only in test code. Implement test-side classification tables for documented groups and assert an expected row for every byte; every remaining byte is an 8-T-state no-op. Include all aliases rather than testing only canonical encodings.
3. **Cover scalar ED groups from seeded independent states.** Test every `IN r,(C)` and `OUT (C),r` form including y=6, all `SBC HL,rr`/`ADC HL,rr` pair and carry combinations, both `LD (nn),rr` and `LD rr,(nn)` directions for BC/DE/HL/SP, every NEG alias, all RETN/RETI aliases, all eight IM encodings, `LD I/R,A`, `LD A,I/R`, and RRD/RLD. Assert complete state and F, exact ordered bus activity, PC/SP, IFF/IM, R increments, and exact T-states/ticks.
4. **Cover all block-operation families and path-dependent outcomes.** For LDI/LDD/LDIR/LDDR, CPI/CPD/CPIR/CPDR, INI/IND/INIR/INDR, and OUTI/OUTD/OTIR/OTDR, use distinct source/destination/memory/port values and independently compute updates and flags. Exercise increment and decrement, counter zero/nonzero (including zero wrapping to `$FFFF`), search match/no-match, carry and half-carry/overflow boundaries, repeat and completion. Repeat forms must check both 21-T repeated iterations (PC restored to the ED prefix) and 16-T completion; non-repeat forms remain 16 T.
5. **Add the full-map assertions and let failures expose defects.** For all 256 subopcodes assert complete visible state, exact full F, ordered memory and I/O transactions, PC/SP, IFF/IM, R, per-step and cumulative T-states, and machine ticks. Retain every discovered defect as an oracle regression and make only the minimal correction in `internal/cpu/z80`.
6. **Run focused and required repository checks.** Run `go test ./internal/cpu/z80`, `go test ./...`, and `go vet ./...`. Fix only in-scope failures and rerun the failing gate. Report exact observed results; roadmap status is maintained separately from this plan.

### Independent expected-state and timing matrix

All ED instructions consume two opcode bytes before semantic accesses. Thus the usual sequential PC is initial PC + 2, except a repeating block instruction restores PC to the ED prefix address. Both opcode bytes increment R using the existing refresh rule (low seven bits increment, bit 7 preserved); immediate address bytes do not increment R. Every row below also asserts that unmentioned visible state is preserved.

| ED encoding family | Independent expected state and full flags | Ordered bus effects | PC/SP, R, and exact timing |
| --- | --- | --- | --- |
| `x=1,z=0`: `IN r,(C)` | Read the selected 8-bit port `C`; write the value to B/C/D/E/H/L/A for y != 6, or discard for y=6. `F = old C flag | S/Z/X/Y(value) | even-parity(value)`; H/N clear. | Fetch ED and subopcode, then exactly one I/O read at C; no memory data access or write. | PC +2; SP unchanged; R increments twice; 12 T / 36 ticks. |
| `x=1,z=1`: `OUT (C),r` | Preserve CPU state; output B/C/D/E/H/L/A for y != 6, and zero for y=6. | Fetch ED and subopcode, then exactly one I/O write `(C,value)`; no memory data access. | PC +2; SP unchanged; R increments twice; 12 T / 36 ticks. |
| `x=1,z=2`: `SBC HL,rr` / `ADC HL,rr` | Pair selector p is BC/DE/HL/SP; q selects subtraction/addition; carry-in is original C. Compute 16-bit result modulo 65536. Set S/Z/F3/F5 from result high byte, H from bit-11 carry/borrow, P/V from signed 16-bit overflow, N only for SBC, C from unsigned carry/borrow. Replace all F bits. | Fetch ED and subopcode only. | PC +2; SP unchanged; R increments twice; 15 T / 45 ticks. |
| `x=1,z=3`: `LD (nn),rr` / `LD rr,(nn)` | p selects BC/DE/HL/SP; q selects load from memory versus store to memory. Little-endian pair value; flags unchanged. | Fetch ED/subopcode, immediate low then high. Store: writes low then high at nn and wrapped nn+1. Load: reads low then high from those addresses. | PC +4; SP changes only when p selects SP on load; R increments twice; 20 T / 60 ticks. Test immediate and data-address wrapping. |
| `x=1,z=4`: all eight `NEG` aliases | `A := 0 - old A`; set S/Z/F3/F5 from result, N; H on low-nibble borrow, P/V only for old A=`0x80`, C iff old A != 0. Replace full F. | Fetch ED/subopcode only. | PC +2; SP unchanged; R increments twice; 8 T / 24 ticks. |
| `x=1,z=5`: all `RETN`/`RETI` aliases | Pop little-endian return PC; set IFF1 to old IFF2; preserve IFF2, IM, registers, and F. All y encodings follow the current common behavior; no NMI source is introduced. | Fetch ED/subopcode, read return low at SP then high at wrapped SP+1; no writes/I/O. | PC = popped value; SP += 2 modulo 65536; R increments twice; 14 T / 42 ticks. |
| `x=1,z=6`: all eight IM aliases | Set IM from test-side alias table: y=`0,1,4,5` -> 0; y=`2,6` -> 1; y=`3,7` -> 2. Preserve other state. | Fetch ED/subopcode only. | PC +2; SP unchanged; R increments twice; 8 T / 24 ticks. |
| `x=1,z=7`, y=`0/1`: `LD I,A` / `LD R,A` | Copy A to I or R after opcode fetch; flags and all other state preserved. (The post-step R reflects both opcode fetch increments and the assigned A value.) | Fetch ED/subopcode only. | PC +2; SP unchanged; 9 T / 27 ticks. |
| `x=1,z=7`, y=`2/3`: `LD A,I` / `LD A,R` | Copy I/R to A; `F = old C | S/Z/X/Y(A)`, plus P/V iff IFF2; H/N clear. Arm the existing immediate accepted-interrupt P/V rule. | Fetch ED/subopcode only; subsequent interrupt stack effects belong to a separately asserted next `Step`, not this instruction's transaction row. | PC +2; SP unchanged; R increments twice before `LD A,R` reads R; 9 T / 27 ticks. Check accepted and unaccepted next-boundary controls. |
| `x=1,z=7`, y=`4/5`: `RRD` / `RLD` | Independently rotate A's low nibble with the two nibbles at `(HL)`; preserve A high nibble. `F = old C | S/Z/X/Y(new A) | even-parity(new A)`; H/N clear. | Fetch ED/subopcode; read `(HL)` once, then write the transformed byte once to `(HL)`. | PC +2; SP unchanged; R increments twice; 18 T / 54 ticks. |
| `x=2,y>=4,z<=3`: block operation map | y bit 0 selects decrement; y bit 1 selects repeat; z selects transfer/search/input/output. Test-only formulas below compute every affected pair/register/F bit from pre-state and the transaction's seeded value. | Transfer/search read `(HL)` once; transfer writes the same byte to `(DE)`. Input reads port C then writes `(HL)`. Output reads `(HL)` then writes port C. No other data transaction. | PC +2 and 16 T on completion/non-repeat; for a repeat predicate that remains true, PC returns to the ED prefix and T=21. SP unchanged; R increments twice. |
| All other ED bytes | All visible state, including all flags, preserved; only PC/R advance from fetching ED and subopcode. | Exactly two memory reads at the opcode addresses; no data memory write/read, no I/O. | PC +2; SP unchanged; R increments twice; exactly 8 T / 24 ticks. |

Block expectations are independent and byte-accurate:

- **Transfer (`z=0`):** read old HL, write old DE; move HL and DE by +1/-1; decrement BC modulo 65536. Preserve old S/Z/C. Let `sum = (old A + value) mod 256`; set F3 from sum bit 3, F5 from sum bit 1 (moved to flag bit 5), and P/V iff new BC != 0; clear H/N. Repeat iff repeat form and new BC != 0.
- **Search (`z=1`):** read old HL; calculate `result = (old A - value) mod 256`; move HL by +1/-1 and decrement BC. Preserve old C; set N, S/Z from result, H from low-nibble borrow, P/V iff new BC != 0. For F3/F5, use `adjusted = result - (H ? 1 : 0)` modulo 256, with F3 from adjusted bit 3 and F5 from adjusted bit 1. Repeat iff repeat form, new BC != 0, and result != 0. This case is CP-like compare behavior and does not add MEMPTR/WZ tracking.
- **Input (`z=2`):** read port C, write value to old HL, move HL by +1/-1, decrement B while preserving C. The intermediate sum for INI is `value + old C + 1`; for IND it is `value + (old C - 1 modulo 256)`. This explicitly confirms the selected `INI` value+C+1 behavior. Let B be its post-decrement value: F3/F5/S from B, Z iff B=0, N from input value bit 7, H/C iff the intermediate sum exceeds 255, and P/V from even parity of `((sum & 7) XOR B)`. Repeat iff repeat form and new B != 0.
- **Output (`z=3`):** read value from old HL, move HL by +1/-1, decrement B while preserving C, then write the value to port C. The intermediate sum is `value + new L` for both directions, where new L is the low byte after the direction update. Derive F3/F5/S/Z/N/H/C/PV with the same post-B and sum rules as input. Repeat iff repeat form and new B != 0.

For all block families, seed counter values 0, 1, and 2. Initial zero verifies 16-bit BC/B decrement wrap; count 1 verifies one-step completion; count 2 verifies a repeating first iteration and a terminal second iteration. For search, use both a matching and non-matching value with a nonzero remaining counter. Vary byte and low-byte operands around sums `0xFF/0x100`, signs, half-carry, parity, and carry; test both HL/DE direction boundaries and memory address wrap. On repeated second steps, assert PC, register/memory effects, final flags, and 16 T completion rather than relying only on a first-iteration 21 T check.

### Unit/integration test matrix, edge cases, and verification commands

| Area | Required cases and assertions |
| --- | --- |
| Full ED map | Exactly one independent expected row for every subopcode `0x00-0xFF`; assert every defined alias and every undefined 8-T no-op. Compare full visible CPU snapshot, all F bits, transaction list, PC/SP, IFF1/IFF2, IM, R, per-step/cumulative T-states, and `MachineTicks == 3*TStates`. |
| I/O (C) | All eight input and output y forms. Verify y=6 input discards data but updates flags, y=6 output sends zero, port is C, memory and I/O transaction interleaving is exact, and flags are independent of output. |
| 16-bit ALU/transfers | All pair selectors and both ADC/SBC directions with carry clear/set; zero, sign, half-carry, signed overflow, carry/borrow and F3/F5. Both load/store directions for each pair including SP and wrapping immediate/data addresses. |
| Unary/return/mode | All NEG, RETN/RETI, and IM aliases; NEG arithmetic boundaries; wrapped stack reads and IFF restoration; IM table coverage, including aliases. |
| Special registers/nibbles | LD I/R,A and LD A,I/R, exact R fetch semantics and flags, immediate accepted-IRQ P/V clear versus no-acceptance control; RRD/RLD nibble results, full F and read-before-write trace. |
| Block transfer/search | Both directions, all four repeat encodings, initial counters 0/1/2, transfer flags and preserved S/Z/C, search match/no-match, H-adjusted X/Y, repeat and completion PC/timing. |
| Block I/O | INI/IND/INIR/INDR and OUTI/OUTD/OTIR/OTDR; increment/decrement, zero/nonzero B, repeat/completion, exact memory/I/O ordering, carry/half-carry/parity boundaries, and explicit INI `value + C + 1`. |
| Policy boundary | CP expected F3/F5 source is the compared operand where CP behavior is tested elsewhere; no ED oracle assumes MEMPTR/WZ. Preserve separate documented BIT approximations and do not infer hidden state from these tests. |
| Verification | `go test ./internal/cpu/z80`, `go test ./...`, and `go vet ./...`; rerun focused checks after any fix. No commercial ROM or host device required. |

### Acceptance criteria

- The ED subopcode set is exhaustively enumerated from `0x00` through `0xFF`, with independent expected semantics and exact T-state totals for every byte.
- Defined I/O(C), 16-bit arithmetic/transfers, NEG/return/IM aliases, special-register/nibble operations, and all block transfer/search/I/O forms assert complete CPU state, full flags, memory/I/O transactions, PC/SP, IFF/IM, R, and exact timing/ticks.
- Block tests distinguish zero/nonzero counters, match/no-match, increment/decrement, carry/overflow boundaries, repeat and completion. Undefined encodings are verified as 8-T-state no-ops.
- The oracle confirms INI's selected `value + C + 1` intermediate-sum behavior and retains explicit CP/MEMPTR policy boundaries without claiming hidden-state accuracy.
- Focused CPU tests, the full Go test suite, and `go vet ./...` pass as observed. This addendum records verification design and policy boundaries; the current evidence summary is at the end of this plan.

### Open questions and risks

- Verify the approved timing table against the recorded Z80 reference, especially block I/O path timing; this plan follows the existing documented repeat/completion policy of 21/16 T-states.
- R is modified by opcode fetch before an ED operation executes. In particular, `LD R,A` overwrites those increments, while `LD A,R` reads the post-fetch value; expected R/A must model that order explicitly.
- IM selection encodings have aliases; use a literal test-side table rather than a production mode helper or a derived assumption.
- Block I/O flag details are undocumented NMOS behavior; keep the exact formulas bounded to the selected implementation policy and the cited compatibility references, and avoid broad hardware claims beyond the decision record.
- Memory and I/O ordering is instruction-semantic order only. These tests do not establish per-T-state bus timing, wait states, device contention, or MEMPTR/WZ behavior.
- A representative undefined-ED test pins the declared policy only; full ED-map semantic and timing assertions are specified separately in this addendum.

## Ordinary DD/FD Indexed-Instruction Verification Addendum

This historical addendum records the ordinary indexed-prefix semantic and timing oracle design. Keep source and test changes within `internal/cpu/z80` and this implementation plan. Follow [the Z80 hardware decision record](../hardware-decisions/02-z80-cpu-core.md) and [the Milestone 2 scope](../milestones/02-z80-cpu-core.md). Do not edit the roadmap, hardware decision, milestone, architecture, or process records.

### Ordered implementation sequence

1. Add a test-only indexed state snapshot and expected-state builder to `internal/cpu/z80/cpu_test.go`. Derive opcode fields, register/pair mapping, substitution exceptions, signed displacement, transaction sequence, and timing from test-side logic and the recorded instruction semantics. Do not call production decoders, register/pair accessors, or timing helpers to compute expectations.
2. Enumerate both DD and FD followed by every byte `0x00-0xFF`. Classify every row explicitly: CB delegates to the existing exhaustive DDCB/FDCB matrix; ED is an ignored index prefix followed by ED semantics and adds 4 T-states per DD/FD prefix; another DD/FD is a repeated prefix and the final one selects IX/IY; all remaining bytes use either an ordinary documented substitution form or ignored-prefix base semantics.
3. For each documented substitution, independently assert full visible register state and F, exact ordered opcode/immediate/data reads and writes, PC/SP, and exact T-states/ticks. Cover 16-bit IX/IY pair loads, increments/decrements and ADD, IXH/IXL/IYH/IYL register transfers/loads/immediate loads/INC/DEC/ALU, indexed-memory load/store/ALU/INC/DEC/LD immediate, PUSH/POP, EX (SP),index, JP (index), and LD SP,index. Include the H/L exceptions for `LD H/L,(IX/IY+d)` and `LD (IX/IY+d),H/L`: the non-memory register remains ordinary H/L, not index high/low.
4. For every other non-CB/non-ED/non-DD/FD suffix byte, assert unchanged documented base semantics with exactly one additional 4-T prefix cost, including ignored DD/FD on instructions that refer to HL/H/L or exchanges that remain unindexed. Include control-flow, stack, and immediate-fetch forms in this ignored-prefix set.
5. Vary signed offsets across negative, zero, positive, and address-wrap cases; vary source-register values so H/L and IXH/IXL (or IYH/IYL) cannot coincide; vary flags, pair values, SP, opcode PC, and target/memory values. Assert the complete instruction-fetch and side-effect trace. Retain any failing cases and make only minimal production fixes in `internal/cpu/z80`.
6. Run focused `go test ./internal/cpu/z80`, then uncached `go test -count=1 ./...`, followed by `go vet ./...`. Report observed outcomes and any uncovered behavior.

### Independent classification and expected-state matrix

Run the following classification for each of the 512 `(prefix, suffix)` pairs, with prefix independently set to DD and FD. Repeated-prefix cases additionally use both DD-FD and FD-DD orderings to prove the last prefix wins. Prefix opcode fetches are part of the ordered memory trace. Unless noted, expected values are computed from pre-instruction state and test-side arithmetic; memory addresses wrap modulo 65536.

| Suffix classification | Independent expected state and memory behavior | PC and timing |
| --- | --- | --- |
| `0xCB` | Dispatch to the already-existing full DDCB/FDCB opcode oracle. That matrix remains responsible for the displacement, indexed-CB result/flags, writeback/copy exceptions, memory trace, and effective-address wrapping. | Existing indexed-CB matrix asserts complete four-byte consumption and 20/23 T-states for one index prefix. |
| `0xED` | DD/FD does not substitute ED semantics. Execute the following ED subopcode and expected behavior independently as the ED oracle specifies; index registers and IXH/IXL/IYH/IYL remain unaffected unless ordinary ED semantics independently name state. | Add exactly 4 T-states per preceding DD/FD prefix to that ED instruction's expected timing; fetch all prefixes, ED, and subopcode in order. |
| `0xDD` or `0xFD` | Consume a repeated prefix; the last DD/FD selects IX or IY for the following instruction. Test both orderings and include further repeated prefixes in the generated cases. | Add 4 T-states per prefix, including the final selecting prefix, to the selected instruction's timing. |
| 16-bit pair substitution (`LD index,nn`, `INC/DEC index`, `ADD index,BC/DE/index/SP`) | Change only IX/IY and flags as specified. `ADD index,rr` uses the old index and selected ordinary BC/DE/SP or selected index pair; preserve S/Z/PV, clear N, derive H/C and X/Y independently. Other registers and F remain unchanged for load/inc/dec. | Include all prefix and immediate fetches. Expected totals: LD index,nn 14 T; INC/DEC index 10 T; ADD index,rr 15 T. |
| Index-half register substitution | For register-only forms, code 4/5 denotes IXH/IXL or IYH/IYL. Independently update/extract the selected half while preserving the other half. Cover `LD r,r`, `LD r,n`, `INC/DEC r`, and ALU-source forms, including self-transfer and flags. | Add the prefix cost to corresponding base form: 8 T for register LD/INC/DEC, 11 T for immediate load, and 8 T for register ALU. |
| Indexed memory substitutions | Calculate effective address as selected index plus signed displacement modulo 65536. Cover `LD r,(index+d)`, `LD (index+d),r`, `ALU (index+d)`, `INC/DEC (index+d)`, and `LD (index+d),n`; assert exact operand read/write order and full flags where modified. For the H/L transfer exceptions, the other operand is ordinary H/L, not index high/low. | Assert displacement and immediate fetches, exact PC, and totals: 19 T for LD/ALU; 23 T for INC/DEC; 19 T for `LD (index+d),n`. |
| Index stack/control substitutions | `PUSH/POP index` transfer the full selected 16-bit index; `EX (SP),index` exchanges the little-endian word at SP and selected index; `JP (index)` loads PC from the selected index; `LD SP,index` updates only SP. Assert stack/data ordering and wrapped addresses. | Exact totals including prefix: PUSH/POP 15/14 T, EX (SP),index 23 T, JP (index) 8 T, LD SP,index 10 T. |
| All other ordinary suffix bytes | Execute unprefixed/base semantics with no index substitution, preserving IX/IY and index halves. This includes instructions that use HL/H/L, e.g. `ADD HL,rr`, `LD H/L,r`, `EX DE,HL`, `JP (HL)`, and `LD SP,HL`, plus immediate, branch, stack, I/O, and HALT forms. Assert the same state and transaction behavior as the independently modeled base opcode, and no displacement fetch unless that base form itself consumes one. | Exactly base instruction timing +4 T per DD/FD prefix; PC includes prefix and base-immediate bytes. |

Every row asserts the complete main/alternate register snapshot, IX/IY, I/R where relevant, F, PC, SP, HALT and interrupt state, exact ordered memory/I/O transactions, `StepResult.TStates`, and `MachineTicks == 3*TStates`. The oracle's classification table must account for every suffix byte under both prefixes; generated case names should include prefix and suffix so a failure identifies one row directly.

### Unit test matrix, edge cases, and verification

| Area | Required cases and assertions |
| --- | --- |
| Full prefix-byte classification | Both DD and FD across suffix bytes `0x00-0xFF`; explicit CB, ED, repeated-prefix, substitution, and ignored-prefix classes. |
| Pair and half-register forms | IX/IY load/add/inc/dec, IXH/IXL/IYH/IYL load/immediate/INC/DEC/ALU use; distinct source values and preservation of unaffected halves/registers. |
| Indexed memory forms | Every register source/destination and ALU operation represented by opcodes, plus INC/DEC and immediate store. Signed negative/zero/positive displacement, 16-bit effective-address wrap, exact bus order, and H/L exceptions. |
| Stack/control forms | PUSH/POP, EX (SP),index with SP wrap, JP (index), LD SP,index; check full pair values, stack order, PC/SP, and exact timing. |
| Ignored-prefix behavior | Every suffix not in the substitution or special-prefix classes keeps base semantics and receives exactly +4 T-states for a single index prefix. Include H/L, HL, base memory, control flow, and I/O cases. |
| Prefix composition | DD/FD before ED gets prefix timing without index substitution; repeated DD/FD orderings select the last prefix; DDCB/FDCB remains covered by the existing complete indexed-CB matrix. |
| Verification commands | `go test ./internal/cpu/z80`, uncached `go test -count=1 ./...`, and `go vet ./...`. |

### Acceptance criteria

- Both DD and FD are tested against all 256 following opcode bytes with an explicit independent classification and expected semantics/timing.
- All documented IX/IY substitutions, index-half forms, indexed-memory forms, stack/exchange/jump/SP forms, and H/L transfer exceptions have full-state, transaction, PC/SP, flag, and exact timing assertions.
- Special CB, ED, and repeated-prefix behavior is explicitly classified; CB relies on the existing full DDCB/FDCB oracle, ED adds prefix timing without substitution, and repeated prefixes use the last DD/FD selector.
- All remaining suffixes assert ignored-prefix base behavior and exactly +4 T-states per single DD/FD prefix.
- Expected state and timing are independent from production decoders/helpers. Focused CPU tests, uncached repository tests, and vet are run and their outcomes reported.

### Open questions and risks

- DD/FD substitution is selective: an apparently similar H/L opcode can use index halves in register-only forms but ordinary H/L in the indexed-memory transfer exceptions. The oracle must encode those exceptions explicitly rather than infer them from one generic register map.
- Prefix byte accounting is easy to double-count around ED and repeated prefixes. Assert ordered fetches and per-prefix +4 costs using independent formulas.
- Existing DDCB/FDCB tests remain the authority for indexed-CB semantics; do not duplicate or weaken that matrix while adding the ordinary-prefix oracle.

## Current Evidence Summary

The Roadmap Tracker records independent semantic and timing oracle coverage for all base opcodes (`0x00-0xFF`), CB/DDCB/FDCB, ED, and ordinary DD/FD prefix+suffix maps. It records successful uncached `go test -count=1 ./...` and `go vet ./...` runs. This evidence is bounded by the plan's policy: timing is instruction-level, not bus-cycle timing; non-indexed `BIT n,(HL)` retains the deterministic operand-derived F3/F5 approximation; MEMPTR/WZ tracking and MEMPTR/WZ-accurate non-indexed BIT flags remain excluded. Nothing here implies broader silicon, clone, or hidden-state guarantees.