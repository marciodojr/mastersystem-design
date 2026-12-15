# Draw a pickup gem and build a tile ROM

## Draw a tile

1. Copy the [tile project](../../romkit/examples/gotiles/) to a writable directory and open it with `smsengine project open <folder>`. Open **Tiles**. [Copy and open an example](smsengine-workspace.md#open-a-working-copy-of-an-example)

2. Select a swatch and paint on the 8 × 8 grid with the left mouse button. Right-click to pick the color under the cursor. Use the R, G, and B buttons to adjust a swatch. Both previews update as you paint. **Add tile** extends the set and **Move left** or **Move right** controls export order. [Tile editor guide](smstile.md) · [Tiles and palettes](../concepts/16-tiles-palettes.md)

## Try a pickup gem

3. The bundled gem uses the following rows from top to bottom. Use **0** for the black background, **4** for the blue outline and facet, **7** for cyan, and **1** for white. Use it as a starting point or add a blank tile to draw another pattern.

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

   ![Tile editor showing the pickup gem with the palette and tiled preview](../images/pickup-smstile.png)

## Build a ROM from the tile

4. Choose **Save**, then open **Emulator** and choose **Build & Play**.
5. Check that the ROM repeats the first tile across the screen with your palette.

   ![Finished pickup gem repeated across the tile demo screen](../images/tile-export-rom.png)
