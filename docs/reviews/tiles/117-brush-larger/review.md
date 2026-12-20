# M117 · Brush size +

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Increase the Pencil to one tile in width and paint across the join between a reflected tile and its unreflected neighbor.

## Starting point

Linux Xvfb with X11 EGL, b6900443 plus the local Preview, Painting and Brush size − changes. Private settings and library, disposable gotiles A and nested gopickuproom B. Use the [Painting fixture](../117-painting-header/review.md) with three cells sharing one pattern and the middle reflected horizontally. Background, Pencil, ink 1, brush 1 px, clean history, no selection. Zoom five steps.

## Control

Tiles → Editor → Painting → Brush size +. Left-click the plus to the right of the width. No dedicated shortcut. The button disables at 8 px.

## Expected behavior

Each press increases the displayed width by one through 8 px. Further presses do nothing. A click at (15,3) should paint columns 12 through 19 in all eight rows with index 1 on release. The first cell, underlying shared source pattern, palette assignments and dimensions must remain unchanged. Undo removes all 64 pixels together. Width changes should preserve Redo.

## Validation method

S01 at 1160 × 820 checks the disabled press, repeated increases, failed Save, retry and discard on Close. S02 at 848 × 620 checks the same upper limit, successful Save and discard on project replacement. In both runs decrease and increase between Undo and Redo. After saving, erase a square, undo and draw a different stroke. Attempt Redo, cancel discard, then confirm and reopen A.

The recordings use paced X11 frames at 800 ms each. The ring identifies the pointer. Compare each recorded A manifest with the original bytes until Save succeeds and the verified saved bytes thereafter. Compare B with its source. Sample the center of every artwork pixel at settled checkpoints. For the saved manifest, reverse the middle reflection. Both edited cells should therefore have index 1 in the first four stored columns and retain their original right halves.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both sizes reach 8 px. S03 and S04 verify the revised maximum hint and the active hint at 7 px. |
| Undo | Pass | One Undo removed the entire mark across the join. |
| Redo | Pass | The two width presses preserved Redo. A new Pencil stroke replaced the Eraser branch. |
| Save | Pass | The denied save left A intact. Retry and normal Save matched the full expected manifest. |
| Discard changes | Pass | Escape kept the branch. Confirming Close or replacement discarded it. Reopening A restored only the original square. |
| Runtime calls | Pass | Desktop frames and a temporary UpdateAt test confirm behavior. The sequence below follows source. |
| Package imports | Pass | Direct dependencies verified using go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The label advances one pixel per press. Plus dims at 8 px. |
| Repeated work | The stepper assigns the new width immediately. It schedules no work. The value stayed at 8 px after a pause. |
| Undo unit | The entire Pencil gesture is one edit. Width is excluded from history. TestSheetSearchAndPaintShareHistory also checks ordering across search and drawing. |
| Repeated activation | Ten presses with five held frames each, starting at 1 px, stopped at 8 px. Right-click had no effect. There is no shortcut to duplicate a step. |
| Cancellation and focus | A width press leaves no pending draft. Undo remains available after clicking the stepper. TestPencilGestureSwitchAndModal covers interruption of an active drawing gesture. |

## Scenarios

### S01 — Paint across a mirrored join at 1160 × 820

**Steps** Hover + and click through to 8 px. Hover and click again. Paint at (15,3), undo, click − then + and redo. Deny directory writes for Save and restore access for the retry. Erase at (15,3), undo and branch with Pencil at (7,3). Attempt Redo, cancel Close, then confirm Close and reopen A.

![Wide window showing the maximum tip, two-cell edit, save retry and Close](S01.gif)

**Result** Pass. The square spanned four columns on each side. The first cell stayed unchanged. All 37 disk snapshots and 11 checks of the 192 displayed pixels matched, including reopen.

### S02 — Verify the maximum in the compact inspector at 848 × 620

**Steps** Repeat the same size and stroke sequence. Save normally. After branching, open B, cancel the discard prompt, repeat and confirm. Reopen A and zoom back in.

![Compact window showing the width limit, drawing history, project replacement and reopen](S02.gif)

