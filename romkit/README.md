# SMS ROM development kit

Build original Sega Master System cartridges using the Go host tools in this repository. The initial target is a fixed 32 KiB cartridge for the North American NTSC SMS II. Version 2 projects use Go source. Legacy version 1 projects use C and Z80 assembly.

The v1.2.0 kit focuses on the tools and the workflow from assets and source to a testable ROM, using devkitSMS as a reference. The pickup demo exercises that workflow. Later releases will address game-logic helpers and reusable libraries of tiles and sound effects.

For the background and a comparison of both build paths, see [From source code to an SMS ROM](../docs/concepts/13-from-source-to-sms-rom.md).

## Build the first Go ROM

The v1.3.0 development checkout supports [version 2 Go manifests](examples/gofill/project.json) for Go ROM projects. The builder uses Go only for these projects. The [Go ROM contract](../docs/rom-development/20-go-rom-contract.md) documents the source subset, hardware target, and asset support.

```sh
go run ./cmd/smsbuild -o romkit/build/gofill.sms romkit/examples/gofill/project.json
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoFillROM$'
```

The test compares all 49,152 pixels with solid green and checks matching ROM bytes across two clean builds. Use the [user manual](../docs/user-manual.md#try-the-first-go-rom) to launch the sample. The version 1 samples below still use SDCC.

For the next example, [build a Go ROM with tile and sound exports](../docs/user-manual.md#use-tile-and-sound-exports-in-a-go-rom). Run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoROMAssets$'` to verify its video, input, and sound without SDCC.

## Build the Mode 4 starter

Use Go as specified in [go.mod](../go.mod) and put SDCC 4.5.0 and its Z80 tools and libraries on your path. On Ubuntu 26.04.1 amd64, the verified packages are `sdcc=4.5.0+dfsg-4` and `sdcc-libraries=4.5.0+dfsg-4`. See the [upstream SDCC release](https://sourceforge.net/p/sdcc/wiki/SDCC%204.5.0%20Release/) for other distributions. Use matching compiler, assembler, linker, and library packages.

From the repository root:

```sh
sdcc --version
go run ./cmd/smsbuild -o romkit/build/mode4.sms romkit/examples/mode4/project.json
go test -count=1 -v ./internal/romkit/rombuild -args -verify-starter
```

The opt-in test builds the starter in two fresh directories and checks the cartridge and every pixel of the red and green pattern in the headless emulator. It also checks that the builder preserves asset bytes, renders a tile export, and plays a PSG export on schedule. To see the pattern in a window, use the emulator with its [desktop prerequisites](../docs/contributor-setup.md):

```sh
go run ./cmd/mastersystem romkit/build/mode4.sms
```

The kit build and headless check require no desktop. `romkit/build/` is ignored by Git. Keep all generated ROM images untracked, including those written to another directory with `-o`.

## Create a project

Copy the [starter sources](examples/mode4/), including the reset and startup assembly. Replace the C entry point with your own `void main(void)`. The starter keeps interrupts disabled and halts when `main` returns. Its startup initializes SDCC's ordinary C static data. The linker starts code at `$0100` and static RAM at `$C000`, with static RAM limited to `$C000–$CFFF` to leave stack space. The reset entry and interrupt vectors are in the startup source.

In your `project.json`, set `"version": 1` and list `.s`, `.asm`, and `.c` source paths in link order, with the startup first. Paths are relative to the manifest directory. An optional `assets` array lists objects such as `{"name":"level_tiles","type":"tiles","path":"graphics/level.bin"}`. Use the types `tiles`, `palette`, and `psg` for the [agreed export formats](../docs/rom-development/14-kit-tooling-and-asset-contracts.md#asset-interfaces). Include `sms_assets.h` from C to access the generated constant arrays and their lengths via `sizeof`. Choose valid, distinct C identifiers.

The builder links the payload, fills unused bytes with `$FF`, and writes the export SMS header and checksum. Programs and their assets must fit before the reserved header at `$7FF0`.

## Draw and use Mode 4 tiles

Use the [desktop prerequisites](../docs/contributor-setup.md) to run the standalone tile editor. It needs Go and the desktop environment. The version 1 tile demo below uses SDCC. The Go tile-and-sound example above uses the same exports with a version 2 manifest.

```sh
go run ./cmd/smstile -project romkit/build/tile-project.json
```

Select one of the 16 palette entries and use the R, G, and B buttons to set its component levels. Paint or drag with the left mouse button and pick the index under the pointer with the right button. The isolated and repeated previews update immediately. Use **Add tile** and the tile strip to edit an ordered set. All tiles share the palette.

Select a tile and use **Move left** or **Move right** to change its position in the export.

The user manual's [pickup gem walkthrough](../docs/user-manual.md#try-a-pickup-gem) includes an 8×8 pattern to draw and a finished project to open.

**Save** writes the editable project. **Reopen** reloads it from disk. **Export** creates a fresh `tiles-…` snapshot beside the project and prints its path. Each snapshot has `tiles.bin` and `palette.bin`. Use `-export-dir` to choose another parent directory. Ctrl+S, Ctrl+O, and Ctrl+E also trigger these actions.

To repeat the first exported tile across a ROM screen, copy the Mode 4 tile example into the export snapshot, then build it. Replace the value of `snapshot` with the path shown by the editor:

```sh
snapshot=romkit/build/tiles-1234567890
cp romkit/examples/mode4/{startup.s,tiles.c,tiles.project.json} "$snapshot"
go run ./cmd/smsbuild -o romkit/build/tiles.sms "$snapshot/tiles.project.json"
go run ./cmd/mastersystem romkit/build/tiles.sms
```

The editor opened on the verified Ubuntu XWayland host with the same host-specific `EGL_PLATFORM=x11` workaround described in the [Ubuntu desktop decision](../docs/platform-decisions/ubuntu-desktop.md). Other desktop configurations require their own validation.

## Author PSG sound effects

Run `go run ./cmd/smssound -project romkit/build/sound-project.json`. The editor builds an ordered sequence of NTSC frame steps with updates to three tone channels and one noise channel. It can preview the effect, save the editable project, and export the kit's PSG frame records.

Select a step and use **Move up** or **Move down** to change the playback order. Preview again to hear how held channels behave in the new sequence.

Start with the [pickup chime walkthrough](../docs/user-manual.md#try-a-pickup-chime), then follow the instructions to build a ROM from the exported effect. The example's [frame player](examples/psg/player.c) can also be reused in another ROM. Call `psg_start` with a kit export and call `psg_frame` once per vertical blank. The [asset contract](../docs/rom-development/14-kit-tooling-and-asset-contracts.md#asset-interfaces) defines the byte stream.

## Combine tiles and sound in a ROM

The [interactive Go pickup demo](../docs/user-manual.md#build-the-interactive-pickup-demo) includes a ready-to-use tile and palette export plus two PSG exports. Move the gem with the D-pad. Press Player 1 Button 1 to turn it green and play the rising chime, then Button 2 to restore its original colors and play the descending chime. The integration test builds with an empty tool search path and checks movement, both colors, and one-shot playback.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoPickupDemoROM$'
```

By default, this test builds the bundled example directly and checks that its ROM matches a build using fresh exports from the editable projects. To check actual editor exports, append `-args` followed by the matching pairs of flags. Use absolute paths because Go runs the test from the package directory.

| Asset | Project flag | Export flag |
|---|---|---|
| Gem | `-tile-project` | `-tile-export` (directory) |
| Rising chime | `-sound-project` | `-sound-export` (PSG file) |
| Descending chime | `-restore-project` | `-restore-export` (PSG file) |

The [legacy pickup source](examples/pickup/main.c) remains available for SDCC testing with `-run '^TestPickupDemoROM$' -args -verify-starter`.

## Resolve manifest assets in your editor

The Go examples with assets include `manifest_assets.go`. It declares the names from `project.json` as typed Go constants, so Go tools can resolve names such as `GemTiles` and `Chime`. Enable the `smsrom` build tag in your editor to include the sample and its declarations. For VS Code with the Go extension, add this to your workspace settings. [gopls build flags](https://go.dev/gopls/settings#buildFlags)

```json
{
  "gopls": {
    "buildFlags": ["-tags=smsrom"]
  }
}
```

For a new version 2 project, or when changing asset names, types, or order, regenerate the file beside your Go source. For example, from the repository root, run:

```sh
go run ./cmd/smsbuild -asset-declarations romkit/examples/gopickup/project.json > romkit/examples/gopickup/manifest_assets.go
```

Keep the generated file out of the manifest's `sources` list. The ROM compiler already declares the asset names internally and binds them to the ROM data. The declaration command reads only the manifest, so it works before you export the assets.

## Upstream components

SDCC runs as an external dependency. The starter's linker map lists only the project's original assembly and C objects. Projects that introduce linked SDCC runtime objects should inspect the affected library notices. The Go builder and starter use [devkitSMS](https://github.com/sverx/devkitSMS/) as a reference. See the [tooling decision](../docs/rom-development/14-kit-tooling-and-asset-contracts.md#build-workflow-and-ownership) for component terms and dependency choices.

The tile editor uses Ebitengine's text renderer and the Go Regular font from `golang.org/x/image/font/gofont/goregular`. The font is distributed under the Go project's license. [Go fonts](https://go.dev/blog/go-fonts)
