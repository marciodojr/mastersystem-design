# Browse and reuse library assets

From the repository root, run `smsengine project open <folder>`. To use the same custom catalog in both tabs, run `smsengine project open --library-dir /path/to/shared-library <folder>`. [Catalog contents](../../romkit/library/README.md) · [Asset library concepts](../concepts/19-the-asset-library.md)

To install an editable copy in another project with the engine on your `PATH`, run `smsengine library install ./asset-library`. From a Linux kit checkout, run `go run ./cmd/smsengine-cli library install /path/to/project/asset-library`. Choose a new destination to preserve existing publications.

## Edit and share palettes

1. Open **Palettes → Editor**. Choose a project card at the bottom, use **New** for 16 black entries or **Duplicate** to copy a starting point. Search or scroll with the wheel to find a card. Drag the browser’s top edge to resize it.
2. Check **Palette information** on the right to see which map slots use this palette. In **Active palette**, select an index from 0 through F. Pick one of the 64 **SMS master colors** or set each red, green and blue channel from 0 to 3 under **Selected color**. Different indices can share a color.
3. Switch **Preview** between **Tile** and **Sprite** and use the arrows to inspect different samples. Index 0 is transparent in the sprite preview. Scroll the inspector or collapse sections to reach the lower controls.
4. Open **Map** and use the two dropdowns at the upper right to assign a project palette to slot 0 and slot 1. The brush’s **Palette** setting selects a slot for each painted cell. Sprites share slot 1. Assign the same palette to both slots to share edits, or duplicate it for independent colors.
5. Check the map and **Save**. Use **Undo** in Map to reverse a slot assignment and in Palettes to reverse a color edit.

Use **Rename** to give a project palette a distinct name. To **Delete** a palette in use, select a replacement from the bottom browser before confirming. Both slots move together if they used the same palette. Undo in Palettes restores the asset and its references. Confirm forms with **Enter** or cancel with **Esc**.

Open **Palettes → Library** and choose **Publish**. Select a project palette and use **Publish** under **Palette information** to store an immutable copy for Tile Set previews and other projects. Identical ordered colors reuse the existing publication and its original name. Project edits and undo leave publications intact.

Choose **Browse** to search the gallery. Select a published palette, check its Tile Set preview references and choose **Import** under **Palette information** to create an editable project copy. Assign it separately in Map. Existing Tile Set previews continue to reference the library copy.

## Import and publish Tile Sets

Open **Tiles → Library**. Choose **Browse** and search for `Mode 4 starter` or another of the [published example Tile Sets](../../romkit/library/README.md#go-example-tile-sets). Select a Tile Set to preview all its tiles. Enter a local name if needed and choose **Import set and open in Editor**. Save from the workspace toolbar to keep the copy. Use the Tile Set selector in Map to paint with it. Import keeps every pixel index and both project palettes. The browser compares each assigned preview with the corresponding map slot and lists any slots with different colors. You can still import the set. The local copy keeps both preview selections. An unset or missing preview uses the corresponding map colors. To repair a missing reference, choose a replacement or **Map colors** in the Tile editor.

To share a local set, choose **Publish**, select the set, and choose **Review publication**. Inspect the complete set in the bottom browser, then choose **Confirm publication**. The publication name starts with the local set name. Enter a different name if one already exists. The library keeps a snapshot of the patterns and the two optional preview IDs. For a fully allocated sheet, publication writes its layout and named groups into the same entry. A slot set to **Map colors** stays unset. Publish custom colors in **Palettes → Library** and select them in Tiles before publishing the set.

Published sets use `romkit/library/tile-sets/` and reference preview colors in `romkit/library/palettes/` by default. Identical ordered colors share a preview asset. Copy both folders when moving a library. The current reader requires version 3 artwork. To update an older installation, install the current bundle in a new directory and open the project with `--library-dir` pointing there. Existing libraries and copies already in projects stay independent. Import the updated set under a new local name to keep your previous copy.

### Open an example sheet

Try **Go Pickup Room Tile Set**. After import, the first 24 rows show the room and the last row holds the sprite parts and lettering. Hover over **Sheet** to check group names. Select **Patterns** to inspect the 198 original patterns. Switch back to **Sheet**, save and reopen the project. The two preview palettes follow the artwork. To place just the room, select its 32 × 24 rectangle before choosing **To Map**.

In a bundled example project, select **Sheet** above the canvas to see the same arrangement. Examples use their editable map colors. Removing an individual pattern that still belongs to a sheet is blocked.

### Open a design review sheet

Search for `Review` in **Tiles → Library → Browse**. Select **Review · Furniture** and choose **Import set and open in Editor**. The card lists six groups. The six drawings open together on a 24 × 16 sheet. Choose **Patterns** to see the 173 distinct patterns, or **Sheet** to return to the complete drawing. Choose **Save** to keep your copy.

![Five review sheets in the Tiles library](../images/review-tile-sets.png)

Hover over **Sheet** to see up to six names and a count of any others. Renaming the local set or publishing it under a new name keeps the groups. A resize that would cut through a group is rejected. Existing project copies stay independent. To bring groups into a project that already has an older copy, import the updated entry under a different local name.

![Furniture group names in the Sheet tooltip](../images/review-sheet-groups.png)

The [five review sets](../../romkit/library/README.md#design-review-tile-sets) each include a companion `layout.json`. The gallery uses it to display the sheet. Import checks that the layout belongs to the selected patterns before changing the project. Entries without a layout still import as patterns. The review sets use **Design review** as the slot 0 preview. To use the same colors in Map, [import the palette](#edit-and-share-palettes) and assign it to slot 0. This affects other artwork using that slot.

## Reuse a sound

1. Open a project and select **Sound**.

   ```sh
   go run ./cmd/smsengine project open romkit/build/library-study
   ```

2. Choose **Library → Browse**. Search by publication name. Type `Library room` to find all seven sounds from that example, or `boss battle` to narrow the list to one loop. See the [Go example sounds](../../romkit/library/README.md#go-example-sounds) for the full list. Use the wheel over the inspector or the arrow buttons to page through results.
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
