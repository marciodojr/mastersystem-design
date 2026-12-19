# M116 · Pick color (`pick`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Sample the displayed ink of a mirrored gem and reuse that index in a different tile without changing the source.

## Starting point

Revision `3fe2faba` with local Fit, Fill, shared Brush size, Eraser and expansion spacing changes. Each Linux Xvfb run uses a separate home, library, gotiles copy and gopickuproom replacement. Use a clean 3 × 1 sheet repeating gem 1 with a horizontal flip on the middle occurrence. No selection or history. Primary 1, secondary 0, Brush size 1. Retain the opening manifest.

## Control

Tiles → Editor → Pick color (`tile.editor.pick`, I). With no selection, left-click for the primary ink or right-click for the secondary. Use Pencil (B) and the same button to apply it.

## Expected behavior

Sample a known pixel and paint the sampled index elsewhere. Displayed (10,2) maps to stored (5,2) in the mirrored gem, index 4. The unflipped coordinate would give 1. Sampling should affect only the chosen ink, leave the document clean and add no project edit. Only painting (3,7) should change index 0 to 4. Leave both neighbors, the shared pattern, map and palettes unchanged.

## Validation method

S01 at 1160 × 820 checks toolbar activation, left click, rejected Save and retry, then window close. S02 at 848 × 620 checks I, right click and project replacement. Use xdotool and paced captures. Try the empty margin, sample twice and pause. Paint, undo, redo and save. Make a new mark, undo it, branch and try Redo. Cancel then confirm discard and reopen. Compare the complete manifest against the expected project at each stage.

S03 and S04 repeat the wide and compact routes with the revised tooltip. Sample the mirrored pixel, paint and undo, then select it with M. Check the hint and right-click menu with Pick active. Dismiss the menu, clear the selection and check that normal guidance returns. Keep the initial file unchanged.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 changes L from 1 to 4. S02 changes R from 0 to 4. Both keep the opposite ink. S03 and S04 show the updated guidance for both buttons. |
| Undo | Pass | The first Undo removes the Pencil mark. Sampling alone creates no edit. |
| Redo | Pass | Redo restores the mark. After a later Undo, a different mark replaces the old branch. |
| Save | Pass | S01 retries a denied write. Both routes save the same single destination pixel. |
| Discard changes | Pass | S01 closes and S02 replaces the project. Cancel retains the draft. Confirm removes the later mark on reopen. |
| Runtime calls | Pass | The trace below distinguishes the sample from the later Pencil commit. A temporary test checks both mouse routes through UpdateAt. |
| Package imports | Pass | Direct edges checked with go list for editor and editor/tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The Painting swatch, index and L or R marker update on click. The tool remains active until B. |
| Repeated work | Each sample reads one displayed index. It returns before cloning pixels or starting a painting gesture. |
| Undo unit | Both samples leave the revision at zero. Painting creates one edit. Shared search history passed in separate checks. |
| Repeated activation | Two clicks and a pause retain the same ink. Clicking the empty drawing margin first does nothing. |
| Cancellation and focus | Sampling has no pending drag to cancel. M responds after cancelling discard. OS focus loss was not tested. |

## Scenarios

### S01 — Primary sample and toolbar at 1160 × 820

**Steps** Zoom, hover Pick color and click the icon. Left-click the empty margin, then (10,2) twice. Pause. Press B, paint (3,7), undo and redo. Deny directory writes and attempt Save. Restore access and press Ctrl+S. Paint (22,7), undo, paint (18,7) and try Redo. Cancel close, press M, close again, discard and reopen.

![Primary sampling from a flipped gem, painting, history and Save retry](S01.gif)

**Result** Pass. Painting shows L 4 and R 0. The first write failed without changing the file. Retry saved the new mark in the first gem. Discard removed the later change to the third gem.

### S02 — Secondary sample and keyboard at 848 × 620

**Steps** Hover Pick color, press I and repeat S01 using right-click for sampling and painting. Save normally. Repeat the branch sequence, cancel project replacement, press M, retry and discard. Reopen the first project.

