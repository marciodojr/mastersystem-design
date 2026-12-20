# M116 · Shift+click Fill

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Draw a one-pixel frame across a mirrored seam. Verify the outline also follows a hole, then compare with an outline made from a whole-tile selection. Save only the frame and discard a later deletion.

## Starting point

- Revision `72b07add` with the local pixel-only Wand changes. Linux Xvfb, X11 EGL, private home and library. Copy gotiles to A and gopickuproom to A/B. Use the same 3 × 1 fixture as the [Wand review](../116-editor-wand/review.md). Repeat tile 1 in slot 0, flipping only the middle occurrence horizontally. Set all 64 pixels to blue (4) except indices 29, 30, 31 and 36 in row-major order, which are red (2).
- Start clean with Pencil, primary ink 1, no selection and empty history. Zoom five steps over the center. Coordinates are zero-based.

## Control

**Tiles → Editor → Shift+click Fill** uses the bucket between Pick color and Select pixels. The command is `tile.editor.fill`. A selection is required. Compare with plain Enter or G for solid fill.

## Expected behavior

Shift-click paints only selected pixels with an unselected neighbor above, below, left or right. Leave holes, diagonals and interior alone. A tile seam adds no border. Each changed fill makes one edit. Repeating the same outline should add none. Undo and Redo keep the selection. Replacing a solid fill after Undo must remove its redo branch. Preserve the source pattern, third occurrence, palettes, groups and project B.

## Validation method

For F01, repeat the same selection setup at 1160 × 820 (S03) and 848 × 620 (S04) with the local Shift hint change. Keep the pointer over the bucket. Press and release Shift without clicking. Expect the count to switch to the one-pixel outline hint and back with no edit. Then Shift-click, undo and verify disk contents remain unchanged.

Capture paced X11 frames with measured pointer rings and adjacent manifest snapshots. Compare the complete saved JSON against independently computed pixel coordinates, including the mirrored storage order. Check cancellation, repeated activation, pause, history, save and reopen.

- S01 at 1160 × 820 selects x=1…14 and y=0…7, then Ctrl-removes x=7…8 and y=3…4. Expect 40 outer pixels plus eight hole neighbors. Deny Save and retry. Discard on close.
- S02 at 848 × 620 selects two whole tiles. Expect 44 border pixels around one 16 × 8 rectangle. Discard when replacing A with B.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 surrounded the hole without coloring its four pixels. S02 put one frame around both tiles. See R02 for the hint. |
| Undo | Pass | One Undo removed both identical applications. The original selection remained visible. |
| Redo | Pass | Redo restored white. After a solid fill was undone, the new yellow outline replaced the solid redo branch. |
| Save | Pass | S01 showed permission denied and retained the draft. Retry saved frame 30. S02 saved at frame 26. |
| Discard changes | Pass | Cancel kept the deleted draft. Discard on close and replacement both restored the saved frame on reopen. |
| Runtime calls | Pass | Visible branch outcomes agree with the source trace and focused checks. |
| Package imports | Pass | Verified direct edges with go list. Rendered both diagrams using Mermaid 11.12. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The bucket was disabled without a selection. Selection enabled it. Shift-click immediately painted a white frame, while the blue interior remained visible. |
| Repeated work | Repeating the outline and pausing left the same pixels. The command still scans the selection but skips the commit for identical indices. No timing benchmark was run. |
| Undo unit | The frame undoes as one change. [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) checks shared search and artwork history in both orders separately. |
| Repeated activation | Two consecutive Shift-clicks needed just one Undo. Enter in S01 and G in S02 painted the full region after releasing Shift. |
| Cancellation and focus | Escape during the first drag left no mask. The command checks text focus. The desktop scenarios exercise modal focus, not a separate keyboard focus-loss recording. |

## Scenarios

### S01 — Outline a hole across a seam at 1160 × 820

**Steps** Hover and Shift-click the disabled bucket. Press M. Drag from (1,0) to (14,7), cancel with Escape and retry. Hold Ctrl and drag from (7,3) to (8,4). Hover Fill. Shift-click twice and pause. Undo, redo, undo. Press Enter to compare solid fill and undo. Choose yellow (5), Shift-click Fill and attempt Redo. Undo and redo the outline. Deny directory writes for Save, restore permission and retry with Ctrl+S. Delete, close, cancel and press M. Close again, discard and reopen A.

![Outline around a central hole across a mirrored tile, history, save retry and close](S01.gif)

**Result** Pass. The 108 selected pixels produced 40 yellow outer pixels and eight yellow neighbors of the hole. The four excluded positions and diagonal corners stayed unchanged. Enter filled all 108 positions before Undo. The denied save left A intact. Reopening showed the yellow outline.

### S02 — One border around two tiles at 848 × 620

**Steps** Repeat the empty attempt. Press Shift+M and drag between the same endpoints. Cancel and retry. Leave both tiles fully selected. Repeat the white outline twice and the history sequence, using G for solid fill. Replace it with the yellow outline. Save, delete, open B and cancel. Press M and retry opening B. Confirm discard, press M in B and reopen A.

