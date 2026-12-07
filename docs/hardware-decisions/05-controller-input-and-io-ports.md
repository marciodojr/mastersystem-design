# Milestone 5: Controller Input and I/O Ports

**Status:** Recommended hardware and implementation decisions for Milestone 5; controller and system I/O behavior is not implied as implemented.
**Scope:** SMS II / NTSC, two standard digital controllers, the controller-related system I/O register, and machine-level routing alongside the existing VDP ports.
**Roadmap status:** This record does not change the roadmap status.

## Decision Summary

Implement two independent standard two-button controller inputs, sampled through the SMS `$DC` and `$DD` input-port registers and their mirrors. Keep frontend input as logical button state. Convert pressed controls to low bits at read time. Add the `$3F` I/O control register for TH/TR direction and output levels, including TH readback on `$DD`; initialize its direction bits as inputs. Compose the input/system-port handler with the existing VDP router at the machine boundary, using access direction and address decode to avoid device overlap. Keep absent or unimplemented reads deterministic at `$FF` and ignore unimplemented writes.

No additional decision blocks this milestone. Pause/NMI, reset-button behavior for other console models, lightgun-specific TH latching/optical behavior, PSG writes, and optional peripherals are outside the approved baseline. V/H counter reads were initially deferred and are now specified by the [2026-12-06 counter addendum](2026-12-06-vh-counter-reads.md); this follow-on does not change this milestone's roadmap status.

## Repository Evidence and Boundaries

- [Roadmap](../roadmap.md) requires emulated controller/system I/O state, a host-independent input API, and tests for reads, writes, and transitions. It does not require Pause handling or peripheral support.
- [Architecture](../architecture.md) assigns logical input and emulated ports to `internal/input`, host input collection to `internal/frontend`, and device wiring to `internal/emulator.Machine`.
- [Controller contract](../../internal/input/controller.go) already defines `Port1`/`Port2`, logical direction and Button1/Button2 flags, `ControllerState`, and `ControllerSink.SetState`. It contains no port-register or electrical behavior yet.
- [Machine I/O router](../../internal/emulator/machine.go) currently forwards `$80-$BF` to the VDP: even ports select data and odd ports select control on writes/status on reads. The machine installs that router as the system bus's single CPU I/O handler.
- [CPU I/O contract](../../internal/cpu/z80/bus.go) presents independent 8-bit port reads and writes. The [system bus](../../internal/bus/system.go) returns `$FF` when no I/O handler exists and otherwise delegates all I/O.
- The selected initial profile is SMS II / NTSC; the existing machine and VDP operate at instruction-step boundaries. This milestone should not imply cycle-accurate port timing.

These are repository contracts and evidence, not proof that the planned input behavior exists. No implementation or verification status is changed here.

## Sourced Hardware Facts

The statements below describe hardware. SMS Power's development pages are technical/reverse-engineered references; the hosted Sega Software Reference Manual is primary-source documentation for the Mark III and earlier family behavior, so model-specific differences are called out rather than generalized silently.

### Standard controller signals and port reads

- SMS hardware provides two controller connectors, conventionally named port A and port B. Each standard pad has Up, Down, Left, Right, Button 1 (TL), and Button 2 (TR). Button 1 is also labeled Start on the standard SMS pad; it is not an additional independent signal.
- The input lines are active-low: an unpressed/disconnected line reads high, and a pressed button pulls its signal low. The host-facing button representation should therefore remain logical/pressed state; port bits are its electrical inverse.
- The conventional input mapping is:

| Port | Bit | Signal |
| --- | ---: | --- |
| `$DC` | 0 | Port A Up |
| `$DC` | 1 | Port A Down |
| `$DC` | 2 | Port A Left |
| `$DC` | 3 | Port A Right |
| `$DC` | 4 | Port A Button 1 / TL |
| `$DC` | 5 | Port A Button 2 / TR |
| `$DC` | 6 | Port B Up |
| `$DC` | 7 | Port B Down |
| `$DD` | 0 | Port B Left |
| `$DD` | 1 | Port B Right |
| `$DD` | 2 | Port B Button 1 / TL |
| `$DD` | 3 | Port B Button 2 / TR |
| `$DD` | 4 | Reset input on some original Master System models; absent on SMS II |
| `$DD` | 5 | Cartridge CONT signal; not a standard controller button |
| `$DD` | 6 | Port A TH input/readback |
| `$DD` | 7 | Port B TH input/readback |

