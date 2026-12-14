# Milestone 82 — Build the ruined chamber

[Roadmap](../roadmaps/v1.14.0.md#82-build-the-ruined-chamber) · [Budget probe](81-playable-third-room.md) · [Open the workspace](../../romkit/examples/grimoires/README.md#open-the-village)

![Forest road and ruined chamber with the traveler at each west entrance](../images/grimoires-ruins.png)

These SMS Engine frames use a temporary startup routine to display each map with the traveler at (0, 16). At this stage the road ended at the arch. [Milestone 83](83-forest-ruins.md) connects the two rooms.

## Inspect the route

Choose **Map → Room → forest**. Follow the road east beyond the roots, then turn north toward the torches. The stone steps meet the grass and dirt at the bend. Only (28, 14) opens beneath the blue star. The pillars on either side are solid. Switch to **dungeon** to inspect the west landing at (0, 16). Toggle **Collision** to see the flanking walls and the gap.

| Landmark | Zero-based coordinates | Expected behavior |
|---|---|---|
| West landing | (0, 16) | One traveler spawn. The opening is one tile wide. Rows 15 and 17 are solid at the doorway. |
| Star | (12, 16) | Walkable clue on the near side. |
| Broken floor | Columns 14–17 | Solid across all rows. The later puzzle can open a path on row 16. |
| Tablet | (24, 8) and (24, 9) | Solid between two torches. The approach at (24, 10) is clear. [Milestone 85](85-tablet.md) adds dialogue. |

## Torch animation

![Four flame poses at the forest arch and in the chamber](../images/grimoires-torches.gif)

The forest replay and chamber test cartridge share the same flame routine. Every eight frames, two pattern uploads during VBlank animate the eight torches without using sprites. Paired flames run two poses apart. The chamber test checks all six interior flames over a 32-frame cycle, including the fixed holders. The forest replay checks both entrance torches against the game clock.

## Checks

On MARCIO-DIAS under Xvfb with `EGL_PLATFORM=x11`, the [workspace test](../../internal/smsengine/gui/editor/map_rooms_test.go) selected the third room, edited a collision cell in a temporary copy, saved, reopened, compared all rooms and built the ROM at 1160 × 820 and 848 × 620. The Map preview and emulator frames were also inspected. The [controller replay](../../internal/romkit/rombuild/grimoires_test.go) walks up to the doorway, checks the single threshold and both solid pillars, then returns to the village.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run '^TestMapRooms$'
```

The [budget test](../../internal/romkit/rombuild/room_transition_test.go) now uses the authored room. It places the traveler beside the gap and changes one cell at (14, 16) in the test cartridge. To reproduce the original synthetic probe, use revision `53d76cc`.

The mossy gateway adds 10 patterns to the original 24. Three more patterns animate the torches. The 37 new patterns cost 1,184 bytes, 160 bytes above the initial art target. The forest now uses the second palette for the arch, adding 16 bytes. The third room adds 3,095 bytes including its alternate palette. The build uses 181 background slots, 12,988 bytes of code and 16,354 bytes of assets. After the header, 3,410 bytes remain in 32 KiB. The separate controller probe leaves 2,170 bytes. Static RAM and the compiler stack bound are 617 and 90 bytes respectively.
