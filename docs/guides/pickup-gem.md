# Draw a pickup gem and build a tile ROM

## Draw and export a tile

1. From the repository root, open a new tile project. On a host with the documented startup crash, enable the commented setting. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

   ```sh
   # export EGL_PLATFORM=x11
   ./scripts/go-desktop run ./cmd/smsengine tiles -project romkit/build/pickup-gem.json
   ```

2. Select a swatch and paint on the 8 × 8 grid with the left mouse button. Right-click to pick the color under the cursor. Use the R, G, and B buttons to adjust a swatch. Both previews update as you paint. **Add tile** extends the set and **Move left** or **Move right** controls export order. [Tile editor guide](smstile.md) · [Tiles and palettes](../concepts/16-tiles-palettes-and-the-smstile-editor.md)

## Try a pickup gem

3. Paint the following rows from top to bottom. Use **0** for the black background, **4** for the blue outline and facet, **7** for cyan, and **1** for white. Leave the zeros untouched on a blank tile.

   ```text
   00444400
   04717740
   47177474
   47777474
   04774740
   00477400
   00044000
   00000000
   ```

   You can also start from the finished gem. Close the editor, copy the example, then open that copy.

   ```sh
   mkdir -p romkit/build
   cp -i romkit/examples/mode4/pickup-gem.json romkit/build/pickup-gem.json
   ./scripts/go-desktop run ./cmd/smsengine tiles -project romkit/build/pickup-gem.json
   ```

   ![Tile editor showing the pickup gem with the palette and tiled preview](../images/pickup-smstile.png)

4. Click **Save**, then **Export**. Use **Reopen** if you need to reload the saved JSON. The terminal shows the snapshot containing `tiles.bin` and `palette.bin`. Exports default to the project directory. Use `-export-dir` to choose a different parent.

## Build a ROM from the tile export

5. Replace the snapshot path with the one printed by the editor. Stage the Go source, manifest, and exports together, then build and play.

   ```sh
   snapshot=romkit/build/tiles-1234567890
   demo=$(mktemp -d romkit/build/tile-demo.XXXXXX)
   cp romkit/examples/gotiles/main.go romkit/examples/gotiles/project.json "$demo/"
   cp "$snapshot/tiles.bin" "$snapshot/palette.bin" "$demo/"
   ./scripts/go-desktop run ./cmd/smsengine build -o "$demo/tiles.sms" "$demo/project.json"
   ./scripts/go-desktop run ./cmd/smsengine play "$demo/tiles.sms"
   ```

6. Verify that the ROM repeats the first exported tile across the screen using your palette.

   ![Finished pickup gem repeated across the tile demo screen](../images/tile-export-rom.png)
