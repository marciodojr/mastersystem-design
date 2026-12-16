# Use the SMS Tile Editor

Open a project and select **Tiles** to edit Mode 4 graphics and choose game colors. [Prerequisites](../user-manual.md#prerequisites) · [Tiles, palettes, and video memory](../concepts/16-tiles-palettes.md)

## Work with a tile project

Open or create a project folder from the repository root. To edit the bundled gem in the workspace, follow the [pickup gem guide](pickup-gem.md).

```sh
mkdir -p romkit/build
# export EGL_PLATFORM=x11
go run ./cmd/smsengine project open romkit/build/tile-study
```

### Import artwork

The importer first rounds each source pixel to the nearest of the 64 SMS colors. **Import info** and **Crop** show this version at the source dimensions. The center canvas shows the result after sampling and matching to the selected 16-color palette. Switching palettes uses the same 64-color source. The original file stays unchanged.

**Tab** and **Shift+Tab** move the blue focus border through enabled controls in either direction. Text fields place the caret at the end. **Enter** previews the artwork from a text field. On buttons, checkboxes and swatches, press **Enter** or **Space** to activate the focused control. Use the arrows to move between swatches or within **Indexed** and **Scene 1×**, then press **Enter** or **Space** to choose a color, paint a pixel or set the placement.

1. For placement, choose the destination room in **Map** first. In **Tiles**, choose **Import** on the left toolbar. **Editor → Set → Import artwork** opens the same tool.
2. Select a PNG or WebP in the file chooser. It starts in the project folder. On Linux with Zenity, the desktop chooser opens over your current Tiles view. In the built-in browser, click a folder to enter it or **Up** to leave it. Selecting a file opens the converted tiles on the center canvas. Use **+** and **−** in the right inspector to expand or collapse **Import info**, **Tile set**, **Palette** and **Destination**. **Preview**, **Cancel** and **Apply** stay at the bottom. To replace an unapplied draft, click the active **Import** tool again and confirm with **Choose image**. Cancelling either dialog or selecting an unreadable file keeps the draft and its pixel corrections. A new preview starts with fresh settings. **Tile Set name** fills in with the filename without its extension. Edit it to keep a custom name, or clear it and choose **Preview** to restore the filename.
3. To remove margins, [crop the source](#crop-the-source) first. In **Tile set**, adjust **Columns** and **Rows** in tiles. The initial preview fits the image inside 32 columns × 24 rows, rounding to whole tiles. A square starts at 24 × 24 and a 16∶9 image at 32 × 18. Even small images scale up. Choose **Original size** to keep one output pixel per source pixel after cropping. The importer fills partial tiles on the right and bottom with the backdrop index. For example, 724 × 544 pixels become 91 × 68 tiles. Clear the checkbox to resume resizing. The maximum sheet area is 65,536 tiles.

   - Drag a slider and release to refresh the preview, or focus a slider and use the arrow keys for single steps. Turn off **Keep aspect ratio** to adjust each axis independently. Turning it back on fits the current crop’s proportions inside the current dimensions.
   - Double-click a value or press **Ctrl+A** to replace it. You can type larger dimensions for standalone sheets. Placement must fit the room, and the project still has a 448-pattern budget.
   - Choose the named game slot to use when indexing the image. Check the swatches against the colors in Palettes. Choose **Exact pixel grid** for whole source pixel blocks or leave it off for averaged sampling. Transparent pixels and tile padding use index 0 by default. Choosing a swatch changes the drawing ink. Click **Set backdrop** to assign that ink to the backdrop. The button shows the assigned index and color even after you pick another ink. Hover over it to see which ink the next click will assign.
   - In Indexed, use the checkerboard to inspect transparency and padding. Choose **Select pixels** (**M**) or **Select tiles** (**Shift+M**). Drag from corner to corner to replace the selection. **Ctrl+drag** toggles a rectangle. Release to keep it. Use **Fill selection** (bucket) for the current ink or **Erase selection** (dashed X) for the assigned backdrop. Both replace opaque artwork inside the selection and undo in one step. Esc clears the selection. [Draft history and project history](../user-manual.md#import-artwork-into-tiles)

4. Click **Preview** or press **Enter** after typing. Click **Original** above the canvas to see the source crop before SMS color rounding. Click **Indexed** to return to the editable grid. Both views keep the same pan and zoom. With **Original size** enabled, the padded edges appear only in Indexed. Switching views preserves pixel corrections. **Apply** always imports the indexed result. [Comparison at both window sizes](../milestones/113-artwork-comparison.md#one-canvas-at-both-sizes)

   In **Indexed**, use **Pick** to sample a pixel or select a swatch in **Palette**. Click with **Pencil** to correct one pixel before optimization. **Erase** restores the sampled value at one pixel and **Reset edits** removes all corrections. Toggle **Grid** to hide the lines. Scroll to zoom, right-drag to pan or click **Fit** to see the whole sheet. Changing the grid dimensions clears corrections.
5. In **Destination**, choose **Set only** to leave the map unchanged. To place the sheet in the current room, choose **Base** or **Scenery**, then click the top-left destination in **Scene 1×** or enter a zero-based column and row. Index 0 on scenery reveals the base. The scene includes the current room's initial sprite placements.
6. Expand **Import info** to compare the SMS source thumbnail with the converted tiles. Check color error, new and reused patterns, map changes and remaining slots. Sheet bytes compare isolated patterns before and after optimization. The 448-slot budget includes all rooms and generated patterns. If placement fails, the scene shows the unchanged room. Adjust the destination, enable **Reuse flips and rotations** or revise the artwork, then preview again.
7. Choose **Apply** to log the imported set and make one workspace edit or **Cancel** to discard the review. Use **Undo** and **Redo** in **Tiles** for the entire import, including placement. Choose **Save** to persist the set and layout. Changing a room through import clears its separate Map undo stack.

![Tiles workspace showing Import on the left, the four-column sheet in the center and Import info expanded on the right](../images/tiles-import.png)

When you switch to another Tiles mode, hover over **Import** to see “Resume artwork import”. Click it to continue your draft. The draft stays in memory until you apply or cancel it, open another project or close the workspace. Saving the project excludes unapplied imports.

After **Apply**, the editor opens the assembled [Sheet](#edit-a-saved-sheet). You can place it later without the source image. The [CLI](import-tile-sets.md#place-a-block) also supports whole-sheet placement, masks and crop recipes.

#### Crop the source

In Original, Indexed, Crop and the Map placement preview, scroll vertically with the wheel, horizontally with **Shift+wheel** and zoom at the pointer with **Ctrl+wheel** (**Command+wheel** on macOS). Original and Indexed share the same view. Navigating in Crop leaves the pending crop rectangle unchanged.

Click **Crop** in the top toolbar. Drag across the full SMS image to keep the area inside the blue border. Drag anywhere along an edge to change the width or height. Drag a corner to adjust both dimensions while the opposite corner stays fixed. The cursor indicates the resize direction. The canvas shows the selection’s pixel dimensions and top-left coordinates. Use the arrow keys to move one source pixel at a time, or **Shift** with the arrows to adjust the right or bottom edge. **Full image** selects the whole source.

Hover over a toolbar icon to see its name. Choose the **Use crop** check mark or press **Enter** after dragging. The **Cancel** cross or **Escape** returns to the previous preview with your edits intact. The source file stays unchanged.

The grid shrinks in proportion to the selection, rounded to whole tiles with at least one tile per axis. **Uncrop** restores the full image and its previous grid dimensions. Changing the crop clears pixel corrections. If **Exact pixel grid** reports an error, adjust the crop or grid so each output pixel covers a whole block of source pixels.

![Crop mode with a 16 × 12 pixel selection and the excluded margins shaded](../images/tiles-import-crop.png)

### Edit a saved sheet

To draw from scratch, choose **Set → New sheet** in the bottom browser. Type a name, press **Enter**, adjust columns and rows with the sliders or arrow keys, then choose **Create sheet**. The starting size is 8 × 8 tiles. Draw anywhere on the canvas.

Use **Set → Resize sheet** to preview a new size. Shrinking cuts cells from the right and bottom. Growing adds blank tiles. **Resize** keeps the top-left corner fixed. Tiles undo restores the previous sheet. Patterns already allocated to slots remain available to existing rooms.

In a narrow Tiles Editor window, Fit, Pixel grid, Tile boundaries and Swap colors move together to a second toolbar row. Hover over an icon to see its action and any shortcuts. **Pixel grid** is available at **20× zoom and above**. Zooming out hides the lines and disables the button. Zoom back in to restore your previous setting. **Tile boundaries** works independently. The artwork opens centered. Scroll vertically with the wheel, horizontally with **Shift+wheel**, and zoom at the pointer with **Ctrl+wheel**. Press **F** to fit and recenter the artwork.

**Project tile sets** shows each set in its saved arrangement, including orientation and palette choices. The first set opens automatically. Search by name, click a card or use the arrow keys. Drag the divider up to reveal more rows. Sheets with no allocated patterns work the same way.

**Undo and Redo** follow one timeline for Tiles edits and searches in Editor and Library. Paint a pixel, type a query and click outside the field. The first **Ctrl+Z** undoes the query and the second undoes the pixel. **Ctrl+Y** or **Ctrl+Shift+Z** reapplies them in order. The toolbar arrows do the same. A new query or drawing edit clears Redo. Searches never mark the project unsaved or change its file.

**Search tile sets** shows text immediately and updates results after a quarter of a second without typing. Characters typed less than half a second apart form one step, even when several arrive together. Text received with a recognized paste shortcut forms its own step. Moving the caret, changing focus or replacing selected text ends a typing group. Undo restores the text, caret and selection. Editor and Library keep their own query values. In Editor, **Enter** opens the first match and **Esc** clears the field. You can undo that clear. Clearing, Undo and Redo refresh matches immediately.

When a set has no saved layout, the editor lays it out in slot order with up to eight columns. Drawing in the empty end of a partial row with Pencil fills out the rectangle. Choose **Save** to keep the layout.

1. Check the active tile ID, transform, palette slot and use count above the 1× preview. Use **Ctrl+wheel** for zoom and **F** to fit.
2. Choose **Select pixels** (**M**) or **Select tiles** (**Shift+M**). As in Import, a drag replaces the selection. **Ctrl+click** or **Ctrl+drag** toggles part of it. Blue shading and dashed edges mark selected tiles. You can paint or clear them without changing the gaps. Select a rectangle for copy, paste or transforms. **Esc** clears the selection. With no selection the entire sheet is editable.
3. Choose **B** for Pencil and draw across a join. A quick drag paints through the release pixel in a single stroke. In-place painting keeps the same tile IDs. Hover the pattern number above the preview to see linked cells, group names, map uses and sprite parts. Changes appear wherever the pattern is used, including existing maps and sprites. The editor outlines linked cells. When a pattern repeats in the sheet, review the affected cell, map and sprite counts before confirming. Check numeric references in game code separately.
4. To change just one copy, click the cell with Select, press **Esc** to clear the selection, then choose **Detach** before painting. The active cell gets a private copy in its displayed orientation. Other cells, maps and sprites keep the original. Use **Detach** if a stroke would assign conflicting colors to one linked pixel.
5. Clear the selection and use Pencil with a nonzero color in the surrounding grid to grow the saved sheet. The editor fills any gaps with independent blank cells. Growing left or up moves named groups with the artwork. An untouched margin takes no space in the saved sheet.
6. **Esc** cancels a stroke. Release to finish. Undo and Redo restore the pixels, dimensions and references for the entire stroke. The footer shows **Undid tile edit** or **Redid tile edit**. **Unsaved** indicates whether the project differs from the last save point. Detach has its own undo step.

![Four white pixels across a join in a 4 × 3 sheet, with a 1× preview in the inspector](../images/tiles-sheet.png)

#### Fill, group and frame a drawing

- Select pixels with **M** or whole tiles with **Shift+M**. Drag a rectangle and choose **Fill** above the color controls to apply the primary ink in one edit. This replaces every selected color. If a pattern link would change an unselected cell, Fill gives the changed occurrence a separate pattern. **Esc** clears a selection.
- Open **Groups** above the color controls. Select a tile rectangle, choose **Name region**, enter a unique name and press **Enter**. Choose a group to select its rectangle again. **Rename** edits the name. **Remove** keeps the artwork. **Colors** brings back the palette.
- For a regular grid, select one frame to define its width and height. **Slice sheet** divides the entire sheet from the upper left using those dimensions. Type a prefix, press **Enter** and check the row order and count. Confirm to create all groups in one edit or press **Esc** to cancel. Partial frames are rejected.
- Compare poses using the bottom center of each thumbnail as the common origin. Scroll the inspector to reach more groups. Choose **Pose only** to hide the selected group from Map. **Show in Map** restores it. The whole sheet remains available.
- To keep a rectangle including its blank margins, select it with **Shift+M** and choose **Set bounds**. Confirm the crop or cancel it. Every group must fit inside the new rectangle. To add blank margins on the right or bottom, clear the selection and choose **Set bounds** to open the resize preview.

Use **Undo** and **Redo** to step through edits, then **Save**. Restarting opens Default Tile Set. Choosing another set and switching tabs keeps your place during the session.

#### Place the selection in Map

Map starts with an empty brush. Press **Escape** to clear a group or cancel an unfinished stroke and clear the brush. In **Map → Brush**, filter by tile set or use **Find group**. Hover a picture to see its name. Click the picture to load the group into the enlarged preview. **Whole set** uses the entire sheet, including a sheet with just one tile. For a sheet larger than the room, choose a smaller named group.

Click the room at the top-left corner of the desired placement. Drag to repeat the group at intervals of its width and height. Only complete groups fit. Release to finish one stroke, or press **Esc** during the drag to cancel. One **Undo** reverses the entire stroke. The brush includes blank cells by default. Turn on **Skip blanks** to preserve the room under tiles whose pixels all use ink zero. Partially drawn tiles replace their entire destination cells.


**Set only** keeps a large sheet editable even when its patterns exceed the available background slots. The import review shows these as **stored**. New blank sheets also start in project storage. The browser includes sheets with stored patterns. Placement allocates the selected stored patterns once and checks the 448-slot total across rooms, including generated patterns. If a selection exceeds capacity, choose fewer tiles. Library publishing requires a fully allocated set.

Select a destination room in **Map** first. Return to **Tiles**, select the block and choose **To Map** in the inspector. Separate tiles keep their spacing, and Map leaves the gaps untouched. The bounding rectangle must fit the room. A pixel selection includes each tile it touches. With no selection the whole sheet goes to Map. Choose **Base** or **Scenery**, then click the top-left destination. Check the outline, changed cell count and free slots. **Cancel** returns to the selection. **Apply** records one Map edit. Use Map undo to revert placement. Newly allocated patterns stay in Tiles until you undo the allocation there. Save to keep the changes.

![Map placement preview showing a 4 × 3 block at column 14 and row 10](../images/tiles-sheet-preview.png)

### Paint and select

Choose a primary index with a left click on the palette and a secondary index with a right click. Paint with the corresponding button. **X** swaps the colors. **I** picks an index from the canvas. **E** writes index zero, whose appearance depends on the rendering context.

Use **B** for Pencil, **G** for flood fill, **L** for Line, **R** for Rectangle, **U** for Filled rectangle and **M** for a pixel selection. **Esc** cancels a stroke or clears a selection. Copy and paste pixels with **Ctrl+C** and **Ctrl+V**. Paste starts at the selection origin and must fit. **Delete** clears the selection or the whole editing area. Press **Ctrl+Z** to undo. To redo, press **Ctrl+Shift+Z** or **Ctrl+Y**. On macOS, use **Command** in place of **Ctrl**.

Flip, rotate or shift the pixels with the top toolbar. A shift wraps the right edge around to the left. Rotation requires a square selection. These commands edit the stored patterns. Map placement flips remain independent. Hover for tool names and open **…** for commands that do not fit.

Scroll over the canvas or use **+** and **-** to zoom. When zoomed in, drag the scrollbars below and to the right of the artwork. You can also pan with the middle button or **Space** and drag. Press **F** to fit and recenter. Toggle the pixel grid and tile boundaries separately. If a room layout is available, **Room** lets you pick a pattern from the scene. **Sheet** returns to painting.

### Arrange tiles

Edit individual tiles directly on the sheet. Use **Shift+M** to select whole tiles or **M** for pixels. Drag to replace the selection. **Ctrl+drag** toggles a rectangle. A stroke across tiles is one undo step. Use **Detach** first to change just one occurrence of a shared tile.

Right-click a rectangle for **Cut**, **Copy** or **Paste**. The shortcuts are **Ctrl+X**, **Ctrl+C** and **Ctrl+V**. Select a destination large enough to fit the copied pixels. Paste starts at the upper left. Use one solid rectangle for clipboard actions. **Delete** clears pixels and keeps the sheet dimensions.

Use **Set** for creating, renaming, duplicating or removing collections. Confirm names with **Enter**. Removal checks known dependencies. Review numeric references in ROM source and external data before confirming.

### Review hardware patterns

Save and close the editor before applying a plan. Preview the saved project with the CLI.

```sh
smsengine-cli tilesets patterns smsengine.json
smsengine-cli tilesets patterns smsengine.json --allocate "Furniture" --order --cleanup
```

The first command shows how many missing sheets would be added. The second also allocates stored patterns for Furniture, orders movable slots by first appearance in the sheets and removes unused movable patterns. Each flag works independently. Compare the stable IDs in `before` and `after`. The first `fixedPrefix` slots stay in place. Layers and sheets protect referenced IDs. Numeric references in game code and external files need manual review.

`exportSlots` lists the ROM slot for each resulting pattern. Export can reuse identical or flipped patterns without merging editable IDs. With room data, unused sheet-only slots beyond the fixed and sprite range are omitted and shown as `-1`. Without room data the exporter keeps those patterns available to game code. To write the reviewed project, repeat the command with the same flags and append `--apply TOKEN` using the returned token. Changing the options or file requires a fresh preview.

### Inspect colors and save

**Inks** shows the game slot number, palette name and 16 swatches for the tile under the pencil. Move off the canvas to see the active tile’s colors. Scroll the inspector to reach more sections or click a header to fold it.

1. Choose primary and secondary inks with left and right click. Painting writes the ink number and preserves each existing cell’s slot. New cells inherit the active tile’s slot, or slot 0 on an empty sheet. Editing a shared pattern affects its other uses.
2. To change default colors, choose **Select tiles**, drag a rectangle or choose **Select all**, then click a named game slot. **Mixed** means the selected tiles use both slots. For example, select just a tree’s crown to give the leaves a different palette from the trunk. This changes future placements with **Use tile colors**. Existing map cells keep their slots.
3. To edit the primary ink itself, click the Palettes icon next to Swap in **Active colors**. Check the [palette’s usage](use-asset-library.md#edit-and-share-palettes) before changing it. If both slots use the same palette, both will change.
4. Expand **Library references** to compare a set’s published colors with game colors. Each selector saves a reference for that slot. Choose **Game colors** to clear it. **Missing** means the reference is unavailable. Drawing and builds still use game colors. **Copy to project** makes an editable copy and leaves both slots alone.

Choose **Save** to write the tiles, palette, per-set preview references and preview layout to `smsengine.json`. Open **Emulator** and choose **Build & Play** to use the saved assets declared by the project. [Build-time controls](../frontend-guide.md#tile-editor-mode-configuration) · [Generate tiles](generate-assets.md#generate-a-hazard-tile) · [Share tile sets](use-asset-library.md#import-and-publish-tile-sets)

## Try changing the tile a ROM displays

Make a working copy of the [pickup gem project](pickup-gem.md#draw-a-tile), resize its sheet to 2 × 1 and draw a checker in the second tile using two swatches. Save and close the editor. Use the [pattern planner](#review-hardware-patterns) with `--allocate "Default Tile Set"` and apply the reviewed plan. Verify that the checker exports to slot 1. The sample initializes the name table with references to pattern slot 0, uploads your palette, and copies the first generated pattern into that slot.

```go
sms.UploadPalette(Colors)
sms.UploadTile(0, Patterns, 0)
```

The first argument to `UploadTile` is the **destination slot in VRAM**. The last argument is the **source index in the export**. Change the last argument to `1` in your local sample and rebuild. The screen now repeats your second tile. [Go tile export sample](../../romkit/examples/gotiles/cmd/main.go)

For a complete drawing and build walkthrough, start with the [pickup gem](pickup-gem.md).
