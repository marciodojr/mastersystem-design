# 107. Place the fragment in Grimoires

[Roadmap](../roadmaps/v1.17.0.md#107-place-the-fragment-in-grimoires) · [Release notes](../releases/v1.17.0.md) · [Approved artwork](../games/grimoires/art/objects/pillar-fragment/README.md)

## Compare the two import paths

Validation used Linux at `fdcc30a` with the M107 changes. Two clean builds of each unchanged example matched each other, including their asset directories, and reproduced the [M99 hashes](99-pillar-fragment.md#clean-builds). The 32 KiB gotiles and 64 KiB Grimoires header checks returned 6f7f and 6907.

Create the [orientation fixture](../../.agents/skills/convert-tile-set/SKILL.md#optional-orientation-exercise) and make two copies before conversion. The project starts with 444 occupied slots. Use the first copy for the following command. Review the report and repeat with its token as described in the [CLI guide](../guides/import-tile-sets.md).

```sh
"$cli" tilesets convert "$project" --source "$art" --name orientations \
  --columns 4 --rows 3 --slot 0 --exact --background 0 \
  --layer base --x 14 --y 10 --out "$work/review"
```

Open the second copy with `smsengine project open`. In Tiles choose **Import**, pick orientations.png, keep the filename stem and type 4 columns. Check 3 rows, palette 0, backdrop 0, **Exact pixel grid** and **Reuse flips and rotations**. Select **Base**, click (14, 10) in the scene, then **Apply** and save.

The first desktop save wrote empty layers, an empty actor library and an unused default sound. After [preserving absent assets](../../internal/smsengine/gui/editor/assets.go), a fresh desktop run under Xvfb and the CLI produced byte-identical manifests, including all indices and transforms. Building both with `smsengine-cli rom build` produced identical asset directories and ROMs. The 12 cells used three editable patterns and one generated rotation in place of ten exact patterns. That saves 192 bytes and fills the 448 slots. Exact matching alone would need 454 slots for placement.

| SMS Engine, frame 100 | Genesis Plus GX, frame 100 |
|---|---|
| ![Orientation scene in SMS Engine](../images/tiles-orientations-sms.png) | ![Orientation scene in GX](../images/tiles-orientations-gx.png) |

The [placement exercise](../../.agents/skills/place-tile-set/SKILL.md#verify-in-play) passed on the 32,768-byte ROM with checksum f45f and SHA-256 `961a185f4097840c99cd343a46054c45e35251ac962c5070cf69ae07a6a12414`. The 32 × 24 region at pixel (112, 80) matched the reviewed PNG in both emulators after rounding RGB channels to the nearest SMS level. Frames 100, 110, 120 and 220 agreed at that precision. Red changed to white during Button 1 and returned on release and reset.

## Convert and place the stone

To reproduce the original import, use the Grimoires project from `fdcc30a` in a disposable folder. The current project already contains the set. Follow [convert-tile-set](../../.agents/skills/convert-tile-set/SKILL.md) using the [approved source](../games/grimoires/art/objects/pillar-fragment/concept.webp) and [production recipe](../games/grimoires/art/objects/pillar-fragment/recipe.json). Review and apply the set-only conversion. Follow [place-tile-set](../../.agents/skills/place-tile-set/SKILL.md) with these arguments.

```sh
"$cli" tilesets inspect "$project" --set "Broken pillar" --out "$work/inspect"
"$cli" tilesets place "$project" --set "Broken pillar" --room dungeon \
  --layer base --x 5 --y 10 --out "$work/place"
```

Inspection reproduced the reviewed layout and PNG. The combined preview and separate placement agreed on the four cell changes and final budget. Applying the placement changed the base IDs from 143, 161, 161, 145 to 310–313 in reading order. The committed manifest preserves the original formatting and unrelated explicit defaults. Its build matched the CLI result byte for byte. The bundled example snapshot includes the four appended patterns.

| Before casting Light | Walking over the break |
|---|---|
| ![West entrance and fragment in SMS Engine](../images/pillar-sms1204.png) | ![Traveler on column 5 in SMS Engine](../images/pillar-sms1304.png) |
| **Crossing lit in SMS Engine** | **Crossing lit in Genesis Plus GX** |
| ![Crossing revealed in SMS Engine](../images/pillar-sms1470.png) | ![Crossing revealed in GX](../images/pillar-1470.png) |

At 1× the dark groove separates two chipped edges. The single pale highlight is smaller than the crossing star. The debris stays beside the pillar, clear of the door, tablet and crossing. The [layout test](../../internal/romkit/rombuild/room_transition_test.go) checks the four cells for walkability, visibility and agreement with the sheet.

## Reproduce the route checks

Run the [M98 routes](98-return-journey.md#reproduce-the-captures) with the current command `go run ./cmd/smsengine-cli rom build -o "$work/game.sms" "$work/smsengine.json"`. Use a separate work directory for each cartridge. After the five runs, keep the same shell and add the walk across both columns.

```sh
python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 64 \
  "$work/game.sms" --out "$work/fragment" \
  --route "$road right:40 wait:6 up:48 wait:6 right:8 wait:6 down:48 wait:6 right:56 wait:6 2:8 wait:28" \
  --capture 1204 1304 1318 1372 1434 1470
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
go test -count=1 ./romkit/examples/grimoires ./romkit/examples -run '^(TestGrimoires|TestVillageAudioLoop|TestExampleTileSetsMatchBundledLibrary)'
```

The [replay test](../../internal/romkit/rombuild/route_replay_test.go) checks the ROM hash in each report, runs its input sequence on SMS Engine's default machine and writes sms-prefixed PPMs alongside the GX frames. For the orientation exercise put its game.sms and gx directory in a separate root. Compare captures at 256 × 192. GX used Genesis Plus GX v1.7.4 20221128, Master System II, NTSC-U, BIOS and overscan off.

- Across the five M98 routes each emulator matched its own pre-change baseline on 43 of 55 frames. The other 12 changed exactly 105 pixels each, all inside the 16 × 16 region starting at (40, 80). That region matched the reviewed preview at SMS color precision in every unobscured dungeon capture.
- Between emulators, nine of the 55 captures differed at SMS color precision in the patrols or blinking traveler, as in M98. The extra walk matched across both emulators inside the fragment on all six frames, including the traveler crossing it at 1304 and 1318. The passage, mural visits, returns, defeat and restart remained playable.
- All four GX quest WAVs matched their pre-change recordings byte for byte. The defeat WAV first diverged around frame 1729 during restart. Its length stayed at 1,411,547 stereo frames and a second run of the new ROM reproduced it exactly. The cause of the audio difference is unconfirmed.

## Cartridge measurements

Two builds produced the same 65,536 bytes, header checksum 670b and SHA-256 `0aad07d41216a0b8d368f21b6eae4ba3901fb7b9af5e680a8dbbd5973056ead5`. Code uses 17,690 bytes, resident assets 4,660 and the directory 25. Fixed space remaining is 10,377 bytes. Bank 2 has 1,419 bytes free and bank 3 has 14,831. Static RAM is 816 bytes and the stack bound is 98 bytes.

The fragment costs four patterns (128 bytes) with no extra rotations. The total is 313 editable plus nine generated, leaving 126 of 448 background slots. These are emulator observations. BIOS boot, cartridge hardware and [hardware timing](98-return-journey.md#limits) remain unverified.
