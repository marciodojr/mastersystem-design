# M118 · [Independent drawing](../../../milestones/115-independent-drawing.md)

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Edit the middle of three visually related tiles. Check two current placements of that position and an older reference to the shared pattern. Follow the same artwork through Save and discard.

## Starting point

Revision feb2d48f with local changes through Sheet. Linux Xvfb with EGL_PLATFORM=x11, private settings, library and disposable gopickuproom A with gotiles B inside it. Start clean with empty history, Pencil index 1 and no selection. Replace the active layout with a 3 × 2 fixture. ID 199 supplies five occurrences. The bottom middle named Center is a horizontal flip of an identical pattern, ID 200, representing the state after placement. Base map row 11 contains ID 199 at column 12 and ID 200 at columns 15 and 18, with different transforms. These are seeded references. Check the actual placement path independently with SheetStamp tests.

## Control

Tiles → Editor → Sheet → Pencil on the flipped Center occurrence. Inspect Map before and after. This is a drawing rule shared by the tools.

## Expected behavior

Displayed pixel (11, 11) in tile (1, 1) should change only there on release. The horizontal flip maps it to stored offset 28 of ID 200. Both current placements should follow their own orientation. ID 199 and the older map reference must stay unchanged. Keep every map entry, group, palette, slot count and ID. One Undo and Redo should reverse and restore the edit.

## Validation method

S01 at 1160 × 820 tests Save failure and retry and Close. S02 at 848 × 620 tests Open. Capture paced X11 frames with pointer rings. Compare the saved object and intermediate bytes. Branch after Undo, cancel discard, discard and reopen. Check history and actual placement behavior with focused tests.

S03 repeats the compact map check with all references in the initial viewport, row 5 at columns 2, 4 and 6. Check Map before, after, on Undo and Redo, then inspect the Save log.

S04 moves the S03 references to row 1, columns 2, 4 and 6 because tree scenery covered the current placements in S03.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S04 show both linked placements changing while the old reference stays fixed. No shared-pattern prompt appeared. |
| Undo | Pass | One Undo cleared the edit. In S04 the tested map strip matched its original pixels exactly. |
| Redo | Pass | Redo restored only the two linked marks. In S01 and S02 painting an adjacent point after Undo replaced the redo branch. |
| Save | Pass | S01 denied the first write and succeeded on retry. All four saved projects preserved the map data. See the actor serialization note below. |
| Discard changes | Pass | Cancelling Close or Open retained the branch and accepted M. Discard and reopen restored the saved Center pixel. |
| Runtime calls | Pass | Checked drawing, change subscriptions, real group stamps and reuse with focused tests. The sequence below follows the source. |
| Package imports | Pass | Checked the direct edges with go list for editor, editor/tiles, editor/maps and romkit/tilemap. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The held mark appeared in Tiles. Release reported pixel (11, 11) in tile (1, 1). S01 and S04 show Map reflecting the edit on the next visit. |
| Repeated work | TestWorkspacePreviewSubscriptions verifies one notification for a changed slot and no extra invalidation on tab switches. TestSheetStroke checks retracing. |
| Undo unit | S04 switched tabs between edits and history operations. One Undo restored both placements. TestSheetSearchAndPaintShareHistory checks both focus orders. |
| Repeated activation | TestGroupPlacementsFollowPosition and the temporary probe check that placing the same source twice reuses its reference. The Pencil has no separate confirmation. S01 checks retry after Save failed. |
| Cancellation and focus | TestPencilGestureSwitchAndModal covers unfinished marks. S01 and S02 check editor input after cancelling discard and after reopening. |

## Scenarios

### S01 — Compare three map references and close at 1160 × 820

**Steps** Open Map and inspect the three green squares in row 11. Return to Tiles, zoom, press and hold Pencil on Center, then release. Recheck Map. Undo and redo in Tiles. Deny writes, save, restore permissions and retry. Undo, paint (12, 11) and try Redo. Close, cancel and press M. Close again, discard and reopen A. Inspect Map and Tiles.

![Older reference on the left and two current placements before and after the edit](S01.gif)

**Result** Pass. The left square kept its original pixels. The center and right each gained one white pixel in opposite orientations. The denied write retained Unsaved. The saved result survived discarding the adjacent mark and reopening.

### S02 — Check replacement and reopening at 848 × 620

**Steps** Repeat the edit and history sequence. Save normally. Branch after Undo, open B, cancel and press M. Repeat Open, discard, verify input in B and reopen A.

![Compact drawing, project replacement and saved sheet](S02.gif)

**Result** Partial. The drawing, saved object, branch and replacement checks passed. The compact Map viewport excluded the three references at row 11. S04 supplies the visual check.

### S03 — Inspect the reuse log at 848 × 620

**Steps** Inspect row 5 before and after editing Center. Return to Map after Undo and again after Redo. Save and open Log.

