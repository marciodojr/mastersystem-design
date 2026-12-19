# M116 · Paint pixel rectangle

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Paint a 4 × 4 pixel rectangle across a seam between two occurrences of a gem. Leave a third identical occurrence unchanged and undo the fill in one step.

## Starting point

- Revision `3fe2faba` · With the local Fit tooltip and regression tests. Linux Xvfb, private library and separate gotiles copies. A gopickuproom copy is the replacement project.
- Use a 3 × 1 sheet referencing ID 1 three times. Mirror the middle cell horizontally. Start clean with no selection, empty history and primary index 1. Zoom to see each pixel. Retain the initial manifest.

## Control

Editor → Select pixels (M), drag from (6,2) to (9,5) inclusive or in reverse, then Fill via the toolbar, G or Enter. Fill requires an active selection.

## Expected behavior

Fill selected pixels across a tile boundary in one action.

Selection and cancellation leave artwork untouched. Fill writes only the 16 displayed pixels, including the mirrored side. Preserve the outline through Undo and Redo. One Save persists both changed occurrences. The original pattern, third cell, map and palettes must remain unchanged.

## Validation method

S01 at 1160 × 820 uses a forward drag, toolbar Fill, denied Save, retry and close. S02 at 848 × 620 reverses the drag, uses Enter and tests replacement. Repeat with G, pause, Undo and Redo. Compare the full project before Save and exact displayed indices afterward. Branch after undoing a later Clear, cancel then confirm discard and reopen. Use xdotool and paced window captures.

S03 repeats the compact route using a zoom anchor that keeps the full gem visible. The yellow ring marks the pointer. Source and destination coordinates are zero-based.

S04 and S05 repeat the hover, selection, Fill and history steps at compact and wide sizes with the new disabled hint.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S03 select the same 16 pixels in opposite directions. S02 records a missed target in the capture script. |
| Undo | Pass | One Undo restores both original occurrences while keeping the selected rectangle. |
| Redo | Pass | Redo restores the fill. Undoing a later Delete and painting a new mark replaces the discarded branch. |
| Save | Pass | S01 retains the initial bytes when saving is denied, then retries. Both successful runs match the full expected file. |
| Discard changes | Pass | S01 exercises close and S03 project replacement. Cancelling returns to Tiles. Confirming discards the later Pencil mark. |
| Runtime calls | Pass | The recordings and temporary repeat test agree with the command and history paths below. |
| Package imports | Pass | Direct edges checked with go list for editor and editor/tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 and S03 show Fill disabled until a selection exists. The dashed selection outlines the area before and after the edit. |
| Repeated work | Repeating Fill captures and compares 16 indices again. Unchanged pixels skip finishPixels. The repeat test confirms no extra revision or stored cells. |
| Undo unit | Both affected cells undo together. Dragging and cancelling do not make asset edits. Shared search history tested separately. |
| Repeated activation | The toolbar or Enter followed by G and a pause gives one visible edit. The direct test issues Enter and G consecutively. |
| Cancellation and focus | Escape during drag clears the draft. After cancelling discard, M selects the pixel tool. OS focus loss was not exercised. |

## Scenarios

### S01 — Forward drag and toolbar Fill at 1160 × 820

**Steps** Hover and try Fill with no selection. Click Select pixels. Cancel the first drag with Escape, repeat it and click Fill. Press G, pause, undo and redo. Temporarily deny writes to the directory for Save, restore access and retry. Clear, undo, deselect and draw a new mark. Try Redo. Cancel close, verify M responds, then close and discard. Reopen the sheet.

![Toolbar fill across the mirrored seam, history, rejected Save and recovery](S01.gif)

**Result** Pass. Only the selected 16 pixels changed. The failed save left the original file intact. The successful save produced two sheet-only patterns. The unchanged neighbor retained ID 1. One Undo removed the entire fill despite the repeated action.

### S02 — Initial reverse drag at 848 × 620

**Steps** Use M and reverse the drag. Try Enter and G, then the history, Save and replacement sequence.

![The starting pointer misses the bottom edge of the zoomed gem](S02.gif)

**Result** Partial. The zoom anchor clipped the top of the artwork. The script misidentified its origin and started below the sheet. No selection formed and no fill was saved. The file stayed unchanged. S03 corrects the capture coordinates.