- `$3F` controls the four controller-port TR/TH lines. Bits 0-3 are directions (`1` input, `0` output); bits 4-7 are output levels (`1` high, `0` low):

| Bit | Meaning |
| ---: | --- |
| 0 | Port A TR direction |
| 1 | Port A TH direction |
| 2 | Port B TR direction |
| 3 | Port B TH direction |
| 4 | Port A TR output level |
| 5 | Port A TH output level |
| 6 | Port B TR output level |
| 7 | Port B TH output level |

- For ordinary SMS/SMS II hardware, software can drive TH and read its level on the corresponding `$DD` bit. TH transitions are also used by particular peripherals, including lightguns, for V/H counter latching. Japanese Master System hardware has a documented TH-output/readback difference, outside this North American SMS II target.
- The SMS I/O map mirrors `$3F` at odd addresses `$01-$3F`, `$DC` at even addresses `$C0-$FE`, and `$DD` at odd addresses `$C1-$FF`. Conventional addresses remain `$3F`, `$DC`, and `$DD`.
- `$3E` is memory/media control. Its semantics and address are separate from `$3F`; the SMS II controller path in scope here uses `$3F`, `$DC`, and `$DD`. Full memory/media gating remains outside this milestone.
- The Mark III manual describes Pause as an edge-triggered `/NMI` source that enters the Z80 handler at `$0066`. Pause is separate from controller Button 1 and from reads of `$DC/$DD`. SMS II does not have the original Master System's polled reset button; its `$DD` reset signal reads as unpressed.

### I/O ownership relevant to machine routing

- SMS I/O decode is separate from memory decode. The relevant standard regions are `$80-$BF` for mirrored VDP data/control/status, `$C0-$FF` for mirrored controller reads (with `$DC/$DD` as the standard addresses), and odd `$01-$3F` for `$3F` control writes.
- `$40-$7F` is used for PSG writes; `$7E/$7F` reads are V/H counter values. Direction ownership is now specified by the [counter addendum](2026-12-06-vh-counter-reads.md), while PSG write implementation remains in Milestone 6.
- A VDP access, controller read, system-control write, PSG write, or counter read is selected by both port decode and transaction direction. A single blanket “unhandled range” rule must not steal a port whose other direction belongs to a later device.
- Hardware open-bus values are not generally established by the sources as a universal fixed `$FF` value. Unconnected controller lines specifically read high; other undriven bus values can depend on hardware and electrical conditions.

## Project Policies and Recommended Defaults

These choices make the initial emulator deterministic; they are not claims about physical power-on state or analog line contention.

### Input state and active-low encoding

- Preserve the existing host-independent `ControllerSink` contract. The frontend submits a complete logical held-button state separately for `Port1` and `Port2`; the frontend owns key/gamepad mapping. No host key codes or frontend types enter the hardware package.
- Map `Port1` to connector A and `Port2` to connector B. Map `Button1` and `Button2` to TL and TR respectively. Do not add a separate Start input because the standard SMS pad has no separate Start wire.
- Start from all buttons released (`$FF` for both controller bytes). For each read, begin with all bits high and clear the bit for every pressed direction/button. State updates take effect on the next port read; no extra debounce, edge queue, or frame sampling is required. This is a stable emulator boundary policy, not a claim about switch bounce or frontend event timing.
- For SMS II, report `$DD` bit 4 high because no polled reset button is present. Report bit 5 high for the baseline 8-bit machine because no cartridge CONT device is modeled. These bits are not exposed as standard controller buttons.

### `$3F` direction and line state

- Reset `$3F` to `$FF`: all four line directions are inputs and the output latches are high. This is the recommended deterministic, input-only startup state consistent with SMS Power's compatibility guidance; exact physical register power-on state is not asserted.
- Writes to any mirrored `$3F` address replace the direction and output-level register. Reads from `$3F` and its mirrors use the deterministic undriven-read value `$FF`; `$3F` is treated as write-only for this scope.
- On `$DD`, a TH bit configured as input reads the attached line; with no TH-capable optional peripheral attached, that line is high. A TH bit configured as output reads the corresponding `$3F` output latch. Effective TH transitions are forwarded to the VDP for H-counter capture as specified by the counter addendum; lightgun-specific optical behavior remains out of scope.
- Treat TR similarly for the line level: when configured as input, the standard pad's Button 2 line is high unless pressed; when configured as output, `$DD` bit 3 (port B) or `$DC` bit 5 (port A) reads the output latch. This deterministic line-resolution rule avoids modeling electrical contention between a driven line and a pressed switch. Ordinary gamepad behavior uses TR as an input.
- Input direction and output level are independent fields. Updating a controller state must not rewrite `$3F`, and writing `$3F` must not mutate logical button state.

