# M141 · Building and correcting a pose

[Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors) · [26 control reviews](../../../milestones/sprites-control-checklist.md#m141) · [Workspace instructions](../../../guides/smsengine-workspace.md#create-sprites-and-entities)

Use a named group for a pose and a single pattern for a correction. A group preserves the arrangement, transparent gaps and project references in one undoable change. A later edit to the group rectangle cannot reorganize a placed pose. Editing shared tile pixels still changes every reference. Each occupied cell still costs a part, so check the total and peak before placing.

## Artist comparison

The artist described group creation as “much faster enjoyable” and expected a second click to do nothing. They wanted to reorganize one or several tiles as in Tiles. The follow-up clarified the boundary.

> After a successful canvas stamp or Create from group. Select the placed parts and clear the stamp.

The earlier repeated-placement recordings predate this decision. Both paths now switch from Fit to Edit, clear the active group and select the newly added parts. An invalid attempt keeps the group ready. Selecting a thumbnail starts placement again. See [Create S05–S06](../141-create-from-group/review.md) and [Stamp S13–S14](../141-stamp-group/review.md).

The artist asked whether preview colors were in Sprite details. When asked to predict a named preview they prioritized parity with play.

> I want to se the same colors showed when playing the game. Sprite editor should be close to what we will se in map workspace and in game.

The toolbar now says **Game · Map 1** by default. Its hint gives the assigned palette. A named comparison says **Preview** and lasts only during this visit to Sprites. The read-only strip in **Sprite details** explains the individual inks. Earlier recordings with a persistent override document the prior behavior.

These are conversation observations and design decisions. The desktop trials below were scripted. There was no timed artist comparison, independent prediction of every ink or unaided trial of the revised interface.

## Reproduce the checks

Use the editor at `5dcc9e96` for the baseline. Later runs include the M141 changes. Build with `go build -o "$tmp/smsengine" ./cmd/smsengine`. Use a private HOME, library directory and Linux Xvfb display at 1280 × 960 with EGL on X11. Start two disposable copies of [Pickup Room](../../../../romkit/examples/gopickuproom/smsengine.json) named A and A/B. Name the latter Second Room. Keep generated build output outside the repository. Open A with `smsengine project open --library-dir "$tmp/library" "$tmp/A"` and select Sprites. Start clean with empty history. Repeat at 848 × 620 and 1160 × 820. The GIFs are paced captures of actual windows with a pointer ring. They show sampled states and do not measure latency.

- Extend A's default sheet with group IDs 15 through 40 at column twice the ID modulo 32, row 24, one cell each. Name them Pickup plus ID, except Spark at 40. Add sets 2 through 10 with one blank slot each. Name the first Quiet and the others Sheet plus ID.
- Add Ember as set 11 with a 2 × 2 sheet. Give each cell its own project slot and use palette 1. In row-major order, 207 cycles inks 0–15 four times, 208 and 209 are empty, 210 is an L in ink 3 along column 1 and row 6 up to column 5. Mark the full rectangle Spark, Pose only. This makes 211 slots, two different Spark choices and a partial final row. The grid starts seven across with two or four complete rows.
- For the bank check append blanks through 255, then a tile beginning with inks 15 down to 9 and zeros elsewhere, then a copy of tile 1. For the empty case open a blank folder instead. Add named palettes 3 through 12 with value (ID + 3 × ink) modulo 64. Name the last Twilight. For the color trials copy 207's pixels to tile 1 in A before opening.
- Follow each report's process. The tile runs share a session from Pattern grid through Tiles · tile set, Tiles and the enlarged preview. The group runs use the final Spark in Ember. The palette runs select Gold coin. A click pair uses a short pause between presses. Compare the A and B manifests after navigation and before writes.

## Edit and recovery boundaries

| Route | Confirmed change and checks |
|---|---|
| [Group browsing](../141-find-group/review.md) | Search and grid changes leave project history untouched. A miss can retain a chosen stamp. Clearing a query reveals it. A set change clears a foreign stamp. Esc first belongs to a focused field, then to the stamp even over the overview. |
| [Create](../141-create-from-group/review.md) | One new sprite, ID sprite-1 and name Spark. Ordered pairs are 207 at (0, −8) and 210 at (8, 0). The empty bottom-left anchor produces no placeholder. Undo removes the whole asset. Redo restores its ID and parts. |
| [Stamp](../141-stamp-group/review.md) | S02–S03 exercise the earlier repeated placement and a single move. S05–S06 use the saved six-part result. A new move followed by Undo and placement of tile 1 invalidates Redo. Cancel keeps the branch. Discard via close at minimum size and project replacement at full size leaves both files unchanged. Restart and search for Spark. |
| [Selection](../141-stamp-group/review.md) | S07–S12 show single use, marquee, modifier toggle, Escape and move history. The toolbar initially lacked its icon. S13–S14 repeat with the shared Tiles icon. Create, rearm and stamp, then move the first pair left and only its upper tile right. Both saves contain 207 at (0, −8), 210 at (0, 0), 207 at (16, −8) and 210 at (24, 0), in that order. Removing write permission on A blocked the first save. Both files stayed unchanged. Restoring write access allowed retry. |
| [Pattern grid](../141-pattern-grid/review.md) | Both creation and placement reject unique slot 256. Matching slot 257 stays 257 on disk and resolves to the matching low pattern for export. |
| [One-tile repair](../141-tile-number-and-enlarged-preview/review.md) | Before direct replacement, S01–S02 placed 210 beside the original, deleted the original and dragged 210 into position. The last two actions undo separately. Both saved player-marker records contain only 210 at (0, 0). This preserves the sprite ID. Adding first protects the one-part minimum. Layer order can change. |
| [Preview](../141-named-preview-palette/review.md) | The selector and strip never assign colors or add a history step. Only a confirmed Palettes assignment is undoable. The palette isolation test saves and checks the actual slot IDs. |

These are shared lifecycle checks. The recordings for individual navigation buttons isolate pointer and view effects. They do not each repeat a failed write or close. The [M140 recovery procedure](../140-delete-sprite/lifecycle.md) covers the same project writer and both discard dialogs.

## Painting occupied cells

Follow-up to `98cf4307`. The artist requested direct replacement and approved preserving partial overlaps after comparing the two parts of Blue gem. This supersedes the overlap rejection in earlier recordings. The existing canvas, pickers and Snap button keep their layout.

- Choose a thumbnail, then click to paint. Drag an occupied part to move it or use Select parts for selection. With Snap enabled, placement uses the 8 × 8 grid. With Snap disabled, placement uses the pointer pixel. The same rule applies to both sources. Only matching top-left coordinates replace a part. A different offset allows overlapping artwork. Blank group cells are skipped.
- [Tile S03–S10](../141-tile-number-and-enlarged-preview/review.md) and [group S15–S18](../141-stamp-group/review.md) cover both sizes. With Snap off, both saved Blue gem projects kept slot 188 at (0, 0) and replaced the sparkle at (6, −4) with slot 1. A group can replace an existing part and append another in a single undoable edit. The resulting selection includes both, even when separated in the part list. A matching stamp with unchanged artwork finishes placement without adding a history step.
- [Placement tests](../../../../internal/romkit/actor/stamp_test.go) check gaps, stacks, negative coordinates and the final 64-part limit. [TestSpriteOverwrite](../../../../internal/smsengine/gui/editor/sprite_source_test.go) exercises the real picker and canvas, cancellation, the gem and sparkle, Undo, Redo and save/reopen.

## Color comparison

| Surface | Initial | Twilight in Sprites | Primary confirmed for slot 1 |
|---|---|---|---|
| Sprites canvas, cards, pickers and strip | Alternate | Twilight for this visit | Primary on return |
| Animations and Map Sprite preview | Alternate | Alternate | Primary |
| Tiles → Sprite for the default set | Alternate | Alternate | Alternate via the tile set |

Compare [the strip](../141-palette-strip/review.md), [named palette](../141-named-preview-palette/review.md) and [Map 1](../141-map-1-option/review.md). Sampling the original captures found the 15 colored inks of tile 1 in Sprites, the animation card and the sheet. Map needs **Visibility → Sprite preview**. Priority scenery covers the static coin at column 6, row 8. Use the animated coin at column 13, row 10. Its initial frame is Gold coin. The [raster check](../../../../internal/smsengine/gui/editor/sprite_source_test.go) compares transparent ink 0 and the other 15 inks against slot 1 there. The preview describes palette choice. Sprite priority, masking and scanline limits can affect visible pixels during play. M146 covers playing the finished pickup.

## Verification

- [Editor dispatch](../../../../internal/smsengine/gui/editor/actors.go) routes menus before the board. [Source](../../../../internal/smsengine/gui/editor/sprites/groups.go) handles filtering and the two picker states. [Selection](../../../../internal/smsengine/gui/editor/sprites/selection.go) records the current subset as a 64-bit mask. It is included in [history](../../../../internal/smsengine/gui/editor/history.go) for restore and excluded from the manifest.
- [Group and movement tests](../../../../internal/romkit/actor/stamp_test.go) check display orientation, empty cells, unsupported artwork, overlap, capacity, legacy offsets and indices 0 and 63. [Editor checks](../../../../internal/smsengine/gui/editor/sprite_source_test.go) cover a rejected stamp followed by retry, a second click, box and toggle, Escape, outside release, atomic moves, deletion, group removal and the last-part guard. [Workspace tests](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) cover search, saved references and reopen. [Palette tests](../../../../internal/smsengine/gui/editor/palettes_test.go) cover assignment, automatic reset, explicit reset and project isolation.
- Run `go run ./internal/uigen -all -check`, `go vet ./...`, `go build ./...` and `EGL_PLATFORM=x11 xvfb-run -a go test ./...`. Inspect direct imports with `go list -f '{{.Name}} {{.Imports}}' ./internal/smsengine/gui/editor/... ./internal/smsengine/history ./internal/romkit/actor`. The graphs show relevant direct edges only. Editor packages own presentation, ROMKit owns placement and encoding, and the CLI stays display-free.

The final Linux run passed the build, vet, generated UI check and all 42 packages with tests. The display-free checks and the temporary Pickup Room CLI ROM build passed. The initial 26 reviews contained 110 paced recordings including earlier problems and repeat runs. The report checker validated the scenario files and suggestion dispositions. All 52 Mermaid diagrams rendered. For a narrow inspector, expand **Sprite details** to read the count. The collapsed compact heading prioritizes Colors.
