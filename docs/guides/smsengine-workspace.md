# Edit, build, and play in smsengine

Use the workspace to edit graphics and sound, build the cartridge, and play it in one window. Edit Go sources under `cmd/` or `internal/` in your code editor. [Build the tools](../../CONTRIBUTING.md#build-and-test-shared-playback)

## Open a working copy of an example

From the kit checkout, copy any folder from `romkit/examples/` and open the copy. The pickup demo is a complete workspace with graphics, sound, and Go code.

```sh
mkdir -p romkit/build
demo=$(mktemp -d romkit/build/workspace-demo.XXXXXX)
cp -R romkit/examples/gopickup/. "$demo/"
# EGL_PLATFORM=x11
romkit/build/bin/smsengine workspace "$demo"
```

Run the full example in the same shell so `$demo` contains the folder created by `mktemp`. Relative paths resolve from the directory where you launch the built executable. If the documented Wayland startup crash occurs, prefix the launch command with `EGL_PLATFORM=x11`. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

To start fresh, run `smsengine workspace path/to/new-folder`. Pass `.` explicitly to use the current directory. The workspace opens its `smsengine.json` or creates a starter configuration and Go source. Every example stores its editable tiles, named sound effects, and ROM asset bindings in that file, so the editors load them as soon as you open it.

If you have an older workspace with separate editor files, use a migrated example as the configuration template and move your sources under `cmd/` or `internal/`. Copy the editable tile and sound data into the matching fields of `smsengine.json`. The engine leaves legacy files in place. [Configuration format](smsengine-workspace.md#workspace-configuration)

## Edit and save

1. The workspace opens on **Tiles**. Edit a tile, reorder the tiles, or adjust the palette. Open **Sound** to select, edit, and preview a named effect.
2. Select **Save** or press **Ctrl+S** to save both editors to `smsengine.json`. Save any Go changes separately in your code editor.
3. Select **Build & Play** and press **Z** in the pickup demo to recolor the gem and trigger the chime.

The status bar shows the workspace name and latest message. Open **Log** to see earlier messages, including editor feedback and build diagnostics. Scroll using the wheel, **Page Up**, or **Page Down**. **Home** jumps to the start and **End** jumps to the latest message. Use **Open folder** to switch workspaces.

## Build, restart, and recover

**Build** reads the saved workspace, generates the cartridge assets under `build/assets/`, and writes `build/game.sms`. The running play session continues while you build. **Build & Play** boots the newly built ROM. **Restart** resets the image already loaded for playback.

If a build fails, open **Log** for the diagnostic. The workspace keeps the last successful ROM and play session. Fix the source or asset error, save any edits, and choose **Build & Play** again.

To play the same output in the standalone emulator, run:

```sh
romkit/build/bin/mastersystem "$demo/build/game.sms"
```

## Workspace configuration

Copy the [screen-fill sample](../../romkit/examples/gofill) to a new directory and edit `cmd/main.go`. A version 2 manifest lists project-relative `.go` files in one `package main` with one parameterless `func main()`. Import `github.com/marciodojr/mastersystem-design/romkit/sms` for the kit's hardware operations. The builder generates the reset entry, initializes work RAM, and halts when `main` returns. See the [Go source subset](../rom-development/20-go-rom-contract.md#accepted-language) for supported types, statements, and operations.

A workspace stores the editable `tiles`, `sound`, and effect-name bindings in `smsengine.json`. Its `assets` array names generated outputs such as `{"name":"LevelTiles","type":"tiles","path":"build/assets/tiles.bin"}`. Use unique Go identifiers for the names. **Save** updates the configuration and **Build** encodes the saved assets. The types `tiles`, `palette`, and `psg` match the [editor export formats](../rom-development/14-kit-tooling-and-asset-contracts.md#asset-interfaces). Each name becomes a typed constant that you pass to the matching SMS operation. [Editor support for asset names](#resolve-manifest-assets-in-your-editor)

For a PSG entry named `Chime`, add `"effects": {"Chime": "Pickup"}` to bind it to the editable effect named `Pickup` in `sound`. The [pickup workspace configuration](../../romkit/examples/gopickup/smsengine.json) shows the tile, palette, and two effect bindings together.

The builder fills unused bytes with `$FF` and writes the export SMS header and checksum. The program and its assets must fit before the reserved header at `$7FF0`.

## Resolve manifest assets in your editor

The Go examples with assets include `manifest_assets.go`. It declares the names from `smsengine.json` as typed Go constants, so Go tools can resolve names such as `GemTiles` and `Chime`. Enable the `smsrom` build tag in your editor to include the sample and its declarations. For VS Code with the Go extension, add this to your workspace settings. [gopls build flags](https://go.dev/gopls/settings#buildFlags)

```json
{
  "gopls": {
    "buildFlags": ["-tags=smsrom"]
  }
}
```

For a new version 2 project, or when changing asset names, types, or order, regenerate the file beside your Go source. For example, from the repository root, run:

```sh
./scripts/go-desktop run ./cmd/smsengine asset-declarations romkit/examples/gopickup/smsengine.json > romkit/examples/gopickup/cmd/manifest_assets.go
```

Keep the generated file out of the manifest's `sources` list. The ROM compiler already declares the asset names internally and binds them to the ROM data. The declaration command reads only the manifest, so it works before you export the assets.
