# M117 · Show palette slots

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Identify each tile’s palette slot before painting. Zoom from compact markers to numbered labels, switch to Sprite and return to Background. Paint one pixel with the overlay enabled and verify the saved drawing.

## Starting point

Linux X11 EGL on Xvfb, b6900443 with local M117 palette menu changes. Use the [three-cell fixture](../117-tile-colors-0/review.md) with private settings and library, disposable gotiles A and nested gopickuproom B. All cells share one pattern, the middle mirrored. Cell slots [0,1,0] use artwork IDs [1,2] and game IDs [1,1]. Index 2 is red in Primary and green in Meadow. Start clean in Background with no selection, Pencil at 1 px, L 1, R 0 and overlay off.

## Control

Tiles → Editor → Tile colors → Show palette slots. Click the box or its label. There is no dedicated shortcut.

## Expected behavior

Expect blue, gold and blue markers at 1× and 2×, and numbers 0, 1, 0 from 3×. Sprite should hide the overlay and returning to Background should restore it. Toggling should leave the sheet, history and project file unchanged. Painting (20,4) should commit on release and isolate the third cell with only offset 36 set to index 1. Preserve all other artwork, colors and assignments.

## Validation method

S01 at 1160 × 820 starts at 2× and uses the checkbox, denied Save, retry and discard on Close. S02 at 848 × 620 starts at 1× and uses the label, normal Save and discard through opening B. Zoom five steps. Check marker position, color and visibility, switch modes, paint, undo, turn off the overlay and redo. After Save, undo a new draft, branch, attempt Redo, cancel discard, then confirm and reopen. Compare raw pixels where unobstructed, complete saved JSON, each file snapshot and the untouched project B. GIFs use discrete X11 frames at 800 ms per frame. Rings indicate pointer targets.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 show compact markers, numbered labels and restoration after Sprite. See R02 for a clarity improvement. |
| Undo | Pass | Undo removed the pixel and left the numbered markers visible. |
| Redo | Pass | Turning markers off preserved Redo. A new stroke after Undo cleared Redo. |
| Save | Pass | Both saved manifests matched the expected third-cell edit. S01 also covers permission failure and retry. |
| Discard changes | Pass | Escape kept the branch. Confirming discard and reopening restored only the saved pixel. |
| Runtime calls | Pass | Input tests and X11 captures agree with the source paths below. |
| Package imports | Pass | Checked direct dependencies using go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The checkbox and markers change together in Background. Sprite keeps the check and hides the markers. |
| Repeated work | Visible cells use their existing slot values during drawing. Toggling requires no changes to the tile data. |
| Undo unit | One Pencil stroke is one edit. The overlay has no history entry. |
| Repeated activation | Press, hold and release changed the flag once per press across four presses at both widths. |
| Cancellation and focus | No overlay dialog opens. Escape cancelled discard and the edited sheet remained available. |

## Scenarios

### S01 — Toggle the checkbox at 1160 × 820

**Steps** Fold Painting and open Tile colors. Hover and click the checkbox at 2×. Zoom to 7×, switch to Sprite and back. Paint, undo, hide markers and redo. Deny write access to A, try Save, restore access and retry with Ctrl+S. Paint, undo, branch and attempt Redo. Cancel Close, then close with discard and reopen A.

![Checkbox, marker sizes, Sprite, history, failed save, retry and close](S01.gif)

**Result** Pass. The small blue, gold and blue marks became 0, 1, 0 with matching underlines. Sprite showed all green highlights and no markers. The failed save left the file intact and the drawing dirty. Retry saved the isolated pixel. The later branch disappeared on discard.

### S02 — Toggle the label at 848 × 620

**Steps** Repeat with the label at 1× and zoom to 6×. Save normally after Redo. Branch as in S01. Open B, cancel discard, then repeat and confirm. Reopen A and compare with the saved state.

![Compact label, mode switch, history, save, project replacement and reopen](S02.gif)

**Result** Pass. The compact panel kept the label reachable. Markers followed the same slot order and returned after Sprite. Only the saved stroke survived replacement. B remained byte-identical to the example.

### S03 — Check the Sprite hint at 1160 × 820

**Steps** Enable markers with the checkbox at 2×. Zoom one step. Switch to Sprite, hover the checkbox, return to Background and hover again.

![Wide zoom boundary and contextual hints](S03.gif)

**Result** Pass. Compact marks became numbered at 3×. Sprite retained the check and explained how to restore markers. Background restored the labels and color key. The file stayed unchanged.

### S04 — Check the Sprite hint at 848 × 620

**Steps** Enable markers using the label at 1×. Zoom to 2× and then 3×. Hover the label in Sprite and again in Background.

![Compact zoom boundary and contextual hints](S04.gif)

**Result** Pass. The complete Sprite hint fit at compact width. The checked state survived both transitions, markers returned at 3× and the file stayed unchanged.

## Code and packages

Follow the [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) into [tileColors](../../../../internal/smsengine/gui/editor/tiles/palette_choices.go). The [canvas](../../../../internal/smsengine/gui/editor/tiles/canvas.go) resolves the [sheet palette](../../../../internal/smsengine/gui/editor/tiles/sheet.go) before drawing each marker. [CaptureHistory](../../../../internal/smsengine/gui/editor/tiles/history.go) omits the overlay flag.

```mermaid
sequenceDiagram
    participant U as Artist
    participant I as Tiles inspector
    participant C as Tiles canvas
    participant P as tilepreview
    U->>I: Press checkbox or label inside clip
    I->>I: Invert colors.overlay
    loop Visible cells
        C->>C: Resolve sheetPalette for cell
        C->>P: Draw indexed pixels
        opt Sheet with overlay enabled in Background
            C->>C: Read cell Palette and choose blue or gold
            alt Zoom below 3×
                C->>C: Draw compact marker
            else Zoom at least 3×
                C->>C: Draw number with colored underline
            end
        end
    end
```

Direct imports relevant to this control and its history boundary follow.

```mermaid
flowchart LR
    E[smsengine/gui/editor] --> T[editor/tiles]
    E --> H[smsengine/history]
    T --> H
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> P[frontend/tilepreview]
    T --> A[romkit/tile]
    P --> A
    P --> U
```

### Supporting checks

Focused Go tests passed in tiles and editor for inspector headers, drawing, assignment with identical colors, Pencil gestures, shared history and saved artwork. The permanent TestShowPaletteSlots checks both hit targets, held input, release, zoom modes, Sprite and Background at both widths. EditRevision and CaptureHistory stayed unchanged. The full Tiles package passed. S03 and S04 verify the rendered 2× to 3× transition.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a permanent regression for checkbox and label input, one toggle per press, unchanged history and marker visibility at 2×, 3× and in Sprite. | gui/editor/tiles | Implemented | [TestShowPaletteSlots](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) passed for both widths. See [S03](S03.gif) and [S04](S04.gif). |
| R02 | Workflow | Keep the remembered checkbox value and show a Sprite-specific hint saying “Slot markers are hidden in Sprite. Switch to Background to see them.” | Tiles | Implemented | The [contextual hint](../../../../internal/smsengine/gui/editor/tiles/palette_choices.go) fit in [S03](S03.gif) and [S04](S04.gif). |

## File review

Does the blue and gold distinction work at 1× and 2×? Does the Sprite hint in S03 and S04 explain the checked state clearly?

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement that” · Added permanent input and marker tests and verified the Sprite hint in S03 and S04.
