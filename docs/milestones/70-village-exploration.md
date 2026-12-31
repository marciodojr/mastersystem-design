# 70. Explore the Forgotten Village

[Roadmap](../roadmaps/v1.12.0.md#70-explore-the-forgotten-village) · [Run the game and edit the route](../../romkit/examples/grimoires/README.md#change-the-route) · [ROM source](../../romkit/examples/grimoires/cmd/main.go)

The village builds on [milestone 69](69-village-project.md). The traveler starts on the southern road. The ceremony hall, page pedestal and east gate are reachable landmarks. Village audio follows in milestone 71, conversations in 72 and page recovery in 73.

## Movement and artwork

The ROM reads the spawn from Objects and checks the Solid bit in Terrain before starting each eight-frame step. It samples directions at cell boundaries in up, down, left, right order. A blocked turn still changes facing. Each VBlank moves the traveler one pixel until the step finishes.

The first 12 entries in Sprites belong to the traveler. Keep them in south, north, west, east order with three poses each (standing, first stride, second stride). The ROM caches their tile references in 24 bytes of arrays. It assumes the first part is the head at (0, −8) and the second is the body at (0, 0). Changing part offsets or reordering the poses requires updating the ROM logic. Only the lower cell collides. The two pillars block movement. The central passage takes the traveler behind the keystone and out onto the cottage path.

![Traveler facing south, north, west and east in standing and walking poses](../images/grimoires-traveler.png)

The traveler uses tiles 46–61. The silver hair, turquoise scarf, dark outline and gold accents use indices 1–4 in Slate roofs. The arch shares the dark outline, silver stone and gold rune colors with the traveler.

Sprite slot 3 draws the cape behind the body using patterns 89–91 and their mirrored counterparts 92–94 for westward travel. The hem rises and falls over 32 frames independently of the walking pose. The collision cell stays unchanged.

At column 8, row 12, the ROM replaces the static page with grass and draws transparent pattern 82 in sprite slot 2. Over 64 frames it hovers one to three pixels above its original position. The replay checks two cycles.

The fountain changes its top two background cells every eight frames. Pattern pairs 27–28, 83–84, 85–86 and 87–88 form one 32-frame loop without using extra sprite slots.

## Verification

Run the [controller regression](../../romkit/examples/grimoires/game_test.go) from the repository root.

```sh
go test -count=1 -v ./romkit/examples/grimoires ./romkit/examples/gopickuproom -run '^Test(GrimoiresBanked|PickupRoomUsesAuthoredGameplay)$'
```

Both passed. Two clean builds produced identical 32 KiB cartridges with 5,427 bytes of code, 6,290 bytes of assets, 21,035 bytes free and a 16-byte header. The display-free CLI build passed too.

- The replay compared full frames at spawn, during both northbound strides and at rest in all four directions. It checked the fountain, hall wall, page pedestal, gate priority, both map palettes and the west, east and south screen edges. The northern edge is behind solid scenery.
- On MARCIO-DIAS, a temporary workspace test on Xvfb with EGL_PLATFORM=x11 activated Build & Play and captured the [opening frame](../images/forgotten-village.png). The gate stands just west of the tree line. A map check confirmed complete multi-cell trees.
- A second workspace test changed the placement and environment data in a copy, saved, reopened and rebuilt. The ROM matched the independently edited test ROM byte for byte. Replaying that workspace ROM confirmed the moved spawn, blocked northward step and open detour. This exercised the workspace model programmatically. Controller playback ran headlessly.
