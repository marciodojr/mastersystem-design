# 64. Manage palettes in the library

[Roadmap and exit criteria](../roadmaps/v1.11.0.md#64-manage-palettes-in-the-library) · [Prerequisite 63](63-named-palettes.md) · [User guide](../guides/use-asset-library.md#edit-and-share-palettes)

The [Palettes tab](../../internal/smsengine/gui/editor/palettes.go) shares workspace save and history. Tiles and Palettes share the [workspace layout](../../internal/frontend/ui/panels.go) with a mode rail, center canvas, right inspector and resizable project browser. [Map](../../internal/smsengine/gui/editor/maps/palettes.go) owns slot assignments and their undo history.

Project assets use local IDs. Each map slot resolves one ID and sprites share slot 1. Swatch changes refresh Tiles, Map and sprite caches. Removing an active palette requires a valid replacement and changes all references in one transaction.

[Library publications](../../internal/romkit/assetlibrary/palettes.go) use the digest of 16 ordered colors. Import creates an independent project asset. The library lists preview users when importing. Project edits and deletions leave published previews intact.

## Checks

- [Domain tests](../../internal/romkit/projectassets/palettes_test.go) exercise duplicate names, independent copies, invalid replacement, cancellation without mutation and shared slot reassignment.
- [Workspace tests](../../internal/smsengine/gui/editor/palettes_test.go) exercise shared color edits, undo, redo, duplicate, assignment, canceled and confirmed replacement, failed save, retry, reopen, build and independent publication. Tile and Map undo preserve later palette edits. Desktop checks at 1160 × 820 and 848 × 620 covered the editor and library. Changing slot 0 in Pickup Room recolored the map and undo restored the original scene and clean state.
- [Preview tests](../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) check session state, distinct indices with equal colors, two sets and missing references. A desktop publication appeared in the preview menu without reopening the project.
- The [roadmap evidence](../roadmaps/v1.11.0.md#palette-editing-and-preview-checks) records integration and desktop results. The desktop checks used a disposable library and project under Xvfb. Mesa reported unavailable DRI3 acceleration. [Milestone 66](66-map-palette-imports.md) covers publishing both Tile Set preview references.
