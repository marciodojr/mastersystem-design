# M114 · Floating labels

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed

## Process

Discover a drawing tool, check its availability and shortcut, and follow the label as focus moves from the sheet to panels and a modal. Use real edits to distinguish hover from activation.

## Starting point

Build revision `3adb58a` plus the reviewed workspace and dialog changes with `go build -o /tmp/smsengine ./cmd/smsengine`. Use a new Linux Xvfb display, temporary home, empty library and copy of romkit/examples/gotiles for each run. Launch `/tmp/smsengine project open --library-dir LIB A`. Begin in Tiles with the clean gem at default zoom, Pencil, ink 1 and no history.

## Control

The shared floating label shown over controls. The label should describe the visible target and follow the pointer without becoming an edit itself.

## Expected behavior

Show the action and available shortcut, distinguish unavailable actions and give labeled controls additional context. Clear the old hint on pointer exit, capture and modal entry. Keep labels in the window. Hover must not alter project data, selection or history.

## Validation method

- S01 at 1160 × 820 and S02 at 848 × 620. Hover Tiles, unavailable history, Save and Pencil. Leave the toolbar, paint, inspect and use Undo and Redo, then save. Check the search field, sheet preview and grip, drag the grip and move away. Add a second stroke, request close while hovering a toolbar control and inspect Cancel and Discard changes. Confirm discard and reopen the saved gem.
- S03 and S04 at the same two sizes. Check palette dropdown rows, clipping, swatches and the compact overflow menu. Inspect Import artwork controls. Check unavailable Uncrop in the separate inventory. Use a Zenity stand-in for the [backdrop pilot](../114-set-backdrop/review.md#starting-point) PNG. Expect no file change.
- Record paced X11 snapshots and manifest copies. Compare saved data after closing. Support the desktop runs with a control inventory and focused tests.

S05–S09 use the local hint changes and the same PNG as S03. The reruns used separate displays sequentially with extra time for startup and drawing. All five Go packages passed under Xvfb (uigen, frontend/ui, editor, editor/tiles and editor/shell). The generated files passed the consistency check. Exactly eight captions changed per size across the repeated probe.

The [caption inventory](inventory.md) records 237 pointer samples including negative checks. Focused Go tests passed under Xvfb in frontend/ui, editor and editor/tiles using the filter `Hint|Cursor|CloseCancel|ReplacementCancel|TilesSaveFailureRetry|SheetSearchAndPaintShareHistory|ImportComparison|ImportKeyboard|Toolbar|Overflow|Dropdown`.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S07 and S09 show shortcut labels and draft-specific confirmations. The reviewer kept the S04 placement. |
| Undo | Pass | S01 and S02 frame 9 reverses the stroke after hovering Undo. |
| Redo | Pass | Frame 11 restores the stroke after hovering Redo. |
| Save | Pass | First manifest change at frame 13 in both runs. Only pixel 36 changed from ink 4 to 1. |
| Discard changes | Pass | Frame 26 reopens the first save with the second stroke gone. |
| Runtime calls | Pass | Traced cursor dispatch through drawing and compared history snapshots after each sample. |
| Package imports | Pass | Checked direct dependencies with go list against the diagram below. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Moving from unavailable Save to Pencil replaces the hint with the tool and B binding. |
| Repeated work | Undo and Redo reflect the available operation on successive visits. |
| Undo unit | Hover adds no step between drawing and reversing the stroke. |
| Repeated activation | Dragging the grip out and back hides the hint during capture. |
| Cancellation and focus | Escape dismisses lists. Opening the close warning clears Save under the stationary pointer. |

## Scenarios

### S01 — Follow a stroke through save and discard at 1160 × 820

**Steps** Hover Tiles, Undo, Save and Pencil. Leave the toolbar, paint, hover and use Ctrl+Z and Ctrl+Y, then save. Inspect search and preview, resize twice, paint again and request close over Save. Hover both choices, press Enter and reopen.

![Standard workspace showing hover, history, grip capture and close](S01.gif)

**Result** Pass. The grip hint disappears during the drag. The warning replaces the background hint and the saved stroke survives.

### S02 — Repeat the edit at 848 × 620

**Steps** Repeat S01 with the compact toolbar. Check the bottom edge while moving from search to the preview and grip.

![Compact workspace showing the same edit and reopen](S02.gif)

**Result** Pass. The sheet hint stays inside the window. Both drags and the close warning suppress the previous hint. The reopened file matches S01.

### S03 — Inspect palette and Import at 1160 × 820

**Steps** Open Map colors, hover its row and press Escape. Move across the ink cells. Open Import with the fixture, hover the name, Crop and Apply, then move away.

![Palette list, ink labels and artwork controls](S03.gif)

**Result** Pass for these targets. The row says “Choose Map colors” and swatches explain both mouse buttons. No project file changed.

### S04 — Check clipping and overflow at 848 × 620

**Steps** Repeat S03. Move just below the visible swatches and open More actions. Hover Zoom in, dismiss the list and continue into Import.

![Compact inspector edge and Zoom in overflow hint](S04.gif)

**Result** Pass for the sampled interactions. The clipped swatch stops responding outside its panel. The Zoom in hint shows the bindings below the row, covering another menu choice while visible. No project file changed.

### S05 — First standard draft check at 1160 × 820

**Steps** Open Import, hover history and selection, change the backdrop, undo and redo, cancel closing, then discard the draft.

![First standard run with late startup frames](S05.gif)

**Result** Partial. Startup frames were blank and the first history hint was missed. See S09.

### S06 — First compact draft check at 848 × 620

**Steps** Paint first, then repeat S05 with unsaved project work.

![First compact run with delayed drawing](S06.gif)

**Result** Partial. Several captures preceded the redraw and the intended backdrop edit was missing. See S07.

### S07 — Keep project work at 848 × 620

**Steps** Paint a pixel. Open Import, hover both unavailable history buttons and both selection tools. Expand Palette, select green and set the backdrop. Hover Undo, press Ctrl+Z, hover Redo and press Ctrl+Y. Request close, hover Cancel and press Esc. Click Import’s Cancel, inspect both choices and press Enter.

![Compact draft history, combined warning and discard import](S07.gif)

**Result** Pass. Frames 5–8 include the four bindings. Frames 12–15 reverse and restore green. The combined warning and import warning describe what Cancel keeps. Discard import returns to the edited sheet with Unsaved visible. The disk copy stayed unchanged.

### S08 — Check the artwork-only warning at 1160 × 820

**Steps** Start with the clean sheet, set a green backdrop, reverse and restore the edit, request close and cancel. Open the import warning.

![Standard draft run interrupted after opening the second warning](S08.gif)

**Result** Partial. The recording stopped after frame 16 before both final captions could be checked. See S09.

### S09 — Keep the artwork draft at 1160 × 820

**Steps** Repeat S07 on a clean project with the palette already visible. Cancel the artwork-only close warning and inspect both choices in the import warning.

![Standard draft shortcuts, close cancellation and discard](S09.gif)

**Result** Pass. Frames 4–7 show the bindings. Frames 10–13 show draft history. Escape keeps green. Confirming Discard import returns to the clean sheet without writing the project.

## Code and packages

[Workspace drawing](../../../../internal/smsengine/gui/editor/draw.go) tracks the pointer for one frame. [Cursor handling](../../../../internal/frontend/ui/cursor.go) maps it into each surface. [Hint rendering](../../../../internal/frontend/ui/hint.go) checks clipping and capture and draws the final text in window coordinates.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles or Import
    participant U as Shared UI
    W->>U: TrackCursor
    W->>T: Draw visible controls
    T->>U: Check hover and set button hint
    opt Dialog open
        W->>U: Reset background hint and draw dialog
    end
    W->>U: DrawHint
    alt Captured or no target
        U-->>W: Skip label
    else Visible target
        U-->>W: Fit label to window and paint
    end
```

[Import drawing](../../../../internal/smsengine/gui/editor/import_draw.go#L71) calls [DrawImportTool](../../../../internal/smsengine/gui/editor/tiles/toolbar.go#L88). The button draws first to establish availability. The hovered tool then supplies its configured shortcut. [Dialog rendering](../../../../internal/smsengine/gui/editor/shell/dialog.go) selects [draft captions](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) after the shared dialog draws. [Import input](../../../../internal/smsengine/gui/editor/import_input.go) handles these bindings outside text fields. Hover ends at drawing. Actual edits use [history](../../../../internal/smsengine/gui/editor/history.go) and saving uses [asset persistence](../../../../internal/smsengine/gui/editor/assets.go).

```mermaid
flowchart LR
    E[editor] --> S[editor/shell]
    E --> T[editor/tiles]
    E --> U[frontend/ui]
    S --> U
    T --> U
    E --> I[frontend/interaction]
    S --> I
    T --> I
    U --> I
    E --> H[smsengine/history]
    T --> H
```

These are selected direct imports. The shared renderer has no project or history dependency. Tiles and shell own the action descriptions.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Use the configured shortcuts for draft Undo and Redo. Apply selection hints after drawing the button. Test the final text for all four controls at both widths, including unavailable history. | editor/tiles | Implemented | [Toolbar](../../../../internal/smsengine/gui/editor/tiles/toolbar.go#L88) and [inventory](inventory.md) verified in [S07](S07.gif) and [S09](S09.gif). |
| R02 | Workflow | Use “Keep editing without discarding changes (Esc)” for Cancel on artwork, combined close and discard import warnings. | editor/shell | Implemented | [Draft prompts](../../../../internal/smsengine/gui/editor/shell/dialog.go) checked in [S07](S07.gif) and [S09](S09.gif). |
| R03 | Workflow | Describe the scope of Discard import with “Discard the artwork draft and keep project edits (Enter)”. | editor/shell | Implemented | [Discard description](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) checked in [S07](S07.gif) and [S09](S09.gif). |
| R04 | Workflow | Place overflow hints beside the menu when space permits. | frontend/ui | Rejected | F03 retains current placement after reviewing S04. |

## File review

**Follow-up** Review [compact](S07.gif) and [standard](S09.gif) shortcuts and draft warnings. Does the new wording explain what remains when you cancel closing or discard just the import?

**Original questions**

- Should Import show the same shortcut hints as Editor when the canvas has focus?
- Do the proposed Cancel and Discard import descriptions make it clear which edits survive?
- In S04, would you prefer the hint beside the menu?

**Reviewer notes**

1. Import should show the same shortcut hints.
2. The cancel and discart import could be improved.
3. The hint is good where it is.

**Feedback log**

**F01 · Reviewer notes · S03 and S04 · R01**

> Import should show the same shortcut hints.

Restored the [four bindings](../../../../internal/smsengine/gui/editor/tiles/toolbar.go#L88). See [S07](S07.gif) and [S09](S09.gif).

**F02 · Reviewer notes · Import dialogs · R02 and R03**

> The cancel and discart import could be improved.

Updated [both descriptions](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml). Review [S07](S07.gif) frames 16 and 19–21 and [S09](S09.gif) frames 14 and 17–19.

**F03 · Reviewer notes · S04 · R04**

> The hint is good where it is.

Kept the existing placement in [S04](S04.gif).

**F04 · Chat approval · S07 and S09 · R01–R04**

> approved let's continue

Approved the revised Import hints and the unchanged overflow placement.
