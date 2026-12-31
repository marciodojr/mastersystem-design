# M146 · From patterns to a playable pickup

[Roadmap](../../../roadmaps/v1.22.0.md#146-from-patterns-to-a-playable-pickup) · [Integration checklist](../../../milestones/sprites-control-checklist.md#m146) · [Try the workflow](../../../guides/smsengine-workspace.md#make-a-coin-turn-in-place) · [Release notes](../../../releases/v1.22.0.md)

M140–145 supplied the poses, patterns, canvas, animation and playback controls. This check follows the same two poses through the saved project, the actor records and two emulators. Both pickups turned in place and both could be collected. The first replay exposed a timing problem in the [Pickup Room game loop](../../../../romkit/examples/gopickuproom/cmd/main.go).

## Artist task

The reviewer received the goal of making a turning pickup from existing patterns, copying a pose, correcting an edit and reopening a disposable project. No click sequence was supplied. They reported “the tests are smooth I didn't need any help.” They described no hesitation. The first action, correction, window size and exact route were not observed. The following results come from separate scripted runs.

The [opening review](../139-inventory/review.md#first-findings-to-reproduce) found four problems. At 848 × 620 and 1160 × 820 the [timeline](../../../../internal/smsengine/gui/editor/animation_library_test.go) reached frame 127 and moving the first frame earlier preserved clean history. [Right-click](../../../../internal/smsengine/gui/editor/sprite_parts_test.go) left the selection intact on empty canvas. Delete still removed selected parts. [First and Home](../../../../internal/smsengine/gui/editor/animation_playback_test.go) showed the first pose while stopped and playback resumed from it.

## Shared references

[Editor integration tests](../../../../internal/smsengine/gui/editor/animated_pickup_test.go) used isolated copies at both sizes. The test set the pattern and zoom directly, created a face from slot 1, copied it and clicked the same cell with slot 190. Undo restored the face and Redo restored the edge. Filtering for **New sprite**, Shift-selecting both cards and clicking **+** produced two frames in order. Their confirmed holds were 3 and 9 ticks with Loop enabled.

**Entities → Graphic** assigned the turn to Spinning Coin. The original placement at row 10, column 13 updated. The Map brush replaced the static coin at row 19, column 22 with a second Spinning Coin under tree D. Project Save and reopen retained both poses, the shared definition and the placements. Changing a pixel of slot 1 through Tiles history changed both the open animation and a static coin at row 8, column 22. Undo restored the saved state.

The [project history tests](../../../../internal/smsengine/gui/editor/project_history_test.go) also verified that removing slot 2 remaps slot 3 to 2 across rooms and sprite parts, invalidates stale history, restores references on Undo and rejects a conflicting Redo before a successful retry.

## Encoding and recovery

The [encoder](../../../../internal/romkit/actor/encode.go) output matched the published `build/assets/actors.bin` byte for byte. The running image contained that complete block. Offsets below are decimal bytes from its start.

| Offset | Hex bytes | Meaning |
|---|---|---|
| 0 | `04 0a 08` | Four definitions, ten graphics, eight static poses |
| 27 | `0a 02 01 00 00 00 08 08` | Spinning Coin uses graphic 10, adds one coin and has an 8 × 8 hitbox |
| 136 and 140 | `01 00 00 01` and `01 00 00 be` | Poses 7 and 8 each have one part at (0, 0), using slots 1 and 190 |
| 155 | `82 01 01 0c 00 07 03 00 08 09 00` | Two frames reserve one slot, loop in 12 ticks and hold poses 7 and 8 for 3 and 9 ticks |

An external manifest edit bypassed the picker guard. A unique pattern at 256 failed Build & Play with an out-of-bank error. Both the previous file and running image retained their bytes. Replacing 256 with a copy of slot 1 allowed the next build to start. The part at (3, 1) minus origin (5, −3) encoded as `01 fe 04 01`, one part at (−2, 4) using slot 1.

## Game

Map showed the first pose with ten requested slots and a peak of five on one line. The open cell contained 32 face pixels and five pixels of the neighboring gem's sparkle. Four sprite pixels showed through the priority tree. Both poses kept their bottom ink at local row 6. Their cell origins stayed at (104, 80) and (176, 152).

For the second pose the test supplied the edge to the same Map compositor in a temporary library. After 45 warmup frames it compared every RGB pixel of both 8 × 8 cells with SMS Engine over 50 frames. Both cells matched the same pose each time. From the first complete edge-to-face transition at frame 57, every frame agreed with [ROMKit](../../../../internal/romkit/actor/animation.go) at the elapsed tick. Map itself shows a static estimate.

### Timing fix

With the original sample and both placements, Genesis Plus GX showed face starts at frames 36, 51, 64, 79 and 92 in the open and 37, 51, 65, 79 and 93 under the tree. A turn averaged 14 frames and the two instances could differ for a frame. The stock scene with one animated pickup still changed pose every eight frames.

The sample advanced unused sequences and searched the placements and frame records again at transitions. It now keeps a frame index and countdown per allocated animated actor. Collection stops that actor. A finished one-shot keeps its last pose even when the player moves. No timing changes were made to the emulator or the ROM format.

In the same idle replay after the fix, both faces started at 46, 58, 70, 82 and 94 and both edges at 49, 61, 73, 85 and 97. The comparison uses elapsed ticks from a transition because the two runs reported different absolute frame numbers. This establishes the 3 + 9 cadence in this scene. More complex scenes can still exceed a frame's work budget.

### Capacity

The test placed one coin immediately right of the player. The player used all preceding slots. The larger fixtures spread the player over eight tile rows to isolate total demand from line overflow. Map and both emulators agreed. Moving right collected the coin in **all five cases**.

| Requested slots | Peak on a line | Coin | Reason |
|---|---|---|---|
| 8 | 8 | Visible | Eighth sprite on its line |
| 9 | 9 | Hidden | VDP omits the ninth on that line |
| 63 and 64 | 8 | Visible | The game could allocate the entire coin |
| 65 | 8 | Hidden | The game skipped allocation before sending sprites to the VDP |

### Desktop and independent replay

On X11 under Xvfb, opening the saved turn and using Build & Play at both sizes started NTSC playback and produced the same image as the CLI without changing the saved manifest. Standalone `go run ./cmd/smsengine rom play "$rom"` took focus, moved right, reached score 00200 and closed cleanly.

Genesis Plus GX v1.7.4 20221128, core SHA-256 `40791618c03ea3f1fa04d925835b10671c8429c5ff9919ef58401303c57df920`, used Master System II, NTSC-U, BIOS and overscan disabled, 256 × 192 at 59.922743 Hz. Both the stock and edited routes scored 00200 at frame 136, collected the open coin at 172, reached below tree D at 400 and collected its coins at 436 and 472. The coin counts were 1, 2 and 3. Leaving the cells at 184 and 496 showed they stayed cleared. Reset at the end restored frame 100 exactly at 596. Each capture included 438,624 stereo frames at 44,100 Hz. No listening test or physical hardware run was performed.

Use a disposable [project copy](../../../../romkit/examples/gopickuproom/README.md#run-the-example) as `$example`. Set `$rom` to a fresh .sms file path and `$out` to a new replay directory. Run the following in Bash for each image. For idle timing use `wait:160` and capture frames 35 through 160. For each capacity fixture use `wait:100 right:20 wait:20 reset:100` and capture 100, 120, 140 and 240. The center sample was yellow for visible coins and dark blue otherwise. Every counter read 1 by 140 and every reset matched frame 100.

```bash
go run ./cmd/smsengine-cli rom build -o "$rom" "$example/smsengine.json"
route="wait:100 $(printf 'right:3 wait:9 %.0s' {1..3})up:3 wait:33 "
route+="$(printf 'down:3 wait:9 %.0s' {1..10})$(printf 'right:3 wait:9 %.0s' {1..9})"
route+="up:3 wait:33 right:3 wait:33 down:3 wait:21 reset:100"
python3 -B .agents/skills/validate-rom/scripts/check.py --kit "$rom" \
  --out "$out" --route "$route" --capture {46..83} 100 136 172 184 292 400 436 472 496 596
```

### Build evidence

Base `cde5a32f` with the M146 sample change, Git blob `bde1cc4bb11230445e2f350aab13e0c83966f958bfd6cb24c2386e2b986f3c8e`. Repeat builds reproduced the 32 KiB images. The new sample uses 7,915 bytes of code, down 508. Static RAM rose by 514 bytes to 3,861 of 4,096. The reported stack figure fell from 144 to 112 bytes. Stock assets occupied 8,874 bytes and edited assets 8,899.

| Scene | Kit checksum | SHA-256 |
|---|---|---|
| Original sample with edited turn before fix | ff36 | `320729ac2acc71619573268ef300c9603bb597ca3d23bafb8a5166aaf688b8a6` |
| Stock after fix | a731 | `2dd69b1fa0aed5a27f92241140cf7fd58967bb8fda1b122358ceec883354f44a` |
| Edited turn after fix | 91b9 | `e930a4fc144d600217c1477b882c71ea972adfee06ab7630cf19facb42db8495` |
| Demand 8 | ca70 | `45dccbdb789f97b8b6ee1d800987ea4521408b303267d54e428b5c81a4e8f001` |
| Demand 9 | c854 | `bc61c2aa743c58c4285927efa245ffc6d0ef259c4b2b6fd5ee0e1aa520839949` |
| Demand 63 | 8708 | `845087f2cf8ea1292d515533296876f589514b97946c6a0c9264f3ec447cb424` |
| Demand 64 | 85b4 | `7cd129734fa4989c7279390dba02bae6ad59422ab363ac30b9d8f4b334fc2040` |
| Demand 65 | 8458 | `da3b2d907422bfa3e4c0ec4b7bff02bcd14b4382e53435182010115818cc27c1` |

## Regression checks

The [checklist](../../../milestones/sprites-control-checklist.md) contains 23, 10, 26, 11, 19, 21 and 13 reviewed controls for M139–145 respectively. All 123 rows have eight linked passes. This audit checked the earlier records and reran the affected paths. The [horizontal timeline](../animation-workspace/review.md) supersedes M144’s vertical rows. Use the [current animation guide](../../../guides/animation-workspace.md) for drag, replace and timing actions. Event markers remain editor data. The [user manual](../../../user-manual.md) and [sample instructions](../../../../romkit/examples/gopickuproom/README.md) link the playable exercise.

The focused editor run passed 27 top-level tests including the three new integration tests, history, preview subscriptions, selectors, animation playback, Import and Map. The [gameplay tests](../../../../romkit/examples/gopickuproom/game_test.go) covered movement after a finished one-shot, shared definitions, re-entry after collection, effects, collision and room clear.

Set `$visuals` to a fresh output directory for the workspace check. The first concurrent visual run captured Background after the Sprite click. The isolated rerun passed without changes to the baselines. Tiles, Sprite, Import and Original matched at both sizes. The disabled Import field differed by the allowed 34 caret pixels. Generated UI, frontend dependencies, headless packages, the full suite (42 packages with tests), vet and build passed.

```sh
go run ./internal/uigen -all -check
python3 -B .agents/skills/verify-frontend/scripts/deps.py
CGO_ENABLED=0 go test -count=1 ./internal/romkit ./internal/romkit/actor ./internal/vdp ./internal/frontend/interaction ./internal/smsengine/history
xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run '^Test(AnimatedPickupWorkflow|PickupRoom|Animation(Timeline|Playback|TimingRecovery|SeekLongHold)|SpritePartRemoval|WorkspacePreviewSubscriptions|ProjectTransactionRestoresReferencesAndPositions|RemapRemovedTiles|WorkspaceBuildFailure|EntityBrowser|HiddenPickup|IndexedMap|SpriteTilePicker|SpriteGroup|MapInspector|ImportSprite|SpriteHistory|RemoveFirstSet)'
go test -count=1 ./romkit/examples/gopickuproom ./romkit/examples -run '^Test(PickupRoom|ExampleAssetDeclarationsAreCurrent)'
xvfb-run -a go test ./...
go vet ./...
go build ./...
xvfb-run -a -s '-screen 0 1280x960x24' python3 -B .agents/skills/verify-frontend/scripts/workspace.py --out "$visuals"
```
