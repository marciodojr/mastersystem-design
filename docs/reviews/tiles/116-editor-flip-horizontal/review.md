# M116 · Flip horizontally (`flip_horizontal`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Mirror a drawing without changing its neighbors. Compare two flips of the entire sheet, then save only a local flip and discard its reversal.

## Starting point

Revision `79a99beb` with local Select tiles and Select pixels updates. Follow the [three-gem Editor setup](../116-editor-select-tiles/review.md) on Linux Xvfb with X11 EGL, disposable A and B and private libraries. Start clean in Pencil with empty history and no selection. Zoom five steps. The middle occurrence is already mirrored.

## Control

Tiles → Editor → Flip horizontally (`tile.editor.flip_horizontal`), the first transform after Wand. Click with artwork loaded. There is no default shortcut.

## Expected behavior

Reverse each displayed row within the selection, or across the sheet when none is selected. Reject holes without editing. A changed flip is one history step. Two flips restore the displayed pixels. Preserve the other occurrences, palette and map on a local edit. Only Save should write A.

## Validation method

S01 at 1160 × 820 targets x=0…7, y=2…5 after cancelling a drag and trying a selection with a hole. S02 at 848 × 620 targets the middle tile. Flip the entire sheet twice, undo both, then branch with the local flip. Check Redo, Undo and Redo. Try a denied Save and retry in S01. Reverse again and cancel then confirm discard on close or project replacement. Compare reopened pixels and complete manifests. Record paced X11 window states.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 restore all displayed pixels after two flips. The hint omits scope. |
| Undo | Pass | One step per changed flip. Two Undos returned to the clean starting point. |
| Redo | Pass | A new local flip replaced the undone branch. Redo restored the local change after Undo. |
| Save | Pass | S01 denied then retried. Both reopened with only the local change. |
| Discard changes | Pass | Cancel retained the reversal. Confirm discarded it on close and replacement. |
| Runtime calls | Pass | Desktop results and a temporary Go test checked effect and revision counts. |
| Package imports | Pass | Direct package edges below checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Both sizes immediately mirrored the artwork. Before R02, the tooltip said “Flip horizontally” with and without a selection. |
| Repeated work | A temporary test invoked the command twice back to back and saw two revisions. An empty drawing produced none. The paused desktop result remained stable. |
| Undo unit | Each changed flip contributes one workspace edit. [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) covers both search orders with paint. |
| Repeated activation | Two clicks intentionally reverse each other. No shortcut is assigned. S01 repaired the gap and retried successfully. |
| Cancellation and focus | S01 cancelled a drag with Escape. The temporary test blocked a flip mid-drag. Both discard prompts returned control on cancellation. |

## Scenarios

S03 and S04 repeat both sizes after the hint change. Check the whole sheet, a rectangle and a selection with a gap before clicking. Reject the gap, repair it and verify one flip and Undo without saving.

### S01 — Pixel rectangle and failed Save at 1160 × 820

**Steps** Hover, flip twice with no selection, then undo twice. Press M and cancel the first drag. Select (0,2) through (7,5). Ctrl+click (5,3) to remove it and try Flip horizontally. Restore that pixel with another Ctrl+click and retry. Try Redo, Undo, Redo. Deny writes to A, click Save, restore access and press Ctrl+S. Flip again, cancel Close, press M, close and discard. Reopen A.

![Whole sheet flip, rejected gap, repaired rectangle and save retry](S01.gif)

**Result** Pass. The hole prompted “Use a rectangle for transforms.” The repaired selection mirrored the first gem only. The original red run at x=5…7 moved to x=0…2 on row 3. The red pixel at (4,4) moved to (3,4). The denied save retained the edit. The saved result survived discard.

### S02 — Already mirrored tile at 848 × 620

**Steps** Repeat the whole-sheet pair and both Undos. Choose Select tiles and click the middle gem. Hover and flip. Try Redo, Undo, Redo and Save. Flip once more. Open B, cancel discard, press M, then repeat and confirm. Reopen A.

![Middle tile flip, history and replacement with a second project](S02.gif)

**Result** Pass. All three gems pointed the same way after the local flip. Undo restored the left-facing middle gem. Redo restored its right-facing image. The saved drawing survived replacement.

