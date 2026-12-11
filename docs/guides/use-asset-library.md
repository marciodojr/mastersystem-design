# Browse and reuse library assets

From the repository root, both editors open the bundled `romkit/library` by default. Use the same `-library-dir` in both editors to work with a separate catalog. [Catalog contents](../../romkit/library/README.md) · [Asset library concepts](../concepts/19-the-asset-library.md)

To install an editable copy in another project with the engine on your `PATH`, run `smsengine assets install-library ./asset-library`. From a kit checkout, run `./scripts/go-desktop run ./cmd/smsengine assets install-library /path/to/project/asset-library`. Choose a new destination so approvals in an existing catalog are preserved.

## Import and publish Tile Sets

Open **Tiles → Library**. Choose **Browse**, search by name, and select a Tile Set to preview all its tiles. Enter a local name if needed and choose **Import set**. Save from the workspace toolbar to keep the copy. Use the Tile Set selector in Map to paint with it. Import preserves the project palette and reports colors it cannot match exactly.

To share a local set, choose **Publish**, select the set, and choose **Publish set**. The publication name starts with the local set name. Enter a different name if one already exists. The library keeps its own snapshot.

Published sets are stored in `romkit/library/tile-sets/` relative to the current working directory by default. Use the same `-library-dir /path/to/shared-library` on the `workspace` and `tiles` commands to work with a different shared directory. Place the flag before the workspace folder.

## Reuse a sound

1. Open `smsengine sound` with a working project.

   ```sh
   ./scripts/go-desktop run ./cmd/smsengine sound -project romkit/build/library-sound.json
   ```

2. Click **Generate → Library**. Choose **Gameplay → Error → Falling Beep**. Select an approved cue in the right panel and click **Preview**.
3. Click **Add to project** to insert an editable copy. Save it with your project and use **Export** to create one stream per effect.
4. To keep a generated candidate in the library for later use, select it in the generator and click **Approve**. Approvals to the bundled catalog appear as repository changes.

[Tile editor controls](smstile.md) · [Sound editor controls](smssound.md) · [Install the editors and library in another repository](developing-roms-in-your-own-project.md#install-the-editors-and-copy-the-asset-library)

## Use library assets in a ROM project

Open **Generator** or **Library** in Tiles, or **Generate** in Sound, then save the workspace. Use a shared palette and preserve tile order when the Go code relies on specific tile indices. The manifest binds PSG asset identifiers to named effects. Builds write their binary inputs under `build/assets/`. [Starter music and event picks](../../romkit/library/README.md#starter-music-and-event-picks) [Library Room example](../../romkit/examples/golibraryroom/README.md)
