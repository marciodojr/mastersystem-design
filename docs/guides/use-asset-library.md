# Browse and reuse library assets

From the repository root, open `smsengine workspace <folder>`. To use the same custom catalog in both tabs, run `smsengine workspace -library-dir /path/to/shared-library <folder>`. [Catalog contents](../../romkit/library/README.md) · [Asset library concepts](../concepts/19-the-asset-library.md)

To install an editable copy in another project with the engine on your `PATH`, run `smsengine assets install-library ./asset-library`. From a Linux kit checkout, run `go run ./cmd/smsengine-cli assets install-library /path/to/project/asset-library`. Choose a new destination to preserve existing publications.

## Import and publish Tile Sets

Open **Tiles → Library**. Choose **Browse** and search for `Mode 4 starter` or another of the [seven published example Tile Sets](../../romkit/library/README.md#go-example-tile-sets). Select a Tile Set to preview all its tiles. Enter a local name if needed and choose **Import set and open in Editor**. Save from the workspace toolbar to keep the copy. Use the Tile Set selector in Map to paint with it. Import preserves the project palette and reports colors it cannot match exactly.

To share a local set, choose **Publish**, select the set, and choose **Review publication**. Inspect the complete set in the bottom browser, then choose **Confirm publication**. The publication name starts with the local set name. Enter a different name if one already exists. The library keeps its own snapshot.

Published sets are stored in `romkit/library/tile-sets/` relative to the current working directory by default.

## Reuse a sound

1. Open a workspace and select **Sound**.

   ```sh
   go run ./cmd/smsengine workspace romkit/build/library-study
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

For a shared directory, pass `-library-dir /path/to/shared-library` to `workspace` before the workspace folder. By default, workspace Sound uses the project's `asset-library` directory when present and otherwise uses `romkit/library`. Browse and Publish both use `sound-effects/`. Older `sound/` folders in external catalogs are left untouched and no longer appear in Browse.

[Tile editor controls](smstile.md) · [Sound editor controls](smssound.md) · [Install the editors and library in another repository](developing-roms-in-your-own-project.md#install-the-editors-and-copy-the-asset-library)

## Use library assets in a ROM project

Open **Generator** or **Library** in Tiles, or **Generator** in Sound, then save the workspace. Use a shared palette and preserve tile order when the Go code relies on specific tile indices. The manifest binds PSG asset identifiers to named effects. Builds write their binary inputs under `build/assets/`. [Published example sounds](../../romkit/library/README.md#go-example-sounds) · [Library Room example](../../romkit/examples/golibraryroom/README.md)
