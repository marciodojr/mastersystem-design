# M123 — Tiles across workspaces

[Roadmap](../roadmaps/v1.19.0.md#123-end-to-end-review) · [Eight control reviews](tiles-control-checklist.md#m123) · [Release notes](../releases/v1.19.0.md)

The two journeys passed at 1160 × 820 and 848 × 620. Recordings use real desktop frames and scripted input under Linux Xvfb, from the working tree based on `702bf5e8`. A temporary Go overlay supplied input, fixed window sizes, recorded frames and read snapshots. The app handled the clicks, edits, history and file writes. The folder tests supplied the selected path to the workspace. They did not automate the OS picker. These results cover scripted usability checks. No new unprompted user session or reviewer approval is claimed.

Each run used separate saved folders, a private library and fresh history. Except for the build fixture, A and B started as [Pickup Room](../../romkit/examples/gopickuproom/smsengine.json) with 198 slots. Desktop clips are shared where one journey exercised several controls. The per-control reports identify the transaction and assertion.

## Compare player poses

[Previous pose](../reviews/tiles/123-previous/review.md) · [Next pose](../reviews/tiles/123-next/review.md) · [Group selection](../reviews/tiles/118-groups-named-group/review.md)

Import Review · Player and select Idle. Previous wraps to Step R. Next returns to Idle and cycles through Step L, Stride and Step R. Reversing twice and advancing twice ends on Idle. The arrows select the same rectangles as clicking thumbnails. They follow the current filter and size, skip Whole set and disappear without another eligible frame. [Navigation tests](../../internal/smsengine/gui/editor/tiles/group_browser_test.go) cover wrapping across rows, filtering, size mismatches and the editor revision. In the additional drawing runs the two marks landed at (72, 0) and (24, 0). Undo removed each stroke and kept its pose selected.

The 12 × 4 sheet contains four 24 × 32 pixel frames. The preview keeps their common bottom center at (12, 32) in frame coordinates. The actual lowest nonzero row is 26 for Idle and Stride and 27 for the two steps, counting from zero. This one-pixel variation belongs to the drawing. The viewer does not shift the artwork to compensate.

These are **zero-based slots in the imported fixture before painting**, read across each row from top to bottom. Resolve the cell IDs again after editing or importing elsewhere. H means horizontal reflection.

| Group | Sheet x in tiles | Top | Second | Third | Bottom |
|---|---:|---|---|---|---|
| Idle | 0 | 198 199 200 | 204 205 206 | 210 211 212 | 216 217 218 |
| Step L | 3 | 201 202 203 | 207 208 209 | 213 214 215 | 219 220 221 |
| Stride | 6 | 198 199 200 | 204 205 206 | 210 211 212 | 222 223 216H |
| Step R | 9 | 201 202 203 | 207 208 209 | 213 214 215 | 224 225 226 |

None of the four groups has a corresponding sprite ID. Import left the actor definitions intact. [Sprite parts](../../internal/romkit/actor/library.go) can reference slots using offsets (8 × column, 8 × row) with the sprite origin at (12, 32). A part cannot carry a sheet flip, so Stride needs a resolved reflected pattern. Both artwork banks point to palette asset 3 here, while the game's sprite bank points to asset 2. Check index zero transparency and the sprite palette before reuse. [Animation frames](../../internal/romkit/actor/animation.go) take a sprite ID and duration in ticks. An artist still needs to create those sprites and assign timing. Browsing groups creates neither.

## Build and render

[Pattern review](../reviews/tiles/123-patterns/review.md) · [Save summary](../reviews/tiles/118-save-pattern-summary/review.md) · [Build regression](../../internal/romkit/rombuild/orientation_integration_test.go)

Run `go test -count=1 ./internal/romkit/rombuild -run '^Test(SheetPattern|Orientation)ROM$'`. The new test builds a six-cell sheet with five source slots. The room repeats blank, asymmetric original, duplicate, horizontal reflection and quarter turn. The unused fourth nonblank slot remains on the sheet.

| Observation | Result |
|---|---|
| Private export | Retained blank and original plus one generated rotation. Three patterns, 96 bytes. |
| Name table | All 768 words checked against the repeating sequence 0, 1, 1, 513, 2 with a row offset. The reflected cell uses bit 9. |
| Source and playback | Both ROMs matched byte for byte. The saved manifest stayed identical. Independent coordinate calculations checked all 49,152 pixels. |

[Export](../../internal/romkit/rombuild/sheet_export.go) preserves the fixed prefix through the last pinned slot. The reduction applies to eligible sheet-only data with known room use. [Boundary tests](../../internal/romkit/rombuild/sheet_export_test.go) cover unplaced edits and pinned sprite references.

An independent run used the validation skill's [checker](../../.agents/skills/validate-rom/scripts/check.py) on the temporary 32 KiB test ROM, SHA-256 `1984d025b3e8d11673f751882e9799fa48754aa0d39e7f1aadb5537c0e6729cd`, kit checksum `b860`. Genesis Plus GX v1.7.4 20221128, NTSC Master System II, BIOS and overscan disabled, produced the expected pixels before and after reset at frames 100 and 200. This is evidence for that fixture only. No ROM is included.

## Import and place

[Apply sheet](../reviews/tiles/123-apply/review.md) · [Apply placement](../reviews/tiles/123-place/review.md) · [Original Apply checks](../reviews/tiles/119-apply/review.md)

1. Generate the [orientation source](../../internal/romkit/tilemap/testdata/orientations.txt) with `SMS_TILESET_FIXTURE="$out" go test -count=1 ./internal/romkit/rombuild -run '^TestOrientationROM$'` in a disposable output directory. Copy only orientations.png into A as Study.png.
2. Use native dimensions. Change (0, 0) from index 2 to 4. Resolve the transforms before comparing the 4 × 3 sheet. All 767 other pixels matched the uncorrected conversion.
3. Choose Base at (5, 10) and Apply. Only the 12 destination cells changed. In row order their saved IDs were 199, 203, 204, 205 / 206, 207, 208, 209 / 200, 210, 201, 202. Each matched the corresponding sheet transform and palette. The previous 198 patterns and project palettes stayed intact.
4. Inspect Map and return to Tiles. One Undo removed the set and restored the previous room. Redo restored both. The [fresh review](../../internal/smsengine/gui/editor/import.go), committed and reopened graphics and room matched, including all 210 slots. [Tests](../../internal/smsengine/gui/editor/import_test.go) also exercise source changes, cancellation and invalid destinations.

## Generate and reuse

[Confirm publication](../reviews/tiles/123-publish/review.md) · [Import into B](../reviews/tiles/123-copy/review.md) · [Create](../reviews/tiles/121-generator-create/review.md)

Stamp the initial and third candidates side by side. Create a 2 × 1 set. Undo returns both stamps to the draft. Redo restores the sheet. Painting changes only the first index from 2 to 1. Cancel publication once, then confirm Atlas in the empty library. A saves the sheet as stored artwork. B imports the two patterns as local slots. Resolving each representation yielded the same 128 indices, two bank assignments and both 16-entry color arrays as the published asset. Both game palette slots and the existing room stayed unchanged. The B import undid and redid locally. A later stroke in B left the library and A intact.

## Save, switch and discard

[Save and project switch](../reviews/tiles/123-save/review.md) · [Original Save checks](../reviews/tiles/114-save/review.md)

The harness denied directory writes for A. Save failed without changing the manifest or clearing dirty state. Restoring permissions and retrying succeeded. Undo marked the project dirty, Redo restored clean, and neither rewrote the saved bytes. Reopening restored the saved graphics, room and palette catalog. Each run branched after Undo and checked that the obsolete Redo disappeared.

After another edit, cancelling replacement kept A dirty. Confirming replacement opened B. Cancelling close kept B editable. Confirming discarded its last stroke. Separate app launches reopened both folders after discard. A matched the saved snapshot. B matched its original state except in the Atlas journey, where it matched the deliberately saved local import.

## Inventory and checks

The [checklist](tiles-control-checklist.md) has 298 rows and seven evidence cells per row. Each row resolves to a distinct review. Three supplemental records bring the total to 301. [Room](../reviews/tiles/118-room/review.md) and [Room cell](../reviews/tiles/118-room-cell/review.md) explain the retired scene preview. [Centered Map preview](../reviews/tiles/120-map-centered-preview/review.md) supersedes the earlier top-left pointer convention. The [original group trace](../reviews/tiles/114-tiles-tab/review.md#group-and-export-paths) now directs readers to Map and Import. Earlier Set backdrop and outline recordings document retired workflows.

- Rendered 606 Mermaid diagrams in headless Chrome. Compared 2,049 package arrows, 73 distinct edges after normalizing package names, with `go list`. Checked the current journey sequences against the handlers, tests and captured state. Historical recordings describe their original revisions.
- Checked local file links and Markdown anchors. All eight new reports passed the review checker with `--ready`. No open suggestion, accepted deferral without a follow-up or blocking finding remains.
- Ran uncached `go test -count=1 ./...` under Xvfb, ten display-free packages with CGO disabled, `go vet ./...`, both command builds, generated UI check and frontend dependency check. All passed.
- The workspace probe matched the saved Tiles, Sprite, Import and Original references at both sizes. The compact disabled view differed only in a 2 × 17 caret rectangle. Revisited Palettes, Sprites, Entities, Sound, Map, Emulator and Log in the Player run. These were navigation smoke checks. See the [frontend catalog](../frontend-catalog.md) for both new pose references.
