# M116 · Saved area indicator

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Predict what Save will retain after growing a one-tile drawing up and left, then erasing its new outer mark.

## Starting point

- Revision `9b59f209` · Clean desktop build of 9b59f20. Xvfb and private library per run. Use disposable gotiles and gopickuproom projects.
- Duplicate the first gem into Gem 2 as a 1 × 1 sheet with tile ID 2. Open clean with empty history and record starting JSON. Select Gem 2 and zoom five wheel steps.

## Control

Tiles Editor canvas. The saved area indicator is passive. Inspect the dimensions beside the sheet title, edge contrast and the tile set card during Pencil, Eraser, history and reload.

## Expected behavior

Paint once in an arbitrary tile. Extend up and left, undo and compare the shading and header tooltip count with the saved cells.

A mark inside must keep 1 × 1. A second mark two tiles left and one up should create a 3 × 2 matrix in one step. Erasing that mark must retain all six cells. F01 keeps the shading and adds a count on hover. No extra outline is required.

## Validation method

S01 at 1160 × 820 tests denied Save, retry and close. S02 at 848 × 620 tests replacement. Click (1,7), then (−11,−4) relative to the initial tile. Check sizing after release, Undo, Redo and erasure. Save, branch after Undo, cancel and confirm discard, reopen and compare JSON, IDs and blank margins. Use xdotool and paced real-window GIFs.

S03 at 848 × 620 reuses a copy of the saved S02 sheet. Compare Background and Sprite with tile boundaries off. Hover the header for its tooltip and verify no disk edit.

S04 and S05 check the new tooltip for one and six tiles, erasure, history and Sprite preview with boundaries hidden. No Save is requested during these runs.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S04 and S05 show the saved tile count above the shaded sheet in both preview modes. |
| Undo | Pass | S01 and S02 return to 1 × 1, keeping the inside mark. Undoing Eraser restores the outside mark at 3 × 2. |
| Redo | Pass | Growth and erasure reapply independently. Painting after Undo replaces the later draft branch. |
| Save | Pass | S01 failed with write access removed and retried successfully. Both complete project files matched the expected six cells. |
| Discard changes | Pass | S01 close and S02 replacement returned to the editable draft on cancellation. Confirming and reopening preserved the saved bytes. |
| Runtime calls | Pass | Observed sizes agree with the gesture and commit paths below. |
| Package imports | Pass | Direct imports verified with go list for editor and editor/tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | During press the mark previews outside the sheet. The header changes on release. The dirty dot records unsaved changes separately. |
| Repeated work | S03 toggles boundaries off and on across a pause. No file change. Drawing the header reads existing dimensions and does not allocate sheet cells. |
| Undo unit | One Pencil release grows the sheet. Erasure is a separate step. The passive indicator has no history. Shared search history tests also passed. |
| Repeated activation | No independent activation or shortcut for the indicator. S01 and S02 run consecutive Undo and Redo cycles without duplicate growth. |
| Cancellation and focus | The indicator cannot take focus. Both discard prompts return to Tiles on Escape. OS focus loss during a stroke was not tested. |

## Scenarios

### S01 — Grow, erase and retry Save at 1160 × 820

**Steps** Follow the two marks above. Undo and redo expansion. Erase the new top-left mark, undo and redo. Remove write access to the folder for Save, restore it and retry. Paint, undo, branch and attempt Redo. Cancel close, then close and discard. Reopen Gem 2.

![Wide header tracks growth and keeps the erased margin through Save and reopen](S01.gif)

**Result** Pass for data and history. The pixel at index 57 in Gem 2 changed from 0 to 1. The original sheet cell retained ID 2 at column 3, row 2. Five new blank cells occupied the rest of the matrix. The failed Save kept the initial bytes. Retry matched the entire expected JSON.

### S02 — Grow, erase and replace the project at 848 × 620

**Steps** Repeat the growth and erasure, save normally and branch. Cancel opening the other project, press M to verify the editor responds, then confirm replacement. Reopen the original.

![Compact window retains the six cells after erasure and project replacement](S02.gif)

**Result** Pass for data and history. Same six cells, IDs and indices as S01. The header stayed at 3 × 2 through erasure. Replacement discarded only the post-save branch.

### S03 — Identify blank saved cells without tile boundaries at 848 × 620

**Steps** Hover the header, turn off Tile boundaries, switch from Background to Sprite, then restore Background and the grid.

