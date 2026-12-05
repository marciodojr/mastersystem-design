# Zilog Z80A clock frequency and regional timing

The Sega Master System’s **Z80A runs at about 3.58 MHz on NTSC consoles and 3.55 MHz on typical European PAL consoles**. That’s only about a **0.9% difference in CPU speed**. The bigger difference is how often the video hardware finishes a frame. [SMS Power clock rates](https://www.smspower.org/Development/ClockRate)

## What 3.58 MHz means

A CPU clock of 3.58 MHz gives the Z80 about **3.58 million clock periods per second**. Zilog calls each clock period a **T-state**. Instructions take several T-states. For example, `LD A, $12` takes **7 T-states**, or about **1.96 microseconds** on an NTSC Master System. The same instruction takes the same number of T-states on both systems, but those T-states are slightly longer on a typical European PAL console. [Zilog Z80 CPU User Manual](https://www.zilog.com/docs/z80/um0080.pdf) · [Sega Master System service manual](https://www.smspower.org/Development/SegaMasterSystemServiceManual)

## How the systems differ

| System | Z80 clock | Total scanlines per frame | Frames per second |
|---|---:|---:|---:|
| **NTSC**, used in North America and Japan | ≈3.580 MHz | 262 | ≈59.92 |
| **Typical European PAL** | ≈3.547 MHz | 313 | ≈49.70 |
| **Brazilian TecToy PAL-M** | ≈3.58 MHz | 262 | ≈60 |

These are common timing configurations. Some board revisions combine them differently. For example, French RGB models use an NTSC-rate oscillator with the VDP set to 50 Hz timing. [MAME Master System hardware definitions](https://github.com/mamedev/mame/blob/master/src/mame/sega/sms.cpp) · [French RGB timing](https://consolemods.org/wiki/Master_System%3AConvert_PAL_System_to_NTSC)

## Why the regional versions exist

Sega made regional versions because the TVs people already owned expected different analog signals. Those standards predated the console by decades and combined two choices. [BBC Engineering’s analog TV standards reference](https://www.bbceng.info/Technical%20Reviews/World-tv-standards/World%20Analogue%20Television%20Standards%20and%20Waveforms.html) · [Master System model differences](https://consolemods.org/wiki/Master_System%3AMaster_System_Model_Differences)

- **Picture timing.** Early black-and-white television systems generally chose scan rates close to their electrical grid frequency. North America standardized on roughly 60 fields per second, while much of Europe used 50. Color broadcasting preserved compatibility with existing black-and-white sets, so the two timing families survived.
- **Color encoding.** NTSC and PAL use different methods to carry color in the analog signal. Brazil adopted **PAL-M**, combining PAL color encoding with the 525-line, roughly 60 Hz broadcast timing family. That is why a Brazilian TecToy Master System runs at roughly the same frame rate as a North American one. [BBC Engineering’s analog TV standards reference](https://www.bbceng.info/Technical%20Reviews/World-tv-standards/World%20Analogue%20Television%20Standards%20and%20Waveforms.html) · [TecToy PAL-M hardware](https://www.smspower.org/Development/BrazilianMasterSystemTECTOYPOWERBASEPAL-M)

## How the CPU clock relates to the picture

A crystal oscillator provides the reference clock. Typical NTSC and European PAL boards use slightly different oscillator frequencies, which accounts for the small CPU speed difference. In the North American NTSC Master System II profile used by this project, the **10.738635 MHz** reference gives **three reference ticks per Z80 T-state** and **two per video dot**. [Sega Master System service manual](https://www.smspower.org/Development/SegaMasterSystemServiceManual) · [Project architecture](../architecture.md)

```mermaid
flowchart LR
    Clock["10.738635 MHz reference clock"] -->|Divide by 3| CPU["Z80 · 3.579545 MHz"]
    Clock -->|Divide by 2| Video["VDP dot clock · 5.369318 MHz"]
    Video --> Line["342 dots per scanline"]
```

A scanline takes **228 Z80 T-states** in both standard NTSC and European PAL timing. The PAL VDP draws **51 more scanlines per frame**. In the usual 192-line mode, all of those added scanlines fall outside the active picture. That gives the CPU **71,364 T-states per PAL frame** and **59,736 per NTSC frame**. The PAL CPU gets more time between frame interrupts because each frame lasts longer. [VDP display timing reference](https://github.com/franckverrot/EmulationResources/blob/master/consoles/sms-gg/Sega%20Master%20System%20VDP%20documentation.txt) · [SMS Power raster timing discussion](https://www.smspower.org/forums/8474-RasterizationTiming)

If a game moves a sprite **one pixel per frame**, it travels about **60 pixels per second on NTSC** and **50 on European PAL**. A game can compensate by adjusting movement for elapsed time. An emulator’s hardware profile needs both the CPU clock and the VDP scanline count because both affect when the game sees its next frame interrupt.
