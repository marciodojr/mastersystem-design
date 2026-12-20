# M116 · Vertical scrollbar

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Scroll down a zoomed sheet and place one mark on its final pixel row. Move between the top and bottom after Undo, then restore the mark and save.

## Starting point

Revision `703806e3` plus local Edges, Copy, Paste, Pan and horizontal scrollbar changes. Linux Xvfb, X11 EGL, isolated settings and library. Reuse the [horizontal scrollbar fixture](../116-editor-horizontal-scrollbar/review.md) in a disposable gotiles A with gopickuproom B. Place the only gem of the second sheet at tile (20,29). Start clean in Pencil with ink 1, no selection and empty history.

## Control

Tiles → Editor → Vertical scrollbar on the right edge of the canvas. Exercise thumb drag and track clicks.

## Expected behavior

A stationary grab preserves the exact offset. Dragging changes only Y. The bottom limit exposes row 239 of the 40 × 30 sheet. Paint local (7,7) in the gem to change only pattern 3 offset 63 from 0 to 1. Scrolling must preserve the Undo and Redo sequence.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 use paced X11 frames. Zoom three steps on the second sheet. Hover, hold, drag and release. Paint the last row, undo, click the top and bottom track and redo. Deny Save then retry in S01 and save normally in S02. Branch after Undo, try Redo, cancel and confirm discard by closing A or opening B. Reopen A and compare full manifests.

A temporary test used newSheetZoomView at both sizes. Starting one screen pixel below the centered position, it pressed the thumb, moved horizontally while held, dragged to the bottom, released over the drawing and pressed the top track three times. Check both axes, capture and edit revision.

S03 (wide) and S04 (compact) verify R01 and R02. Hold the thumb, drag through the middle and bottom, release and hover the gem. Drag horizontally to compare the column label. Expect the final row to be 29 and the final column 39, with no writes.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both sizes reached tile (20,29) at 4×. The hover text identified the tile before painting. R02 addresses feedback while dragging. |
| Undo | Pass | Frame 10 removed the mark in one step. |
| Redo | Pass | Frames 11–13 moved to the top, returned to the bottom and restored the mark. |
| Save | Pass | S01 denied write kept the original file. Retry in frame 15 and normal Save in S02 frame 14 changed only pattern 3 offset 63. |
| Discard changes | Pass | Both cancellations kept the draft. After confirming and reopening, S01 frame 30 and S02 frame 36 showed only the saved mark. |
| Runtime calls | Pass | Source trace, real input and the temporary test confirmed capture, axis isolation and release. |
| Package imports | Pass | Verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Frames 4–6 show the moving thumb and sheet. S01 and S02 kept “pencil”. S03 and S04 show visible rows during capture. Frame 8 shows the tile coordinates on hover. |
| Repeated work | Three successive top presses stopped at zero with no change to the drawing revision. Captured input returns before paint processing. |
| Undo unit | Only the Pencil mark entered drawing history. Both track clicks preserved Redo. |
| Repeated activation | Direct drag and track clicks share one input handler. No keyboard shortcut duplicates a thumb press. |
| Cancellation and focus | The temporary test released over the drawing without leaving the scrollbar active or painting. OS focus loss was not exercised. |

## Scenarios

### S01 — Bottom edge, retry and close at 1160 × 820

**Steps** Drag to the bottom. Paint the last pixel of the gem, undo, visit both track ends and redo. Deny directory writes for the first save and restore permission for retry. Paint a draft, undo, paint elsewhere and try Redo. Cancel Close, confirm discard and reopen A.

![Wide vertical drag, edge edit and close](S01.gif)

**Result** Pass. The first save failed without changing A. The retry kept only the mark at (167,239). Trying Redo after branching left the replacement edit intact. Cancellation retained that draft.

### S02 — Bottom edge and project replacement at 848 × 620

**Steps** Repeat S01 with normal Save. After branching, open B, cancel replacement and check the draft. Confirm replacement on the next attempt. Reopen A and scroll back down.

![Compact vertical drag, edge edit and project replacement](S02.gif)