![Two tiles share one outline, then project replacement discards a later deletion](S02.gif)

**Result** Pass. The yellow frame covered 44 pixels. No internal seam appeared. G filled both complete tiles before Undo. Pickup Room accepted M after project replacement. Reopening A restored the saved outline.

### S03 — Stationary hover over a pixel selection at 1160 × 820

**Steps** Recreate the S01 region with its central hole. Hover Fill. Hold Shift, release and press it again without moving the pointer. Click, release Shift, then undo.

![The 108-pixel hint switches to the outline description, then the frame surrounds the hole](S03.gif)

**Result** Pass. The hint changed from 108 pixels to “Outline · 1 px inside selection and holes” and back. The edit took one click and one Undo. All 16 disk snapshots matched the baseline.

### S04 — Stationary hover over two tiles at 848 × 620

**Steps** Recreate the S02 two-tile selection. Repeat the modifier sequence, Shift-click and undo.

![The compact two-tile hint changes on Shift and returns on release](S04.gif)

**Result** Pass. The compact hint fit without clipping. The two-tile count returned on release. The outline crossed the seam and Undo restored the original pixels. All 13 disk snapshots matched the baseline.

**Supporting checks**

For S01 and S02, all 77 manifest snapshots matched either the starting bytes before Save or the successful save thereafter. For each saved JSON comparison, start with the original, assign private IDs 2 and 3 to the first two occurrences and set the next ID to 4. Write index 5 only at the rectangle perimeter and, for S01, at x=6 or 9 on rows 3–4 and x=7 or 8 on rows 2 and 5. Reverse local x in the middle tile. Both complete files matched this expectation. B stayed byte-identical.

The focused tests passed in `internal/edit`, `internal/smsengine/gui/editor/tiles` and `internal/smsengine/gui/editor` under Xvfb. [TestSelectionShapeAndEdge](../../../../internal/edit/selection_test.go) checks edge adjacency. [TestFillActionPreservesSelection](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) checks command availability and restoration. [TestDisconnectedFill](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) compares both selection units across four activation routes. [TestMixedSheetBrushAndFill](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) covers palette conflicts on Fill.

## Code and packages

Static trace verified against the source and behavior tests. The GIFs show UI outcomes. No runtime profiler was attached.

1. The [bucket definition](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) shares the [toolbar hint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) and [command gate](../../../../internal/smsengine/gui/editor/tiles/commands.go) with ordinary Fill. A focused text field, active gesture, missing selection or modal prevents the fill.
2. [applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) reads Shift and captures the source. [SelectionEdge](../../../../internal/edit/selection.go) checks the four immediate pixel neighbors with a caller-supplied membership predicate. The caller also checks the target itself, so no color lands inside a hole. A selected tile contributes its pixels to the same predicate.
3. [resolveInk and finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) check the target palettes and send changed pixels to [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). A conflict reloads the sheet. No changed index means no commit. The workspace observes the revision and owns [history](../../../../internal/smsengine/gui/editor/history.go), [save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    actor A as Artist
    participant W as Workspace
    participant T as Tiles
    participant E as edit
    participant R as ROMKit
    A->>T: Shift-click Fill
    alt No selection or input blocked
        T-->>A: No edit
    else Selection ready
        T->>T: Capture displayed pixels and mask
        loop Each candidate
            T->>E: SelectionEdge with membership predicate
            E-->>T: Any direct neighbor outside
            opt Selected boundary pixel
                T->>T: Resolve ink in target palette
            end
        end
        alt Ink unavailable
            T-->>A: Abort immediately and restore sheet
        else Identical pixels
            T-->>A: Keep selection without history
        else Changed
            T->>R: PaintSheet
            R-->>T: Updated project
            W->>T: Observe revision and capture checkpoint
            A->>W: Undo then Redo
            W->>T: Restore checkpoint
            A->>W: Save
            alt Write denied
                W-->>A: Retain draft for retry
            else Saved
                A->>W: Delete then close or replace
                W-->>A: Cancel or discard later deletion
            end
        end
    end
```

Selected direct imports verified with `go list`. The callback from SelectionEdge to the membership predicate does not add an import from edit to Tiles.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> E[internal/edit]
    T --> R[romkit/tile]
    H --> E
    H --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a regression test for an outline with a 2 × 2 hole straddling a mirrored seam. | editor/tiles | Implemented | [TestOutlineAroundHoleAcrossMirroredSeam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) checks the full 24 × 8 drawing, all 48 painted pixels, one revision after a repeat and the retained selection on Undo. Passed. |
| R02 | Workflow | While Shift is held, show “Outline · 1 px inside selection and holes” in the bucket hint. Restore the ordinary count on release. | Tiles toolbar | Implemented | [toolbarHint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) uses the [outline label](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) only for an active selection with Shift. [TestFillToolbarHint](../../../../internal/smsengine/gui/editor/tiles/layout_test.go), S03 and S04 passed. |

## File review

Please check the revised hint in S03 and S04.

**Reviewer notes**

**Feedback log**

F01 · Chat, R01 and R02 · “implement the suggestions” · Both implemented and verified in the linked tests and S03–S04.
