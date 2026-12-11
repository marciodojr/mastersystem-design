# M14 tooling decision and asset contracts

## Build workflow and ownership

Use the root Go module. Put executables at `cmd/smsbuild`, `cmd/smstile`, and `cmd/smssound`. Place kit code under `internal/romkit` and source-only samples under `romkit/examples`. Keep encoding and build packages independent of Ebitengine. Kit packages and emulator packages should have no imports across this boundary. Run emulator checks separately against the generated images.

- `internal/romkit/rombuild` owns project loading, asset embedding, SDCC invocation, and cartridge packaging. Its external Go tests build sample ROMs and render them through the emulator.
- `internal/romkit/tile` owns the headless tile project format and asset exports.
- `internal/romkit/tileeditor` owns the Ebitengine tile editor and uses the headless tile package.
- `internal/romkit/sound` owns the headless PSG project format, export, and PCM preview. `internal/romkit/soundeditor` connects them to the Ebitengine editor.

The build command takes a versioned JSON project manifest containing ordered source paths and named asset exports relative to the project directory. It generates C byte arrays with stable identifiers and lengths, compiles C for Z80, assembles startup and other assembly sources, links to Intel HEX, and writes a deterministic 32 KiB ROM. Keep generated files in an explicitly ignored build directory. Validate paths, duplicate asset identifiers, input lengths, and image capacity. Use linear asset placement for the first cartridge profile and report overflow. Add bank packing when a banked profile has its own decisions and tests.

| Component | Decision and license |
|---|---|
| [SDCC 4.5.0](https://sourceforge.net/p/sdcc/wiki/SDCC%204.5.0%20Release/) | External Z80 compiler, assembler, and linker. Upstream lists GPL tool components and runtime GPL with linking exceptions. M15 must record the exact installed build and inspect the notices of any runtime objects linked into the sample. |
| [devkitSMS](https://github.com/sverx/devkitSMS/) | Reference for the SDCC pipeline, SMS runtime conventions, ROM packaging, and asset packing. Implement the scoped startup, runtime helpers, and host tooling locally. The upstream tree is a reference only, with no vendored code or binary dependency and therefore no build pin. |
| [Ebitengine v2.9.8](https://github.com/hajimehoshi/ebiten/tree/v2.9.8) | Keep the existing module pin for both editors. Preserve dependency notices as applicable to distributed host binaries. |
| Kit source and examples | Use original code and assets under repository terms. Record separate terms before incorporating third-party material. |

The [devkitSMS inventory](https://github.com/sverx/devkitSMS/blob/master/LICENSES.txt) describes constituent terms. The [SMS startup source](https://github.com/sverx/devkitSMS/blob/master/crt0/src/crt0_sms.s) carries GPL-2.0-or-later with a specific linking exception. SMSlib's bundled routines have their own notices. If a later milestone selects any upstream code, pin the exact revision and review the affected files and output obligations first.

## Asset interfaces

- **Tile project.** Versioned JSON with a 16-entry palette of packed CRAM values and an ordered tile list. Each tile is 64 indices in row-major order. Export an ordered concatenation of 32-byte planar tiles and a separate 16-byte palette. The builder accepts these files under distinct asset types and embeds them unchanged.
- **Workspace Map references.** Base and scenery cells saved by smsengine use a positive `tileId` from `tiles.catalog.slots`. A cell may also carry its transform, palette, and priority. Legacy integer cells and objects with a zero-based `tile` field still load. The ROM builder resolves IDs to current slots before encoding Mode 4 artwork and reports the cell coordinates when an ID is missing or beyond the background pattern range.
- **Sound project.** Versioned JSON with an ordered list of steps. Each step has a positive integer duration in NTSC frames and a list of complete semantic channel updates. Tone periods use 1–1023, noise uses the PSG's three-bit control value, and attenuation uses 0–15. Unspecified channels hold their current state. Start playback with all channels muted and mute them again at end.
- **Sound export.** Sequence of records, each containing one byte of duration (1–255 frames), one byte of PSG write count, and that many raw PSG bytes. Split longer durations into a first record with writes and continuation records with no writes. A single zero duration byte terminates playback. Apply writes at the start of each record in channel order, using complete latch/data pairs for tone periods. Initialize and mute at termination in the player. Validate record lengths and the terminator before embedding. The preview and target runtime use the same step timing and write order.

## Validation handoff

M15 checks clean-build hashes, header and bounds, and a known display pattern. M16 checks planar encoding with known pixel positions and displays exported graphics. M17 checks PSG register writes, timing, and termination against known sequences, and checks sound preview on the desktop. M18 builds a sample from both exports and checks frame output, logical controller input, and PSG output. Track generated images by hash and source revision in the development records. Use the existing ignored ROM policy for acquired fixtures. A separate map editor or tracker is outside the initial deliverables unless integration demonstrates a concrete gap.