![Black and checkerboard sheet interiors against the blue-gray canvas](S03.gif)

**Result** Partial. The black rectangle in Background and the checkerboard in Sprite both distinguish the sheet from the unused blue-gray area in this fixture. The tooltip repeats the title and dimensions. No separate gold edge or explanation of blank cells appears. The file stayed unchanged.

The [prototype](../114-tiles-tab/full-set.md) proposed a gold dashed **sheet perimeter**. The [removed yellow marker](../115-rectangle-selection/review.md) followed one active tile. They serve different purposes. No outline was added in this review.

### S04 — Confirm the count at 1160 × 820

**Steps** Hover the title of the one-tile sheet. Grow it two columns left and one row up, erase the outer mark, undo and redo the erasure. Hide tile boundaries and hover again in Background and Sprite.

![The wide tooltip changes from one to six tiles and retains six through erasure](S04.gif)

**Result** Pass. At 6× the tooltip showed one tile initially and six after growth. Erasing, undoing and redoing kept the count at six. Both previews kept their existing shading. Disk stayed unchanged.

### S05 — Confirm the count at 848 × 620

**Steps** Repeat S04 in the compact window at 4×. Check the entire tooltip with the grid off in both previews.

![The compact tooltip fits and explains that blank tiles are saved](S05.gif)

**Result** Pass. The full count and sheet title fit in both modes. The indicator remained passive and the file stayed unchanged.

## Code and packages

Static trace checked against S01–S05. On hover, sheetTitleHint counts actual sheet cells, including blanks and excluding trailing padding. It uses [generated label definitions](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) and retains the title and group list. [layout](../../../../internal/smsengine/gui/editor/tiles/layout.go) adds drawing margins. [drawTileCanvas](../../../../internal/smsengine/gui/editor/tiles/canvas.go) draws the sheet, unused space, optional grid and header. [startStroke and dragStroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go) buffer nonzero Pencil marks outside the matrix until release. [finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go) sends those marks to [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). Existing cells keep their IDs. Empty cells fill the rectangle. [RestoreHistory](../../../../internal/smsengine/gui/editor/tiles/history.go) reloads the sheet. The workspace handles [Save](../../../../internal/smsengine/gui/editor/assets.go), [close](../../../../internal/smsengine/gui/editor/workspace.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant R as ROMKit
    W->>T: Hover canvas title
    T->>T: Format cell count without changing history
    W->>T: Pencil press outside the sheet
    T->>T: Preview mark with existing dimensions
    alt Cancel
        T->>T: Drop draft and retain bounds
    else Release
        T->>R: PaintSheet with outside coordinates
        alt Invalid growth
            R-->>T: Error, reload original
        else Valid rectangle
            R-->>T: New cells and preserved original IDs
            T->>T: Reload, show dimensions and dirty dot
            T-->>W: One edit revision
            W->>T: Restore dimensions on Undo or Redo
            W->>W: Save matrix or discard later changes
        end
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    T --> U[frontend/ui]
    T --> V[frontend/tilepreview]
    T --> R[romkit/tile]
```

Focused checks passed with `EGL_PLATFORM=x11 go test -count=1 ./internal/romkit/tile ./internal/smsengine/gui/editor/tiles -run 'PaintSheet|SheetGrowth|SheetCanvasFits|SheetTabs|Navigation|Clipboard|Paste|SharedSearchHistory|ModeCommands'`. See [growth history](../../../../internal/smsengine/gui/editor/tiles/groups_test.go), [working margins](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) and [growth limits and group coordinates](../../../../internal/romkit/tile/sheet_paint_test.go).

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Keep the current shading and dimensions. Add “Save includes all 6 tiles, including blank tiles” to the header tooltip using the actual count. Leave the canvas free of an extra outline. | Tiles | Implemented | [Header tooltip](../../../../internal/smsengine/gui/editor/tiles/canvas.go) verified in [S04](S04.gif) and [S05](S05.gif). |
| R02 | Code | Extend the existing growth history test through erasing the outer mark, undoing and redoing it. Assert the six cells and original ID survive. | Tiles tests | Implemented | [TestSheetGrowthHistory](../../../../internal/smsengine/gui/editor/tiles/groups_test.go) and [TestSheetTitleGroups](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed, including padding and group names. |

## File review

The accepted design keeps shading and explains the saved cell count on hover.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “continue with the suggestions and the recomendation.” Implemented both suggestions without adding an outline. See S04 and S05.
