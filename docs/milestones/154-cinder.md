# 154. Practice projects and the Cinder escape

[Roadmap](../roadmaps/v1.24.0.md#154-prepare-the-practice-project) · [First edit and playable route](../guides/red-suns/README.md) · [Example sources](../../romkit/examples/redsuns/README.md)

**Complete.** The starter draws sample inks. The separate Cinder prototype can be escaped, lost and retried. Both are original version 3 workspaces. No installed library, external artwork or downloaded ROM is needed.

**Historical scope.** These results describe the original single-planet prototype. The [current complete game](../../romkit/examples/redsuns/README.md#escape-all-three-planets) contains all three planets and sound. Use [the full game checks](161-course-replay.md#play-before-lesson-1) for the current build. For the prototype commands below, use revision `4f39be95`.

## Asset inventory

[The design](../games/red-suns/game-design.md) covers the full journey. Keep these names consistent when recording the lessons. The numbers below identify the prototype's fixed layout. Use new project-local IDs when creating a fresh asset.

| Lesson | Starting point and handoff |
|---|---|
| Palettes | Start with **Sample ground** and **Sample suit** in the practice project. Create **Dusk** for game slot 0 and **Suit** for slot 1. Check ink 0 on the lower two sprite rows. |
| Tiles | **Ink samples** is the practice strip. In Cinder, **World** has 8 columns and 22 rows. Rows 0–1 contain ash, rims, rock, ridge, hatch, lights and cargo outline. **Red suns** spans rows 2–5. **Rocket**, crater, scree, trail, fissure, basalt, exhaust and marker occupy rows 6–8. Row 9 reads **CINDER**. Rows 10–21 hold the twelve eight-tile messages. **Crew** uses slot 1. Its 5 × 4 sheet holds two right-facing strides above their left-facing mirrors, with the alien and supplies in the last column. After Crew, **Flight** holds the 3 × 3 rocket with its flame centered in the fourth row. **Suit** ink 0 leaves clear space around the moving pieces. The 16 × 8 **Terrain** sheet follows Flight. The island uses its lava, calderas, shoreline and landing pad. The later planets need water, bridge and crystal groups. The journey also needs Earth, wormhole, blast and ending artwork. |
| Maps | Cinder uses the [volcanic island](../guides/red-suns/03-terrain.md#cinder) as its primary map. Leave (15,9) open in the ridge and the return path along row 19 clear. Add Shoal and Shard as the [second and third rooms](../games/red-suns/game-design.md#three-planet-maps) in the Maps lesson. Supply the room bindings and Go transitions there. |
| Sprites and animations | **Stride A** and **Stride B** make **Walk**. **Alien A** and **Alien B** make **Patrol**. **Stride left A** and **Stride left B** make **Walk left**. **Ration** and **Cylinder** are stationary. All eight Crew groups and both Flight groups are pose-only. The first checkpoint reads both poses in each animation and changes pose with distance traveled. General timeline timing is still ahead. |
| Entities | **Astronaut** uses Walk at (4,14). **Food** uses Ration and Score 1 at (8,9). **Oxygen** uses Cylinder and Coin 1 at (25,9). The game uses one cell per hitbox and controls the alien separately. Supply the playable source and matching asset declarations as part of the lesson. |
| Sounds | Reserve **Ration**, **Oxygen**, **Warning**, **Contact** and **Launch** for the five one-shot effects. Add the PSG bindings and calls with the Sounds lesson. Both current cartridges are silent. |

[The starter](../../romkit/examples/redsuns/starter/cmd/main.go) previews saved tile and palette changes immediately on the next build. The original Cinder prototype uses a separate program and manifest. No source or manifest edits are needed for either exercise. Keeping these copies separate lets readers compare the start and finish before the intermediate lessons exist.

## Workspace and recording checks

On Linux with Go 1.27.4, Xvfb, Mesa software rendering and `EGL_PLATFORM=x11`, opened practice, imports and Cinder against one empty private library. Used the normal `project open --library-dir` command at 1160 × 820. The checked-in catalog stayed unchanged.

- In practice, selected ink D, clicked **Select pixels**, held Shift through a four-tile left drag, released the mouse and Shift, pressed Enter and Esc, then saved with Ctrl+S. Reopened and used **Emulator → Build & Play**. Columns 3–6 of **Ink samples** produced the red strip. The import copy retained its original colors.
- In a copy of Cinder, changed **Dusk** ink A from red to cyan (3 to 60 in SMS color memory), saved, closed and reopened. Both suns and the lava showed cyan bands in **Build & Play**. The edited CLI and workspace images matched byte for byte at SHA-256 `b03369bae375d71e023a9b37d8860732443d23cb2b662f43a9d43f886d9d0815`. The unedited workspace build matched the Cinder image below.
- Started the unedited image in the workspace and with `smsengine rom play`. Z changed **START** to **GET BOTH**. After walking left, the astronaut kept facing left when stopped and when walking down. Walking right put the pack back on his left.
- Reviewed the [19-frame editor recording](../guides/red-suns/images/00-getting-started/first-edit.gif) for control names, cursor position, drag, release, key combinations and the final selection color. The original 181-frame escape recording and [62-frame turning close-up](../guides/red-suns/images/00-getting-started/walk.gif) use frames from SMS Engine's emulated display with controller and key labels. Playback is slowed for reading.
- Compared rows 4–23 of Base and Scenery with the [Maps checkpoint](../../romkit/examples/redsuns/checkpoints/03-maps.json) after resolving the two projects’ tile IDs. All 640 cells on each layer and all 768 environment flags matched. The prototype keeps its own prompts and actors. After converting RGB channels to the console’s four levels, the escape GIF matched the independent captures at the start (100), ignition and ascent (601–637) and end (679).

## Cartridge checks

Rebuilt Cinder from `ab8cc36c` with the new Flight sheet and sprite-based liftoff. The Git tree for `romkit/examples/redsuns` was `962e98e9130a35264df5071039069f1126e079bd5907a9f73423f6968ceed7ff`. Two clean copies of each project produced identical 32,768-byte images. The [kit checker](../../.agents/skills/validate-rom/scripts/check.py) accepted both headers and checksums.

| Project | SHA-256 | Checksum | Code + assets | Free | Static RAM / stack |
|---|---|---|---|---:|---|
| Starter | `1e248e4ed4491ad7e96ce07ffd0ddee3a899006c3baf43db43bec0366a0975cc` | `8ec3` | 1,146 + 578 B | 31,028 B | 0 / 26 B |
| Cinder | `dd9446756c04c5f73b42e5c90f6fb8df4c76b87839d527b58f4bd91bd020bea9` | `1dff` | 5,653 + 13,353 B | 13,746 B | 72 / 72 B |

Run the [ROM tests](../../romkit/examples/redsuns/game_test.go) from the checkout root.

```sh
go test -count=1 -v ./romkit/examples/redsuns ./romkit/examples -run '^(TestRedSuns|TestExampleAssetDeclarationsAreCurrent)'
go test -tags smsrom ./romkit/examples/redsuns/...
```

The tests passed. The turning test checks the visible pixels of both strides against the right-facing artwork and its horizontal mirror. The other tests compare the starter's pixels, check named on-screen prompts after both pickups and launch, hold Button 1 through escape, retry contact, reject an empty launch, wait for timeout and rebuild after moving the cylinder below the hatch. The escape test checks every pixel in the 24 × 80 flight path on all 36 moving frames. Transparent pixels must reveal the original Base layer, including the hatch, pad, shoreline and lava. A fresh press starts another attempt. The moved pickup test walks against the solid rocket before collecting oxygen first.

## Independent replay

Genesis Plus GX v1.7.4 20221128 used Master System II, NTSC, BIOS disabled and overscan disabled. Starter captures at frames 100 and 200 matched across reset. To replay the single-planet prototype, use the original folder name at `4f39be95`. For the [current project](../../romkit/examples/redsuns/complete-game/), use the [three-planet replay](161-course-replay.md#replay-the-routes). At the historical revision, [build the cartridge](../../romkit/examples/redsuns/README.md#build-without-a-display) and run these commands in the same shell.

```sh
out=$(mktemp -d)
check=.agents/skills/validate-rom/scripts/check.py
rom=romkit/examples/redsuns/cinder/build/game.sms
python3 "$check" --kit "$rom" --out "$out/turn" \
  --route 'wait:100 1:1 left:16 wait:12 down:8 wait:8 right:16 wait:10' \
  --capture 100 107 116 128 134 142 151 171
python3 "$check" --kit "$rom" --out "$out/escape" \
  --route 'wait:100 1:1 right:32 up:40 right:136 down:80 left:168 up:40 1:2 wait:80' \
  --capture 100 174 312 598 $(seq 601 637) 679
python3 "$check" --kit "$rom" --out "$out/oxygen-first" \
  --route 'wait:100 1:1 wait:22 down:40 right:168 up:80 left:136 down:40 left:32 wait:8 1:5 wait:60' \
  --capture 417 554 625 692
python3 "$check" --kit "$rom" --out "$out/retry" \
  --route 'wait:100 1:1 wait:88 right:32 up:40 right:100 wait:15 1:2 wait:10 1:2 wait:1810 1:4 wait:20' \
  --capture 376 388 2200 2224
```

| Route | Frames and observations |
|---|---|
| Turn | 100 faced right. The visor pointed left on both strides at 107 and 116, at rest at 128 and on the downward step at 134. It stayed left at 142, then pointed right at 151 and 171. |
| Escape | 100 showed the hatch and both supplies. 174 showed **GET AIR**, 312 **TO HATCH**, and 598 **LAUNCH**. At 601 the engine ignited. The rocket rose 48 pixels through frame 637 with the shoreline visible between its fins. Frame 679 showed **ESCAPED**. |
| Oxygen first | 417 showed **GET FOOD** with the cylinder aboard. 554 showed **TO HATCH**, 625 **LAUNCH** and 692 **ESCAPED** after crossing the gap on the way home. |
| Retry | 376 showed **CAUGHT** with food aboard. 388 restored both pickups. 2200 showed **TOO LATE** with empty lights. 2224 showed the astronaut back at the hatch. |

These are scripted checks of one planet. Physical console playback, a first-time reader's experience, travel between planets and in-game sound remain unverified.
