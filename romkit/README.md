# SMS ROM development kit

Build original Sega Master System cartridges from Go source. The kit targets a fixed 32 KiB cartridge for the North American NTSC SMS II and uses version 2 manifests. Run the commands below from the repository root with Go as specified in [go.mod](../go.mod). To install the tools and build a ROM outside this repository, see [Developing SMS ROMs in your own Go project](../docs/concepts/15-developing-roms-in-your-own-project.md).

## Build the first Go ROM

The [screen-fill sample](examples/gofill/project.json) calls `sms.FillScreen` to produce a solid green screen. The [Go ROM contract](../docs/rom-development/20-go-rom-contract.md) documents the source subset, hardware target, and asset support.

```sh
go run ./cmd/smsbuild -o romkit/build/gofill.sms romkit/examples/gofill/project.json
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoFillROM$'
```

The test compares all 49,152 pixels with solid green and checks matching ROM bytes across two clean builds. Use the [user manual](../docs/user-manual.md#try-the-first-go-rom) to launch the sample.

For the next example, [build a Go ROM with tile and sound exports](../docs/user-manual.md#use-tile-and-sound-exports-in-a-go-rom). Run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoROMAssets$'` to verify its video, input, and sound.

## Build the Mode 4 starter

The starter includes a red and green tile and palette. Build it and verify the cartridge layout and completed frame with the headless test.

```sh
go run ./cmd/smsbuild -o romkit/build/mode4.sms romkit/examples/mode4/project.json
go test -count=1 -v ./internal/romkit/rombuild -run '^TestMode4Starter$'
```

To see the pattern in a window, use the emulator with its [desktop prerequisites](../docs/contributor-setup.md):

```sh
go run ./cmd/mastersystem romkit/build/mode4.sms
```

The kit build and headless check require no desktop. `romkit/build/` is ignored by Git. Keep all generated ROM images untracked, including those written to another directory with `-o`.

## Create a project

Copy the [screen-fill sample](examples/gofill/) to a new directory and edit `main.go`. A version 2 manifest lists project-relative `.go` files in one `package main` with one parameterless `func main()`. Import `github.com/marciodojr/mastersystem-design/romkit/sms` for the kit's hardware operations. The builder generates the reset entry, initializes work RAM, and halts when `main` returns. See the [Go source subset](../docs/rom-development/20-go-rom-contract.md#accepted-language) for supported types, statements, and operations.

An optional `assets` array lists exports such as `{"name":"LevelTiles","type":"tiles","path":"graphics/level.bin"}`. Use unique Go identifiers for the names and project-relative paths. The types `tiles`, `palette`, and `psg` match the [editor export formats](../docs/rom-development/14-kit-tooling-and-asset-contracts.md#asset-interfaces). Each name becomes a typed constant that you pass to the matching SMS operation. [Editor support for asset names](#resolve-manifest-assets-in-your-editor)

The builder fills unused bytes with `$FF` and writes the export SMS header and checksum. The program and its assets must fit before the reserved header at `$7FF0`.

## Migrate a version 1 project

Create a version 2 manifest and port your program to Go. Replace the C and assembly entries in `sources` with Go files and implement your entry point as `func main()`. Keep the tile, palette, and PSG export files and their manifest records. Replace references to C asset arrays with the corresponding manifest names in Go. Use the [SMS API](sms/sms.go) for video, controller input, VBlank, and PSG playback.

The older C and assembly samples remain available at the [v1.2.0 tag](https://github.com/marciodojr/mastersystem-design/tree/v1.2.0/romkit). The current `smsbuild` accepts version 2 manifests.

## Draw and use Mode 4 tiles

Use the [desktop prerequisites](../docs/contributor-setup.md) to run the standalone tile editor.

```sh
go run ./cmd/smstile -project romkit/build/tile-project.json
```

Select one of the 16 palette entries and use the R, G, and B buttons to set its component levels. Paint or drag with the left mouse button and pick the index under the pointer with the right button. The isolated and repeated previews update immediately. Use **Add tile** and the tile strip to edit an ordered set. All tiles share the palette.

Select a tile and use **Move left** or **Move right** to change its position in the export.

The user manual's [pickup gem walkthrough](../docs/user-manual.md#try-a-pickup-gem) includes an 8×8 pattern to draw and a finished project to open.

**Save** writes the editable project. **Reopen** reloads it from disk. **Export** creates a fresh `tiles-…` snapshot beside the project and prints its path. Each snapshot has `tiles.bin` and `palette.bin`. Use `-export-dir` to choose another parent directory. Ctrl+S, Ctrl+O, and Ctrl+E also trigger these actions.

To repeat the first exported tile across a ROM screen, copy the Mode 4 tile example into the export snapshot, then build it. Replace the value of `snapshot` with the path shown by the editor.

```sh
snapshot=romkit/build/tiles-1234567890
cp romkit/examples/gotiles/main.go romkit/examples/gotiles/project.json "$snapshot/"
go run ./cmd/smsbuild -o romkit/build/tiles.sms "$snapshot/project.json"
go run ./cmd/mastersystem romkit/build/tiles.sms
```

The editor opened on the verified Ubuntu XWayland host with the same host-specific `EGL_PLATFORM=x11` workaround described in the [Ubuntu desktop decision](../docs/platform-decisions/ubuntu-desktop.md). Other desktop configurations require their own validation.

## Author PSG sound effects

Run `go run ./cmd/smssound -project romkit/build/sound-project.json`. A project holds named effects, each with its own sequence of NTSC frame steps. Use the **Effects** arrows to switch and **Move left** or **Move right** to reorder effects. **Export all PSG** writes a snapshot directory with one numbered file per effect, in project order. [Sound editor walkthrough](../docs/user-manual.md#make-and-use-a-psg-sound-effect)

Select a step and use **Move up** or **Move down** to change the playback order. Preview again to hear how held channels behave in the new sequence.

Start with the [pickup chime walkthrough](../docs/user-manual.md#try-a-pickup-chime), then [play the export in a ROM](../docs/user-manual.md#play-your-export-in-a-rom). The [Go sound sample](examples/psg/main.go) starts playback with `sms.StartEffect` and advances it once per vertical blank with `sms.StepEffect`. The [asset contract](../docs/rom-development/14-kit-tooling-and-asset-contracts.md#asset-interfaces) defines the byte stream.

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

For a project with multiple effects, also pass `-sound-effect` and/or `-restore-effect` with the exact effect names. The [pickup sound project](examples/psg/pickup-effects.json) contains `Pickup` and `Restore`.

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

The kit used [devkitSMS](https://github.com/sverx/devkitSMS/) as a reference for the cartridge format and console programming workflow. The [historical tooling decision](../docs/rom-development/14-kit-tooling-and-asset-contracts.md#build-workflow-and-ownership) records the v1.2 component terms.

The tile and sound editors use Ebitengine's text renderer and the Go Regular font from `golang.org/x/image/font/gofont/goregular`. The font is distributed under the Go project's license. [Go fonts](https://go.dev/blog/go-fonts)
