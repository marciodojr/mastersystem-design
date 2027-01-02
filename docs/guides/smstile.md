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

1. For placement, choose the destination room in **Map** first. In **Tiles**, choose **Import** on the left toolbar. **Editor → Project tile sets → Import artwork** opens the same tool.
2. Select a PNG or WebP in the file chooser. It starts in the project folder. On Linux with Zenity, the desktop chooser opens over your current Tiles view. In the built-in browser, click a folder to enter it or **Up** to leave it. Selecting a file opens the converted tiles on the center canvas. Use **+** and **−** in the right inspector to expand or collapse **Import info**, **Tile set**, **Palette** and **Destination**. **Preview**, **Cancel** and **Apply** stay at the bottom. To replace an unapplied draft, click the active **Import** tool again and confirm with **Choose image**. Cancelling either dialog or selecting an unreadable file keeps the draft and its pixel corrections. A new preview starts with fresh settings. **Tile Set name** fills in with the filename without its extension. Edit it to keep a custom name, or clear it and choose **Preview** to restore the filename.
3. To remove margins, [crop the source](#crop-the-source) first. In **Tile set**, adjust **Columns** and **Rows** in tiles. The initial preview fits the image inside 32 columns × 24 rows, rounding to whole tiles. A square starts at 24 × 24 and a 16∶9 image at 32 × 18. Even small images scale up. Choose **Original size** to keep one output pixel per source pixel after cropping. The importer fills partial tiles on the right and bottom with index 0. For example, 724 × 544 pixels become 91 × 68 tiles. Clear the checkbox to resume resizing. The maximum sheet area is 65,536 tiles.

   - Drag a slider and release to refresh the preview, or focus a slider and use the arrow keys for single steps. Turn off **Keep aspect ratio** to adjust each axis independently. Turning it back on fits the current crop’s proportions inside the current dimensions.
   - Double-click a value or press **Ctrl+A** to replace it. You can type larger dimensions for standalone sheets. Placement must fit the room, and the project still has a 448-pattern budget.
   - Choose the named game slot to use when indexing the image. Check the swatches against the colors in Palettes. Fully transparent pixels and padding use index 0. For sprites, enable **Sprite artwork · Palette 1**. The converter uses the second game palette and limits visible colors to indices 1–15. Clear the option to restore the previous background palette.
   - In Indexed, use the checkerboard to inspect transparency and padding. Choose **Select pixels** (**M**) or **Select tiles** (**Shift+M**). Drag from corner to corner to replace the selection. **Ctrl+drag** toggles a rectangle. From **Select pixels**, use **Shift+drag** for a whole-tile range. Release to keep it or press **Esc** during the drag to restore the previous selection and tool. The [line, wand and outline tools](#paint-and-select) work here too. Use **Fill selection** (bucket) for the current ink or **Delete** for ink 0. Both replace opaque artwork inside the selection and undo in one step. The selection stays active. Esc clears the selection. [Draft history and project history](../user-manual.md#import-artwork-into-tiles)

4. Click **Preview** or press **Enter** after typing. Click **Original** above the canvas to see the source crop before SMS color rounding. Click **Indexed** to return to the editable grid. Both views keep the same pan and zoom. With **Original size** enabled, the padded edges appear only in Indexed. Switching views preserves pixel corrections. **Apply** always imports the indexed result. [Comparison at both window sizes](../milestones/113-artwork-comparison.md#one-canvas-at-both-sizes)

   In **Indexed**, use **Pick** to sample a pixel or select a swatch in **Palette**. Click with **Pencil** to correct one pixel before optimization. Drag **Eraser** (**E**) to write ink 0. **Reset edits** removes all corrections. Toggle **Grid** to hide the lines. Scroll to zoom, right-drag to pan or click **Fit** to see the whole sheet. Changing the grid dimensions clears corrections.
5. In **Destination**, choose **Set only** to leave the map unchanged. To place the sheet in the current room, choose **Base** or **Scenery**, then click the top-left destination in **Scene 1×** or enter a zero-based column and row. Index 0 on scenery reveals the base. The scene includes the current room's initial sprite placements.
6. Expand **Import info** to compare the SMS source thumbnail with the converted tiles. Check color error, new and reused patterns, map changes and remaining slots. Import automatically reuses flipped and rotated patterns while preserving each tile’s orientation. Sheet bytes compare isolated patterns before and after optimization. The 448-slot budget includes all rooms and generated patterns. If placement fails, the scene shows the unchanged room. Adjust the destination or revise the artwork, then preview again.
7. Choose **Apply** to log the imported set and make one workspace edit or **Cancel** to discard the review. Use **Undo** and **Redo** in **Tiles** for the entire import, including placement. Choose **Save** to persist the set and layout. Changing a room through import clears its separate Map undo stack.

![Tiles workspace showing Import on the left, the four-column sheet in the center and Import info expanded on the right](../images/tiles-import.png)

When you switch back to the editor, hover over **Import** on the left or **Import artwork** in **Project tile sets**. Both show “Resume artwork import” and reopen the same draft. The draft stays in memory until you apply or cancel it, open another project or close the workspace. Saving the project excludes unapplied imports.

After **Apply**, the editor opens the assembled [Sheet](#edit-a-saved-sheet). You can place it later without the source image. The [CLI](import-tile-sets.md#place-a-block) also supports whole-sheet placement, masks and crop recipes.

#### Crop the source

In Original, Indexed, Crop and the Map canvas, scroll vertically with the wheel, horizontally with **Shift+wheel** and zoom at the pointer with **Ctrl+wheel** (**Command+wheel** on macOS). Original and Indexed share the same view. Navigating in Crop leaves the pending crop rectangle unchanged.

Click **Crop** in the top toolbar. Drag across the full SMS image to keep the area inside the blue border. Drag anywhere along an edge to change the width or height. Drag a corner to adjust both dimensions while the opposite corner stays fixed. The cursor indicates the resize direction. The canvas shows the selection’s pixel dimensions and top-left coordinates. Use the arrow keys to move one source pixel at a time, or **Shift** with the arrows to adjust the right or bottom edge. **Full image** selects the whole source.

Hover over a toolbar icon to see its name. Choose the **Use crop** check mark or press **Enter** after dragging. The **Cancel** cross or **Escape** returns to the previous preview with your edits intact. The source file stays unchanged.

The grid shrinks in proportion to the selection, rounded to whole tiles with at least one tile per axis. **Uncrop** restores the full image and its previous grid dimensions. Changing the crop clears pixel corrections.

![Crop mode with a 16 × 12 pixel selection and the excluded margins shaded](../images/tiles-import-crop.png)

### Edit a saved sheet

To draw from scratch, choose **Project tile sets → New tile set** in the bottom browser. One click opens a blank 32 × 24 drawing. The editor uses the first available name in the sequence **Tile set 01**, **Tile set 02**, and so on. Use **Rename tile set** or **Resize tile set** afterward to change it. Draw anywhere on the canvas.

Hover over the dimensions above the canvas to see how many tiles Save includes. Erasing an outer mark keeps the blank tiles in the sheet. The blue-gray working area outside the sheet is excluded.

Use **Project tile sets → Resize tile set** to preview a new size. Shrinking cuts cells from the right and bottom. Growing adds blank tiles. **Resize** keeps the top-left corner fixed. The editor keeps your zoom and panel position and shows the new dimensions. Confirming unchanged dimensions leaves Undo and Redo intact. Tiles undo restores the previous sheet. Patterns already allocated to slots remain available to existing rooms.

Before confirming **Remove tile set**, check the name and dimensions against the card. If the dialog warns about numeric ROM references, check any code that uses tile numbers. The project must keep at least one allocated tile. A sheet stored without hardware slots does not meet this requirement.

In a narrow Tiles Editor window, Fit, Pixel grid and Tile boundaries move together to a second toolbar row. Swap colors stays in **Painting**. Hover over an icon to see its action and any shortcuts. **Pixel grid** is available at **20× zoom and above**. Zooming out hides the lines and disables the button. Zoom back in to restore your previous setting. **Tile boundaries** is available from **2×**. At 1× the lines disappear so every pixel stays visible. Zooming back in restores your boundary setting. The artwork opens centered. Scroll vertically with the wheel, horizontally with **Shift+wheel**, and zoom at the pointer with **Ctrl+wheel**. Press **F** to fit and recenter the artwork.

**Project tile sets** shows each set in its saved arrangement, including orientation and palette choices. The first set opens automatically. Search by name, click a card or use the arrow keys outside the search field. Left and Right follow the list across rows. Up and Down move to the nearest column in the adjacent row and stop at the top or bottom. If the current set is filtered out, any arrow opens the first match. Drag the divider above the cards up to reveal more rows, or down to give the canvas more space. Release to keep the height or press **Esc** while dragging to restore it. At 848 × 620, expanding the browser fits two rows at the default card size. Sheets with no allocated patterns work the same way. Scroll over the cards to browse without opening a set, even while typing in search. Small trackpad movements add up to whole rows. Point at a card and use Ctrl+wheel (Command+wheel on macOS) or + and − to resize previews.

The second open tile set reveals tabs. Select a tab to restore its zoom and pan. A dot marks unsaved edits. Hover and click × to close a view without discarding edits. Project Save includes closed sets. When only one set remains, the canvas reclaims the tab row.

**Undo and Redo** follow one timeline for Tiles edits and searches in Editor and Library. Paint a pixel, type a query and click outside the field. The first **Ctrl+Z** undoes the query and the second undoes the pixel. **Ctrl+Y** or **Ctrl+Shift+Z** reapplies them in order. The toolbar arrows do the same. A new query or drawing edit clears Redo. Searches never mark the project unsaved or change its file.

**Search tile sets** shows text immediately and updates results after a quarter of a second without typing. Characters typed less than half a second apart form one step, even when several arrive together. Text received with a recognized paste shortcut forms its own step. Moving the caret, changing focus or replacing selected text ends a typing group. Undo restores the text, caret and selection. Editor and Library keep their own query values. In Editor, click a card to open a tile set, even when only one matches. **Enter** leaves the search field focused and the current sheet unchanged. **Esc** clears the field. You can undo that clear. Clearing, Undo and Redo refresh matches immediately.

When a set has no saved layout, the editor lays it out in slot order with up to eight columns. Drawing in the empty end of a partial row with Pencil fills out the rectangle. Choose **Save** to keep the layout.

1. Expand **Selection** to see the active column and row, ink count and selection dimensions. Hover with **Pencil** to check the tile and pixel coordinates. Use **Ctrl+wheel** to zoom at the pointer and **F** to fit. Fit stops at 1×. If part of the sheet is still outside the window, hold **Space** and drag with the left mouse button, or drag with the middle mouse button. During a drag, **Panning** replaces the brush preview and shows the tile coordinates under the pointer. Release the mouse button to return to the tool. Drag the vertical scrollbar to see visible rows or the horizontal scrollbar to see visible columns. Both use zero-based tile coordinates. Each range includes partially visible tiles and excludes drawing margins.
2. Choose **Select pixels** (**M**) or **Select tiles** (**Shift+M**). As in Import, a drag replaces the selection. **Ctrl+click** or **Ctrl+drag** toggles part of it. Blue shading and dashed edges mark selected tiles. Use Fill or Clear to change only the selected pixels. Choosing Pencil, Eraser, Pick color, Line or the magic wand clears the previous selection. Switching back to Select pixels or Select tiles cancels an unfinished stroke. Cut, Copy and Paste support disconnected selections. Transforms require a rectangle. During a drag, **Esc** restores the previous selection even while **Ctrl** is held. From **Select pixels**, hold **Shift** and drag to select whole tiles. Press **Esc** before releasing the mouse to restore the previous selection and return to **Select pixels**, even with **Shift** held. After release, **Esc** clears the selection. With no selection the entire sheet is editable.
3. Press **B** for Pencil and choose a width under **Painting → Brush size**. Click to paint a square or drag across a join. Press **E** to erase with the same width. The outline shows the tip size. Press **Esc** before releasing to cancel. A quick drag paints through the release pixel in a single stroke. Repeated or mirrored drawings stay independent.
4. Change one of three identical tiles, save and open **Log**. Look for **Saved artwork** under TILES. The sheet goes from one unique pattern to two. Paint it back to the original to return to one.
5. Clear the selection and use Pencil with a nonzero color in the surrounding grid to grow the saved sheet. The editor fills any gaps with independent blank cells. Growing left or up moves named groups with the artwork. An untouched margin takes no space in the saved sheet.
6. **Esc** cancels a stroke. Release to finish. Undo and Redo restore the pixels, dimensions and references for the entire stroke. The footer shows **Undid tile edit** or **Redid tile edit**. **Unsaved** indicates whether the project differs from the last save point.

![Four white pixels across a join in a 4 × 3 sheet, with a 1× preview in the inspector](../images/tiles-sheet.png)

#### Fill, group and frame a drawing

- Choose a [selection tool](#paint-and-select) and use the bucket on the top toolbar to fill it. In Editor, hover over Fill to see how many pixels or tiles are selected. The count excludes gaps. Choose another ink and fill again to recolor the same area.
- Expand **Groups** below **Selection**. Select a rectangle of whole tiles, choose **Create group**, enter a unique name and press **Enter**. The status shows the group name and size. Press **Esc** while naming to cancel without losing the rectangle. Hover over a picture to see its name and dimensions. Click it to select its rectangle again. The first picture selects **Whole set**, including blank margins. This keeps **Fill** available and disables named group actions. Click the named picture to work with that group even if it covers the entire sheet. Pose-only groups appear here even when hidden in Map. **Rename** edits the name. **Remove** keeps the artwork. After confirmation, the status names the removed group and confirms its artwork was kept. Collapse **Groups** to make more room for the palette.
- Select a named group and click **Zoom to** between **Find group** and **Grid**. Press **Esc** to clear the selection for drawing. Click the return arrow or press **F** to fit the canvas. Manual zoom or pan ends group framing. Large groups may still need scrolling at 1×.
- The preview shows the selected artwork, group name and dimensions. A new whole-tile rectangle appears as **Selection** until named. Use **Find group** to filter pictures by name and the **Grid** icon beside it to toggle borders. Scroll over the pictures or drag their scrollbar to reach more groups, even when only one row is visible. Use the canvas zoom shortcut to resize them. The selected picture stays highlighted with borders off.
- To compare poses, select a named group. If another visible group has the same width and height, **‹ Previous pose** and **› Next pose** appear in place of the tile set name. The arrows follow thumbnail order and wrap at either end. They skip the whole sheet. Filter with **Find group** to narrow the comparison. Clear the filter if a pose is missing. Stepping selects the new region without editing it or creating animation frames.
- For a regular grid, select one frame to define its width and height. Hover over **Slice sheet** to check the group count and frame dimensions. The command divides the entire sheet from the upper left using those dimensions. Type a prefix, press **Enter** and check the total, grid dimensions and name range. Hover over a shortened name to read it in full. Confirm to create all groups in one edit. Press **Esc** in the preview to edit the prefix, then **Esc** again to abandon it. Cancelling a Close prompt during the preview also restores the draft prefix. **Slice sheet** is disabled until a rectangle of whole tiles fits evenly across the sheet in both directions. Hover over the button to see why it is unavailable.
- Compare poses using the bottom center of each thumbnail as the common origin. Scroll the inspector to reach more groups. Choose **Pose only** to hide the selected group from Map. **Show in Map** restores it. The status names the group and confirms whether it is available in Map. The whole sheet remains available.
- To keep a rectangle including its blank margins, select it with **Shift+M** and choose **Set bounds**. Check the old and new dimensions and the number of tiles to be removed. Confirm the crop or choose **Cancel** (Esc) to keep the selection and existing bounds. The status reads “Bounds unchanged.” Every group must fit inside the new rectangle. To add blank margins on the right or bottom, clear the selection and choose **Set bounds** to open the resize preview.

Use **Undo** and **Redo** to step through edits, then **Save**. Restarting opens Default Tile Set. Choosing another set and switching tabs keeps your place during the session.

#### Place tile sets and groups in Map

Map starts with an empty brush. Press **Escape** to clear a group or cancel an unfinished stroke and clear the brush. In **Map → Brush**, filter by tile set or use **Find group**. Hover a picture to see its name. Click the picture to load the group into the enlarged preview. **Whole set** uses the entire sheet, including a sheet with just one tile. For a sheet larger than the room, choose a smaller named group.

Regrouping a sheet leaves existing placements in position. Editing the pixels of a referenced tile still changes its appearance in the room. Undo reverses a stroke together with any new tile references it created. If later artwork edits or another room depend on those changes, resolve those edits first.

In **Base**, right-click any painted cell of a complete group to pick it up with its orientation, palette choice and priority. If several groups match, the largest wins. A partial match leaves the current brush alone. With **Skip blanks** on, click a painted tile inside the group. Right-clicking in **Scenery** removes the scenery cell.

Move the pointer to the center of the desired placement. A translucent preview snaps to the tile grid. Click to stamp the outlined area.

**Flip horizontally** reverses the group’s columns. **Flip vertically** reverses its rows. Both mirror the artwork inside each tile. Click the same flip again to return to the previous orientation. **Rotate left** and **Rotate right** turn the entire group by 90°. To place a rotated 1 × 2 group against the top edge, point at the grid line between the first two rows.

**Reset** restores the group’s original orientation and per-tile palettes. It keeps the selected group, layer, priority and **Skip blanks** setting.

A group spanning the full width or height stays aligned with the room along that axis. Drag to repeat the group at intervals of its width and height. Only complete groups fit. Release to finish one stroke, or press **Esc** during the drag to cancel. One **Undo** reverses the entire stroke. The brush includes blank cells by default. Turn on **Skip blanks** to preserve the room under tiles whose pixels all use ink zero. Partially drawn tiles replace their entire destination cells.


**Set only** keeps a large sheet editable even when its patterns exceed the available background slots. The import review shows these as **stored**. New blank sheets also start in project storage. The browser includes sheets with stored patterns. Placement gives each selected position a stable reference and checks the 448-slot total across rooms after reuse, including generated patterns. If a selection exceeds capacity, choose fewer tiles. You can publish a drawing before placing it.

To place part of a drawing, select a rectangle in **Tiles → Groups** and choose **Create group**. Open the destination room in **Map** and select its picture in **Brush**. For separated objects, make a group for each or use **Skip blanks** if the gaps are blank.

Hold the mouse button to preview your stroke. The canvas shows how many room cells changed and how many of the 448 background patterns the project would use after reuse. Press **Esc** to cancel. Release to place the group and see the count in the status bar. If the stroke exceeds capacity, release restores the original room. Choose a smaller group or reduce the number of distinct patterns, then try again.

![Map brush preview with 64 changed cells and 210 of 448 patterns used](../images/map-brush-capacity.png)

### Paint and select

Choose a primary index with a left click on the palette and a secondary index with a right click. Paint with the corresponding button. **X** swaps the colors. Press **I** to pick an index from the canvas. Left-click to set the primary ink. Right-click sets the secondary ink when there is no selection. With a selection, right-click opens the clipboard menu. Press **Esc** to clear the selection before sampling the secondary ink. Drag with **Eraser** (**E**) to write index 0 without changing either ink.

Use **Background** and **Sprite** above the sheet to check the same drawing in both contexts. Background uses the assigned palette on each tile and displays all 16 indices. Sprite uses palette 1 everywhere and shows index 0 as a checkerboard. The switch updates the active colors, group thumbnails and actual-size preview without changing any pixels, palette assignments or history. Each open sheet remembers its own view. To change palette assignments, return to **Background**.

Use **B** to draw freehand. In Editor and the Indexed view in Import, the bucket is available only when you have a selection. Press **W** and click a connected region to select it with the magic wand. Press **G** to fill the selection.

| To draw | Select | Paint |
| --- | --- | --- |
| A solid rectangle | Press **M** and drag between opposite corners. | Click **Fill** or press **G**. |
| A rectangular frame | Drag a rectangle. | Hold **Shift** and click **Fill** for a one-pixel inner outline. |
| A straight line in Editor | Choose the ink and brush size in **Painting**. Press **L**. | Drag between endpoints and release to paint. **Esc** cancels the preview. |
| A connected area | Press **W** and click an ink index. The wand follows matching pixels up, down, left and right. | Choose an ink and click **Fill**. |

**M** selects by pixel and **Shift+M** by whole tile. Both start in rectangle mode. In Editor and Import, **W** clears a whole-tile selection and always selects individual pixels. **Ctrl+click** toggles a connected region. In Import, **L** still uses the last rectangle unit to select a line for Fill. In Editor, Line shares Pencil’s brush size and mouse inks.

A new gesture replaces the selection. **Ctrl** toggles the affected pixels or tiles, so you can add a separate area or cut a hole. An outline also follows the edges of holes. Fill, Undo and Redo keep the selection available. In Editor and Import, **Esc** cancels an unfinished drag even while **Ctrl** is held. After release, **Esc** clears the selection. Selection alone leaves the drawing unchanged.

In Editor, copy and paste pixels with **Ctrl+C** and **Ctrl+V**. Select a single pixel or tile to place the entire copied shape. Paste starts at the upper left and grows the sheet if needed. In both Editor and Import, **Delete** clears only selected pixels to ink 0. This works with rectangles, the wand and whole tiles. Without a selection, Delete leaves the drawing untouched. Press **Ctrl+A**, then **Delete** to clear the entire sheet. Press **Ctrl+Z** to undo. To redo, press **Ctrl+Shift+Z** or **Ctrl+Y**. On macOS, use **Command** in place of **Ctrl**.

Flip, rotate or shift the pixels with the top toolbar. Hover over **Flip horizontally** or **Flip vertically** to check which pixels will change. With no selection, either command mirrors the entire tile set. To flip only part of the drawing, select a rectangle without gaps. The right arrow beside **Rotate right** shifts each row one pixel to the right. The last pixel wraps to the left edge of the selection. With no selection, it wraps to the left edge of the entire tile set. Select a rectangle without gaps to limit the shift. Select a square without gaps. Choose **Rotate right** for a 90° clockwise turn or **Rotate left** for a 90° counterclockwise turn. With no selection, either command turns the entire tile set if it is square. Hover to check the target before clicking. These commands edit the stored patterns. Map placement flips remain independent. Hover for tool names and open **…** for commands that do not fit.

Scroll over the canvas or use **+** and **-** to zoom. When zoomed in, drag the scrollbars below and to the right of the artwork. You can also pan with the middle button or **Space** and drag. Press **F** to fit and recenter. Toggle the pixel grid and tile boundaries separately. Use **Generator** to compare candidates in a sample room. Use **Map** to place the finished artwork.

### Arrange tiles

Edit individual tiles directly on the sheet. Use **Shift+M** to select whole tiles or **M** for pixels. Drag to replace the selection. **Ctrl+drag** toggles a rectangle. A stroke across tiles is one undo step. Only targeted pixels change, even on tiles that look alike.

Right-click inside a selection for **Cut**, **Copy** or **Paste**. Left-click a command to run it. Right-click again or press **Escape** to dismiss the menu without changing the selection. The shortcuts are **Ctrl+X**, **Ctrl+C** and **Ctrl+V**. Copy reports the number of selected pixels, counting 64 per whole tile. With nothing selected, **Ctrl+C** prompts you to select pixels or tiles and keeps the previous copy available. **Ctrl+V** prompts you to copy first if the clipboard is empty or to select a destination if nothing is selected. Cut and Copy preserve the spacing of disconnected pixels or tiles and wand selections.

To paste, select one starting pixel or tile. For a larger or irregular destination, Paste uses the upper-left corner of its bounding box. The full copied shape can extend beyond the destination selection and overlap the source. Gaps in the copied shape preserve the underlying artwork. Selected zeros overwrite the destination. The sheet grows by whole tiles to the right and down as needed, filling new empty cells with zeros. The pasted shape stays selected. One Undo reverses the paste and any growth together.

If every selected pixel is index 0, **Cut** leaves the clipboard unchanged. Use **Copy** to copy those zeros. **Delete** clears selected pixels and keeps the sheet dimensions.

The six icons on the right of **Project tile sets** import artwork, create a sheet, resize it, rename it, duplicate it or remove it. Hover over each icon for its label. Confirm names with **Enter**. Removal checks known dependencies. Review numeric references in ROM source and external data before confirming.

![Right-aligned tile set actions with the Resize tile set tooltip](../images/tiles-set-toolbar.png)

### Review hardware patterns

After saving, open **Log** and find **Saved artwork** for each changed tile set. The counts show total cells, unique patterns, reused cells and how many matches used flips. The Map brush shows project-wide usage during placement, including fixed slots and generated patterns. Unplaced artwork can have zero ROM cost. You can save over-budget drawings and reduce usage before building.

Placing a group twice links both placements to the same source positions. Similar artwork in other positions remains independent. Older maps that only recorded a shared ID cannot distinguish which copy was intended. Re-place the group once to make those placements follow a specific copy.

Save and close the editor before applying a plan. Preview the saved project with the CLI.

```sh
smsengine-cli tilesets patterns smsengine.json
smsengine-cli tilesets patterns smsengine.json --allocate "Furniture" --order --cleanup
```

The first command reports per-set counts under `sheets` and shows how many missing sheets would be added. The second also allocates stored patterns for Furniture, orders movable slots by first appearance in the sheets and removes unused movable patterns. Each flag works independently. Compare the stable IDs in `before` and `after`. The first `fixedPrefix` slots stay in place. Layers and sheets protect referenced IDs. Numeric references in game code and external files need manual review.

`exportSlots` lists the ROM slot for each resulting pattern. Export can reuse identical or flipped patterns without merging editable IDs. With room data, unused sheet-only slots beyond the fixed and sprite range are omitted and shown as `-1`. Without room data the exporter keeps those patterns available to game code. To write the reviewed project, repeat the command with the same flags and append `--apply TOKEN` using the returned token. Changing the options or file requires a fresh preview.

### Inspect colors and save

A new tile set starts with the game’s current pair. Start drawing immediately. You can use one palette in both slots. Later changes to game slot assignments leave your drawing intact.

1. **Painting** shows the artwork palettes with the same swatch size and positions as **Import → Palette**. Left-click for the primary ink or right-click for the secondary ink. Hover a swatch to see its palette, index and RGB values. A mixed sheet shows a grid for each palette and marks the same primary index in both. **L 0·3** means the left button uses slot 0, ink 3. Hover with Pencil or Line to preview the primary ink on the outlined tile. **3 → 7** means ink 7 matches the chosen color. **Unavailable** warns that the stroke would be cancelled. In **Tile colors**, enable **Show palette slots** to mark the background cells. Zoom in to see the slot numbers.
2. In Background, empty cells take the brush palette. On occupied cells Pencil, Line and Fill use the same color in the cell’s palette when possible. If that color is unavailable, the entire edit is cancelled. Erasing writes index 0. In Sprite view the indices use palette 1 and drawing preserves background assignments.
3. To change cell assignments, choose **Select tiles**, select whole tiles and choose a slot under **Tile colors**. The counts include every tile on the sheet, including repeated drawings. When the colors differ, check the preview and apply or cancel. **Mixed** means the selected tiles use both slots. Existing map cells keep their assignments.
4. Use **Tile colors** to choose the two project palettes for the set. Compare each ink in the **Before** and **After** grids. For example, ink 9 is always second on the bottom row. Check the result on the canvas before choosing **Apply** or **Cancel**. To edit a color, click the Palettes icon next to Swap in **Painting**. Edits affect every set and game slot sharing that palette. Duplicate it first to keep a change local.
5. [Publish or import a tile set](use-asset-library.md#import-and-publish-tile-sets) with both artwork palettes. In Map, click the group preview to compare different colors before placing it.

Choose **Save** to write the tiles, artwork palette IDs, palette assets and layout to `smsengine.json`. Open **Emulator** and choose **Build & Play** to use the saved assets declared by the project. [Build-time controls](../frontend-guide.md#tile-editor-mode-configuration) · [Generate tiles](generate-assets.md#generate-a-hazard-tile) · [Share tile sets](use-asset-library.md#import-and-publish-tile-sets)

## Try changing the tile a ROM displays

Make a working copy of the [pickup gem project](pickup-gem.md#draw-a-tile), resize its sheet to 2 × 1 and draw a checker in the second tile using two swatches. Save and close the editor. Use the [pattern planner](#review-hardware-patterns) with `--allocate "Default Tile Set"` and apply the reviewed plan. Verify that the checker exports to slot 1. The sample initializes the name table with references to pattern slot 0, uploads your palette, and copies the first generated pattern into that slot.

```go
sms.UploadPalette(Colors)
sms.UploadTile(0, Patterns, 0)
```

The first argument to `UploadTile` is the **destination slot in VRAM**. The last argument is the **source index in the export**. Change the last argument to `1` in your local sample and rebuild. The screen now repeats your second tile. [Go tile export sample](../../romkit/examples/gotiles/cmd/main.go)

For a complete drawing and build walkthrough, start with the [pickup gem](pickup-gem.md).
