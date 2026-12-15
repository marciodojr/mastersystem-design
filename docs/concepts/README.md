# Contributor Learning Path

Start here if you are new to Go, the Master System, the emulator, or the ROM kit. Each page links to the relevant implementation or project decisions. The [contribution guide](../../CONTRIBUTING.md) covers setup and a first change. The [user manual](../user-manual.md) covers running the emulator and building ROMs.

## Suggested Order

1. [Go for contributors](11-go-for-contributors.md): modules, packages, interfaces, errors, tests, and a ROM-free cartridge test.
2. [Master System overview](00-mastersystem-overview.md): the CPU, memory, graphics, sound, input, and how they fit together.
3. [ROM images](07-rom-images.md) and [cartridges and mapping](04-zilog-za80a-and-cartridge.md): the data a cartridge supplies and how the CPU accesses it.
4. [Z80A CPU](01-zilog-z80a-cpu-overview.md), [clock frequency](02-zilog-z80a-frenquency-discussion.md), [bus](03-zilog-z80a-bus.md), and [work RAM](05-work-ram.md): processor and memory foundations.
5. [Controllers](06-controllers.md), [video and the VDP](08-video-and-vdp.md), and [PSG and audio](09-psg-and-audio.md): input, pictures, and sound, with test examples.
6. [Machine timing and interrupts](10-machine-timing-and-interrupts.md): how CPU steps, device time, and interrupt requests interact.
7. [Ebitengine and the frontend](12-ebitengine-frontend.md): how a host window, controls, graphics, and audio connect to the emulated machine.
8. [From source code to an SMS ROM](13-from-source-to-sms-rom.md): how Z80, SDCC, devkitSMS, and the Go-to-Z80 compiler fit into the build workflow.
9. [Developing the Go pickup demo](14-developing-the-go-pickup-demo.md): editable assets, cartridge builds, the frame loop, and emulator verification.
10. [Developing SMS ROMs in your own Go project](../guides/developing-roms-in-your-own-project.md): install the kit from a published version and build a ROM in a separate Go module.
11. [Tiles, palettes, and video memory](16-tiles-palettes.md) explains indexed art, tile exports, and cartridge capacity. [Tile editor guide](../guides/smstile.md)
12. [PSG steps, frames, and sound settings](17-steps-frames.md) explains channel settings and effect timing. [Sound editor guide](../guides/smssound.md)
13. [Master System video modes and Mode 4](18-master-system-video-modes.md) explains the legacy modes and the graphics format used by the kit.
14. [The asset library](19-the-asset-library.md) explains tile and audio roles, generated candidates, published entries, and ROM exports.
15. [Checking a Master System ROM with Genesis Plus GX](20-independent-rom-validation.md) explains how to compare the same cartridge in two emulators and separate those results from console testing. The optional independent replay uses a local core.
16. [How a Master System game can use 1 MiB of ROM](21-rom-banking.md) follows a forest tile from bank 63 into video memory.
17. [Choosing filters and palettes for artwork import](22-artwork-import-filters.md) proposes experiments to measure image quality and tile usage.

## Scope and Evidence

The existing CPU, memory, controller, cartridge, and ROM pages explain console concepts. The video, audio, machine-timing, Go, and frontend pages fill gaps between those concepts and the current code. Hardware references, implementation choices, and passing synthetic tests are different kinds of evidence: no learning example claims full hardware accuracy, audible host output, or general ROM compatibility. See [known accuracy limits](../compatibility/known-issues.md).

The exercises include commands and expected `PASS` results for existing tests. They need no supplied ROM file, window, GPU, or physical audio device. The Go ROM tests build their own images. Building frontend tests can still require native development packages. See the [contributor setup](../contributor-setup.md).
