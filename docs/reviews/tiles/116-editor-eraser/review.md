# M116 · Eraser (`erase`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

S01 and S02 record the original 1 px Eraser. S03 and S04 supersede that behavior. Both tools now use Painting → Brush size.

## Process

Erase part of a known horizontal line across two tiles, save it and discard a later erasure.

## Starting point

Revision `3fe2faba` with local Fit, Fill, Pencil size and expansion padding changes. Use Xvfb, isolated home and library directories, a fresh gotiles copy and a separate gopickuproom replacement per run. Set row 7 of gem 1 to eight copies of ink 1. Reference it three times in a 3 × 1 sheet with the middle cell flipped horizontally. Open clean in Background with no selection or history. Keep the original file.

## Control

Tiles → Editor → Eraser (`tile.editor.erase`, E). Set Brush size to 3 px first (formerly Pencil size). Activate Eraser by toolbar or keyboard. Hold the left button and drag. Release commits.

## Expected behavior

Erase a known line and check the replacement index. S03 and S04 should use the shared 3 px tip, with one revision for the full strip. In the original S01 and S02 only displayed x = 2 through 11 at y = 7 should change from 1 to 0. Those runs used a fixed one-pixel Eraser. Preserve other rows, the third occurrence, the source pattern, maps and palettes. Escape cancels a held stroke. Retracing zero adds no edit. Undo and Redo should each take one step.

## Validation method

S01 at 1160 × 820 checks the toolbar, forward drag, failed Save and retry, and close. S02 at 848 × 620 checks E, reverse drag and project replacement. Use xdotool and paced captures. Cancel once, repeat, retrace, pause, undo, redo and save. Check Sprite transparency and return to Background. Erase one more pixel, undo, branch and try Redo. Cancel and confirm discard. Reopen and compare the entire file with the expected indices and IDs.

S03 and S04 repeat the wide and compact routes with rows 5–7 initialized to ink 1. Set Brush size to 3 while using Pencil, switch to Eraser and drag at y = 6 from x = 2 to 11 or in reverse. Expect the shared square tip to erase exactly x = 1–12 across all three rows in one edit. Check the size and Eraser hints, cancellation, retracing, history, Save and discard.

S05 repeats the wide hover transition with a longer pause to check the size hint after switching tools.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both directions remove 36 pixels at 3 px in S03 and S04. The hover hint identifies index 0. The same pixels display the background color or a checkerboard depending on preview mode. |
| Undo | Pass | One Undo restores the complete strip after retracing it. |
| Redo | Pass | Redo removes the line segment again. A new erasure after Undo replaces the old branch. |
| Save | Pass | S01 and S03 check a denied write and retry. All four files match all expected indices and metadata. |
| Discard changes | Pass | S01 and S03 use close. S02 and S04 replace the project. Cancel preserves the draft. Confirm discards the later change. |
| Runtime calls | Pass | The stroke trace agrees with the captured transitions and temporary history assertions. |
| Package imports | Pass | Direct imports verified for editor and editor/tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The line disappears under the tip during drag. Escape restores it before release. |
| Repeated work | Retracing visits the same pixels. With no changed indices, release skips finishPixels. The temporary test confirmed an unchanged history snapshot. |
| Undo unit | One changed drag is one edit. The later single-pixel edits branch separately. Shared search history was checked in focused tests. |
| Repeated activation | S01 and S02 retrace in the opposite direction and pause. No second Undo is needed. A failed Save can be retried. |
| Cancellation and focus | Escape rolls back the draft. M works after cancelling discard. TestSheetEraseShortcuts checks Delete while search has focus. OS focus loss was not exercised. |

## Scenarios

### S01 — Forward erasure and close at 1160 × 820

**Steps** Zoom in and press + twice in Painting. Hover and click Eraser. At y = 7 drag from x = 2 through 8 to 11. Press Escape before release. Repeat without Escape and retrace in reverse. Pause, undo and redo. Deny directory writes, click Save, restore permissions and retry with Ctrl+S. Switch to Sprite and back. Erase (22,7), undo, erase (18,7) and try Redo. Cancel close, press M, close again, discard and reopen.

![Toolbar Eraser, index zero in both previews, save recovery and close](S01.gif)

**Result** Pass. Eraser stayed one pixel wide with Pencil at 3 px. Denied Save preserved the original file. The successful retry stored only the ten changed pixels in two new sheet occurrences. The third gem kept its full line after discard.

### S02 — Reverse erasure and project replacement at 848 × 620

**Steps** Set Pencil to 3 px, hover Eraser and press E. Reverse the endpoints in S01, cancel once, repeat, retrace, undo, redo and save. Check both previews and repeat the branch sequence. Open the replacement project, cancel discard, press M, retry and confirm. Reopen the original.

![Keyboard Eraser across a flipped tile, history, replacement and reopen](S02.gif)

**Result** Pass. The saved indices match S01. The original pattern, flip, third occurrence, palettes, map and replacement project were unchanged. The later unsaved gap disappeared on reopen.