**Why the second flip still says Unsaved.** The fixture starts with three cells sharing pattern 1. A temporary Go test using the same drawing found that the first full flip gave those cells independent sheet references 2, 3 and 4. The second restored every displayed pixel but kept those references. Undo twice to recover the original sharing. This follows the [independent drawing rule](../../../frontend-guide.md). Both scenarios undo the pair before saving.

**Supporting checks** Compared each manifest snapshot with the initial bytes before successful Save and saved bytes thereafter. Reconstructed the expected full JSON by reversing the eight rows of pattern 1 horizontally into sheet-only pattern 2, updating only the selected cell reference and next ID. The middle flip flag, other occurrences, maps, palettes and B remained unchanged.

### S03 — Scope before clicking at 1160 × 820

**Steps** Hover with nothing selected. Press M and select (0,2) through (7,5). Hover again. Ctrl+click (5,3), hover and try the command. Restore that pixel, hover, flip and undo.

![Whole tile set, rectangle and gap hints with retry and Undo](S03.gif)

**Result** Pass. The hint changed from “Flip entire tile set horizontally” to “Flip selection horizontally”. Removing one pixel showed “Flip horizontally · Select a rectangle without gaps” before the rejected click. Repair restored the selection hint. Undo reversed only the local flip.

### S04 — Compact scope hints at 848 × 620

**Steps** Repeat S03 and check that the longest hint stays visible and the two adjacent tiles remain unchanged.

![Compact scope hints followed by rejection, repair and one local flip](S04.gif)

**Result** Pass. All three hints fit. Only the selected rectangle changed after repair. Undo restored the drawing. All 30 snapshots across S03 and S04 matched the initial manifest.

**Supporting checks** The [toolbar](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) reads [configured labels](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) without changing command behavior. [TestFlipHorizontalHint](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) checks all three states. Generation, freshness checks and the Tiles, editor and uigen packages passed.

## Code and packages

This source trace explains the recorded outcomes. The temporary Go overlay checked revision counts and displayed pixels without instrumenting individual calls.

- The [toolbar](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) exposes the command. The [shortcut list](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) is empty for this action. [registerCommands](../../../../internal/smsengine/gui/editor/tiles/commands.go) gates execution during a gesture or dialog.
- [area and applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) reject masks, capture the displayed rectangle, then read row positions in reverse. The fixture exercises the multi-cell path. For a full single cell there is a separate transform shortcut.
- [finishPixels and finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) call [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). [EditSheet](../../../../internal/romkit/tile/sheet_edit.go) reverses display transforms for storage and separates changed shared cells. The workspace manages [history](../../../../internal/smsengine/gui/editor/history.go), [saving](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    actor A as Artist
    participant T as Tiles
    participant R as ROMKit tile
    participant W as Workspace
    A->>T: Flip horizontally
    alt Gesture active
        T-->>A: Command unavailable
    else Selection has holes
        T-->>A: Ask for a rectangle
    else Rectangle or whole drawing
        T->>T: Capture and reverse each row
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
| R01 | Code | Keep a regression that flips an asymmetric region across a mirrored seam twice. Check displayed pixels, unaffected neighbors and one revision per changed click. | editor/tiles | Implemented | [TestFlipHorizontalAcrossMirroredSeam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed. It checks both the original mark and its mirrored occurrence, a blocked drag and two completed flips. The [existing transform test](../../../../internal/smsengine/gui/editor/tiles/modes_test.go) covers a single pattern. |
| R02 | Workflow | Make the hint say “Flip entire tile set horizontally” or “Flip selection horizontally” and explain the rectangle requirement for a selection with gaps. | Tiles toolbar | Implemented | [TestFlipHorizontalHint](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) and S03 and S04 verify all three states. |

## File review

Do the hints in S03 and S04 make the scope clear before clicking?

**Reviewer notes**

**Feedback log**

F01 · Chat · “continue” · Interpreted as proceeding with R01 and R02. Both implemented and checked. The whole-set default remains unchanged. Awaiting feedback on S03 and S04.

F02 · Chat · “continue” · Proceed to Flip vertically following verification.