![Right-click sample with I, secondary Pencil, history and replacement](S02.gif)

**Result** Pass. Painting shows L 1 and R 4. Right-click paints the same index at (3,7) as S01. Both saved projects match the complete expected data. The replacement project stays unchanged.

### S03 — Toolbar guidance at 1160 × 820

**Steps** Hover Pick color, click the tool, sample (10,2), paint (3,7) with B and undo. Press M and select (10,2). Hover Pick color, press I and right-click the selection. Press Esc to dismiss the menu and Esc again to clear the selection. Hover once more.

![Wide Pick color hints and clipboard menu](S03.gif)

**Result** Pass. With no selection the tooltip explains both inks. With a selection it explains the clipboard menu. Right-click opens Cut, Copy and Paste. Clearing restores the secondary ink hint. The saved file stayed unchanged.

### S04 — Keyboard guidance at 848 × 620

**Steps** Repeat S03 using I to select the tool and right-click to sample and paint before testing the selection menu.

![Compact Pick color hints and clipboard menu](S04.gif)

**Result** Pass. Both hints fit and retain I. Right-click opens the clipboard menu with the selection active. The normal hint returns after clearing. The saved file stayed unchanged.

## Code and packages

[SheetPixels](../../../../internal/romkit/tile/sheet_edit.go) orients the displayed cells when [openSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go) loads the sheet. The [toolbar](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) and [I shortcut](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) select the [same tool](../../../../internal/smsengine/gui/editor/tiles/commands.go). With no selection, [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) ignores empty margins, locates the active cell and passes the mouse button to [startStroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go). With a selection, a right-click can open the clipboard menu instead. The sample reads the index directly from the displayed cell. It does not search the palette for an RGB match.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant R as ROMKit
    T->>R: SheetPixels on open
    R-->>T: Displayed tile occurrences
    W->>T: Pick color or I
    alt Empty margin
        T->>T: Ignore click
    else Occupied cell, no selection
        T->>T: locateCell and read artwork.pixel
        alt Left click
            T->>T: Set selectedColor
        else Right click
            T->>T: Set secondary
        end
        T-->>W: No asset revision
    end
    W->>T: B and click another cell
    T->>R: finishPixels calls PaintSheet
    R-->>T: Updated destination
    T-->>W: One revision for Pencil
    W->>T: Restore on Undo or Redo
    W->>W: Save or discard the later mark
```

Direct imports below cover the read and paint paths. The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> E[internal/edit]
    T --> R[romkit/tile]
```

The expected manifest assigns ID 2 to the first occurrence only and advances the next ID to 3. Its sheet-only pattern copies gem 1 with offset 59 changed to index 4. The mirrored source, third cell, original pattern, palettes and maps stay identical. Compare each captured file to the opening bytes before successful Save and the saved bytes afterward.

Run `EGL_PLATFORM=x11 go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/romkit/tile -run 'PickMirroredInk|PickToolbarHint|PencilThickness|SheetStroke|StrokeNotifies|FilteredStroke|SharedSearchHistory|SheetEditOrientations'`. The [stroke](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [notification](../../../../internal/smsengine/gui/editor/tiles/changes_test.go) and [orientation](../../../../internal/romkit/tile/sheet_edit_test.go) tests passed alongside a temporary Go overlay that checked both inks, empty margin rejection, repeated sampling, clean history and secondary painting.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a permanent mirrored sampling regression covering both buttons, unchanged history and reuse with Pencil. | Tiles tests | Implemented | [TestPickMirroredInk](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed for both buttons. The mirrored coordinate distinguishes displayed index 4 from stored index 1 at the same local position. |
| R02 | Workflow | Extend the hint to “Pick color · Left for primary · Right for secondary” when no selection is active. With a selection explain that right-click opens the menu. Keep I. | Tiles toolbar | Implemented | [Toolbar hint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) and [hint regression](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) verified in [S03](S03.gif) and [S04](S04.gif). |

## File review

The updated tooltips appear in S03 and S04.

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement the suggestions” · Implemented R01 and R02. Verified with permanent tests and both follow-up recordings.
