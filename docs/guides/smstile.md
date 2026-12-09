# Use the SMS Tile Editor

Use `smsengine tiles` to edit Mode 4 tile projects and export graphics for a ROM. Launch it from the repository root with the desktop prerequisites installed. [Prerequisites](../user-manual.md#prerequisites) · [Tiles, palettes, and video memory](../concepts/16-tiles-palettes-and-the-smstile-editor.md)

## Work with a tile project

Start with a local copy of the gem project. Run these commands from the repository root.

```sh
mkdir -p romkit/build
cp -i romkit/examples/mode4/pickup-gem.json romkit/build/tile-study.json
# export EGL_PLATFORM=x11
./scripts/go-desktop run ./cmd/smsengine tiles -project romkit/build/tile-study.json
```

![SMS Tile Editor with the pickup gem displayed in the editing grid, single-tile preview, tiled preview, and palette](../images/pickup-smstile.png)

1. **Paint the tile.** Select a swatch and click or drag on the 8×8 canvas. Right-click a pixel to select its index. The single-tile preview shows the shape at a glance. Use the tiled preview to check how adjacent edges meet when the same tile repeats.
2. **Edit the palette.** Select a swatch and use its R, G, and B controls. Each component offers levels 0 through 3. Try changing the cyan swatch while watching the gem preview. All tiles in the project share the same palette.
3. **Organize the tile set.** Choose **Add tile** for a blank pattern. Select a thumbnail or use the arrow buttons to navigate. **Move left** and **Move right** change the order in which patterns are exported. A tile shown as **Tile 1** in the editor is source index `0` in Go. If a ROM already refers to several indices, check those references after reordering.
4. **Save and export.** **Save** writes the editable JSON. **Reopen** reloads it from disk. **Export** writes a new snapshot from the current editor state and prints its path. Use `-export-dir` to choose the parent directory for the snapshots.


Uncomment the setting only if the editor hits the documented Wayland startup crash. To start from a blank project, pass a new file path to `-project`. Use **Room** to inspect a project with a saved room layout. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance) · [Generate tile candidates](generate-assets.md#generate-a-hazard-tile) · [Reuse a library tile](use-asset-library.md#reuse-a-tile)

## Try changing the tile a ROM displays

Add a second tile to your local gem project and draw a checker using two swatches. A PNG can serve as a reference for redrawing an image on the canvas. Export both tiles, then follow the [tile export ROM walkthrough](pickup-gem.md#build-a-rom-from-the-tile-export). The sample initializes the name table with references to pattern slot 0, uploads your palette, and copies the first exported pattern into that slot.

```go
sms.UploadPalette(Colors)
sms.UploadTile(0, Patterns, 0)
```

The first argument to `UploadTile` is the **destination slot in VRAM**. The last argument is the **source index in the export**. Change the last argument to `1` in your local sample and rebuild. The screen now repeats your second tile. You can also move the second tile into the first position in the editor, export again, and use source index `0` to see how the export order affects the ROM. [Go tile export sample](../../romkit/examples/gotiles/main.go)

For a complete drawing and export walkthrough, start with the [pickup gem](pickup-gem.md).
