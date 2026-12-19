# M116 · Flip vertically (`flip_vertical`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Turn a horizontal stripe upside down across the seam of two repeated cells, then compare with flipping a whole mirrored tile. Keep the third occurrence untouched by local flips.

## Starting point

At `79a99beb` with the local selection fixes and horizontal flip hints, follow the [three-gem Editor setup](../116-editor-select-tiles/review.md). Use Linux Xvfb, X11 EGL, disposable gotiles A, nested gopickuproom B and private libraries. Start saved with an empty history, Pencil and no selection. Zoom five steps. The middle tile has a horizontal flip.

## Control

Tiles → Editor → Flip vertically (`tile.editor.flip_vertical`), immediately right of Flip horizontally. Click in Editor outside a pending gesture or modal. No default shortcut.

## Expected behavior

Reverse rows within a complete rectangle. Without a selection reverse the entire drawing. Reject a hole without editing. Each changed flip is one history step. A second flip restores all displayed pixels. Save only the local edit. Preserve maps, palettes and unaffected artwork.

## Validation method

Use paced X11 captures and compare full project files. S01 at 1160 × 820 targets x=6…9, y=2…7 across the seam. The stripe at y=3 should move to y=6. Cancel a drag, remove one pixel, try Flip and repair. S02 at 848 × 620 targets the middle tile, swapping its marks on rows 3 and 4. Both start with two whole flips, undo both, branch locally, try Redo, Undo and Redo. Deny Save and retry in S01. Discard a later reversal on close or replacement after cancelling once. Reopen A.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both sizes restored the original drawing after two flips. S01 rejected a gap. S03 and S04 verify the new hints. |
| Undo | Pass | A single Undo reversed the local change. Two Undos returned to the clean starting state after the pair. |
| Redo | Pass | Local work replaced the undone branch. Undo then Redo restored exactly the local change. |
| Save | Pass | S01 retried after denied access. Both reopened with the expected local drawing. |
| Discard changes | Pass | Cancellation retained the later reversal. Confirming close or replacement discarded it. |
| Runtime calls | Pass | Recordings and a temporary command test verified displayed pixels and edit counts. |
| Package imports | Pass | Selected direct edges checked against go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The top and bottom swapped on click. Before R02 the hint remained “Flip vertically” with or without a selection. |
| Repeated work | A blank flip produced zero revisions. Two back-to-back changed commands produced two. Pausing after each desktop click showed no extra flip. |
| Undo unit | Each changed click produced one edit. [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) covers focus and both orders using paint. |
| Repeated activation | Each click was intentional. No shortcut is assigned. S01 retried after repairing the selection. |
| Cancellation and focus | Escape cancelled the pending drag. An active drag blocked the command in the temporary test. Both cancelled discard prompts returned to Editor. |

## Scenarios

S03 and S04 repeat both widths with the shared hints. Check whole sheet, rectangle and gap before clicking. Reject the gap, repair it and verify one flip and Undo without saving.

### S01 — Mirror a stripe across a seam at 1160 × 820

**Steps** Hover and flip twice, then undo twice. Press M and cancel the first drag. Drag (6,2) to (9,7). Ctrl+click (7,3) to leave a hole, try Flip vertically and restore the missing pixel with another Ctrl+click. Hover and flip. Try Redo, Undo and Redo. Deny writes to A, click Save, restore access and press Ctrl+S. Flip again, cancel Close, press M, then close and discard. Reopen A.

![A four-pixel stripe moves down across two cells after repairing a gap](S01.gif)

**Result** Pass. The gap produced “Use a rectangle for transforms.” After repair, the four red pixels moved down three rows. The red ends outside the selection stayed on row 3. The third tile stayed intact. Save failed on denied access and succeeded on retry. Reopening showed the saved stripe.

### S02 — Reverse the mirrored middle gem at 848 × 620

**Steps** Repeat the whole-sheet pair and undo both. Use Select tiles on the middle gem. Hover, flip, try Redo, Undo and Redo, then Save. Flip again. Open B and cancel the discard prompt. Press M, repeat and confirm. Reopen A.

![Compact middle tile reversal, history, save and replacement](S02.gif)

**Result** Pass. The middle gem’s three-pixel run moved from row 3 to row 4. Its single pixel moved to row 3. Left and right neighbors stayed unchanged. The saved vertical flip survived replacement.

