# 61. Consolidate edit history

[Roadmap and exit criteria](../roadmaps/v1.10.0.md#61-consolidate-edit-history) · [Prerequisite milestone 60](60-dependent-views.md)

## Ownership

The display-free [history package](../../internal/edit/history.go) keeps up to 64 entries per history. A gesture retains its first checkpoint until release. Canceling drops it without touching redo. Every committed edit gets a new position, including the first edit on a branch. Only a successful save marks a position saved. Undo and redo can revisit that position while preview revisions continue to advance.

[Tiles](../../internal/smsengine/gui/editor/tiles/history.go) owns artwork and layout snapshots. [Map](../../internal/smsengine/gui/editor/maps/history.go) owns layers and selection. [Map placement](../../internal/smsengine/gui/editor/maps/placement.go) restores live cells and dirty state on cancellation. The [workspace](../../internal/smsengine/gui/editor/history/history.go) records before and after checkpoints for each project transaction. Sprites and Entities share one actor library and saved position.

## Project transactions

- Tile removal [stages reference changes](../../internal/romkit/projectassets/removal.go) before writing. For undo and redo, the workspace prepares the Tile snapshot and checks the expected Map and actor data before changing any asset. A conflict leaves the transaction available for retry.
- On success the history moves to its target position. The workspace restores affected Map and actor versions and then applies the Tile snapshot. Synchronous preview subscribers see the completed change.
- Swapping or removing slots, or restoring a different slot sequence, discards Map history, the Map clipboard and both actor histories. Their snapshots could otherwise restore obsolete slot numbers. Pixel edits preserve these histories. Clearing obsolete entries preserves saved positions. Opening another project resets all histories.

## Verification

- [Shared tests](../../internal/edit/history_test.go) exercise grouping, cancellation, rejection in both directions, observer reentry, eviction and branching. [Tile commands](../../internal/smsengine/gui/editor/tiles/commands_test.go) and [Map gestures](../../internal/smsengine/gui/editor/map_module_test.go) check editor behavior.
- [Workspace transactions](../../internal/smsengine/gui/editor/project_history_test.go) cover saving during a pending edit, failed save, invalid restore, conflicts, retry, dependent references and saved positions. [Removal tests](../../internal/smsengine/gui/editor/tile_removal_test.go) cover failed application. [Notification tests](../../internal/smsengine/gui/editor/tile_changes_test.go) cover conflicted undo.
- Ran the combined `smsengine workspace` on a temporary Pickup Room copy on MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`. The first short key sequence left a stroke visible. Repeating with explicit key presses and releases restored the initial Sprites and Map screenshots pixel for pixel after two undos. Redo showed **Unsaved**, Save cleared it, undo showed it again and redo restored the saved screenshot exactly. Mesa reported unavailable DRI3 acceleration.
- All four application builds, `go vet ./...` and the uncached suite passed with 30 tested packages. With CGO disabled and display variables unset, UI generation check mode, dependency checks, display-free tests, CLI help and the gofill build passed. The ROM matched the earlier baseline byte for byte. Hosted CI and other desktop platforms remain unverified.
