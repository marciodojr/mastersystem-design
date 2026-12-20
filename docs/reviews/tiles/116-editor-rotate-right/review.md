# M116 · Rotate right (`rotate_right`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Turn an asymmetric mark clockwise across a seam, then compare with turning a mirrored tile. Save only one quarter-turn and discard another.

## Starting point

Use revision `79a99beb` with the local selection, flip and Rotate left changes, including shared rotation validation. Follow the [three-gem Editor setup](../116-editor-select-tiles/review.md) on Linux Xvfb with X11 EGL. Use separate disposable gotiles A and nested gopickuproom B copies, isolated homes and private libraries. Start saved, with clean history, Pencil and no selection. Zoom five steps. The middle occurrence is horizontally mirrored.

## Control

Tiles → Editor → Rotate right (`tile.editor.rotate_right`), immediately after Rotate left. Click outside a pending gesture or dialog. There is no default keyboard binding.

## Expected behavior

For a solid square of side n, local (x,y) moves to (n−1−y,x). Reject non-square areas and gaps without editing. Each changed click contributes one revision. Four turns restore all displayed pixels. Preserve all other artwork, maps and palettes. Only Save should write A.

## Validation method

S01 and S02 were interrupted. Repeat from clean fixtures as S03 and S04 with the same expectations.

Compare paced X11 captures and project manifests. First try the unselected 24 × 8 sheet. S01 at 1160 × 820 cancels a drag, tries a rectangle and removes a pixel from a 6 × 6 square at (4,1). Repair it and expect the horizontal run to move to x=7. S02 at 848 × 620 targets the mirrored middle tile. Check Undo, Redo and branching, denied Save and retry in S01, and both discard routes. Reopen A to check the first turn survived.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both valid squares matched the clockwise prediction. S05–S10 verify the revised hints. |
| Undo | Pass | A single Undo restored the original artwork after a quarter-turn. Rejections left the project clean. |
| Redo | Pass | Redo restored the first turn. Repeating the turn after Undo replaced the old branch. |
| Save | Pass | S03 denied then retried. Both complete runs reopened at one turn. |
| Discard changes | Pass | S03 and S04 cancelled then confirmed close or replacement. |
| Runtime calls | Pass | Desktop observations and a temporary Go test checked pixels and revisions. |
| Package imports | Pass | Selected direct imports below were checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Before R02 the toolbar said “Rotate right” on both valid and invalid targets. The status line explained the square rule after an invalid click. |
| Repeated work | The temporary test ran four consecutive commands with one revision each. A single paused click produced one quarter-turn. |
| Undo unit | One step per changed rotation. [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) checks both search orders with paint. |
| Repeated activation | No default shortcut exists. The square worked after repairing the gap. Repeating the command intentionally added a second quarter-turn. |
| Cancellation and focus | Escape cancelled the pending drag. The temporary command test blocked a mid-drag turn. Cancelling discard returned focus to the workspace. |

## Scenarios

S05 and S06 check the invalid sheet only. The capture script skipped the selection steps, so S09 and S10 repeat both widths for the rectangle, gap, repaired selection and Undo. S07 and S08 use only the first cell to check the whole-set hint, clockwise turn and Undo. No saves are expected.

### S01 — Initial seam run at 1160 × 820

**Steps** Try the full sheet. Press M, cancel a drag, then try (6,2) through (9,7). Select (4,1) through (9,6). Ctrl+click (7,3) to create a gap, try Rotate right, restore the missing pixel and retry.

![Initial rejections and clockwise rotation across the seam](S01.gif)

**Result** Partial. The sheet, rectangle and gap all produced “Select a square without gaps to rotate”. The repaired square turned clockwise. The recording process stopped after the first local turn. S03 repeats the lifecycle.

### S02 — Initial mirrored tile run at 848 × 620

**Steps** Try the whole sheet, choose Select tiles, click the middle gem and rotate it. Undo, Redo, Undo, rotate again and try Redo. Save, rotate a second time, open B and cancel discard.

![Initial compact rotation through the first discard cancellation](S02.gif)

**Result** Partial. The first turn reached disk. Cancellation retained the second turn on screen. Recording stopped before confirmation and reopen. S04 repeats the lifecycle.

### S03 — Full seam lifecycle at 1160 × 820

**Steps** Repeat S01 on a fresh A. Undo, Redo, Undo, rotate again and try Redo. Deny writes to A and click Save. Restore access and press Ctrl+S. Turn again, cancel Close, press M, then close and discard. Reopen A.

![Square repair, right turn across two cells, history, save retry and discard on close](S03.gif)

**Result** Pass. The red run at y=3, x=5…9 moved to x=7, y=2…6. The extra pixel at (4,4) moved to (6,1). Denied access left the edit unsaved. Retry saved the first turn. Reopening after discard preserved that turn and the third gem.

### S04 — Full mirrored tile lifecycle at 848 × 620

**Steps** Repeat S02 from clean copies. After cancelling discard, press M, open B again, confirm discard and verify B. Reopen A.

![Clockwise middle tile rotation and reopening after project replacement](S04.gif)

**Result** Pass. The mirrored gem’s bar moved to x=12, y=0…2. Its extra pixel moved to (11,3). Both neighbors stayed unchanged. Confirming replacement loaded B. A reopened with just the saved quarter-turn.

**Supporting checks** Compared all 192 displayed pixels at the zoomed baseline and key rotation, rejection, history and reopen steps. Used a 3 × 3 sample around each pixel center to avoid the selection border. Compared snapshots against the original bytes through denied Save and saved bytes after success. Rebuilt the expected manifest by rotating the local square and reversing the middle cell’s display reflection before storage. S03 gained two independent cell references and S04 one. All other fields including maps and palettes matched. B matched the original example.

