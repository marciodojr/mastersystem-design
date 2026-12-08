# M14 hardware decision — SMS ROM kit

Use the [existing North American NTSC SMS II profile](00-hardware-scope-and-core-interfaces.md) with Mode 4 at 256×192, standard controls, and the SMS PSG.

## Cartridge

Use one 32 KiB image mapped at `$0000–$7FFF`. Reserve `$7FF0–$7FFF` for the Sega header. Use the export SMS region and 32 KiB size codes (`$4C` combined), with a little-endian 16-bit sum of bytes `$0000–$7FEF` and deterministic `$FF` padding. Reject linked ROM data that overlaps the header or lies outside the payload, and check that reset starts at `$0000`. Use work RAM at `$C000–$DFFF` for runtime data and stack. This baseline needs no mapper writes, cartridge RAM, or switched banks. Reserve support for larger banked projects for a separately verified extension.

## Graphics and audio

- A Mode 4 tile is 8×8 pixels, with indices 0–15. Export 32 bytes per tile, four bitplane bytes per row in low-plane-first order, with bit 7 at the left. A palette export is 16 bytes in SMS CRAM order, one 6-bit color per byte with red in bits 0–1, green in 2–3, and blue in 4–5. The sample uses the background palette.
- The PSG offers three tone channels and one noise channel with per-channel attenuation. Export effects at one step per completed NTSC VDP frame. Schedule playback from the ROM's frame timing. Derive preview durations from the [machine timing profile](../architecture.md), independent of desktop refresh. Use PSG latch/data semantics for tone, noise, and attenuation writes.
- Use [devkitSMS](https://github.com/sverx/devkitSMS/) for the build workflow reference. Use SMS Power's [ROM header](https://www.smspower.org/Development/ROMHeader), [VDP](https://www.smspower.org/Development/315-5246), and [PSG](https://www.smspower.org/Development/SN76489) references and the repository's device tests for independent checks. The initial scope has no additional repository dependency. Revisit devkitSMS-linked repositories if advanced scrolling, input, or audio enters scope.
