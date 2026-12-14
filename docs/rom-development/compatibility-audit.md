# ROM kit compatibility audit for v1.16.0

The [combined room export](room-asset-migration.md) and four automatic conversions have been removed. Use the [project migration guide](project-format-migration.md) for older files. Verification covered the repository examples and fixtures.

## Removed conversions

| Area | Current behavior |
|---|---|
| Map layers | Artwork, scenery, environment properties and placements have distinct fields. The [reader](../../internal/romkit/rombuild/project.go) rejects embedded gameplay fields and the old entity grid. |
| Actor definitions | The [builder](../../internal/romkit/rombuild/workspace.go) checks each placement's definition and kind. New projects start with explicit player and pickup definitions. The editor never assigns missing definitions on open. |
| Sound files | [LoadLibrary](../../internal/romkit/sound/library.go) requires a version 2 effect collection. The version 1 file reader and writer are gone. |
| Tile references | Saved graphics require a catalog. [Map cells](../../internal/romkit/tilemap/tilemap.go) require positive tile IDs. Editors still use resolved slots in memory. |

## Verification

All eight bundled projects with tiles and the tree scene fixture now contain catalogs. The maps in Grimoires, Pickup Room and the tree scene use stable IDs throughout. All ten example ROMs and both tree fixtures matched the pre-migration builds at `3c4554c` byte for byte. Genesis Plus GX captures and audio matched for Pickup Room movement and reset and the Grimoires forest crossing, return and reset. Saving and reopening Grimoires in the Linux workspace under Xvfb preserved the ROM.

## Other findings

- Six examples use `StartEffect` or `StepEffect` directly. They are goassetpilot, goassets, golibraryroom, gopickup, gopickuproom and psg. Removing this API requires migrating the games and checking timing, mixing and ROM size. The sound file conversion above is independent of the runtime driver.
- The [asset library](../../internal/romkit/assetlibrary/library.go) keeps three separators in the hash input for published names. Changing this convention would change identifiers. There is no second reader to remove.
- All 12 tracked JSON project manifests with a source list declare version 3. The [project reader](../../internal/romkit/rombuild/project.go) rejects older versions. The [M30 design](30-smsengine-design.md) describes the earlier version 2 workflow.
- [Legacy video modes](../concepts/18-master-system-video-modes.md) refer to SMS hardware history. They are outside the kit format migration.