**Supporting checks** Compared the red or blue center of every displayed pixel at the initial zoom, both full flips, their Undos, local flip, history steps, reversal and reopen. Compared all captured manifests against the initial or saved bytes. The independent expected JSON reverses only selected rows in display coordinates, then accounts for the middle cell’s horizontal reflection. S01 stores two changed cells and S02 one. Original pattern 1, neighbors outside the edit, map, palette and project B matched.

Focused editor tests passed for selection, horizontal flip, pattern transforms, sheet strokes and shared history. A temporary Go overlay also exercised three vertically stacked occurrences with a vertically reflected middle cell. Select (1,5) through (3,12). The mark at (2,6) should move to (2,11) and back. The command was blocked mid-drag. Both completed flips matched all three expected tiles and increased the revision once each.

### S03 — Scope and repair at 1160 × 820

**Steps** Hover before selecting. Press M and drag from (6,2) to (9,7). Hover again. Ctrl+click (7,3) to remove a pixel, hover and try the flip. Restore that pixel, check the hint again, flip and undo.

![The hint follows the selection and explains the gap before clicking](S03.gif)

**Result** Pass. “Flip entire tile set vertically” changed to “Flip selection vertically”. A gap showed “Flip vertically · Select a rectangle without gaps” before the rejected click. Repair restored the selection hint. Only the four stripe pixels moved down. One Undo restored the drawing.

### S04 — Compact scope and repair at 848 × 620

**Steps** Repeat S03 in the smaller window. Check the longest hint fits and that the third gem stays unchanged.

![Compact vertical flip hints, rejection, repair and Undo](S04.gif)

**Result** Pass. All three hints fit. The gap blocked the flip, and after repair the command affected only the rectangle. Undo restored the stripe. All 30 captured manifests across S03 and S04 matched the starting file.

**Supporting checks** [TestFlipVerticalAcrossMirroredSeam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) checks the marks at y=6 and y=9 move to y=11 and y=8 and back, including neighboring pixels, blocked input during a drag and revision counts. [TestFlipVerticalHint](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) checks all three [configured labels](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml). Both tests share their checks with horizontal flip.

## Code and packages

This source trace explains the recorded outcomes. The temporary Go overlay checked revision counts and displayed pixels without instrumenting individual calls.

- The [toolbar](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) exposes the command. The [shortcut list](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) is empty for this action. [registerCommands](../../../../internal/smsengine/gui/editor/tiles/commands.go) gates execution during a gesture or dialog.
- [area and applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) reject masks, capture the displayed rectangle, then read each pixel from the same column in the opposite row. The fixture exercises the multi-cell path. For a full single cell there is a separate transform shortcut.
- [finishPixels and finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) call [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). [EditSheet](../../../../internal/romkit/tile/sheet_edit.go) reverses display transforms for storage and separates changed shared cells. The workspace manages [history](../../../../internal/smsengine/gui/editor/history.go), [saving](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    actor A as Artist
    participant T as Tiles
    participant R as ROMKit tile
    participant W as Workspace
    A->>T: Flip vertically
    alt Gesture active
        T-->>A: Command unavailable
    else Selection has holes
        T-->>A: Ask for a rectangle
    else Rectangle or whole drawing
        T->>T: Capture and reverse row order
        alt Pixels changed
            T->>R: PaintSheet and EditSheet
            R-->>T: Updated sheet
            W->>T: Observe revision and capture history
            A->>W: Undo or Redo
            W->>T: Restore snapshot
            A->>W: Save and retry on failure
            A->>T: Flip again
            A->>W: Cancel then confirm discard
        else Symmetric artwork
            T-->>A: No new revision
        end
    end
```

Selected direct imports verified with `go list -json ./internal/smsengine/gui/editor ./internal/smsengine/gui/editor/tiles`. The workspace observes Tiles through callbacks.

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
| R01 | Code | Extend the [horizontal seam regression](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) to cover vertically stacked tiles with a reflected middle cell. Check both flips and one revision per changed click. | editor/tiles | Implemented | [TestFlipVerticalAcrossMirroredSeam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed for vertically stacked tiles. |
| R02 | Workflow | Share [horizontal flip’s scope checks](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) for the vertical hint. Name the entire tile set or selection and explain gaps before clicking. | Tiles toolbar | Implemented | S03 and S04 verify the shared scope logic and unchanged action. [Hint tests](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) passed for both axes. |

## File review

Do the hints in S03 and S04 make the affected area clear before clicking?

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement the suggestions” · R01 and R02 implemented and verified. See S03 and S04.

F02 · Chat · “continue” · Proceed to Rotate left after verification.
