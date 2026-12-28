# 2. Build a rocket from nine tiles

[Course](README.md) · [1. Palettes](01-palettes.md) · [All tile grids and groups](02-tile-grids.md) · [Finished checkpoint](#recover-the-finished-sheets)

The orange nose of the rocket fits in a single tile. The window sits in the square below it, and both fins stretch across the joins. Draw the nine squares together and you can place the whole rocket on each planet with one click.

![World contains Cinder’s rocket, red suns, instruments, messages, water, bridge, crystals, Earth, wormhole and blast. Crew shows four astronaut poses, two alien poses and both supplies.](images/02-tiles/sheets.svg)

*World is one tall sheet, shown in three sections. Crew is a separate sheet. The two astronaut poses in the lower half of Crew face left.*

A **tile** is an 8 × 8 square of pixels. Each pixel stores one of the 16 ink numbers from [Lesson 1](01-palettes.md). A **Tile Set** collects these drawings on a sheet. A **group** gives a rectangle on that sheet a name. Later, Map can stamp the **Rocket** group and Sprites can turn **Stride A** into a pose.

**Choose a starting point.** To draw the game yourself, follow the steps below with the [tile grids](02-tile-grids.md) open alongside the editor. To practice publishing and reusing finished art first, [open the checkpoint](#recover-the-finished-sheets) and jump to [Publish both sets](#publish-both-sets).

## Start with the game colors

Use the [course folders](README.md#set-up-your-own-copies) and terminal from Lesson 1. Start with **practice** saved with Dusk in game slot 0 and Suit in slot 1. If you missed the lesson, [recover its final project](01-palettes.md#recover-the-finished-project) and replace the first line below with `art="$recovered"`. On macOS, use Command wherever a step says Ctrl.

```sh
art="$course/practice"
"$course/smsengine" project open --library-dir "$course/library" "$art"
```

1. In **Tiles → Editor**, look at **Project tile sets** at the bottom. Keep **Ink samples**. The practice program still uses it.
2. Click **New tile set** (**+**). A blank 32 × 24 sheet opens. Click **Rename tile set** (the pencil above the cards). Select the old name with **Ctrl+A**, type `World` and press **Enter**.
3. Click **Resize tile set**. Move the two sliders to **8 columns** and **34 rows**. Check the name and dimensions before clicking **Resize**. The warning covers blank cells trimmed from the right. The left edge stays in place.
4. Expand **Tile colors**. In the top dropdown choose **0 · Dusk**, then choose **1 · Suit** in the second. New sheets inherit the game pair, so both may already be correct. The **Tile set** counts should put all 272 cells in slot 0.
5. Click **Sprite** above the canvas. The black sheet becomes a checkerboard because this view uses slot 1 and treats ink 0 as transparent. Click **Background** to draw World.

![The two Tile colors dropdowns select Dusk and Suit. Sprite reveals transparent ink 0 and Background brings black back.](images/02-tiles/colors.gif)

*Switching the preview leaves the drawing and its slot assignments alone.*

**Why does Ink samples still look different?** Each set remembers its own two artwork palettes. Map and the game use the current game slots. A sheet created before Lesson 1 can still show Sample ground in Tiles even while the game uses Dusk. Check the two names under **Tile colors** if a drawing looks right in one editor and wrong in another.

## Draw your first patch of ground

Coordinates start at zero. Tile **(2,0)** is the third tile in the first row. Inside that tile, pixel **(1,3)** is the second pixel of the fourth line. Watch the tile coordinates under the canvas as you move the pointer.

```text
11111111
11111111
11111111
13111111
11111111
11111111
11111111
11111111
```

1. Point at the top row and hold **Ctrl** while rolling the wheel up. At **20×** or higher, turn on **Pixel grid**. Turn on **Tile boundaries** to see the heavier lines between tiles. Press **F** to fit the sheet if you lose your place.
2. In **Painting**, left-click ink **1**. Press **Shift+M** for **Select tiles**. Click tile **(2,0)** once. Check the selection covers one square. Press **Enter** to fill it, then **Esc** to deselect.
3. Press **B** for **Pencil**. Set **Brush size** to **1 px** and choose ink **3**. Click pixel **(1,3)** once. If the footer shows whole-sheet pixel coordinates, that is **(17,3)**. Save with **Ctrl+S**.

![The reader selects ink 1, presses Shift+M, selects one tile, fills with Enter, deselects with Esc and uses B and ink 3 to paint a single pixel before saving.](images/02-tiles/draw.gif)

*The one pale fleck breaks up a solid patch of dark ash. The 63 other pixels still use ink 1.*

To copy a finished tile, press **Shift+M**, click its square and press **Ctrl+C**. Click the destination tile, press **Ctrl+V**, then **Esc**. A copied patch can be edited independently. If the sheet grows unexpectedly, use **Ctrl+Z** and check that you clicked inside its bounds.

## Join the rocket across three rows

Open [World rows 6–8](02-tile-grids.md#world-row-6). Use **only the first three blocks** on each line for the rocket. Each block has eight characters, one per pixel. Spaces divide tiles. Each new line moves down one pixel. Zoom until you can see the 3 × 3 square, leaving space for the crater on the right.

1. Fill the rectangle from **(0,6)** to **(2,8)** with ink 1. Deselect. With the one-pixel Pencil, change the other pixels using the grid. Leave every printed 1 alone. Use ink 0 for the black gaps.
2. Start with the nose in **(1,6)**. The top line is `111BB111`. Put ink B in the center two pixels. On the next line, `11BCCB11`, put C between two B pixels. Work down through the white hull. The two outside tiles stay dark until the last line.
3. Continue straight down into row 7. The blue window sits in **(1,7)**. Where the fins start, the three blocks read `111111A3 57777655 3A111111`. Follow that stripe across both joins.
4. In row 8, look for `111ABBBA AAAAAAAA ABBBA111` on the first line. The red center should run across both seams. Compare the result in **Preview · 1:1** with the [finished sheet](images/02-tiles/sheets.svg). A dark vertical break usually means you skipped the first or last pixel of a tile.
5. Expand **Groups** in the right panel. Collapse **Painting** if space is tight. Press **Shift+M** and drag from tile **(0,6)** through **(2,8)**. Release the mouse. Check **Selection** shows **3 × 3** and a complete rocket.
6. Click **Create group**, type `Rocket` and press **Enter**. Save. Click the new picture in **Groups** to select the same rectangle again.

![A left drag with Select tiles covers the complete rocket. Create group, the keys for Rocket, Enter and Ctrl+S name and save it.](images/02-tiles/rocket.gif)

*The preview includes both fins and the feet. The purple crater and the exhaust stay outside the group.*

### Finish World

Use the [World group table](02-tile-grids.md#world) as your checklist. Follow each linked row and name every rectangle with **Create group**. Skip Rocket if you already named it. The table accounts for all 272 cells in 53 groups.

| Rows | Draw and check |
|---|---|
| [0–1](02-tile-grids.md#world-row-0) | Finish the ground variations, rims, hatch, clock and cargo outline. Leave **Space** black at (0,0). |
| [2–5](02-tile-grids.md#world-row-2) | Draw both suns together, including the horizon. Keep the black corners inside the 8 × 4 group. |
| [6–8](02-tile-grids.md#world-row-6) | Finish the crater, trail, ridge pieces and exhaust beside the rocket. |
| [9–21](02-tile-grids.md#world-row-9) | Copy repeated letters where the ink matches. Include all eight tiles of each message so it erases the previous one. |
| [22–24](02-tile-grids.md#world-row-22) | Repeat the Water group beside a Bridge. Keep the three crystal pieces separate so a wall can stop at a gap. Leave room for Blast on the right. |
| [25–33](02-tile-grids.md#world-row-25) | Finish the planet names, Earth, Wormhole, the three views from orbit, Flare and HOME. Earth and the rocket appear again on the way home. |

## Make Crew and its left-facing poses

1. **Save** World. Create another set, name it `Crew` and resize it to **5 columns** and **4 rows**. Confirm **Dusk** and **Suit** in **Tile colors**.
2. In **Background**, press **Shift+M**. Drag from **(0,0)** through **(4,3)**. Under **Tile colors → Selected tiles**, choose **1 · Suit**. Check that all 20 tiles will change, then click **Apply**. Press **Esc** and save.

![Shift+M and a left drag select the whole Crew sheet. Choosing slot 1 and Apply assigns all 20 cells to Suit.](images/02-tiles/slots.gif)

*Crew now draws with Suit. The game slots stay as they were.*

3. Follow the [Crew grids](02-tile-grids.md#crew). Leave ink 0 around the helmet and between the boots. Use ink 1 for black outlines. Draw **Stride A** in the top-left 2 × 2 square and **Stride B** immediately to its right.
4. Select the entire **Stride A** rectangle, copy it and paste with the upper-left corner at **(0,2)**. Leave the pasted 2 × 2 area selected. Click **Flip horizontally** once. Repeat with **Stride B** starting at **(2,2)**. Compare with [rows 2 and 3](02-tile-grids.md#crew-row-2). The visor should lead and the orange pack should trail. If the whole sheet flips, undo and select just one pose.
5. Draw both aliens and the two pickups in column 4. Name the eight rectangles from the table. Under **Groups**, select each named picture and choose **Pose only**. Check that the button changes to **Show in Map**. Click **Sprite** to inspect the gaps in the suit, then save.

![Sprite reveals the transparent edges. Selecting Stride A and clicking Pose only changes the action to Show in Map. Ctrl+S saves it.](images/02-tiles/pose.gif)

*Pose only hides a named group from the Map brush. The group stays available in Sprites.*

## Make the poses available to Sprites

A palette slot chooses colors. A **pattern slot** holds the 8 × 8 drawing itself. Saving an unplaced sheet can leave its patterns in project storage. Sprites needs a matching drawing in the correct orientation in slots 0–255. Give Crew its slots before placing the much larger World sheet.

1. Save and close the workspace. From the same terminal, preview the [pattern plan](../smstile.md#review-hardware-patterns).

   ```sh
   go run ./cmd/smsengine-cli tilesets patterns "$art/smsengine.json" --allocate Crew
   ```

2. Check `sheets.Crew.cells` is 20. In the fresh project, `before` has 17 entries for Ink samples and `after` has 37. The first 17 stay in order. The 20 new positions are **17–36**. The numbers *inside* these lists are project IDs and can be larger than 255. The export can reuse identical or mirrored patterns, so its count may be smaller. Copy the value of `token`.
3. Replace `TOKEN` below with that value. Run the command and check for `"applied":true`. If the project changed, preview it again and review the new plan.

   ```sh
   go run ./cmd/smsengine-cli tilesets patterns "$art/smsengine.json" --allocate Crew --apply TOKEN
   ```

4. Reopen the art project. Check that both sheets and their groups survived. **Build & Play** still shows the palette samples. The map and actors come in later lessons.

   ```sh
   "$course/smsengine" project open --library-dir "$course/library" "$art"
   ```

## Publish both sets

1. In **Tiles → Editor**, open **Crew**. Click **Library** on the left, then **Source → Publish** on the right. Check the name and **5 × 4** dimensions.
2. Under **Artwork palettes**, click **Slot 1** to inspect the selected tile with Suit. Both palette strips travel with the set. The sample switch leaves the saved drawing alone.
3. Under **Publish to library**, keep the name `Crew`. Click **Review publication**, check the name again, then click **Confirm publication**. Choose **Browse** and look for Crew.
4. Switch to **Publish**, select **World** from **Project tile sets** at the bottom and repeat with **Slot 0**. Check for **8 × 34** and **53 groups**. Confirm and find both sets in **Browse**. Close the workspace.

![In Library, Source changes to Publish. The reader compares slot 1, reviews and confirms Crew, then returns to Browse.](images/02-tiles/publish.gif)

*Review lets you check the candidate. Confirm writes the snapshot. Each publication needs its own name.*

## Import and check the copies

Use the **imports** folder from the [course setup](README.md#set-up-your-own-copies). If you tried the last palette exercise, restore Dusk A and Suit 5 as described in [Lesson 1](01-palettes.md#prove-that-the-copy-is-independent).

```sh
"$course/smsengine" project open --library-dir "$course/library" "$course/imports"
```

1. Open **Tiles → Library → Browse**. Click **Crew** in the bottom gallery. Check the preview, then click **Import set and open in Editor** on the right. Save.
2. Repeat for **World**. Close and reopen **imports**. The project contains its own copies and can use them even if the library moves.

![The reader selects Crew in Browse, checks the 5 × 4 sheet, clicks Import set and open in Editor and presses Ctrl+S.](images/02-tiles/copy.gif)

*The new Crew card appears beside Ink samples. The original game palettes stay assigned.*

3. Click **Crew** and expand **Groups**. Select **Stride left A** and click **Zoom to** beside **Find group**. Verify the visor is on the left and **Show in Map** is offered. Press **F**. Open **World** and select **Rocket**. Check its 3 × 3 outline and both fins.

![After reopening imports, selecting Crew and Groups reveals Stride left A. Zoom to frames the four tiles.](images/02-tiles/reopen.gif)

*The left-facing pixels, group name and pose setting survived the trip through the library.*

**Try an edit.** Select Rocket, click **Zoom to**, then press **Esc** and **B**. Paint over one orange pixel on the nose with ink 1. Save and compare the original in **Library → Browse → World**. Only the project copy should change. Return to **Editor**, undo the edit and save. Keep your original **art** folder for Lesson 3.

### If a copied left-facing pose cannot stamp

The library can store a left-facing tile as a right-facing pattern plus a flip. Tiles displays it correctly. Sprites needs the actual left-facing pixels in a pattern slot. If a group in **imports** reports **needs matching artwork in sprite slots 0–255**, use the following steps on the fresh course copy. The original art project and the checkpoint already have those patterns.

1. In **Tiles → Editor**, open the imported **Crew**. With the canvas active press **Ctrl+A**, then **Ctrl+C** to copy its displayed pixels.
2. Create a blank set and resize it to **5 × 4**. Leave the suggested name, usually **Tile set 01**. Press **Ctrl+A**, then **Ctrl+V** to paste across the blank sheet. Save and close. This extra sheet supplies patterns. Keep the named groups on the original Crew.
3. Repeat the [pattern plan](#make-the-poses-available-to-sprites) with `"$course/imports/smsengine.json"` as the file and `--allocate "Tile set 01"` using the actual new name. On the course copy the list grows from 227 to 247 entries, so all 20 fit below 256. If yours would go over, use the checkpoint in a fresh folder instead.
4. Apply the reviewed plan. Reopen **imports** and retry **Stride left A** from **Crew** in Sprites.

## Recover the finished sheets

To start from the [completed artwork](../../../romkit/examples/redsuns/checkpoints/02-tiles.json), run these commands after [setup](README.md#set-up-your-own-copies). Keep the printed folder name. This creates a new project and preserves previous edits.

```sh
art=$(mktemp -d "$course/tiles.XXXXXX")
cp -R romkit/examples/redsuns/starter/cmd "$art/"
cp romkit/examples/redsuns/checkpoints/02-tiles.json "$art/smsengine.json"
echo "$art"
"$course/smsengine" project open --library-dir "$course/library" "$art"
```

**Check the handoff.** In a spare copy, choose **Map → Create map**. Select **Rocket** in **Brush** and stamp it once. Look for nine tiles changing together. In **Sprites → Sprite source → Groups**, search for `Stride A`, select its thumbnail and click **+** above the project cards. Look for four parts forming one 16 × 16 astronaut. Repeat with `Stride left A`. Close the spare copy without saving these test placements.

[Course](README.md) · [Tile editor reference](../smstile.md#edit-a-saved-sheet) · [Library reference](../use-asset-library.md#import-and-publish-tile-sets) · [Next lesson plan — Maps](../../roadmaps/v1.24.0.md#157-maps)
