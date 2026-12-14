# 58. Protect asset references

[Roadmap and exit criteria](../roadmaps/v1.10.0.md#58-protect-asset-references) · [Prerequisite milestone 57](57-workspace-validation.md)

## Removal and identity

A [catalog ID](../../internal/romkit/tile/catalog.go) identifies a tile within one project. A slot is its current position in the exported pattern sequence. The [removal plan](../../internal/romkit/projectassets/removal.go) prepares a compacted copy, keeps surviving IDs and translates the editable preview. The project owns the preview layout. Removing a tile still used by that layout is rejected.

The [Tile editor](../../internal/smsengine/gui/editor/tiles/removal.go) passes the plan to the [workspace](../../internal/smsengine/gui/editor/tile_removal.go) before installing the replacement. The plan stages changes to base cells, scenery and sprite parts. Any deleted or missing slot or unresolved Map ID stops the operation before the first write. On success the host clears Map history and clipboard, cancels pending selection moves, updates selections and marks only affected dependent editors dirty. The workspace still owns the cross-editor undo checkpoint. Numeric references in Go code and external files remain the author's responsibility.

## Storage ownership

| Operation | Owner and persistence |
|---|---|
| Publish | The [library](../../internal/romkit/assetlibrary/tile_sets.go) stages an independent snapshot of patterns and palette. Publication names are unique within each kind after trimming and case folding. |
| Import | The [tile project](../../internal/romkit/tile/library.go) maps colors exactly, preserves index zero and allocates local set and tile IDs. The library ID records provenance. Saving and building use the local copy even if its publication later disappears. |
| Save | The [workspace](../../internal/smsengine/gui/editor/workspace.go) snapshots editable data. [Map storage](../../internal/romkit/tilemap/references.go) converts live slots to local IDs on a copy. Sprite parts retain their updated numeric slots. [Project storage](../../internal/smsengine/gui/editor/project/project.go) validates and replaces the manifest before clearing dirty flags. Standalone Tiles saves its own project file. |
| Export | The [builder](../../internal/romkit/rombuild/workspace.go) resolves saved IDs and writes generated assets under `build/assets`. It checks destinations and stages all bytes before replacing files individually. A failure during the final series of renames can still leave mixed outputs. Rebuild after fixing the cause. Standalone Tile export creates a separate snapshot directory. |

## Palette references for a future migration

Keep today's [tile project format](../../internal/romkit/tile/project.go). Each 8×8 tile contains 64 four-bit indices. The embedded `tiles.palette` supplies bank zero and an optional `tilemapPalette` supplies bank one. [Bank one defaults to bank zero](../../internal/romkit/tilemap/tilemap.go) when omitted.

A future reader could expose those arrays as project-local palette resources in memory. A Tile session could choose a preview resource without changing indices. A Map would select a pair of resources. Saving to the existing format would materialize the selected 16-color arrays in the two existing fields, preserving an omitted alternate when it inherits the primary. The current format cannot preserve additional palette identities or sharing across projects. Persisting them requires a separately approved migration.

An explicit missing reference should identify its owner and stop save or export until the author selects a replacement. Only legacy omission inherits the primary. Export would resolve the pair to the two hardware banks, preserve each cell's bank, flips and priority, and leave runtime palette changes to the game.

## Verification

- [Display-free tests](../../internal/romkit/projectassets/removal_test.go) exercised reordered IDs, multi-tile removal, external previews and late rejection without partial edits. [Fixture tests](../../internal/romkit/rombuild/asset_ownership_test.go) covered missing IDs, collisions, isolated imports, failed publication and a blocked palette output that previously allowed partial replacement.
- [Workspace tests](../../internal/smsengine/gui/editor/tile_removal_test.go) compared tile, palette and available Map outputs byte for byte across unedited saves of all seven graphics examples. A failed Pickup Room save preserved the manifest and dirty state. A retry and reopen retained the compacted catalog, artwork layers and sprite references.
- On MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`, the Pickup Room workspace blocked removal of tile 2 used by Gold coin. Removing unused tile 3 reduced the count from 198 to 197. Save and reopen retained 197 tiles. The CLI built the edited copy. Mesa reported unavailable DRI3 acceleration.
- Vet, all four builds, UI check mode and the uncached Go suite passed. With CGO disabled and display variables unset, the asset, builder and CLI tests passed. Dependency checks found no Ebitengine, GLFW or internal frontend packages in the removal operation or CLI. The gofill ROM matched the earlier baseline.