### Port defaults and machine-level composition

- Compose a machine-owned I/O dispatcher that preserves device ownership: route the existing `$80-$BF` VDP behavior unchanged; route mirrored `$3F` writes and `$DC/$DD` reads to controller/system input state; route `$40-$7F` reads to VDP counters by parity and writes to the PSG. The dispatcher may be implemented as a router or another existing-style composition; this record does not mandate concrete types.
- Decode per access direction. VDP reads/writes keep the current mirror pattern. Controller registers are reads; `$3F` is a write. Unclaimed reads return `$FF`; unclaimed writes are ignored. This is the existing repository's deterministic no-handler policy generalized to the machine router, not an electrical open-bus claim.
- Treat `$3E` as not implemented by this milestone: its writes are ignored and reads return `$FF`. Do not confuse it with `$3F` or claim that SMS II needs a `$3E` joystick-enable write. If memory/media gating is later implemented, it belongs to system memory/bus ownership.
- Keep PSG writes explicitly unhandled/no-op until Milestone 6. The prior `$FF` read fallback for `$7E/$7F` is superseded by the counter addendum: even reads in `$40-$7F` belong to the V counter and odd reads to the H counter, while writes remain PSG-owned. `$3F` remains input/I/O-owned; effective TH transitions are forwarded to the VDP for H capture. Lightgun-specific behavior remains deferred.
- Reset the emulated controller state to released and `$3F` to `$FF` as part of machine reset. Reset is machine lifecycle behavior, not a controller-port input and not caused by SMS II `$DD` bit 4.

### Pause, reset, and NMI boundary

- Do not add Pause to `ControllerState` and do not implement Pause as a polled `$DC/$DD` bit. Hardware Pause is a separate edge-triggered NMI input, distinct from maskable VDP `/INT` and ordinary controller buttons.
- NMI handling is out of scope and does not block standard controller I/O. The current [CPU](../../internal/cpu/z80/cpu.go) exposes `/INT` but no NMI input or `$0066` NMI-entry behavior. Correct Pause support therefore requires a separately scoped CPU/machine change; do not simulate it by raising `/INT`, jumping the PC from the input package, or calling `Machine.Reset`.
- Keep SMS II reset-button behavior out of the input API. Other model reset-button semantics can be considered with a future hardware-profile change.

## Deferred Scope

- Pause-button NMI generation and CPU NMI acceptance/return behavior.
- Original Master System polled reset input and model-specific reset behavior; SMS II has no such button.
- Light Phaser and other lightguns, including optical detection, light-pulse inputs, peripheral-specific latch enables, and screen-position accuracy. Basic H-counter capture on effective TH transitions is specified by the counter addendum.
- V/H counter reads are covered by the follow-on counter addendum; lightgun-specific optical support, precise beam/raster capture, border timing, and sub-instruction I/O timing remain deferred.
- PSG writes at `$40-$7F`, including `$7F`; YM2413/FM ports and audio control.
- Sports Pad/trackball, paddles, Mega Drive multi-button modes, 3D glasses, cartridge CONT peripherals, and other optional devices.
- Full `$3E` memory/media-enable behavior, external-slot arbitration, electrical contention, analog floating-bus/open-bus emulation, and sub-instruction CPU/I/O timing.

These items are deferred, not claims that the hardware lacks them or that no software uses them. None is needed for the Milestone 5 standard two-controller port-read exit criterion.

## Synthetic Verification Guidance

Use generated ROM bytes and logical input injection only; tests must not require commercial ROMs, a frontend, a window, or audio output.