**Result** Pass. The same pixel changed in A. The smaller thumb remained usable. Frame 22 shows the draft after cancelling replacement. Frame 28 shows B. Across both runs all 68 manifest snapshots matched the expected states and B stayed byte-identical.

### S03 — Row and column feedback at 1160 × 820

**Steps** Hold the vertical thumb, drag to the bottom and release. Hover the gem, then drag horizontally to the right and release.

![Wide row and column ranges](S03.gif)

**Result** Pass. Rows 9–20 changed to 12–23 and then 19–29. Hover confirmed tile (20,29). The horizontal range ended at columns 22–39. Both releases restored Pencil.

### S04 — Row and column feedback at 848 × 620

**Steps** Repeat S03 at the compact size, comparing the last visible row and column against the sheet dimensions.

![Compact row and column ranges](S04.gif)

**Result** Pass. Rows 12–17 changed to 18–23 and then 25–29. The horizontal range ended at columns 29–39. Both releases restored Pencil. All 22 follow-up snapshots matched the starting project and B remained unchanged.

## Code and packages

During a captured drag, drawTileCanvas calls scrollStatus with the sheet dimensions and active axis. It counts partially visible tiles by sampling the first and last visible screen pixels and clips the range to the sheet. The existing scrollbar input path is unchanged.

The [Tiles layout](../../../../internal/smsengine/gui/editor/tiles/layout.go) passes scaled sheet bounds and margins to [CanvasPanel.Content](../../../../internal/frontend/ui/canvas.go). [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) gives [CanvasScroll.Update](../../../../internal/frontend/ui/canvas_scroll.go) first access to pointer input. [Scrollbar.Grab and OffsetAt](../../../../internal/frontend/ui/scrollbar.go) convert the press and movement into a clamped offset. Layout maps the next Pencil click using the updated origin. This trace follows the source. Recordings verify the visible behavior.

```mermaid
sequenceDiagram
    participant E as Tiles pixelInput
    participant S as ui.CanvasScroll
    participant B as ui.Scrollbar
    E->>S: Update with bars, offset and pointer
    alt Press on active vertical track
        S->>B: Grab at cursor
        B-->>S: Thumb anchor or half thumb width
        Note over S: Save start coordinate and exact content offset
    else Button released
        S->>S: Clear capture
    end
    alt Vertical drag captured
        S->>B: OffsetAt using anchor
        B-->>S: Clamped Y
        opt Thumb at original grab coordinate
            S->>S: Restore original offset within limits
        end
        S-->>E: Update Y and consume input
        Note over E: Return before Pencil or history
    else No capture
        S-->>E: Continue editor input
    end
```

Selected direct imports verified with go list. The scrollbar types live together in frontend/ui.

```mermaid
flowchart LR
    W[gui/editor] --> T[gui/editor/tiles]
    W --> U[frontend/ui]
    T --> U
    T --> I[frontend/interaction]
    W --> H[smsengine/history]
    T --> H
```

[Canvas tests](../../../../internal/frontend/ui/canvas_test.go), [no-travel handling](../../../../internal/frontend/ui/panels_test.go), [final pixel mapping](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go) and [workspace history tests](../../../../internal/smsengine/gui/editor/sheet_test.go) passed.

The temporary test preserved offsets (620,450) and (601,450) while the pointer moved sideways. Dragging to the bottom reached the vertical limit without changing X or creating a revision. The [shared grab regression](../../../../internal/frontend/ui/canvas_test.go) covers the exact stationary offset for both axes.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extract the visible range calculation from columnStatus and reuse it for rows. Test partial tiles, exact boundaries, a single row and margins on both axes. | gui/editor/tiles | Implemented | [Shared range calculation](../../../../internal/smsengine/gui/editor/tiles/canvas.go) and [TestCanvasScrollStatus](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) passed on both axes. |
| R02 | Workflow | Show the visible row range while dragging vertically. Match horizontal numbering, exclude margins and restore the tool on release. | Tiles Editor | Implemented | [S03](S03.gif) and [S04](S04.gif) verify row 29, column 39 and restored tool feedback. |

## File review

See frames 4–11 in S03 and S04 for both drag directions and release.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement them” — Shared the range calculation, added row feedback, tested both axes and updated the [Tiles guide](../../../guides/smstile.md).