**Result** Pass. The disabled plus held at 8 px. The two edited cells retained their orientations and gained independent sheet-only patterns. All 43 disk snapshots and 11 canvas checks matched. B remained byte-identical to its source in both runs.

### S03 — Maximum hint at 1160 × 820

**Steps** Starting at 1 px, click + through 8 px. Hover and click the disabled button. Step down once and hover + again.

![Wide inspector at the maximum and after returning to 7 px](S03.gif)

**Result** Pass. The tooltip reads “Maximum brush size reached · 8 px · Unavailable”. Clicking kept the width at 8 px. At 7 px the active hint returned. The manifest stayed byte-identical.

### S04 — Maximum hint at 848 × 620

**Steps** Repeat S03 at compact width. Check that both hints fit inside the window.

![Compact inspector showing the disabled and active hints](S04.gif)

**Result** Pass. Both hints fit and the button reactivated at 7 px. The manifest stayed byte-identical.

## Code and packages

The [control labels](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) provide the hover copy. [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) delegates inspector hits to [inspect and brushStepper](../../../../internal/smsengine/gui/editor/tiles/inspector.go). The handler compares the proposed width with tile.Side. [DrawHint](../../../../internal/frontend/ui/hint.go) adds the common disabled suffix.

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant Inspector
    participant UI
    participant ROMKit
    Artist->>Tiles: Hover or press plus
    Tiles->>Inspector: Check visible stepper bounds
    alt Already at tile.Side
        Inspector->>UI: Disabled plus and hint
    else Visible left click
        Inspector->>Inspector: Increase brushSize by one
        Inspector->>UI: Show new width
    else Held, right click or clipped
        Inspector->>Inspector: Keep width
    end
    Note over Tiles,Inspector: Stepper stops here without editing project or history
    Artist->>Tiles: Paint across the join and release
    Tiles->>ROMKit: PaintSheet with displayed pixels
    ROMKit-->>Tiles: Return updated project or error
    alt Accepted
        Tiles->>Tiles: Commit sheet once
    else Rejected
        Tiles->>Tiles: Reload unchanged sheet and report error
    end
```

[tipBounds](../../../../internal/smsengine/gui/editor/tiles/pixels.go) starts an 8 px square three pixels above and left of each [GridLine](../../../../internal/edit/grid.go) point. [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) passes the displayed result to [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). [EditSheet](../../../../internal/romkit/tile/sheet_edit.go) reverses the display transform and isolates modified positions. [CaptureHistory](../../../../internal/smsengine/gui/editor/tiles/history.go) excludes brush width. The workspace owns [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard checks](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
flowchart LR
    W[gui/editor] --> T[gui/editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    T --> G[edit]
    T --> R[romkit/tile]
```

The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go), [seam and tip](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [workspace history](../../../../internal/smsengine/gui/editor/sheet_test.go) checks passed. Run from the repository root.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'TestDrawingInspector|TestPencilThickness|TestSheetPencilAcrossMirroredBoundary|TestEraserRetraceAcrossMirroredSeam|TestLineBrush|TestSheetSearchAndPaintShareHistory|TestSearchSaveOnlyPersistsArtwork|TestPencilGestureSwitchAndModal'
```

A temporary overlay exercised repeated plus presses at both sizes in Sprite mode with an active selection. Pencil, Eraser and Line matched every width. The selection, inks, mode, revision, dirty state and captured history stayed unchanged.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Share the held-press test between + and −, including right-click rejection, limits and all three tool footprints. | gui/editor/tiles | Implemented | [TestDrawingInspector](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) now checks both directions at both sizes. Tiles tests passed. |
| R02 | Workflow | At 8 px, lead the disabled hint with “Maximum brush size reached · 8 px”. | Tiles | Implemented | [brushStepper](../../../../internal/smsengine/gui/editor/tiles/inspector.go) selects the maximum hint. S03 and S04 confirm the active hint returns at 7 px. |

## File review

Review the maximum and active hints in S03 and S04.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement both” · Shared the regression checks and updated the disabled hint. Verified at both sizes in S03 and S04.