- **Released defaults:** after construction/reset, verify `$DC == $FF`, `$DD == $FF`, and `$3F` reads as the chosen `$FF` fallback. Verify both logical controller states are released and independent.
- **Button mapping and polarity:** press each of the six buttons/directions on each controller independently and assert exactly its documented bit clears while all other bits stay high. Check representative simultaneous presses, including the example Port A Right-only result `$F7` at `$DC`.
- **Port mirrors:** compare reads through every even address `$C0-$FE` with `$DC`, every odd address `$C1-$FF` with `$DD`, and writes to every odd `$01-$3F` alias with `$3F`. Include boundary addresses and ensure reads/writes in other directions do not accidentally alias a controller operation.
- **TH/TR control:** verify reset direction bits are inputs; write patterns that independently configure all four direction bits and all four output levels; verify input-mode button reads remain active-low, output-mode TR reads the latch, TH output is visible in `$DD` bits 6/7, and effective TH output transitions capture H at the defined instruction-step boundary. Verify `$3F` writes do not alter held buttons and input updates do not alter `$3F`.
- **Absent system signals:** assert `$DD` bits 4 and 5 remain high in the baseline regardless of controller state. Confirm there is no separate Start or Pause bit.
- **Reset/replay:** hold buttons and modify `$3F`, reset the machine, then verify released inputs, `$3F == $FF` internal reset policy, unchanged ROM startup, and deterministic replay of a synthetic sequence.
- **Machine routing:** execute a small synthetic CPU program using `IN`/`OUT` (or use the system port boundary) to read controller mirrors and write `$3F`. Verify the VDP's `$80-$BF` aliases and existing command/data behavior remain unchanged. Verify `$3E` and unimplemented reads use `$FF`, unimplemented writes are no-ops, PSG writes do not mutate VDP/controller state, and `$40-$7F` reads route by parity to the VDP counters once the addendum is implemented.
- **Instruction-step timing:** change logical input between machine steps and verify the next CPU port read observes that state; do not assert sub-instruction arrival timing or analog switch behavior.

These checks establish the deterministic project contract. They do not prove commercial-game compatibility, every SMS board revision, optional peripheral behavior, analog electrical characteristics, or cycle-accurate input sampling. Pause/NMI tests belong with a future CPU/machine NMI scope.

## References

### Hardware references

- [SMS Power: Peripheral Ports](https://www.smspower.org/Development/PeripheralPorts) — `$3F` TH/TR direction and output bits, `$DC/$DD` layouts and mirrors, active-low input levels, and model-specific caveats.
- [SMS Power: Joypad](https://www.smspower.org/Development/Joypad) — standard pad's Up/Down/Left/Right/TL/TR connections, Button 1/Start label, and active-low behavior.
- [SMS Power: I/O Port Map](https://www.smspower.org/Development/IOPortMap) — access-direction-aware port assignments and mirrored VDP/controller/PSG/counter ranges.
- [Sega Software Reference Manual for the Mark III, hosted by SMS Power](https://www.smspower.org/Development/SMSOfficialDocs%26num%3D5) — original-family I/O port tables, `$3F` register, Pause NMI at `$0066`, and peripheral descriptions. It documents Mark III behavior; SMS II distinctions above are taken from the SMS Power model-specific pages.
- [SMS Power: Reset Button](https://www.smspower.org/Development/ResetButton) — original Master System reset input versus SMS II's absent/unpressed reset signal.
- [SMS Power: Interrupt Mechanism](https://www.smspower.org/Development/InterruptMechanism) — edge-triggered `/NMI`, `$0066` entry, and distinction from level-sensitive `/INT`.
- [SMS Power: Port `$3E`](https://www.smspower.org/Development/Port3E) — memory/media-enable port and model-specific bit meanings; distinct from controller I/O control at `$3F`.

### Project references

- [Roadmap](../roadmap.md), [architecture](../architecture.md), and [controller concepts](../concepts/06-controllers.md) — milestone goals, ownership boundaries, and existing explanatory mapping.
- [Controller API](../../internal/input/controller.go), [machine router](../../internal/emulator/machine.go), [CPU I/O boundary](../../internal/cpu/z80/bus.go), and [system bus](../../internal/bus/system.go) — current contracts to preserve and extend.
- [Milestone 0 decision](00-hardware-scope-and-core-interfaces.md), [Milestone 1 decision](01-cartridge-memory-system-bus.md), and [Milestone 4 decision](04-vdp-and-video-output.md) — selected profile, memory/I/O separation, current VDP aliases, timing granularity, and deferred counter/peripheral boundaries.