![Tree scenery covering the test positions and the saved artwork log](S03.gif)

**Result** Partial. Scenery obscured the two current placements. Log reported six cells, two unique patterns, four reused and zero flipped matches. S04 moves the comparison to a clear row.

### S04 — Compare the visible map row through history at 848 × 620

**Steps** Repeat S03 using row 1. Compare the green cells at columns 2, 4 and 6 in frames 3, 10, 14 and 18. Save and open Log.

![Visible older and current references through Undo and Redo](S04.gif)

**Result** Pass. The old reference stayed fixed. At 4×, the only differences were two 4 × 4 blocks, one per current placement. Undo restored the complete strip. Redo restored exactly those two blocks. The usage report matched S03.

## Code and packages

[SheetStamp](../../../../internal/romkit/tilemap/stamp.go) uses [PlacementDraft](../../../../internal/romkit/tile/sheet_storage.go) to isolate a shared position when placing a group. The [map cell](../../../../internal/romkit/tilemap/tilemap.go) persists a tile ID and transform. An older cell with just the original shared ID cannot identify the intended occurrence.

The [Pencil](../../../../internal/smsengine/gui/editor/tiles/pixels.go) edits oriented pixels. [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) passes them to [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). [EditSheet](../../../../internal/romkit/tile/sheet_edit.go) reverses the display transform. Center already has an independent ID, so this edit updates that slot in place. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) subscribes [Map](../../../../internal/smsengine/gui/editor/maps/tiles.go) to tile changes. The diagrams distinguish callbacks from imports.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant P as Tile project
    participant M as Map
    opt Placement setup exercised separately by tests
        M->>P: SheetStamp requests PlacementDraft
        P-->>M: Independent slot for Center
    end
    W->>T: Pencil at displayed 11,11
    alt Cancel gesture
        T->>T: Restore scratch pixels
    else Release
        T->>P: PaintSheet and EditSheet
        alt Invalid edit
            P-->>T: Error
            T->>T: Reload previous artwork
        else Valid
            P-->>T: Updated ID 200, stored offset 28
            T-->>W: Commit one edit
            T-->>M: Notify subscribed Map editor
            M->>M: Redraw affected room
            W->>T: Restore Undo or Redo snapshot
            T-->>M: Notify on restoration
            W->>W: Save or retain dirty state for retry
            W->>P: SheetUsage after successful Save
            W->>W: Discard later branch on Close or Open
        end
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> M[editor/maps]
    W --> A[romkit/projectassets]
    T --> A
    M --> A
    T --> P[romkit/tile]
    M --> P
    M --> L[romkit/tilemap]
    L --> P
```

### Supporting checks

- Compared the map strips in the original captures. S01 frames 10 and 25 and S04 frames 10 and 18 differ from their baselines at the same two logical pixels. S04 frame 14 had zero differences.
- Compared all 104 captured manifests against initial or saved bytes. The only changed artwork value was ID 200 offset 28, from 4 to 1. All 200 slots, IDs, transforms, palettes, groups and map layers were preserved. Save also wrote explicit zero x and y values for omitted sprite-part and hitbox coordinates. Accounting for those defaults made the complete objects match. B and the private libraries were untouched.
- A temporary Go probe placed the same flipped position twice through SheetStamp, edited it and painted it back. The unique count went from one to two and back to one. The original slot and neighbors stayed intact. Restoring the ink preserved the post-placement catalog.
- Focused [placement](../../../../internal/romkit/tilemap/stamp_test.go), [orientation](../../../../internal/romkit/tile/sheet_edit_test.go), [sheet history](../../../../internal/smsengine/gui/editor/sheet_test.go), [Map notifications](../../../../internal/smsengine/gui/editor/tile_changes_test.go) and [export](../../../../internal/romkit/rombuild/sheet_export_test.go) tests passed. No ROM or hardware playback was needed for this editor check.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Add a troubleshooting note beside group placement in the user manual. If an older map cell still shows the original art, place the intended group there again to link future edits. | Tiles and Map documentation | Implemented | The [user manual](../../../user-manual.md) explains how to replace the old placement. The placement test replaced one of two identical cells and verified that the untouched cell kept its original reference. |
| R02 | Code | Extend TestGroupPlacementsFollowPosition to paint the source back to its original ink and assert reuse returns without changing the placement IDs. | romkit/tilemap | Implemented | [TestGroupPlacementsFollowPosition](../../../../internal/romkit/tilemap/stamp_test.go) passed. Unique patterns went from one to two and back to one. Both transformed placements followed the middle tile throughout and the post-placement catalog stayed unchanged. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Added troubleshooting guidance and extended the permanent placement regression. The focused case and the ROMKit, tilemap and tile package tests passed. S01 and S04 remain applicable because editor behavior did not change.
