# Milestone 77 — Edit both rooms in Map

[Roadmap](../roadmaps/v1.13.0.md#77-edit-both-rooms-in-map) · [Room exports](76-room-exports.md) · [Workspace guide](../guides/smsengine-workspace.md#switch-or-create-rooms)

Map uses the named room bindings from milestone 76. Each room owns its layers, history and saved position. A new room gets a stable ID and three exports. The workspace checks the asset budget before adding it. Grimoires now includes a forest with a west entrance at column 0, row 16, built from the original 134 patterns. Milestone 78 connects the two rooms in the game.

## Verification

Run the [room tests](../../internal/smsengine/gui/editor/map_rooms_test.go) and the shared tile transaction test from the repository root on Linux with Xvfb.

```sh
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run 'Test(MapRooms|NewMapRoom|CreateNamedRoomsFromEmptyProject|SharedRoomTileRemoval|RoomCapacityFailureKeepsEdits|ProjectTransactionRestoresReferencesAndPositions)$'
```

- At 1160 × 820 and 848 × 620, changed village artwork, forest collision and the forest spawn. Switched rooms, undid and redid edits independently, saved from the forest and compared both sets of layers after reopening.
- Created rooms from an empty project and a single-room example. Rejected an additional room at the asset limit, then saved and recovered the preceding edits.
- Removing the shared tree pattern at slot 5 reported both rooms and left their layers intact. A successful slot removal and its undo restored references across rooms even after switching.
- On MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`, inspected rendered frames of the village, selector and forest collision and entity tools at both sizes after save and reopen. In a separate desktop launch via `go run ./cmd/smsengine workspace` on a disposable copy, selected the forest, created and saved `room3`, and closed the window. The CLI built Grimoires. Other desktops and physical console playback remain unverified.
