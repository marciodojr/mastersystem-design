# M24 hardware decision — Go-only workflow migration

Keep the [M20 North American NTSC Master System II target](20-go-rom-target.md), with a fixed 32 KiB ROM at `$0000–$7FFF`, a generated Sega header at `$7FF0`, generated startup and interrupt vectors, and the existing static RAM and stack limits. The maintained examples require neither bank switching nor cartridge RAM. Preserve the [M22 Mode 4, input, and PSG decisions](22-go-sms-apis.md) and the [M23 pickup behavior](23-go-pickup-demo.md). The existing Go ROM APIs and editor formats are sufficient for this migration.

| Sample | Expected behavior |
|---|---|
| Mode 4 starter | Initialize Mode 4 with `FillScreen`, then use the existing tile and palette operations to reproduce the repeated 8×8 red and green pattern. Even tile rows start with four red pixels followed by four green pixels. Odd tile rows reverse the colors. |
| Tile export | Upload the first exported 8×8 pattern and its background palette. Repeat it across the completed 256×192 frame. Compare pixels against the original project color indices and palette. |
| PSG export | Start the supplied effect once and call `StepEffect` once per VBlank. Verify the effect timing and silence after its terminator through the existing emulator PCM samples. |

The Mode 4 name table already references tile 0 after `FillScreen`. Replacing tile 0 once updates every cell, so both video examples can apply their pattern and palette during VBlank without rewriting the whole name table during active display. Keep initialization and once-per-frame PSG timing within the existing startup and API responsibilities.

Use completed emulator frames and PCM for regression checks. A version 2 build must preserve the observed output and cartridge constraints even though the generated code and layout differ from the C and assembly samples. Retain devkitSMS as the historical hardware-programming reference described in the [M14 tooling decision](../rom-development/14-kit-tooling-and-asset-contracts.md). The Go compiler supplies the active build, startup, and linking path. This migration requires no new emulator behavior or physical-console claim.
