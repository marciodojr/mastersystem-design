# M117 · Brush size −

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Narrow a Pencil mark, then use Eraser and Line to refine the same artwork without resetting the brush.

## Starting point

Linux X11 EGL under Xvfb, b6900443 plus the local Preview cue and Painting header changes. Private settings and library, disposable gotiles A and nested gopickuproom B. Use the [Painting fixture](../117-painting-header/review.md) with three cells sharing one pattern and a mirrored middle cell. Start clean in Background with Pencil, ink 1, size 1 and no selection. Zoom five steps.

## Control

Tiles → Editor → Painting → Brush size −. Left-click the minus beside the width. It disables at 1 px. No dedicated shortcut.

## Expected behavior

Each press reduces width by one, never below 1. Size is session state. A 2 px Pencil click at (20,4) should set offsets 36, 37, 44 and 45 of the third cell to 1 on release. Undo removes the mark. Decreasing again must preserve Redo and the original stroke footprint. Only the edited cell should gain a private pattern. Palette assignments, colors and neighboring cells should remain unchanged.

## Validation method

S01 at 1160 × 820 tests the lower limit during pending Redo, denied Save and close. S02 at 848 × 620 tests sharing the reduced 2 px width across all three tools, then the lower limit and replacement with B. Undo an Eraser draft, branch with Line and try Redo. Cancel discard before confirming it. Reopen A and compare complete manifests and displayed pixel centers.

Both GIFs use paced samples of real X11 windows, 800 ms per frame. Rings mark the pointer. Check each recorded A manifest against its original bytes or the validated saved version. Compare B with its source and sample all 192 displayed pixel centers at each settled drawing checkpoint.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both sizes show the new width. S03 and S04 confirm the revised minimum hint at 1 px. |
| Undo | Pass | One Undo removes the entire 2 × 2 Pencil mark. Undoing Eraser restores the saved state. |
| Redo | Pass | S01 restores the original 2 px stroke with the brush now at 1 px. Line replaces the erased branch. |
| Save | Pass | S01 denies the first write and permits the retry. Both saves match the expected private cell and pattern. |
| Discard changes | Pass | Escape retained the Line branch. Confirming either discard route and reopening A restored only the saved Pencil mark. |
| Runtime calls | Pass | Pointer recordings and a temporary UpdateAt test confirm the behavior. The sequence follows source. |
| Package imports | Pass | Verified the direct imports below with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The value changes on press. Minus dims at 1 px. The next stroke uses the smaller tip. |
| Repeated work | The handler assigns one integer for each accepted click. There is no timer or save. The width remains stable after a pause. |
| Undo unit | Only the drawing enters history. TestSheetSearchAndPaintShareHistory also checks focus across query edits and strokes. |
| Repeated activation | Ten presses from 8 px with five held frames per press stopped at 1 px. Right-click did nothing. No keyboard binding duplicates the step. |
| Cancellation and focus | There is no pending width edit to cancel. Toolbar shortcuts still select Eraser and Line. TestPencilGestureSwitchAndModal checks interrupted strokes. |

## Scenarios

### S01 — Decrease with Redo pending at 1160 × 820

**Steps** Increase twice, hover − and decrease from 3 to 2. Paint (20,4), undo, decrease to 1 and try − again. Redo. Deny directory writes for Save, restore access and retry. Press E and click (17,1), undo and use L from (17,1) to (21,1). Attempt Redo, cancel Close, then confirm Close and reopen.

![Width limit, pending Redo, retry and 1 px tools](S01.gif)

**Result** Pass. The disabled minus stayed at 1 px. Redo restored four white pixels. Eraser cleared one pixel and Line covered five. All 34 disk snapshots and 11 canvas checks matched, including the reopened drawing.

### S02 — Share a 2 px tip at 848 × 620

**Steps** Repeat through the first Undo, redo immediately and save. Repeat the Eraser and Line sequence at 2 px. Reduce to 1 and press − again. Open B, cancel, repeat and confirm. Reopen A and zoom in.

![Compact controls, 2 px strokes, minimum size and project replacement](S02.gif)

**Result** Pass. Eraser cleared four pixels. Line covered a 6 × 2 area. All 40 disk snapshots and 11 canvas checks matched. B stayed byte-identical to its source in both runs.

### S03 — Minimum hint at 1160 × 820

**Steps** Increase to 2 px. Hover −, click it, move away and hover again. Press the disabled button.

![Wide active and minimum brush size hints](S03.gif)

**Result** Pass. The active hint describes the decrease. At 1 px the tooltip reads “Minimum brush size reached · 1 px · Unavailable”. Another click left the width and file unchanged.

### S04 — Minimum hint at 848 × 620

**Steps** Repeat S03 at the compact size and check the right edge of both hints.

![Compact active and minimum brush size hints](S04.gif)

**Result** Pass. Both hints fit completely and the disabled press left the brush at 1 px. The project file stayed unchanged.

## Code and packages

The [control labels](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) supply the width and hover descriptions. [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) routes inspector events to [inspect and brushStepper](../../../../internal/smsengine/gui/editor/tiles/inspector.go). The handler uses the visible clip and left-click state. The [hover helper](../../../../internal/frontend/ui/hint.go) gives the button description precedence over the row hint.

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant Inspector
    participant UI
    Artist->>Tiles: Pointer over minus
    Tiles->>Inspector: inspect and brushStepper
    alt Width already 1
        Inspector->>UI: Draw disabled minus and minimum hint
    else Visible left click
        Inspector->>Inspector: Store width minus one
        Inspector->>UI: Show new width
    else Held, right click or clipped
        Inspector->>Inspector: Keep width
    end
    Note over Tiles,Inspector: Size change ends here without project or history edits
    Artist->>Tiles: Draw and release
    Tiles->>Tiles: Apply tipBounds along GridLine
    Tiles-->>Artist: Commit one drawing gesture
```

The [stroke code](../../../../internal/smsengine/gui/editor/tiles/pixels.go) applies the same square tip at each [GridLine](../../../../internal/edit/grid.go) point. [CaptureHistory](../../../../internal/smsengine/gui/editor/tiles/history.go) excludes brush width. [Save](../../../../internal/smsengine/gui/editor/assets.go) finishes pending gestures and snapshots the project. [Discard checks](../../../../internal/smsengine/gui/editor/workspace_dialog.go) inspect project edits and unfinished fields.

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

The [stepper tests](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go), [drawing tests](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [history tests](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. Run from the repository root.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'TestDrawingInspector|TestPencilThickness|TestEraserRetraceAcrossMirroredSeam|TestLineBrush|TestSheetSearchAndPaintShareHistory|TestSearchSaveOnlyPersistsArtwork|TestPencilGestureSwitchAndModal'
```

A temporary overlay tested the actual minus hit target at both sizes in Sprite mode with an active selection. Each decrement changed all three tip sizes together. Inks, selection, preview mode, dirty state, revision and captured history stayed unchanged.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend TestDrawingInspector to hold the minus button across frames and verify all three tool footprints after each step. | gui/editor/tiles | Implemented | [TestDrawingInspector](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) passed at both sizes, including right-click, held presses, all three tips and unchanged history. |
| R02 | Workflow | At 1 px, lead the disabled hint with “Minimum brush size reached · 1 px”. | Tiles | Implemented | [brushStepper](../../../../internal/smsengine/gui/editor/tiles/inspector.go) selects the minimum hint. S03 and S04 confirm the active text and shared disabled suffix. |

## File review

Review the disabled hint in S03 and S04.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement them” · Added permanent regression coverage and the minimum-size hint. Verified in S03 and S04.
