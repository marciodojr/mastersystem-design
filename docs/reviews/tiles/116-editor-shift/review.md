# M116 · Shift pixels right with wrap (`shift`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Move a stripe right one pixel and wrap the last column to the left. Compare the entire sheet, a rectangle spanning two cells and one whole tile. Save a single local shift and discard another.

## Starting point

Revision `79a99beb` with local selection, flip and rotation changes. Use the [three-gem Editor setup](../116-editor-select-tiles/review.md) on Linux Xvfb with X11 EGL. Start saved with Pencil, empty history and no selection. Zoom five steps. Each run has a private library and disposable copies of gotiles A and nested gopickuproom B. The middle occurrence is horizontally mirrored.

## Control

Tiles → Editor → Shift pixels right with wrap (`tile.editor.shift`), the right arrow beside Rotate right. Click in Editor outside a gesture or dialog. No default shortcut.

## Expected behavior

For each affected row, the final pixel moves to the first column and the others move right by one. No selection means the full sheet. Reject gaps without an edit. Each changed click makes one history entry. Only Save writes A. Preserve unaffected artwork, maps and palettes.

## Validation method

S01 and S02 stopped during discard verification. S03 and S04 reopen copies of their saved files and repeat the second shift, cancellation, discard and reopen checks.

Use paced X11 captures. Check x=23 wraps to x=0 on row 3 and undo. S01 at 1160 × 820 cancels a drag, selects (4,2) through (9,5), toggles a gap and repairs it. Expect x=9 to wrap to x=4. S02 at 848 × 620 selects the first tile. Expect x=7 to wrap to x=0. Check Undo, Redo and branching, a denied Save and retry in S01, then cancel and confirm discard via close or replacement. Compare complete project files and reopened pixels.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both widths wrapped at the correct edge. S05 and S06 verify the updated hints. |
| Undo | Pass | One Undo restored the original after the full and local shifts. The gap created no edit. |
| Redo | Pass | Redo restored the local shift. A fresh shift after Undo replaced the branch. |
| Save | Pass | Denied access retained the edit. Retry in S01 and normal Save in S02 persisted one local shift. |
| Discard changes | Pass | S03 and S04 repeat cancellation, confirmation and reopen from the saved copies. |
| Runtime calls | Pass | Recorded outcomes and a temporary Go command test checked pixels and revision counts. |
| Package imports | Pass | Selected direct imports checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The row moved at once. Before R02 both sizes showed “Shift pixels right with wrap” with or without a selection. |
| Repeated work | Five commands in succession committed five changes and restored a five-column region. A one-column shift added no revision. Paused clicks moved once. |
| Undo unit | Each changed shift took one step. [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) covers search focus in both orders using paint. |
| Repeated activation | No shortcut is assigned. A second click moved the stripe one more pixel. Repair allowed retry in S01. |
| Cancellation and focus | Escape cancelled a drag. The command test blocked a mid-drag shift. Cancelling discard returned control to Editor. |

## Scenarios

S05 and S06 check the new hints at both widths. Shift the whole drawing, undo, reject a gap, restore the rectangle and verify local wrap and Undo without saving.

### S01 — Shift across a mirrored seam at 1160 × 820

**Steps** Hover, shift the entire sheet and undo. Press M, cancel the first drag and select (4,2) through (9,5). Ctrl+click (7,3), try Shift, restore the pixel and retry. Undo, Redo, Undo, shift again and try Redo. Deny writes to A, click Save, restore access and press Ctrl+S. Shift again, close and cancel.

![Full and local wrap, rejected gap and retry after failed Save](S01.gif)

**Result** Partial. On row 3 the full sheet wrapped x=23 to x=0. A gap produced “Use a rectangle for transforms.” After repair the last selected red pixel wrapped to x=4. Row 4’s red pixel moved from x=4 to x=5. Save succeeded on retry. Recording stopped after cancellation. S03 completes discard and reopen.

### S02 — Wrap inside one tile at 848 × 620

**Steps** Shift the entire sheet and undo. Choose Select tiles, click the first gem and run the same local history branch. Save normally. Shift again. Open B, cancel, repeat and confirm. Reopen A.

![One-tile wrap and discard during replacement](S02.gif)

**Result** Partial. The first tile’s last red pixel wrapped to its left edge. The mirrored and repeated neighbors stayed unchanged. Cancellation kept the second shift. Confirmation opened B. Recording ended before the zoomed comparison on reopening A. S04 repeats it.

### S03 — Discard on close at 1160 × 820

**Steps** Open a copy of A saved by S01. Reselect the 6 × 4 rectangle and shift once more. Close, cancel, press M, close again and confirm discard. Reopen and zoom.

![Cancel then confirm close and recover the saved local shift](S03.gif)

**Result** Pass. The second shift survived cancellation. Reopening showed exactly one shift, including the red pixel at (5,4).

### S04 — Discard on replacement at 848 × 620

**Steps** Start from S02’s saved A. Select the first tile and shift it again. Open B, cancel, press M, repeat and confirm. Verify B, then reopen A and zoom.