### S03 — Reverse drag and Enter at 848 × 620

**Steps** Zoom nearer the viewport center, cancel the first drag and then drag from (9,5) to (6,2). Press Enter, repeat with G, undo, redo and save. Branch as in S01. Cancel project replacement, check M, then confirm replacement. Reopen the original.

![Reverse selection, Enter fill and project replacement](S03.gif)

**Result** Pass. The selected area and saved indices match S01. The second occurrence kept its horizontal flip. The original pattern and the replacement project were unchanged.

### S04 — Compact Fill guidance at 848 × 620

**Steps** Hover disabled Fill, try it, press M, cancel a drag, select in reverse and hover again. Press Enter then G. Undo and redo.

![Compact disabled and enabled hints with keyboard Fill](S04.gif)

**Result** Pass. The unavailable hint now reads “Select pixels or tiles to fill [G] · Unavailable”. The active hint retains Enter and Shift+click guidance. One Undo removes the fill.

### S05 — Wide Fill guidance at 1160 × 820

**Steps** Repeat S04 using the toolbar for selection and Fill with a forward drag. Repeat with G and check Undo and Redo.

![Wide Fill guidance and undo boundary](S05.gif)

**Result** Pass. Both hints fit, and the repeated action left one edit. Neither run wrote the project.

## Code and packages

This is a static trace checked against recordings and tests. [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) and [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) route the drag to [selectShape](../../../../internal/smsengine/gui/editor/tiles/pixels.go). Release includes the final pixel. [toolbarInput and toolbarShortcut](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) share [tile.editor.fill](../../../../internal/smsengine/gui/editor/tiles/commands.go). The command requires a selection and rejects text focus or room preview. [applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) compares displayed indices before calling [finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go). [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) delegates in-bounds changes to [EditSheet](../../../../internal/romkit/tile/sheet_edit.go), which reverses the display transform before storing each changed occurrence.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant R as ROMKit
    W->>T: Drag selection across two cells
    alt Escape before release
        T->>T: Restore previous selection
    else Release
        T->>T: Keep selection without project revision
        W->>T: Click Fill or press Enter or G
        alt Disabled or no changed pixel
            T->>T: Skip project commit
        else Changed rectangle
            T->>R: PaintSheet and EditSheet
            R-->>T: Two independent occurrences
            T-->>W: One revision
            W->>T: Undo or redo with selection retained
            W->>W: Retry failed Save or discard later draft
        end
    end
```

Direct imports are shown below. The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go), [close](../../../../internal/smsengine/gui/editor/workspace.go) and [discard confirmation](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> E[internal/edit]
    T --> R[romkit/tile]
```

The file comparison uses displayed x for the left cell and 15 − x for the flipped cell. The saved project must match the baseline with IDs 2 and 3 assigned only to the changed positions, their new stored indices and the next ID advanced to 4. The original pattern stays intact. Temporary manifest snapshots check each captured frame.

[Selection across a seam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [Fill preservation](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) and [orientation](../../../../internal/romkit/tile/sheet_edit_test.go) passed. Repeat with `EGL_PLATFORM=x11 go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/romkit/tile -run 'PixelRectangleAcrossSheetSeam|FillActionPreservesSelection|SheetEditOrientations|SharedSearchHistory|CancelTileToggleDrag'`. A temporary Go overlay also issued Enter and G, compared history snapshots and verified one revision and exactly two stored patterns.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend the existing seam test with consecutive Enter and G actions. Assert a single revision, unchanged history snapshot on repeat and two stored patterns. | Tiles tests | Implemented | [Permanent seam test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed in both directions. The temporary probe passed. Keep the check alongside both drag directions. |
| R02 | Workflow | When Fill is unavailable because nothing is selected, show “Select pixels or tiles to fill” in its tooltip. Keep the existing shortcut and outline guidance when enabled. | Tiles toolbar | Implemented | [Hint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) verified in [S04](S04.gif) and [S05](S05.gif). S01 and S03 show the disabled hint describes activation without explaining how to enable it. |

## File review

Would the selection prompt make it clear how to enable Fill? Please comment on R01 and R02.

**Reviewer notes**

**Feedback log**

F01 · Chat · “continue” · Treated as direction to proceed with R01 and R02. No separate file comments. Follow-up verified in S04 and S05.
