# Developing SMS ROMs in your own Go project

Your ROM project can live in its own repository. It imports the public `romkit/sms` package for the console API and uses `smsengine build` to produce a cartridge image. The combined `smsengine` app requires a desktop session; use `smsengine-cli build` for a display-free build. [From source code to an SMS ROM](../concepts/13-from-source-to-sms-rom.md)

## Create a project and build the tools

Install Go 1.24 or newer and the checkout build prerequisites. Set `kit_checkout` to the absolute path of your Master System kit checkout. Run the following in a POSIX shell from the parent directory of the new ROM project. [Shared playback build instructions](../../CONTRIBUTING.md#build-and-test-shared-playback)

```sh
kit_checkout=/absolute/path/to/mastersystem-design
mkdir green-screen
cd green-screen
go mod init example.com/green-screen
kit=github.com/marciodojr/mastersystem-design
go mod edit "-require=$kit@v0.0.0" "-replace=$kit=$kit_checkout"
mkdir -p bin
GOBIN="$PWD/bin" go -C "$kit_checkout" install ./cmd/smsengine-cli ./cmd/smsengine-gui ./cmd/smsengine ./cmd/smsemulator
```

The local replacement supplies the API and commands from the same checkout. The `v0.0.0` requirement is a placeholder for that replacement. Install all four binaries together: `smsengine` combines the CLI and GUI command sets, while `smsengine-cli` and `smsengine-gui` can also run separately. For a shared project, pin a published kit version in `go.mod` and build the tools from its matching checkout. Follow the release instructions for the version you select.

## Write and build a ROM

Create a `cmd/` directory and save this as `cmd/main.go`. The import is the same one used by the repository's Go ROM examples.

```go
package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0x0c)
}
```

Save this as `smsengine.json` at the project root.

```json
{
  "version": 2,
  "name": "Green Screen",
  "sources": ["cmd/main.go"]
}
```

Tidy the module and build the cartridge.

```sh
go mod tidy
./bin/smsengine build -o build/green-screen.sms smsengine.json
```

The builder reads the Go files listed in the manifest. It translates the supported Go code and SMS API calls into Z80 instructions and packages them into `build/green-screen.sms`. Use `go mod tidy` for host tooling and `smsengine build` for the cartridge build. Each ROM project has its own manifest and can reuse the same `romkit/sms` import. [Supported Go subset](../rom-development/20-go-rom-contract.md#accepted-language)

Keep `go.mod`, `go.sum` if one was generated, your Go source, and `smsengine.json` in your repository. To keep the installed tools and generated ROMs local, add `/bin/` and `/build/` to your project's `.gitignore`.

## Run it in an emulator

Open `build/green-screen.sms` in the engine or the standalone emulator. Both use the same playback controls. [Desktop prerequisites](../user-manual.md#prerequisites)

```sh
./bin/smsengine play build/green-screen.sms
# Or use the standalone emulator:
./bin/smsemulator build/green-screen.sms
```

The screen should be solid green. The emulator needs a graphical session. On the documented Linux hybrid graphics host, use the X11 workaround if the default launch crashes. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

## Add graphics and sound

Run `./bin/smsengine workspace .` to edit graphics and sound. Save edits to `smsengine.json` with the workspace **Save** button. Declare the asset name, type, and generated path under `build/assets/` in the configuration. The compiler makes the name available as a typed constant. For example, a tile asset named `GemTiles` can be passed to `sms.UploadTile`. [Workspace configuration](smsengine-workspace.md#workspace-configuration)

Use `smsengine asset-declarations` to generate a companion Go file so the editor can resolve the manifest's names. Use the same build tag on your source and the generated file when enabling those tagged files in your IDE. The screen-fill example above has no manifest assets, so it needs no companion file or build tag. [IDE asset declarations](smsengine-workspace.md#resolve-manifest-assets-in-your-editor)

## Install the editors and copy the asset library

Install an editable copy of the bundled catalog into a new `asset-library` directory. Pass the copied directory with `workspace -library-dir ./asset-library <folder>` to use it for Tiles and Sound. The command works even before you initialize a Go module, and it preserves any existing destination. [Catalog contents and license](../../romkit/library/README.md)

```sh
./bin/smsengine assets install-library ./asset-library
```

Keep the copied library's `tile-sets/` and `sound/` layout. You can keep the catalog with your project. The workspace saves the tile and sound data it uses in its configuration. [Library entry structure](../concepts/19-the-asset-library.md)

## Build a ROM with assets from the copied library

1. Copy the complete tile-and-sound example to a fresh directory and install an editable copy of the catalog there.

   ```sh
   mkdir -p build
   demo=$(mktemp -d build/library-demo.XXXXXX)
   cp -R "$kit_checkout/romkit/examples/goassets/." "$demo/"
   ./bin/smsengine assets install-library "$demo/asset-library"
   ./bin/smsengine workspace -library-dir "$demo/asset-library" "$demo"
   ```

2. Open the library in **Tiles** or **Sound** and choose an asset to edit. Keep the effect name bound to the ROM or update that binding under `effects` in `smsengine.json` before reopening the workspace.
3. Choose **Save**, then open **Emulator** and choose **Build & Play**. Press **Z** or Player 1 **Button 1** to display the tile and play the selected cue once. [Tile and sound workspace](tile-and-sound-rom.md)

## Prior release verification

For the previous commands, use the [v1.4.0 version of this guide](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/docs/guides/developing-roms-in-your-own-project.md).

Both v1.3.0 editors installed in a separate Go repository. For the v1.4.0 candidate, both installed editors opened a copied catalog of 240 visual and 173 sound entries, including music and event cues. In an isolated desktop session, the installed editors exported a Brick tile project and an Error cue. The installed builder produced a 32 KiB ROM from those exports with an empty tool search path. The emulator showed the Brick tile after Button 1, and the integration test verified all 15 frames of the selected cue and silence afterward. [M29 verification record](../process/milestones/29-library-rom-integration.md#external-project-install-and-library-reuse)

## Migrate authoring commands

Run these subcommands with the installed engine. For a display-free checkout command, use `go run ./cmd/smsengine-cli`. For the combined command surface, use `go run ./cmd/smsengine` from a graphical session. To run only the GUI command set, use `go run ./cmd/smsengine-gui` from a graphical session.

| Previous command | Engine command |
|---|---|
| `smsbuild -o game.sms project.json` | `smsengine build -o game.sms project.json` |
| `smsbuild -asset-declarations project.json` | `smsengine asset-declarations project.json` |
| `smstile` | `smsengine tiles` |
| `smssound` | `smsengine sound` |
| `smsasset -theme grass -seed 42` | `smsengine assets generate -theme grass -seed 42` |
| `smsasset -install-library asset-library` | `smsengine assets install-library asset-library` |

These equivalents support the direct authoring workflow. The [workspace guide](smsengine-workspace.md) covers the single-file project workflow.
