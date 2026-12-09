# Developing SMS ROMs in your own Go project

You can keep an SMS ROM in its own repository and use the published Master System kit through Go modules. Your project owns its Go source, manifest, and assets. It imports the public `romkit/sms` package for the console API and uses the `smsbuild` command from the same module to produce a cartridge image. Go downloads both from the version you select, so you can start in an empty directory. [From source code to an SMS ROM](../concepts/13-from-source-to-sms-rom.md)

## Create a project and pin the kit version

Install Go 1.24 or newer. The following commands use a POSIX shell. Create a project directory and initialize a Go module. Replace `example.com/green-screen` with your own module path when you have one.

```sh
mkdir green-screen
cd green-screen
go mod init example.com/green-screen

kit=github.com/marciodojr/mastersystem-design
version=v1.4.0
go get "$kit/romkit/sms@$version"
GOBIN="$PWD/bin" CGO_ENABLED=0 go install "$kit/cmd/smsbuild@$version"
```

This pin selects the v1.4.0 release, which supports version 2 Go manifests. Use the same version for the API in `go.mod` and the `smsbuild` executable, especially when upgrading. `go get` records the dependency for Go tools, including your editor. `go install` places the builder in this project's `bin` directory. [v1.4.0 release notes](../releases/v1.4.0.md)

## Write and build a ROM

Save this as `main.go`. The import is the same one used by the repository's Go ROM examples.

```go
package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0x0c)
}
```

Save this as `project.json` in the same directory.

```json
{
  "version": 2,
  "sources": ["main.go"]
}
```

Tidy the module and build the cartridge.

```sh
go mod tidy
./bin/smsbuild -o build/green-screen.sms project.json
```

The builder reads the Go files listed in the manifest. It translates the supported Go code and SMS API calls into Z80 instructions and packages them into `build/green-screen.sms`. Use `go mod tidy` for host tooling and `smsbuild` for the cartridge build. Each ROM project has its own manifest and can reuse the same `romkit/sms` import. [Supported Go subset](../rom-development/20-go-rom-contract.md#accepted-language)

Keep `go.mod`, `go.sum`, your Go source, the manifest, and any project assets in your repository. To keep the installed tools and generated ROMs local, add `/bin/` and `/build/` to your project's `.gitignore`.

## Run it in an emulator

Open `build/green-screen.sms` in a Master System emulator. To use this project's desktop emulator, first install its platform prerequisites. In the same shell as above, install and launch it with these commands. [Desktop prerequisites](../user-manual.md#prerequisites)

```sh
GOBIN="$PWD/bin" go install "$kit/cmd/mastersystem@$version"
./bin/mastersystem build/green-screen.sms
```

The screen should be solid green. The emulator needs a graphical session. On the documented Linux hybrid graphics host, use the X11 workaround if the default launch crashes. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

## Add graphics and sound

Use the tile and sound editors to export patterns, palettes, and PSG effects into your project's directory. Declare each export in the manifest's `assets` list with a project-relative path, an asset type, and a name. The ROM compiler makes that name available as a typed constant. For example, a tile asset named `GemTiles` can be passed to `sms.UploadTile`. The pickup demo shows how to build and test a ROM with these files. [Pickup demo development walkthrough](../concepts/14-developing-the-go-pickup-demo.md)

Use `smsbuild -asset-declarations` to generate a companion Go file so the editor can resolve the manifest's names. Use the same build tag on your source and the generated file when enabling those tagged files in your IDE. The screen-fill example above has no manifest assets, so it needs no companion file or build tag. [IDE asset declarations](../../romkit/README.md#resolve-manifest-assets-in-your-editor)

## Install the editors and copy the asset library

The bundled asset catalog and the `-library-dir` option are available starting in v1.4.0. [Release notes](../releases/v1.4.0.md)

From your own Go project, pin the same kit version for the public API, ROM builder, and both editors. Install the platform prerequisites before building or running the desktop editors. [Desktop prerequisites](../user-manual.md#prerequisites)

```sh
kit=github.com/marciodojr/mastersystem-design
version=v1.4.0
go get "$kit/romkit/sms@$version"
GOBIN="$PWD/bin" CGO_ENABLED=0 go install "$kit/cmd/smsbuild@$version"
GOBIN="$PWD/bin" go install "$kit/cmd/smstile@$version" "$kit/cmd/smssound@$version"
```

Install an editable copy of the bundled catalog into a new `asset-library` directory. Use the same library path in both editors. The command works even before you initialize a Go module, and it preserves any existing destination. [Catalog contents and license](../../romkit/library/README.md)

```sh
go run "$kit/cmd/smsasset@$version" -install-library ./asset-library
```

Keep the copied library's `tiles/` and `sound/` layout. You can keep the whole catalog with your project or commit the specific editable assets and exports your game needs. [Library entry structure](../concepts/19-the-asset-library.md)

## Build a ROM with assets from the copied library

1. Launch the installed tile editor from your project repository. Uncomment the setting if the editor hits the documented Wayland startup crash. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

   ```sh
   mkdir -p build/editors
   # export EGL_PLATFORM=x11
   ./bin/smstile -project build/editors/tiles.json -library-dir "$PWD/asset-library" -export-dir "$PWD/build/editors"
   ```

   Choose **Generate → Library → Terrain → Brick**, select an entry, and click **Use in new project**. Click **Export** and note the tile snapshot path.

2. In another terminal at the project root, open the installed sound editor. Apply the same documented XWayland setting there if needed.

   ```sh
   ./bin/smssound -project build/editors/sound.json -library-dir "$PWD/asset-library" -export-dir "$PWD/build/editors"
   ```

   Choose **Generate → Library** and select a cue under **Gameplay → Error → Falling Beep**. Click **Add to project**, then **Save** and **Export all PSG**. In a new project the imported cue is the second effect. Use its `02-…psg` file from the exported snapshot.

3. Replace the example snapshot paths below with the ones printed by the editors. Reuse the supplied tile-and-sound sample from the downloaded module. Its existing `GemTiles` identifier refers to whichever tile export you supply.

   ```sh
   tiles=build/editors/tiles-REPLACE
   sounds=build/editors/effects-REPLACE
   kit_dir=$(go list -m -f '{{.Dir}}' github.com/marciodojr/mastersystem-design)
   demo=$(mktemp -d build/library-demo.XXXXXX)
   cp "$kit_dir/romkit/examples/goassets/main.go" "$kit_dir/romkit/examples/goassets/project.json" "$demo/"
   cp "$tiles/tiles.bin" "$tiles/palette.bin" "$demo/"
   cp "$sounds/"02-*.psg "$demo/effect.psg"
   ./bin/smsbuild -o "$demo/library-demo.sms" "$demo/project.json"
   ```

4. Open `"$demo/library-demo.sms"` in the emulator you installed above. Press **Z** or Player 1 **Button 1** to display the first Brick tile and play the selected Error cue once. The [tile-and-sound guide](tile-and-sound-rom.md) shows the same sample with a gem.

## Verification

Both v1.3.0 editors installed in a separate Go repository. For the v1.4.0 candidate, both installed editors opened a copied catalog of 240 visual and 173 sound entries, including music and event cues. In an isolated desktop session, the installed editors exported a Brick tile project and an Error cue. The installed builder produced a 32 KiB ROM from those exports with an empty tool search path. The emulator showed the Brick tile after Button 1, and the integration test verified all 15 frames of the selected cue and silence afterward. [M29 verification record](../process/milestones/29-library-rom-integration.md#external-project-install-and-library-reuse)