Focused Tiles and editor tests passed for selection, shared history, transforms and rotation validation. A temporary Go overlay adapted the existing left-turn test. Inks at offsets 1, 14 and 40 moved to 15, 54 and 2 in a standalone tile and 55, 14 and 58 in a mirrored occurrence. Four rapid clockwise turns restored all displayed pixels, with one revision per turn. A turn during an active selection drag did nothing.

### S05 — Non-square sheet at 1160 × 820

**Steps** Hover over Rotate right on the unselected 24 × 8 drawing, click, then try Undo.

![Square requirement on hover and rejection on the wide sheet](S05.gif)

**Result** Partial. The hint and error both said “Select a square without gaps to rotate”. No edit was committed. The capture script skipped the selection steps, repeated in S09.

### S06 — Non-square sheet at 848 × 620

**Steps** Repeat S05 at compact width. Check the hint and the status line.

![Compact square requirement on the unselected sheet](S06.gif)

**Result** Partial. Both messages fit and agreed. The same script skipped the selection steps, repeated in S10.

### S07 — Whole square tile set at 1160 × 820

**Steps** Keep just the first gem on a 1 × 1 sheet. Hover without selecting, click Rotate right and undo.

![A whole tile set turns clockwise and Undo restores the original](S07.gif)

**Result** Pass. “Rotate entire tile set 90° right” identified the target. The right-hand bar moved to the bottom. Undo restored it.

### S08 — Whole square tile set at 848 × 620

**Steps** Repeat S07 at compact width. Check the complete hint, rotation direction and Undo.

![Compact whole-set hint and clockwise turn](S08.gif)

**Result** Pass. The entire hint fit. One click turned the gem clockwise and Undo restored it.

### S09 — Repair and turn a selection at 1160 × 820

**Steps** Repeat S05. Select (6,2) through (9,7) and try rotation. Select (4,1) through (9,6), remove (7,3) using Ctrl+click, then hover and click. Restore that pixel, hover, rotate and undo.

![Invalid rectangle and gap followed by the repaired clockwise turn](S09.gif)

**Result** Pass. All invalid targets showed the same guidance before and after clicking. Repair changed the hint to “Rotate selection 90° right”. Only the square turned and Undo restored it.

### S10 — Repair and turn a selection at 848 × 620

**Steps** Repeat S09. Check the hint and status line for clipping, then compare the repaired result and Undo with the initial drawing.

![Compact square guidance and rotation of the repaired selection](S10.gif)

**Result** Pass. The hints fit. Both sizes matched the expected pixels after each rejection, the clockwise turn and Undo. All 72 follow-up snapshots across S05–S10 matched their unchanged project files.

**Supporting checks** [TestRotateRightDirectionAndHistory](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [TestRotateRightHints](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) share setup and assertions with the left-turn tests. The Tiles, editor and UI generator packages passed, along with generation freshness and frontend dependency checks.

## Code and packages

The [rotation hints](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) and both rotation commands share [canRotate](../../../../internal/smsengine/gui/editor/tiles/pixels.go). The [label definitions](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) supply direction-specific hints and shared square guidance.

This source trace explains the recorded outcomes. The temporary Go overlay checked revision counts and displayed pixels without instrumenting individual calls.

- The [toolbar](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) exposes the command. The [shortcut list](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) is empty for this action. [registerCommands](../../../../internal/smsengine/gui/editor/tiles/commands.go) gates execution during a gesture or dialog.
- [area and applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) reject masks and unequal sides. For a square the source column is y and the source row is n−1−x. A full single-cell drawing uses [Rotate90](../../../../internal/smsengine/gui/editor/tiles/transforms.go) via [Transform.Apply](../../../../internal/romkit/tile/transform.go).
- [finishPixels and finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) call [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). [EditSheet](../../../../internal/romkit/tile/sheet_edit.go) reverses display transforms for storage and separates changed shared cells. The workspace manages [history](../../../../internal/smsengine/gui/editor/history.go), [saving](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    actor A as Artist
    participant T as Tiles
    participant R as ROMKit tile
    participant W as Workspace
    A->>T: Rotate right
    alt Gesture active
        T-->>A: Command unavailable
    else Selection has holes or unequal sides
        T-->>A: Report selection error
    else Solid square
        alt Entire single tile
            T->>R: Apply Rotate90
        else Selected square or larger sheet
            T->>T: Capture square and read source at (y, n-1-x)
        end
        alt Pixels changed
            T->>R: PaintSheet and EditSheet
            R-->>T: Updated sheet
            W->>T: Observe revision and capture history
            A->>W: Undo or Redo
            W->>T: Restore snapshot
            A->>W: Save and retry on failure
            A->>T: Rotate again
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
    T --> M[romkit/tilemap]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend the [direction and history test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) with clockwise expectations for the standalone tile and mirrored selection. Share the setup and four-turn assertions. | editor/tiles | Implemented | [TestRotateRightDirectionAndHistory](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed for the whole tile and mirrored selection. |
| R02 | Workflow | Reuse the [Rotate left hint logic](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) for Rotate right. Name the target and 90° direction for valid squares. Show the existing square guidance for invalid targets. | Tiles toolbar | Implemented | S07–S10 and [TestRotateRightHints](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) verify the three states at both widths. |

## File review

Do the whole-set and selection hints in S07–S10 make the target and direction clear?

**Reviewer notes**

**Feedback log**

F01 · Chat · “continue” · Interpreted as proceeding with both suggestions. R01 and R02 implemented and verified.

F02 · Chat · “continue” · Proceed to Shift pixels right with wrap after verification.
