# 60. Refresh dependent views

[Roadmap and exit criteria](../roadmaps/v1.10.0.md#60-refresh-dependent-views) · [Prerequisite milestone 59](59-map-tool-lifecycle.md)

## Delivery and ownership

Each Tile view owns a [change publisher](../../internal/romkit/projectassets/changes.go) for its lifetime. A session starts with an independent copy of its catalog and tiles. The publisher compares committed revisions against that baseline. Pixel changes carry the affected slots, typed tile IDs and set IDs in one notification. Palette, slot order and set metadata changes have separate flags. IDs and revision numbers are local to the session.

[Tile edits](../../internal/smsengine/gui/editor/tiles/editor.go) still call the owning operations directly. A [stroke](../../internal/smsengine/gui/editor/tiles/pixels.go) can update the canvas many times before release. Only the committed result reaches subscribers. A canceled stroke, rejected edit, identical snapshot or stale revision produces no notification. History restoration follows the same path after conflict checks.

Callbacks run synchronously on the update thread. During delivery the editor blocks command execution, input and history restoration, and supplies independent snapshots to readers. Closing the view clears its subscriptions. Switching tabs preserves the session. A replacement workspace binds its own listeners after installing the new project.

## Preview dependencies

- [Map](../../internal/smsengine/gui/editor/tile_changes.go) checks the current brush, base cells, scenery and first-frame graphics of placed entities. The filtered picker can refresh independently. Returning to Map no longer forces a full rebuild. The renderer also tracks actor revisions.
- [Sprite compositions](../../internal/smsengine/gui/editor/actors.go), including animation and entity previews, reuse decoded visible pixels by tile ID. A pixel edit evicts only changed patterns. A primary palette edit leaves sprites using an explicit alternate bank intact.
- [Tile Library](../../internal/smsengine/gui/editor/tiles/tile_set_library.go) refreshes affected local Publish cards once per edit. A change to the selected snapshot cancels its pending review. Browse continues to show independent published copies.

## Verification

- [Publisher tests](../../internal/romkit/projectassets/changes_test.go) exercised multi-tile identity, stale revisions, repeated data, nested delivery and closing during a callback. [Editor tests](../../internal/smsengine/gui/editor/tiles/changes_test.go) covered stroke cancellation and release, nested edits, failed removal, disposal, draft retention and published snapshots.
- [Workspace tests](../../internal/smsengine/gui/editor/tile_changes_test.go) covered scenery, sprite cache eviction, gameplay overlays, alternate palettes, unrelated artwork, tab navigation, project replacement, history conflicts and successful undo and redo.
- Compared the milestone 59 and 60 builds using a temporary Pickup Room copy on MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`. All eight screenshot pairs matched pixel for pixel. The sprite, Map and local Publish previews changed after editing. Undo restored the initial sprite and Map artwork. Both builds retained the Unsaved label after undoing both strokes. [Milestone 61](../roadmaps/v1.10.0.md#61-consolidate-edit-history) covers save points. Mesa reported unavailable DRI3 acceleration.
- Vet, all four builds and the uncached suite passed with 30 tested packages. UI check mode, display-free tests, dependency checks, CLI help and the gofill build passed with CGO disabled and display variables unset. The ROM matched the earlier baseline. The [workflow](../../.github/workflows/ui.yml) passed actionlint and both local test stages. GitHub-hosted execution remains unverified.