![Cancel and confirm replacement, then verify the saved tile](S04.gif)

**Result** Pass. Cancelling retained the extra shift. Confirmation opened B. A reopened with one local shift and both neighbors intact.

**Supporting checks** Sampled all 192 displayed pixels at key states using the majority color in a 3 × 3 center sample. Compared snapshots before and after Save byte for byte. Independently reconstructed the full expected manifest in display coordinates, accounting for the horizontal reflection. Both local edits changed only the first cell’s reference, its new sheet-only pattern and the next ID. S01’s two selected columns inside the mirrored neighbor had identical incoming colors. Maps, palettes and B stayed unchanged.

Focused selection, transform, sheet stroke and shared history tests passed. A temporary Go overlay also tested a five-column rectangle across the seam. The first two rows changed from 1 2 3 3 2 and 4 5 6 6 5 to 2 1 2 3 3 and 5 4 5 6 6. Five shifts restored every pixel in five revisions. Neither a pending drag nor a one-column selection produced an edit.

### S05 — Whole drawing and selection hints at 1160 × 820

**Steps** Hover over Shift with no selection, click and undo. Press M and drag (4,2) through (9,5). Ctrl+click (7,3) to create a gap. Hover and try Shift, then restore the missing pixel, hover, shift and undo.

![The whole sheet wraps, a gap is rejected and the repaired selection wraps locally](S05.gif)

**Result** Pass. “Shift entire tile set right 1 px · Wrap to left edge” preceded the wrap from x=23 to x=0. “Shift right · Select a rectangle without gaps” appeared before rejection. Repair changed the hint to “Shift selection right 1 px · Wrap to left edge”. The red end at x=9 wrapped to x=4.

### S06 — Compact wrap hints at 848 × 620

**Steps** Repeat S05. Check the complete text, both wrap boundaries, unaffected neighbors and Undo.

![Compact whole-set, gap and selection hints with one-step Undo](S06.gif)

**Result** Pass. All three hints fit. Both sizes matched the expected 192 pixels after full wrap, rejection, local wrap and each Undo. All 38 project snapshots matched the original saved files.

**Supporting checks** [TestShiftWrapAcrossMirroredSeam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) covers independent rows, rejection during a drag, one revision per changed click, a full cycle and a one-column no-op. [TestShiftHint](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) checks all three hints. Tiles, editor and UI generator packages passed, along with generated-file freshness and frontend dependency checks.

## Code and packages

The recordings and manifests show visible results and persistence. This trace follows the source. The temporary command test checked edit revisions without instrumenting individual calls.

- The [toolbar](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) uses the same selection checks as both flip buttons to choose a [configured hint](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml). The [shortcut list](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) has no binding. [registerCommands](../../../../internal/smsengine/gui/editor/tiles/commands.go) requires a ready Editor and closes room preview when running the command.
- [area, capture and applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) choose the selection or drawing bounds. A mask is rejected. Shift reads the previous column from the original row, using the final column for the left edge. It skips unchanged writes and commits once if any pixel changed.
- [finishPixels and finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) call [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). [EditSheet](../../../../internal/romkit/tile/sheet_edit.go) stores transformed pixels in source orientation and separates changed occurrences. The workspace manages [history](../../../../internal/smsengine/gui/editor/history.go), [saving](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    actor A as Artist
    participant T as Tiles
    participant R as ROMKit tile
    participant W as Workspace
    A->>T: Shift right
    alt Active gesture
        T-->>A: Unavailable
    else Selection has gaps
        T-->>A: Request a rectangle
    else Rectangle or whole drawing
        T->>T: Snapshot the displayed region
        T->>T: Read previous column modulo width on each row
        alt Any pixel changed
            T->>R: PaintSheet and EditSheet
            R-->>T: Updated sheet
            W->>T: Observe revision and capture history
            A->>W: Undo or Redo
            W->>T: Restore snapshot
            A->>W: Save and retry on failure
            A->>T: Shift again
            A->>W: Cancel then confirm discard
        else Identical rows after shift
            T-->>A: No new revision
        end
    end
```

Selected direct imports verified with `go list -json ./internal/smsengine/gui/editor ./internal/smsengine/gui/editor/tiles`. The workspace observes edits through callbacks.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> R[romkit/tile]
    T --> I[frontend/interaction]
    T --> E[internal/edit]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a two-row regression across a mirrored seam with distinct inks. Verify independent wrapping, restoration after one full cycle and no edit for a single column. | editor/tiles | Implemented | [TestShiftWrapAcrossMirroredSeam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed. |
| R02 | Workflow | Name the target in the hint, for example “Shift selection right 1 px · Wrap to left edge”. Identify the whole tile set when nothing is selected. Explain gaps before clicking. | Tiles toolbar | Implemented | S05 and S06 verify all three states at both widths. [TestShiftHint](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) passed. |

## File review

Is the difference between wrapping within a selection and wrapping across the entire tile set clear? Please comment on R01 and R02.

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement that” · Both recommendations implemented and verified. See S05 and S06.

F02 · Chat · “continue” · Proceed to Background / Sprite after verification.