### S03 — Shared 3 px tip and toolbar Eraser at 1160 × 820

**Steps** Set Brush size to 3 with Pencil active. Hover and click Eraser. Repeat S01 at y = 6, including cancellation, retrace, Undo, Redo, denied Save and retry, both previews and close. The later marks at y = 7 extend to the edge of the sheet.

![Wide Eraser follows Brush size across a mirrored seam](S03.gif)

**Result** Pass. The erasure spans three rows and 12 columns. Undo restores the strip. The saved sheet remains 3 × 1. The Eraser hint explains Sprite transparency. The wide recording still showed the previous hint when the pointer moved over the size value. S04 captures the size hint.

### S04 — Shared 3 px tip and E at 848 × 620

**Steps** Repeat S02 at y = 6 with the shared size. Hover the size value, drag in reverse and check the saved project after replacement.

![Compact Eraser uses the same size and restores the saved strip after discard](S04.gif)

**Result** Pass. The size hint names both tools. The reverse stroke matches S03. The third occurrence stays intact after discard, and the map and palettes match the starting project.

### S05 — Wide size hint after changing tools

**Steps** Set Brush size to 3, hover and activate Eraser, then pause two seconds over the size before moving onto the sheet.

![Shared size hint after selecting Eraser](S05.gif)

**Result** Pass. The wide hint reads “Pencil and Eraser · 3 × 3 px per click”. The outline covers the shared square. The saved manifest remained unchanged.

## Code and packages

The [toolbar](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) and [E shortcut](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) select the same [tool command](../../../../internal/smsengine/gui/editor/tiles/commands.go). This changes the active tool without painting. [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) begins a stroke on occupied artwork. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) handles Escape and samples the release position. In [pixels.go](../../../../internal/smsengine/gui/editor/tiles/pixels.go), startStroke overrides the ink with 0. Pencil and Eraser read the same session brushSize through tipBounds for both hover and drawing. dragStroke interpolates via [GridLine](../../../../internal/edit/grid.go) and checks selection membership and occupancy. Eraser cannot grow the sheet.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant E as edit
    participant R as ROMKit
    W->>T: Choose Eraser and press on artwork
    T->>T: Snapshot pixels and force ink 0
    loop Pointer changes cell
        T->>E: GridLine from last sample
        E-->>T: Visit each center along the drag
        T->>T: Write 0 inside the square tip and editable area
    end
    alt Escape
        T->>T: Restore original pixels
    else Retrace with no differences
        T->>T: Skip sheet commit
    else Changed release
        T->>R: finishPixels calls PaintSheet
        R-->>T: EditSheet returns isolated occurrences
        T-->>W: One revision
        W->>T: Restore history on Undo or Redo
        W->>W: Save or discard the later edit
    end
```

[finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go) delegates to [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) and [EditSheet](../../../../internal/romkit/tile/sheet_edit.go). The editor owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go). This is a static trace checked against recordings and tests. Direct imports below were verified with go list.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> E[internal/edit]
    T --> R[romkit/tile]
```

The expected manifest assigns sheet-only IDs 2 and 3 to the first two cells and advances the next ID to 4. Clone gem 1 for each new pattern. For S03 and S04 write 0 on rows 5–7 at stored columns 1–7 on the left and 3–7 in the flipped cell. For S01 and S02 write 0 to stored row 7 at columns 2–7 in the first and 4–7 in the second (15 minus displayed x). Compare the complete manifest to this expected project. Check each captured file against the initial bytes before successful Save and the saved bytes afterward.

Run `EGL_PLATFORM=x11 go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/romkit/tile -run 'Eras|PencilThickness|SheetStroke|StrokeNotifies|FilteredStroke|SharedSearchHistory|SheetEditOrientations|GroupFillAndBounds'`. The [shortcut](../../../../internal/smsengine/gui/editor/tiles/sheet_preview_test.go), [tip size](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [notification](../../../../internal/smsengine/gui/editor/tiles/changes_test.go) checks passed. A temporary Go overlay also asserted exact indices, cancellation, a single revision and two stored occurrences after a repeat, and history restoration.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add permanent Eraser coverage for cancelling and retracing a mirrored seam with a larger Pencil size. Check exact indices, one revision and unchanged history on repeat. | Tiles tests | Implemented | [TestEraserRetraceAcrossMirroredSeam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed with cancellation, retracing, Undo and Redo. |
| R02 | Workflow | Explain the preview difference in the Eraser hint. Use “Erase to index 0 · Transparent in Sprite preview” and keep E. | Tiles toolbar | Implemented | [Toolbar label](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) and shortcut verified in [S03](S03.gif) and [S04](S04.gif). |

## File review

The [Painting stepper](../../../../internal/smsengine/gui/editor/tiles/inspector.go) now controls both tools.

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement the suggestions, eraser must share the pencil size setting.” · Implemented R01 and R02 and shared Brush size. See S03 and S04.
