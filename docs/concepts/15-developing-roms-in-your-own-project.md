# Developing SMS ROMs in your own Go project

You can keep an SMS ROM in its own repository and use the published Master System kit through Go modules. Your project owns its Go source, manifest, and assets. It imports the public `romkit/sms` package for the console API and uses the `smsbuild` command from the same module to produce a cartridge image. Go downloads both from the version you select, so you can start in an empty directory. [From source code to an SMS ROM](13-from-source-to-sms-rom.md)

## Create a project and pin the kit version

Install Go 1.24 or newer. The following commands use a POSIX shell. Create a project directory and initialize a Go module. Replace `example.com/green-screen` with your own module path when you have one.

```sh
mkdir green-screen
cd green-screen
go mod init example.com/green-screen

kit=github.com/marciodojr/mastersystem-design
version=v1.2.1-0.20261208134156-97db25449b36
go get "$kit/romkit/sms@$version"
GOBIN="$PWD/bin" CGO_ENABLED=0 go install "$kit/cmd/smsbuild@$version"
```

This pin selects a published development revision that supports version 2 Go manifests. Use the same version for the API in `go.mod` and the `smsbuild` executable, especially when upgrading. `go get` records the dependency for Go tools, including your editor. `go install` places the builder in this project's `bin` directory. [Pinned kit revision](https://github.com/marciodojr/mastersystem-design/commit/97db25449b364d9827354d1653ad25067753971cc50a64e88fa6fe426e8be26b)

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

Use the tile and sound editors to export patterns, palettes, and PSG effects into your project's directory. Declare each export in the manifest's `assets` list with a project-relative path, an asset type, and a name. The ROM compiler makes that name available as a typed constant. For example, a tile asset named `GemTiles` can be passed to `sms.UploadTile`. The pickup demo shows how to build and test a ROM with these files. [Pickup demo development walkthrough](14-developing-the-go-pickup-demo.md)

If your installed builder supports `-asset-declarations`, you can generate a companion Go file so the editor can resolve the manifest's names. Use the same build tag on your source and the generated file when enabling those tagged files in your IDE. The screen-fill example above has no manifest assets, so it needs no companion file or build tag. [IDE asset declarations](../../romkit/README.md#resolve-manifest-assets-in-your-editor)
