# Use the SMS Tile Editor

Use `smsengine tiles` to edit Mode 4 tile projects and export graphics for a ROM. Launch it from the repository root with the desktop prerequisites installed. [Prerequisites](../user-manual.md#prerequisites) · [Tiles, palettes, and video memory](../concepts/16-tiles-palettes.md)

## Work with a tile project

Start with a blank standalone tile project. Run these commands from the repository root. To edit the bundled gem in the workspace, follow the [pickup gem guide](pickup-gem.md).

```sh
mkdir -p romkit/build
# export EGL_PLATFORM=x11
go run ./cmd/smsengine-gui tiles -project romkit/build/tile-study.json
```

### Paint and select

Choose a primary index with a left click on the palette and a secondary index with a right click. Paint with the corresponding button. **X** swaps the colors. **I** picks an index from the canvas. **E** writes index zero, whose appearance depends on the rendering context.

Use **B** for Pencil, **G** for flood fill, **L** for Line, **R** for Rectangle, **U** for Filled rectangle and **M** for a pixel selection. **Esc** cancels a stroke or clears a selection. Copy and paste pixels with **Ctrl+C** and **Ctrl+V**. Paste starts at the selection origin and must fit. **Delete** clears the selection or the whole editing area. Undo and redo with **Ctrl+Z** and **Ctrl+Y**.

Flip, rotate or shift the pixels with the top toolbar. A shift wraps the right edge around to the left. Rotation requires a square selection. These commands edit the stored patterns. Map placement flips remain independent. Hover for tool names and open **…** for commands that do not fit.

Scroll over the canvas or use **+** and **-** to zoom. When zoomed in, drag the scrollbars below and to the right of the artwork. You can also pan with the middle button or **Space** and drag. Press **F** to fit and recenter. Toggle the pixel grid and tile boundaries separately. If a room layout is available, **Room** lets you pick a pattern from the scene. **Pixels** returns to painting.

### Arrange tiles

Use the bottom selector to filter by set. Enter a stable tile ID in **Find ID** and press **Enter**. The ID in the header is independent of the zero-based ROM slot. Navigate with arrows. Drag the dock edge or click **Rows** to show more tiles. Scroll there to browse and use **Ctrl+wheel** to resize thumbnails. Turn off IDs and separators for continuous artwork.

Drag a rectangle in the browser to edit the exact tiles shown, even in a filtered set. **Size** arranges tiles starting at the active tile in filtered order. Choose 1×1, 2×1, 1×2, 2×2 or 4×4. A stroke across tiles is one undo step. Shift-click highlights a range and Ctrl-click toggles individual tiles. These highlights leave the active tile as the sole editing target. Right-click a thumbnail for tile actions. **Ctrl+D** duplicates the active tile. The left and right move buttons change export order.

Use **Set** for creating, renaming, duplicating or removing collections. Confirm names with **Enter**. Removal checks known dependencies. Review numeric references in ROM source and external data before confirming.

### Inspect colors and save

Scroll the inspector and click section headers to fold them. **Region** previews the complete editing area. Cycle the repeat count for seamless textures. **Compare** uses the other bank in the repeated preview. Palette 1 previews the workspace map palette or mirrors Palette 0 when none is configured. Switching banks leaves the project unchanged. In Palette 0, edit the shared project color with channel levels 0–3 or expand **SMS master colors** to assign one of 64 values.

**Save** writes editable JSON. **Reopen** reloads it. **Export** writes a snapshot and prints its path. Use `-export-dir` to choose the parent directory. [Build-time controls](../frontend-guide.md#tile-editor-mode-configuration) · [Generate tiles](generate-assets.md#generate-a-hazard-tile) · [Share tile sets](use-asset-library.md#import-and-publish-tile-sets)

## Try changing the tile a ROM displays

Make a working copy of the [pickup gem workspace](pickup-gem.md#draw-a-tile), add a second tile, and draw a checker using two swatches. The sample initializes the name table with references to pattern slot 0, uploads your palette, and copies the first generated pattern into that slot.

```go
sms.UploadPalette(Colors)
sms.UploadTile(0, Patterns, 0)
```

The first argument to `UploadTile` is the **destination slot in VRAM**. The last argument is the **source index in the export**. Change the last argument to `1` in your local sample and rebuild. The screen now repeats your second tile. You can also move the second tile into the first position in the editor, save and build again, and use source index `0` to see how the export order affects the ROM. [Go tile export sample](../../romkit/examples/gotiles/cmd/main.go)

For a complete drawing and build walkthrough, start with the [pickup gem](pickup-gem.md).
