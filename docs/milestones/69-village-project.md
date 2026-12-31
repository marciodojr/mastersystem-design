# 69. Boot the village project

[Roadmap](../roadmaps/v1.12.0.md#69-boot-the-village-project) · [Game design, engine requirements and lessons](../../romkit/examples/grimoires/README.md)

Milestone 68 established named palettes and indexed tiles. The village exercises those features in an independent version 3 workspace. The [ROM entry point](../../romkit/examples/grimoires/cmd/main.go) uploads the primary colors, patterns and map. Map upload supplies the alternate palette for the cottages. The scene stays on screen when the program returns to the runtime halt loop.

The map uses 12 grass-to-road patterns for straight edges and inner and outer corners. Single-tile saplings fit above the side exits, and narrow two-tile trees flank the tower. The wider trees each occupy a complete 2 × 2 block.

The measurements below describe the static build. [Milestone 70](70-village-exploration.md) adds walking and supersedes these figures.

## Build baseline

| Region | Bytes |
|---|---:|
| Code including startup | 910 |
| Linked assets | 3,043 |
| Free before the header | 28,799 |
| Reserved header | 16 |
| Total cartridge | 32,768 |

The game declares no static RAM and uses two local 16-bit values for the pattern count and upload index. The compiler accepted the [stack budget](../hardware-decisions/20-go-rom-target.md). The four bytes of locals exclude call frames and runtime overhead. The build report does not measure peak stack use.

## Verification

From the repository root, run the [headless regression](../../romkit/examples/grimoires/game_test.go) and the original starter game check.

```sh
go test -count=1 -v ./romkit/examples/grimoires ./romkit/examples/gopickuproom -run '^Test(GrimoiresBanked|PickupRoomUsesAuthoredGameplay)$'
```

Both passed. Two separate directories containing only the manifest and Go source produced byte-identical ROMs. After 50 emulated frames all 49,152 pixels matched the intended map indices and palette selections. The display-free build in the [workspace README](../../romkit/examples/grimoires/README.md#open-the-village) also succeeded.

On MARCIO-DIAS, a temporary Ebitengine test launched the workspace on Xvfb with EGL_PLATFORM=x11 and activated the Emulator toolbar’s Build & Play action. A 900 × 680 capture showed the running NTSC scene with a red hall, two blue roofs, a gold tower emblem and the fountain. One earlier capture timed out at 30 seconds. The retry with a longer timeout passed. This verifies emulated playback on isolated X11 only. Movement and dialogue are future milestones.
