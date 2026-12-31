# 157. Make a bridge safe to cross

[Roadmap](../roadmaps/v1.24.0.md#157-maps) · [Lesson 3](../guides/red-suns/03-maps.md) · [Game layouts](../games/red-suns/game-design.md#three-planet-maps) · [Tile checks](156-tiles.md)

**Complete.** The [three-room checkpoint](../../romkit/examples/redsuns/checkpoints/03-maps.json) uses World, Crew and [Terrain](../guides/red-suns/02-tile-grids.md#terrain) from Lesson 2. Cinder has four calderas surrounded by lava. Two sandy islands share the lagoon on Shoal. Shard has crystal walls and holes in the ice. The [map flight](../../romkit/examples/redsuns/README.md#fly-the-three-maps) takes a separate copy through Earth, the wormhole, three landings, three blasts and the return home. A white square tests the future boot cell. Sprites, pickups, patrols, launch conditions, the clock and audio belong to the later lessons. The [finished game](../../romkit/examples/redsuns/README.md#escape-all-three-planets) includes the full crew and sound on all three planets.

## Workspace checks

Used the editor at `1cf01c49` on Linux with Go 1.27.4, Xvfb, Mesa software rendering, `EGL_PLATFORM=x11` and a private library. Opened working copies at 1160 × 820. Built the full layouts from the saved groups using the editor’s stamp, layer and room save code. Recorded the individual exercises on copies at the corresponding steps. The full layout was assembled programmatically.

- Matched all 128 pixel grids and 61 group rectangles to Terrain. Reconstructed Base, Scenery and Environment from the coastline charts, detail tables, landing pads and obstacle placements. All 768 cells on each layer matched each planet in the checkpoint.
- Rebuilt the layouts from the revised [Tiles checkpoint](../../romkit/examples/redsuns/checkpoints/02-tiles.json) with its three sheets. The saved project matched the Maps checkpoint after parsing the JSON. The resulting flight cartridge matched the SHA-256 below. The [Terrain publication and import checks](156-tiles.md#library-round-trip) now belong to Lesson 2.
- Created Cinder with **New map** in a project containing all three sheets. **Save map** offered a whole-project save. Added Shoal to a finished Cinder copy. Saving assigned `main` and `room2` and bound the first two sets of room exports. Reopened the complete project with Shard as `room3`.
- Compared Cinder’s Base and Scenery after painting the ridge and rocket against the complete layout. Both matched. Starting with 260 solid cells and painting through the gap gave 274, with 14 in the selected column segment. Erasing (15,9) restored the expected 273 and left both artwork layers intact.
- Reopened all three maps from their cards. **Env. → Select → Ctrl+A** returned the counts below. **Inspect** reported Solid at (6,13) and None across rows 11–15 of both bridge columns. Checked the two ends of each crossing in the cartridge replays.
- Saved Solid at (24,13) with **Save map**. Only that one property changed in Shoal. Both visual layers, Cinder, Shard and the shared artwork matched the original. Erasing and saving again restored the full workspace file byte for byte. The checked-in JSON uses more compact whitespace.
- Ran the [copy and recovery steps](../guides/red-suns/03-maps.md#share-a-working-copy). Reopened a copy of just `cmd/` and `smsengine.json`. The cards and counts survived. **Build & Play** produced the same cartridge as the command line. The desktop workspace and standalone player both showed Earth and reached Cinder on **Z**.

| Room | Solid out of 768 | Cells per lap | First route | Reverse route |
|---|---:|---:|---|---|
| Cinder · `main` | 273 | 62 | Food, oxygen, hatch at frame 774 | Oxygen, food, hatch at 1270 |
| Shoal · `room2` | 308 | 72 | Oxygen, food, hatch at 2024 | Food, oxygen, hatch at 2600 |
| Shard · `room3` | 283 | 74 | Oxygen, food, hatch at 3370 | Food, oxygen, hatch at 3962 |

The frame numbers above refer to the independent replay below. Food and oxygen indicate visits to the reserved cells. No entities are placed yet.

## Recording review

Decoded each 1160 × 904 loop and checked its frame delays, pointer, control labels, held inputs, releases and final hold against the recorded steps. The label strip sits below the full workspace. Rendered the Markdown with tables enabled and checked the local image and navigation targets.

| Recording | Frames | Start and observed result |
|---|---:|---|
| [Primary map](../guides/red-suns/images/03-maps/cinder-map.gif) | 17 | Empty Map to named Cinder. Enter confirms the whole-project save. |
| [Ridge](../guides/red-suns/images/03-maps/ridge-art.gif) | 26 | Decorated ground to two sections of rock. The gap stays open on row 9. |
| [Rocket](../guides/red-suns/images/03-maps/rocket.gif) | 11 | Base to Scenery. The stamp leaves the hatch free and Ctrl+S saves both layers. |
| [Solid](../guides/red-suns/images/03-maps/solid.gif) | 14 | Lava, calderas and rocket already solid. One collision stroke crosses the gap. |
| [Repair](../guides/red-suns/images/03-maps/gap-fix.gif) | 21 | Shift+M counts 14 solid cells. Erase, Inspect and Save restore the crossing. |
| [Second room](../guides/red-suns/images/03-maps/new-map.gif) | 19 | New map, Shoal, Save map and Enter. The Cinder tab restores the ridge. |
| [Bridges](../guides/red-suns/images/03-maps/bridges.gif) | 32 | Reopened project to three tabs, the Shoal count and inspection of both banks and crossings. |
| [One blocked plank](../guides/red-suns/images/03-maps/test-bridge.gif) | 27 | The east bridge changes twice. Both other tabs retain their terrain. |

## Reproduce the cartridge

Rebuilt from `ab8cc36c` with the [transparent rocket](../../romkit/examples/redsuns/maps/) in the [same example tree as Cinder](154-cinder.md#cartridge-checks) and checkpoint SHA-256 `54460312cb1b1b006e1cc40c562eb228ebbeeca484eccf151d38e7951723f52e`. All art comes from the course. The copy command keeps Ink samples and Crew at 0–36. It converts the World rocket and flame into the Flight sprite sheet at 37–48, then allocates World at 49–320 to preserve art drawn directly from Go. Terrain follows World. The surface routine loads Suit in the second palette slot for Shoal’s water and palms.

```sh
work=$(mktemp -d)
for copy in first second; do
  go run ./romkit/examples/redsuns/maps romkit/examples/redsuns/checkpoints/03-maps.json "$work/$copy"
  go run ./cmd/smsengine-cli rom build -o "$work/$copy.sms" "$work/$copy/smsengine.json"
done
cmp "$work/first.sms" "$work/second.sms"
go test -count=1 -v ./romkit/examples/redsuns/maps
go test -count=1 ./internal/romkit
go test -count=1 -v ./romkit/examples/redsuns ./romkit/examples -run '^(TestRedSuns|TestExampleAssetDeclarationsAreCurrent)'
go test -count=1 ./romkit/examples -run '^TestMaintainedWorkspacesBuildFromCopy$/redsuns'
go test -tags smsrom -run '^$' ./romkit/examples/redsuns/...
go vet ./romkit/examples/redsuns/...
go vet -tags smsrom ./romkit/examples/redsuns/...
```

The [flight test](../../romkit/examples/redsuns/maps/main_test.go) checked the declarations, rejected an existing destination, held Button 1 across landings and verified the probe pixels at the hatch, against the rocket and at every turn of the first route. On departure, it checked the cyan spiral beside the nose, the gold nose itself and the opaque black window rim. The flight reached **HOME**. A flood fill from each hatch reached all 367, 332 and 357 open cells respectively in rows 4–23. The sample builds, existing Cinder and starter tests, dependency check, tagged compilation and vet checks passed.

The two clean 32,768-byte images matched. Checksum `a187`, SHA-256 `1f1560e42267f7a1e9b53cd7dcc8acd340112c93c295aecfbe00cd7061c44e03`. The linker reported 3,600 bytes of code, 20,571 bytes of assets, 8,581 bytes free, zero bytes of static RAM and a 52-byte stack budget.

## Independent replay

Run after the builds above. The three long lines each cover one planet in both directions. The first Up on each surface tries to walk into the rocket.

```sh
route="wait:100"
route="$route 1:8 wait:162 up:8 right:32 up:40 right:136 down:80 left:168 up:40 down:40 right:168 up:80 left:136 down:40 left:32"
route="$route 1:8 wait:162 up:8 right:24 up:104 right:136 down:88 right:24 down:16 left:184 right:184 up:16 left:24 up:88 left:136 down:104 left:24"
route="$route 1:8 wait:162 up:8 down:32 right:88 down:16 right:96 up:96 down:16 left:96 up:16 left:56 down:48 left:32 right:32 up:48 right:56 down:16 right:96 up:16 down:96 left:96 up:16 left:88 up:32"
route="$route 1:8 wait:282 1:8 wait:92 reset:100"
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/first.sms" --out "$work/gx" \
  --route "$route" --capture 100 155 190 270 278 310 350 486 566 734 774 814 \
    982 1062 1198 1238 1270 1300 1358 1440 1448 1472 1576 1712 \
    1800 1824 1840 2024 2208 2224 2248 2336 2472 2576 2600 2630 \
    2688 2770 2778 2810 2898 2914 3010 3106 3122 3218 3234 3290 \
    3338 3370 3402 3450 3506 3522 3618 3634 3730 3826 3842 3930 \
    3962 3992 4050 4084 4220 4352 4452
cmp "$work/gx/100.ppm" "$work/gx/4352.ppm"
cmp "$work/gx/100.ppm" "$work/gx/4452.ppm"
```

Genesis Plus GX v1.7.4 20221128 ran in Master System II mode, NTSC, BIOS and overscan disabled. Checked all 64 pixels of the white square at 54 expected positions across the landings, blocked steps and turns. The ship was above Earth at 100. The spiral showed through around the nose at 155 and remained visible after the ship disappeared at 190. Each orbit picture changed into a blast at 1358, 2688 and 4050. Both suns erupted at 4084. Earth and **HOME** appeared at 4220. Restart and reset reproduced the opening frame. The captured stereo PCM was silent throughout 4,452 frames.

For the blocked bridge check, replayed `wait:100 1:8 wait:162 1:8 wait:162 right:160 up:80` against the saved edit and a clean copy. Only `room2environment.bin` differed among the exported assets. Both runs matched at frames 440 and 600. At frame 680 the blocked run stopped at (24,14) while the open crossing let the probe reach (24,10).

Physical hardware and an unaided reader walkthrough remain untested.
