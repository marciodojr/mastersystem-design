# Milestone 82 — Build the ruined chamber

[Roadmap](../roadmaps/v1.14.0.md#82-build-the-ruined-chamber) · [Budget probe](81-playable-third-room.md) · [Open the workspace](../../romkit/examples/grimoires/README.md#open-the-village)

![Forest road and ruined chamber with the traveler at each west entrance](../images/grimoires-ruins.png)

These SMS Engine frames use a temporary startup routine to display each map with the traveler at (0, 16). The main game reaches the east end of the forest. The forest-to-dungeon transition belongs to milestone 83.

## Inspect the route

Choose **Map → Room → forest**. The road beyond the roots reaches a stone entrance at column 31. Switch to **dungeon** and inspect the same three rows, 15–17, at the west edge. Toggle **Collision** to see the flanking walls and the gap.

| Landmark | Zero-based coordinates | Expected behavior |
|---|---|---|
| West landing | (0, 16) | One traveler spawn. All three doorway rows have clear head and foot space. |
| Star | (12, 16) | Walkable clue on the near side. |
| Broken floor | Columns 14–17 | Solid across all rows. The later puzzle can open a path on row 16. |
| Tablet | (24, 8) and (24, 9) | Solid between two torches. The approach at (24, 10) is clear. Dialogue comes in milestone 85. |

## Checks

On MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`, the [workspace test](../../internal/smsengine/map_rooms_test.go) selected the third room, edited a collision cell in a temporary copy, saved, reopened, compared all rooms and built the ROM at 1160 × 820 and 848 × 620. The Map preview and emulator frames were also inspected. The [controller replay](../../internal/romkit/rombuild/grimoires_test.go) follows the opened forest trail to column 31 and returns to the village.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine -run '^TestMapRooms$'
```

The [budget test](../../internal/romkit/rombuild/room_transition_test.go) now uses the authored room. It places the traveler beside the gap and changes one cell at (14, 16) in the test cartridge. To reproduce the original synthetic probe, use revision `53d76cc`.

The 24 new patterns cost 768 bytes. The third room adds 3,095 bytes including its alternate palette. The build uses 168 background slots, 12,760 bytes of code and 15,922 bytes of assets. After the header, 4,070 bytes remain in 32 KiB. The separate controller probe leaves 3,011 bytes. Static RAM and the compiler stack bound remain 609 and 90 bytes respectively.
