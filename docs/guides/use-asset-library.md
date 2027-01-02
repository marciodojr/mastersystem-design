# Browse and reuse library assets

From the repository root, run `smsengine project open <folder>`. To use the same custom catalog in both tabs, run `smsengine project open --library-dir /path/to/shared-library <folder>`. [Catalog contents](../../romkit/library/README.md) · [Asset library concepts](../concepts/19-the-asset-library.md)

To install an editable copy in another project with the engine on your `PATH`, run `smsengine library install ./asset-library`. From a Linux kit checkout, run `go run ./cmd/smsengine-cli library install /path/to/project/asset-library`. Choose a new destination to preserve existing publications.

## Edit and share palettes

New empty projects have **Fern** assigned to slot **0** and **Ember** to slot **1**. See [Palette basics](workspace-help/README.md#palettes) for a side-by-side comparison.

1. Open **Palettes → Editor**. Select a project card. Search or scroll to find a card and drag the browser’s top edge to resize it. Click **+** above the cards for **New palette**. The form offers **Blank** for 16 black entries, **Copy** for a copy of the selected card and **Library** for a published palette. New palettes start unassigned.
2. Check the card and **Game palettes** to see which slots use this palette. Choose an ink from 0 through F below the master colors. Pick one of the 64 **SMS master colors** or set each channel from 0 to 3 under **Selected color**. Editing an assigned palette changes every use of that ink. Different inks can share a color.
3. Under **Preview**, try **Tile** and **Sprite** with the same palette. Start with **Sample · Gem** or **Sample · Hatchling**, then use the list or arrows to choose a project Tile Set or sprite. Click a tile to enlarge it, use the arrows to inspect its neighbors and click again to return to the sheet. Switch palette cards to recolor the same drawing. Ink 0 is transparent on sprites. Each mode remembers its choice and returns to its sample if the artwork is removed.
4. On a short screen, scroll down or collapse **Preview**. Under **Game palettes**, choose **Assign here** next to slot 0 or 1. Compare the **Before** and **After** grids above the room previews. The top row shows inks 0–7 and the bottom row shows 8–F. Confirm to affect every room using that slot, or cancel to leave the game unchanged. Slot 1 also supplies sprites. Both slots can share a palette. To edit them independently, create a copy and assign it to one slot.
5. Use **Undo** in Palettes to reverse a slot assignment or color edit. Check the result in Map and **Save**. To recolor only new placements, select the group in **Map → Brush** and change **Use tile colors** to a named slot.

![Pickup Room before and after replacing Primary with Classic in game slot 0](../images/frontend/assign-palette-1160.png)

Click the pencil (**Rename palette**) to give a project palette a distinct name. First replace any uses in **Tiles → Tile colors**. To delete a palette assigned to the game, click the trash can (**Delete palette**), select a replacement from the bottom browser and confirm. Both slots move together if they used the same palette. Undo in Palettes restores the asset and its references. Confirm forms with **Enter** or cancel with **Esc**.

Open **Palettes → Library** and choose **Publish**. Select a project palette and use **Publish** under **Palette information** to store an immutable copy for Tile Set previews and other projects. Identical ordered colors reuse the existing publication and its original name. Project edits and undo leave publications intact.

Choose **Browse** to search the gallery. Select a published palette and choose **Copy to project** under **Palette information**. Give the copy a unique name and confirm. Editing the new project palette leaves the published reference intact. Assign it separately under **Game palettes**.

## Import and publish Tile Sets

Open **Tiles → Library**. Choose **Browse** under **Source**. In **Library tile sets** at the bottom, search for `Mode 4 starter` or another of the [published example Tile Sets](../../romkit/library/README.md#go-example-tile-sets). Select a card to preview the whole sheet in the center. Under **Import to project**, enter a nonblank name that is unique in this project and choose **Import set and open in Editor**. Save from the workspace toolbar to keep the copy. Use the Tile Set selector in Map to paint with it.

Search filters the cards after a short pause. Press **Esc** while typing to clear the filter. Browse, Publish and Editor keep separate searches in the same Tiles undo history. Saving the project leaves those searches out. Click outside the field to use the arrow keys to move between cards. In Publish, the arrows change the preview while your Editor tab stays open.

To check your project while browsing, switch to **Editor** and back to **Library**. The selected sheet stays open if it is still in the results. Switching from **Publish** to **Browse** clears the preview until you select a shared set.

Drag the top edge of the browser to see more sets. Press Esc during the drag to restore the previous height. The wheel scrolls cards and Ctrl+wheel changes their size. Over the read-only sheet, Ctrl+wheel zooms around the pointer and the wheel scrolls the drawing. Hold Shift to scroll horizontally. Middle-drag to pan or use the scrollbars to reach the edges. The header shows the current zoom. The + and − keys zoom the sheet or resize cards according to pointer position. Choose **Fit canvas** (F) to center the entire sheet. **Tile boundaries** is available at 2× and **Pixel grid** at 20×. Both guides start off and have separate settings from Editor.

Open **Preview colors**. On a short screen this folds **Source** to make space. Reopening **Source** folds the colors panel temporarily. Both can appear together again when the window is taller. **Artwork** uses each tile’s original palette. **Game 0** and **Game 1** preview the entire sheet in one game slot and count changed tiles, including repeated drawings. Click a tile on the sheet to see its coordinates and color warning below the canvas. The warning compares the indices that tile uses with the corresponding game slots. A copy still reads the original index even when the color exists elsewhere. “No shared index” means that a pixel would need different replacement indices in the two banks. Import always keeps its original index.

![The Furniture sheet in Game 0 with the changed tile count](../images/frontend/library-colors-848.png)

Import copies both artwork palettes into the project and reuses any palette with the same 16 colors in the same order. Editing a shared palette affects every use of that asset. To recolor one set independently, duplicate the palette in **Palettes**, then choose the duplicate under **Tiles → Tile colors**. The game slots, existing map cells and library original stay unchanged during import. Undo and Redo in Tiles include the newly copied palettes. After saving you can reopen the drawing without the library.

To publish, open **Source → Publish**. It previews the active Editor set. Select another card in **Project tile sets** to preview it without changing Editor tabs. **Artwork palettes** shows both palettes that will travel with the sheet, with slot 0 above slot 1. Click a tile on the sheet and use **Slot 0** or **Slot 1** to inspect it in either palette. Switching the sample leaves the sheet and both saved palettes unchanged. On short screens, scroll down to **Publish to library**. Choose a unique name and click **Review publication**. Press Escape to cancel or click **Confirm publication** to write the copy. Folding **Publish to library** or leaving Library also cancels confirmation. When you return, the candidate stays selected and you can start the review again. The snapshot includes unplaced artwork. Project Undo and discarding project changes leave the library copy intact. You can also publish a standalone palette through **Palettes → Library**.

### Compare a group in Map

**Map → Brush** shows game colors. When the group preview says **Colors differ**, click it to compare the original, current placement and adapted artwork.

![The Chest group in its artwork palette, game colors and an adapted copy](../images/frontend/group-colors-848.png)

- **Keep game colors and close** returns to the brush with the current settings. Esc and right-click do the same. Paint as usual with the original indices.
- **Adapt to game colors** opens a separate copy of the entire tile set in Tiles. The comparison reports how many pixels need an approximate color. Check this before creating the copy. Existing map placements still point to the original.
- **Assign artwork palettes** opens a before and after preview in Palettes. Each side shows slot 0 above slot 1. **Use palettes** changes the game slots for every room and sprites. Cancel to keep the current pair.

![Room and sprite preview before and after assigning both artwork palettes](../images/frontend/assign-pair-848.png)

Published sets live in `romkit/library/tile-sets/`. Install an updated bundle in a fresh directory and use `--library-dir` to open it. Existing copies in projects remain independent.

### Open an example sheet

Try **Go Pickup Room Tile Set**. After import, the first 24 rows show the room and the last row holds the sprite parts and lettering. Save and reopen the project. The canvas keeps both artwork palettes. To place just the room, name its 32 × 24 rectangle in **Tiles → Groups**, then choose that group in **Map → Brush**.

Bundled examples open directly on their sheets and use their assigned game palettes.

### Open a design review sheet

Search for `Review` in **Tiles → Library → Browse**. Select **Review · Furniture** and choose **Import set and open in Editor**. The canvas header lists six groups. The six drawings open together on a 24 × 16 sheet. Choose **Save** to keep your copy.

![Five review sheets in the Tiles library](../images/review-tile-sets.png)

Hover over the canvas title to see up to six names and a count of any others. Renaming the local set or publishing it under a new name keeps the groups. A resize that would cut through a group is rejected. Existing project copies stay independent. To bring groups into a project that already has an older copy, import the updated entry under a different local name.

![Furniture group names in the canvas title tooltip](../images/review-sheet-groups.png)

The [five review sets](../../romkit/library/README.md#design-review-tile-sets) each include a companion `layout.json`. The cards and canvas use it to display the sheet. Import checks that the layout belongs to the selected patterns before changing the project. Entries without a layout open in slot order with up to eight columns. Missing group names and transforms cannot be inferred. The review sets use **Design review** as the slot 0 preview. To use the same colors in Map, [copy the palette to the project](#edit-and-share-palettes) and assign it to slot 0. This affects other artwork using that slot.

## Reuse a sound

1. Open a project and select **Sound**.

   ```sh
   go run ./cmd/smsengine project open romkit/build/library-study
   ```

2. Choose **Library → Browse**. Search by publication name. Type `Library room` to find all seven sounds from that example, or `boss battle` to narrow the list to one loop. See the [Go example sounds](../../romkit/library/README.md#go-example-sounds) or search for `Space`, `City`, and `Farms` to find the [original themed music and effects](../../romkit/library/README.md#original-game-sound-collections). Use the wheel over the inspector or the arrow buttons to page through results.
3. Select a result to inspect its waveform and read-only PSG timeline. Click **Preview** to audition it.
4. Choose **Import and edit** to add an independent copy to the local project. If the name is already in use, the editor adds a number such as `Pickup 2`. Existing game bindings stay with the original effect. Save the project to keep your edits.

![Sound Library showing the seven Library Room publications](../images/sound-library.png)

## Publish a sound

Use the Sound Editor to publish a local effect. For a generated cue, first select it in **Generator** and choose **Add to project**. **Save batch** keeps candidates available in Generator. Only **Publish copy** adds an effect to the shared library.

1. Choose **Sound → Library → Publish** in the workspace.
2. Select a local effect. Check its timeline and click **Preview**. The publication name starts with the effect name. Use 1–24 letters, digits, spaces, hyphens or underscores. Publication names must be unique regardless of capitalization.
3. Choose **Publish copy**. The library saves the current steps and loop setting. Later edits in either project leave this snapshot unchanged. Publish a revision under a new name.
4. Select **Browse** to refresh the list. Open another project with the same library directory to import the copy.

For a shared directory, pass `--library-dir /path/to/shared-library` to `smsengine project open` before the project folder. By default, the Sound editor uses the project's `asset-library` directory when present and otherwise uses `romkit/library`. Browse and Publish both use `sound-effects/`. Older `sound/` folders in external catalogs are left untouched and no longer appear in Browse.

[Tile editor controls](smstile.md) · [Sound editor controls](smssound.md) · [Install the editors and library in another repository](developing-roms-in-your-own-project.md#install-the-editors-and-copy-the-asset-library)

## Use library assets in a ROM project

Open **Generator** or **Library** in Tiles, or **Generator** in Sound, then save the project. Use a shared palette and preserve tile order when the Go code relies on specific tile indices. The manifest binds PSG asset identifiers to named effects. Builds write their binary inputs under `build/assets/`. [Published example sounds](../../romkit/library/README.md#go-example-sounds) · [Library Room example](../../romkit/examples/golibraryroom/README.md)
