# ROM kit compatibility audit for v1.16.0

The [combined room export](room-asset-migration.md) has been removed. The checks below cover the project loader, editors, compiler, examples and tracked JSON files at `3305655`. They cannot establish what external projects use.

## Remaining input conversions

| Area | What the code accepts | Migration before removal |
|---|---|---|
| Map layers | [LoadLayers](../../internal/romkit/tilemap/layers.go) reads Solid and object fields from artwork, old Environment tiles and a separate entity grid. These are editable fields in JSON, independent of the removed binary export. | Move Solid to environment properties, artwork overlays to scenery and objects to placements. Check pickup visibility against background priority. |
| Actor definitions | The [editor](../../internal/smsengine/workspace.go) and [builder](../../internal/romkit/rombuild/workspace.go) can supply default player and gem IDs for placements without definitions. | Assign explicit definitions in projects using actor libraries. Preserve the meaning of index zero for games without an actor library. |
| Sound files | [LoadLibrary](../../internal/romkit/sound/library.go) wraps a version 1 effect as `Effect 1` in a version 2 library. | Convert standalone effects to named entries in version 2 libraries. The scan found 23 tracked JSON effect collections, all version 2, and no version 1 single-effect JSON files. Check external libraries and generated fixtures separately. |
| Tile references | [EnsureCatalog](../../internal/romkit/tile/catalog.go) supplies a default Tile Set. [ResolveTileIDs](../../internal/romkit/tilemap/references.go) accepts numeric slots alongside stable IDs. | All eight examples with tiles omit the catalog, including Grimoires. Save catalogs and stable map references before requiring them. Compare each rebuilt cartridge with its baseline. |

## Other findings

- The compiler calls its single-effect PSG path `legacy`. Six examples use `StartEffect` or `StepEffect` directly. They are goassetpilot, goassets, golibraryroom, gopickup, gopickuproom and psg. Removing this API requires migrating the games and checking timing, mixing and ROM size. The sound file conversion above is independent of the runtime driver.
- The [asset library](../../internal/romkit/assetlibrary/library.go) keeps three separators in the hash input for published names. Changing this convention would change identifiers. There is no second reader to remove.
- All 12 tracked JSON project manifests with a source list declare version 3. The [project reader](../../internal/romkit/rombuild/project.go) rejects older versions. The [M30 design](30-smsengine-design.md) describes the earlier version 2 workflow.
- [Legacy video modes](../concepts/18-master-system-video-modes.md) refer to SMS hardware history. They are outside the kit format migration.
