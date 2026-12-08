# Master System controllers and the Z80A

The standard Master System controller has a direction pad and two buttons, **1** and **2**. Each direction and button has its own signal wire. Pressing a control pulls its wire to ground, and the console’s I/O hardware exposes that signal as a bit the Z80A can read. These inputs are **active-low**. A pressed control reads as `0`, and a released control reads as `1`. Button 1 is also labeled **Start** on the standard pad. [Master System joypad reference](https://www.smspower.org/Development/Joypad) · [Peripheral port reference](https://www.smspower.org/Development/PeripheralPorts)

![Two Sega Master System control pads with buttons labeled 1 Start and 2. The lower-left pad has a short joystick, and the upper-right pad has a flat directional pad.](../images/sms-controllers.jpg)

*Both controllers have Buttons 1 and 2. The early model at lower left has a screw-in joystick on its directional pad. The model at upper right has a flat directional pad.* [Photo credit](../images/README.md#master-system-controller-signals)

## From the controller to the CPU

When the Z80A reads I/O port `$DC`, the console packs six signals from socket A (Player 1) and two from socket B (Player 2) into one byte. The data bus carries that byte to the Z80A, which stores it in its accumulator, register A.

![Controller signals flow from sockets A and B into port $DC. The console sends the resulting byte over the data bus to the Z80A accumulator.](../images/sms-controller-to-cpu.png)

| I/O port | Bits | Signals in bit order |
|---|---|---|
| `$DC` | 0–3 | Socket A Up, Down, Left, Right |
| `$DC` | 4–5 | Socket A Buttons 1 and 2 |
| `$DC` | 6–7 | Socket B Up and Down |
| `$DD` | 0–1 | Socket B Left and Right |
| `$DD` | 2–3 | Socket B Buttons 1 and 2 |

A game reads socket B across both ports. `IN A, ($DC)` performs an I/O read, and the console places the input byte on the data bus. `LD A, ($00DC)` performs a memory read at address `$00DC`. The Z80A uses the same physical buses for both operations and distinguishes them with control signals. The `$` prefix denotes hexadecimal. [Sega software reference manual](https://www.smspower.org/Development/SMSOfficialDocs%26num%3D5) · [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf) · [Z80A buses](03-zilog-z80a-bus.md)

## How a game reads a button

If Right on the first pad is the only control pressed across both pads, `IN A, ($DC)` loads binary `1111 0111` (`$F7`) into the accumulator. Bit 3 is zero.

```asm
    in   a, ($DC)         ; Read the controller signals
    bit  3, a             ; Set the zero flag if Right is pressed
    jr   z, move_right    ; Run the movement code if bit 3 was zero
```

Games **poll** the controllers by reading them repeatedly, often once per frame. If Right stays held, bit 3 stays zero. To detect a new press, the game can compare the current sample with the previous one stored in work RAM and look for the bit changing from 1 to 0. The movement code can then check for a wall, update the player’s position, and send new sprite coordinates to the VDP. [Peripheral port reference](https://www.smspower.org/Development/PeripheralPorts) · [Work RAM example](05-work-ram.md#how-a-game-uses-work-ram)

## How Mega Drive buttons A, B, and C relate

The letters **A** and **B** identify the Master System’s controller sockets. **A, B, and C** also happen to be the action button labels on a Mega Drive/Genesis controller. When a compatible Mega Drive pad is plugged into the Master System, ordinary input reads use these mappings. [Master System joypad reference](https://www.smspower.org/Development/Joypad) · [Mega Drive pad compatibility discussion](https://www.smspower.org/forums/19300-WrongSMSTestSuiteResultsWithMegadrivePads)

| Mega Drive button | Master System input | Reading in socket A |
|---|---|---|
| B | Button 1 | Bit 4 of `$DC` goes to zero |
| C | Button 2 | Bit 5 of `$DC` goes to zero |
| A and Start | Require a different `TH` signal state | Ordinary Master System reads see the B/C pair |

The Mega Drive pad shares signal wires between B/C and A/Start. The `TH` line selects which pair the pad reports. On supported Master System models, software can use I/O port `$3F` to configure the direction and output level of the `TH` and `TR` lines. This also lets software communicate with peripherals that use those lines. [Mega Drive controller signal discussion](https://www.smspower.org/forums/17284-WhyDontSomeGamesWorkWithTheMegaDriveController) · [Peripheral port reference](https://www.smspower.org/Development/PeripheralPorts)

## The console’s Pause button

Pressing **Pause** on the console triggers a **non-maskable interrupt (NMI)**. The Z80A starts executing the interrupt handler at `$0066`. The handler can set a flag for the main loop to act on. This path is separate from polling the pad’s Button 1, labeled Start. [Pause signal reference](https://www.smspower.org/Development/SMSCartridge) · [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf)
