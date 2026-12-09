# SMS ROM development kit

Build original Sega Master System cartridges from Go source. The kit targets a fixed 32 KiB cartridge for the North American NTSC SMS II and uses version 2 manifests. Run the commands below from the repository root with Go as specified in [go.mod](../go.mod). To install the tools and build a ROM outside this repository, see [Developing SMS ROMs in your own Go project](../docs/guides/developing-roms-in-your-own-project.md).

## Install the kit commands

The examples run `smsengine` through the checkout build script. To install both commands from this checkout, run the following with the desktop build prerequisites and GNU `patch` installed.

```sh
./scripts/go-desktop install ./cmd/smsengine ./cmd/mastersystem
```

Go installs the executables in `GOBIN` or in the `bin` directory under `go env GOPATH` when `GOBIN` is unset. Add the installation directory to `PATH` to invoke the commands by name. [Desktop prerequisites](../docs/user-manual.md#prerequisites)

### Migrate authoring commands

Run these subcommands with the installed engine. To run them from the checkout, use `./scripts/go-desktop run ./cmd/smsengine` in place of `smsengine`.

| Previous command | Engine command |
|---|---|
| `smsbuild -o game.sms project.json` | `smsengine build -o game.sms project.json` |
| `smsbuild -asset-declarations project.json` | `smsengine asset-declarations project.json` |
| `smstile` | `smsengine tiles` |
| `smssound` | `smsengine sound` |
| `smsasset -theme grass -seed 42` | `smsengine assets generate -theme grass -seed 42` |
| `smsasset -install-library asset-library` | `smsengine assets install-library asset-library` |

Keep using the existing project manifests, editable asset files, and editor options.

## Build the first Go ROM

The [screen-fill sample](examples/gofill/project.json) calls `sms.FillScreen` to produce a solid green screen. The [Go ROM contract](../docs/rom-development/20-go-rom-contract.md) documents the source subset, hardware target, and asset support.

```sh
./scripts/go-desktop run ./cmd/smsengine build -o romkit/build/gofill.sms romkit/examples/gofill/project.json
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoFillROM$'
```

The test compares all 49,152 pixels with solid green and checks matching ROM bytes across two clean builds. Use the [green-screen walkthrough](../docs/guides/first-go-rom.md) to launch the sample.

For the next example, [build a Go ROM with tile and sound exports](../docs/guides/tile-and-sound-rom.md). Run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoROMAssets$'` to verify its video, input, and sound.

## Build the Mode 4 starter

The starter includes a red and green tile and palette. Build it and verify the cartridge layout and completed frame with the headless test.

```sh
./scripts/go-desktop run ./cmd/smsengine build -o romkit/build/mode4.sms romkit/examples/mode4/project.json
go test -count=1 -v ./internal/romkit/rombuild -run '^TestMode4Starter$'
```

To see the pattern in a window, use the emulator with its [desktop prerequisites](../docs/contributor-setup.md):

```sh
./scripts/go-desktop run ./cmd/smsengine play romkit/build/mode4.sms
```

On Linux, the checkout-built engine can build a ROM without a running display. The headless Go checks use the ROM builder directly. `romkit/build/` is ignored by Git. Keep all generated ROM images untracked, including those written to another directory with `-o`.

## Create a project

Use `smsengine workspace` to create a starter or open an existing manifest and use the editors and integrated player in one window. [Workspace walkthrough](../docs/guides/smsengine-workspace.md)

Copy the [screen-fill sample](examples/gofill/) to a new directory and edit `main.go`. A version 2 manifest lists project-relative `.go` files in one `package main` with one parameterless `func main()`. Import `github.com/marciodojr/mastersystem-design/romkit/sms` for the kit's hardware operations. The builder generates the reset entry, initializes work RAM, and halts when `main` returns. See the [Go source subset](../docs/rom-development/20-go-rom-contract.md#accepted-language) for supported types, statements, and operations.

An optional `assets` array lists exports such as `{"name":"LevelTiles","type":"tiles","path":"graphics/level.bin"}`. Use unique Go identifiers for the names and project-relative paths. The types `tiles`, `palette`, and `psg` match the [editor export formats](../docs/rom-development/14-kit-tooling-and-asset-contracts.md#asset-interfaces). Each name becomes a typed constant that you pass to the matching SMS operation. [Editor support for asset names](#resolve-manifest-assets-in-your-editor)

The builder fills unused bytes with `$FF` and writes the export SMS header and checksum. The program and its assets must fit before the reserved header at `$7FF0`.

## Migrate a version 1 project

Create a version 2 manifest and port your program to Go. Replace the C and assembly entries in `sources` with Go files and implement your entry point as `func main()`. Keep the tile, palette, and PSG export files and their manifest records. Replace references to C asset arrays with the corresponding manifest names in Go. Use the [SMS API](sms/sms.go) for video, controller input, VBlank, and PSG playback.

The older C and assembly samples remain available at the [v1.2.0 tag](https://github.com/marciodojr/mastersystem-design/tree/v1.2.0/romkit). The current `smsengine build` accepts version 2 manifests.

## Draw and use Mode 4 tiles

Open `smsengine tiles` to paint tiles, edit their shared palette, and export `tiles.bin` and `palette.bin`. The tile guide covers the controls and export order. The pickup gem walkthrough builds a ROM that repeats your first exported pattern. [Tile editor guide](../docs/guides/smstile.md) · [Draw and build the pickup gem](../docs/guides/pickup-gem.md)

## Author PSG sound effects

Open `smsengine sound` to create named effects, preview them, and export a PSG stream per effect. The sound guide covers step and channel controls. The pickup chime walkthrough builds a one-shot sound ROM. [Sound editor guide](../docs/guides/smssound.md) · [Edit and build the pickup chime](../docs/guides/pickup-chime.md)

## Generate pilot asset batches

In `smsengine tiles`, choose **Generate**, then select a **Tile role**. For Terrain, pick a **Terrain material** from Grass, Soil, Concrete, Brick, or Stone. For Prop, Pickup, or Hazard, pick an **Asset type** and a **Room material**. Compare the eight candidates in the room preview. An object project opens with its object tile selected. Its first five tile slots contain the contextual room tiles and slot six contains the object painted against the floor. **New batch** generates new terrain for Terrain, or new variations of the selected Prop, Pickup, or Hazard while keeping the same room. **Use in new project** saves the chosen project under `terrain/` beside the editor's launch project and opens it in **Room** view. Save any current edits before switching. To reopen the generated project later, pass its JSON path to `-project`. Keep its adjacent `.layout.json` file so the room opens with it. [Tile roles and examples](../docs/concepts/19-the-asset-library.md#visual-asset-terms)

In `smsengine sound`, choose **Generate** and choose a **Group**, then select an **Audio role** and **Style**. Select a cue and use **Preview** to audition it. **New batch** advances the seed. Use **Save batch** to keep all eight candidates and click a batch in **Saved batches** to audition it later. The default folder is `romkit/build/sound-batches`. To share a different batch folder across projects, launch each editor with the same `-batch-dir`. **Add to project** inserts an editable copy of the current cue. Use **Save** in the editor to keep the edited project. [Audio roles and style reference](../docs/concepts/19-the-asset-library.md#audio-role-and-style-reference)

Under **Music & Events**, **Ambience** and **Boss Battle** repeat in preview. **Boss Victory**, **Player Death**, **Map Complete**, and **Power-up** play once. Use **Style** to select the musical structure before generating variations. After adding a piece to the project, **Loop preview** controls whether it repeats in the editor and is saved with the project. Each PSG export contains one pass of the piece. The ROM controls when music repeats and how it shares channels with gameplay cues.

From the repository root, generate one batch of Grass terrain and one of Error sound cues.

```sh
grass=$(./scripts/go-desktop run ./cmd/smsengine assets generate -theme grass -seed 42 -count 8)
errors=$(./scripts/go-desktop run ./cmd/smsengine assets generate -theme error -seed 42 -count 8)
```

Each command prints a fresh directory under `romkit/build/assets`. Use `-out` to change the parent directory. The batch manifest records the recipe version, seed, candidate count, and project references. The same inputs reproduce the candidate files in a new directory.

Open the Grass PNG previews to compare floor repeats and wall caps in an assembled strip. For sound, open the copied library and use the **Effects** arrows and **Preview** button to audition the named cues. Copy candidates into a working directory before editing to keep the saved batches available.

```sh
mkdir -p romkit/build/asset-review
cp -n "$grass/grass-01.json" romkit/build/asset-review/grass-01.json
cp -n "$errors/error-effects.json" romkit/build/asset-review/error-effects.json
./scripts/go-desktop run ./cmd/smsengine tiles -project romkit/build/asset-review/grass-01.json -preview-layout "$grass/batch.json"
./scripts/go-desktop run ./cmd/smsengine sound -project romkit/build/asset-review/error-effects.json
```

With `-preview-layout`, the tile editor starts in **Room** view and updates the assembly as you edit tiles or change the palette. Click a tile in the room to select it, or choose **Tile** to return to the isolated and repeated previews. The layout uses the exported tile order.

Run each editor command in its own terminal to keep both windows open. Save and export through the existing editor controls. Use the documented desktop settings for your host. [M27 pilot plan](../docs/milestones/27-seeded-asset-batches.md)

## Curate generated assets

In either editor, choose **Generate**, select a candidate, and click **Approve** to add an editable snapshot to the curated library. Use **Library** to browse approved entries. Filter tiles by role and type, or sounds by audio role and style. The library shows approved counts for the current filter and the release target. Opening a tile as a new project or adding a cue to a project gives you a working copy.

Both editors use the tracked [curated library](library/README.md) under `romkit/library` when launched from the repository root. Tile projects are stored under `tiles/`, and effects and music are stored under `sound/`. Approvals in this library are repository changes. Use the same `-library-dir` in both editors for a separate catalog, such as `romkit/build/asset-library` for local work. Each entry has a stable ID, a normal editable project, and metadata for its role, recipe version, seed, and license. Re-approving the same content does not increase the count. For an object tile, changing the backdrop also leaves the count unchanged. Saved sound batches are available separately for audition and selection.

Use `./scripts/go-desktop run ./cmd/smsengine assets install-library /path/to/project/asset-library` to install an editable copy from this checkout. An installed `smsengine` can run the same subcommand from the destination project. [External project install guide](../docs/guides/developing-roms-in-your-own-project.md#install-the-editors-and-copy-the-asset-library)

### Use approved assets in a ROM project

Open each chosen asset as an editable copy and export it. Start with tiles that use the same palette values in the same slots. The room layout uses positions in the saved tile order, so keep that order when reusing the layout. The game loads the palette and chooses where to place the tiles.

From each export snapshot, copy the chosen `tiles.bin`, `palette.bin`, or `.psg` file into a stable path inside your ROM project. Use that project-relative path in `project.json`. For sound, name the file for its use, such as `assets/map-complete.psg`, so changes to effect order or export snapshot names do not require manifest changes. [Starter music and event picks](library/README.md#starter-music-and-event-picks)

## Build the curated library room

The [library room](examples/golibraryroom/README.md) uses a mixed Stone floor, gem, two music loops, and gameplay cues. It demonstrates how a Go ROM can interrupt a loop for an event and restart the appropriate track when the cue ends.

## Combine tiles and sound in a ROM

The [interactive Go pickup demo](../docs/guides/interactive-pickup-demo.md) includes a ready-to-use tile and palette export plus two PSG exports. Move the gem with the D-pad. Press Player 1 Button 1 to turn it green and play the rising chime, then Button 2 to restore its original colors and play the descending chime. The integration test builds with an empty tool search path and checks movement, both colors, and one-shot playback.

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
./scripts/go-desktop run ./cmd/smsengine asset-declarations romkit/examples/gopickup/project.json > romkit/examples/gopickup/manifest_assets.go
```

Keep the generated file out of the manifest's `sources` list. The ROM compiler already declares the asset names internally and binds them to the ROM data. The declaration command reads only the manifest, so it works before you export the assets.

## Upstream components

The kit used [devkitSMS](https://github.com/sverx/devkitSMS/) as a reference for the cartridge format and console programming workflow. The [historical tooling decision](../docs/rom-development/14-kit-tooling-and-asset-contracts.md#build-workflow-and-ownership) records the v1.2 component terms.

The tile and sound editors use Ebitengine's text renderer and the Go Regular font from `golang.org/x/image/font/gofont/goregular`. The font is distributed under the Go project's license. [Go fonts](https://go.dev/blog/go-fonts)
