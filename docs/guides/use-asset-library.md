# Browse and reuse approved assets

From the repository root, both editors open the bundled `romkit/library` by default. Use the same `-library-dir` in both editors to work with a separate catalog. [Catalog contents](../../romkit/library/README.md) · [Asset library concepts](../concepts/19-the-asset-library.md)

To install an editable copy in another project with the engine on your `PATH`, run `smsengine assets install-library ./asset-library`. From a kit checkout, run `./scripts/go-desktop run ./cmd/smsengine assets install-library /path/to/project/asset-library`. Choose a new destination so approvals in an existing catalog are preserved.

## Reuse a tile

1. Open `smsengine tiles` with a working project.

   ```sh
   ./scripts/go-desktop run ./cmd/smsengine tiles -project romkit/build/library-tiles.json
   ```

2. Click **Generate → Library**. Choose **Hazard → Deep Water** and select an approved entry to see its saved backdrop.

   ![Tile library filtered to Deep Water hazards with an approved entry shown in its room](../images/curated-library.png)

3. Click **Use in new project** to open an editable copy. Click a tile in the room to select it. Save the working copy and click **Export** to write `tiles.bin` and `palette.bin`. The editor prints the snapshot path.

## Reuse a sound

1. Open `smsengine sound` with a working project.

   ```sh
   ./scripts/go-desktop run ./cmd/smsengine sound -project romkit/build/library-sound.json
   ```

2. Click **Generate → Library**. Choose **Gameplay → Error → Falling Beep**. Select an approved cue in the right panel and click **Preview**.
3. Click **Add to project** to insert an editable copy. Save it with your project and use **Export all PSG** to create one stream per effect.
4. To keep a generated candidate in the library for later use, select it in the generator and click **Approve**. Approvals to the bundled catalog appear as repository changes.

To build a ROM with the exports, copy them into stable project-relative paths and name them in the ROM manifest. Use the kit guide for palette compatibility and tile order, or build Library Room to see a complete example. [Use approved assets in a ROM](../../romkit/README.md#use-approved-assets-in-a-rom-project) · [Build Library Room](../../romkit/examples/golibraryroom/README.md)

[Tile editor controls](smstile.md) · [Sound editor controls](smssound.md) · [Install the editors and library in another repository](developing-roms-in-your-own-project.md#install-the-editors-and-copy-the-asset-library)
