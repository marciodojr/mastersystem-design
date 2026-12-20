# M115 · Toggle selection

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Both suggestions implemented · Follow-up recordings ready

## Process

Fill two separated gems in a single edit, then discard a later edit.

## Starting point

- Revision `7fda095` · Clean build on Linux using isolated Xvfb displays and private libraries.
- Copy gotiles to A and nest gopickuproom as B. Add Gem 2 with three copies of tile 1 (IDs 2–4, first indices 2–4, slot 0), Gem 3 and five Stone cards. Add a second palette named Red with entries 4 and 7 set to 12 and 3. Start clean on the first card without history or selection.

## Control

Tiles → Editor → Select tiles (tile.editor.select_tiles, Shift+M). Hold Ctrl (tile.toggle_selection) over the canvas with tile units active.

## Expected behavior

Ctrl-select disconnected tiles and check which cells receive an edit.

Show disconnected outlines. Toggling again removes a tile. Escape during drag restores the mask. Only Fill commits. Undo and Redo cover both outer cells together. Save keeps the middle tile and unrelated data intact.

## Validation method

S01 at 1160 × 820 checks failed save, retry and close. S02 at 848 × 620 checks replacement. Both use paced X11 captures, five zoom steps, rapid toggles and a pause, Fill, Undo, Redo, whole JSON comparison, branching and reopen.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05 and S06 restore the outer tiles with Ctrl still held. The tooltip shows the configured gesture. |
| Undo | Pass | One Ctrl+Z restored all three gems and cleared dirty state after Fill. |
| Redo | Pass | Ctrl+Y reapplied Fill. S01–S04 used a no-op pencil stroke. S05–S06 changed a middle pixel after Undo and Redo could no longer reapply Delete. |
| Save | Pass | S03 denied the first write by removing directory write permissions, verified unchanged bytes, restored permissions and retried. S03 and S04 reopened the expected JSON. |
| Discard changes | Pass | S03 cancelled close then discarded. S04 cancelled replacement then opened B. Both reopened A without the redone deletion. |
| Runtime calls | Pass | Recorded input and disk outcomes plus focused tests below. Internal sequence inferred from source. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01–S04 show two separate outlines before the drag. No project change yet. |
| Repeated work | Each drag update recomputes from the initial mask. No delayed filter or project write. Stroke start clones the pixel buffer even for selection. Allocation cost on large sheets was not measured. |
| Undo unit | S03–S04 show one Fill step. TestSheetSearchAndPaintShareHistory checks both orders of edits across search focus. |
| Repeated activation | S01–S02 sent two Ctrl clicks 215 ms apart after the failed cancel. The final outlines differed after a pause. Paced frames cannot establish how many presses reached the app. S03–S04 separated those clicks. |
| Cancellation and focus | Ctrl+Escape failed in S01–S02 and passed in S05–S06. Plain Escape restored both outer tiles. Dialog cancellation returned shortcuts to Tiles. OS focus loss mid-drag remains untested. |

## Scenarios

Open Gem 2 and zoom five steps. Select the left tile and Ctrl-click the right. Ctrl-drag from the middle to the right. Try cancelling before mouse release. Toggle the right tile twice, pause, press Enter, undo, redo and save. Expect only IDs 2 and 4 to contain 64 copies of index 1 each. Compare all JSON fields, attempt a history branch and discard the unsaved change.

### S01 — Cancel while holding Ctrl at 1160 × 820

**Steps** Click Select tiles. Keep Ctrl down through Escape and the two quick clicks. Test failed Save, retry, cancel close, then discard and reopen.

![The middle gem joins the selection and all three turn white](S01.gif)

**Result** Fail. After Escape the left and middle tiles were outlined. After the burst all three were selected. IDs 2, 3 and 4 were filled. All other fields matched.

### S02 — Cancel while holding Ctrl at 848 × 620

**Steps** Use Shift+M and the same modifier sequence. Cancel opening B once, then discard and switch projects. Reopen A.

![The left and middle gems receive Fill in the compact window](S02.gif)

**Result** Fail. Escape again left the left and middle tiles selected. After the burst those two remained selected. Only IDs 2 and 3 were filled.

### S03 — Release Ctrl before Escape at 1160 × 820

**Steps** Repeat S01 with Ctrl released before Escape, keeping the mouse down. Press Ctrl again and click twice with a pause between clicks.

![Escape restores the outer pair and Save succeeds after retry](S03.gif)

**Result** Pass. The right outline disappeared and returned. The two outer gems changed together. The saved project matched the expected object and remained byte-identical after discard and reopen.

### S04 — Release Ctrl before Escape at 848 × 620

**Steps** Repeat S02 with the S03 cancellation order and separated clicks. After switching to B, use M before reopening A.

![The center gem stays intact through Fill, replacement and reopen](S04.gif)

**Result** Pass. Only IDs 2 and 4 changed. The saved project matched the expected object and remained byte-identical after replacement and reopen.

### S05 — Cancel with Ctrl held after the fix at 1160 × 820

**Steps** On the working tree based on 7fda095 with R01 and R02, hover and click Select tiles. Keep Ctrl down through Escape. Remove and restore the right tile with separate clicks. Fill, undo, redo, deny Save, then retry. Delete, undo, deselect and paint sheet pixel (11, 2) from index 7 to 1. Attempt Redo, cancel close, then close with discard and reopen.

![The tooltip explains Ctrl-click and Escape restores both outer tiles](S05.gif)

**Result** Pass. The correct mask returned before Fill. The saved JSON matched exactly. Redo left the new pixel and both white tiles in place. Discard removed only the unsaved edit.

### S06 — Cancel with Ctrl held after the fix at 848 × 620

**Steps** Repeat S05 using Shift+M after hover. Save directly, branch with the same middle pixel, cancel replacement once and switch to B with discard. Check keyboard input there and reopen A.

![The compact tooltip fits and the center gem survives Fill and reopen](S06.gif)

**Result** Pass. Both outer tiles filled and the center gem remained unchanged on disk. Redo preserved the new branch. Reopening A restored the saved version.

## Code and packages

The [gesture binding](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) reads Ctrl at stroke start. The [active gesture handler](../../../../internal/smsengine/gui/editor/tiles/editor.go) checks the [shell cancel binding](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml) using [exact modifier matching](../../../../internal/frontend/interaction/shortcuts.go). Before R01, Ctrl+Escape missed that branch. Mouse release retains the preview. R01 now ignores the primary modifier on a copy of the input when checking cancel during a selection gesture. Other shortcuts still receive the original input.

[selectShape and applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) use [ToggleCells](../../../../internal/edit/selection.go) and selectedPixel to exclude gaps. [finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go) submits the result. The [workspace](../../../../internal/smsengine/gui/editor/workspace.go) handles saving.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant E as edit
    participant R as ROMKit
    W->>T: Ctrl drag in tile units
    T->>E: ToggleCells with original mask
    E-->>T: Preview selected cells
    alt Escape with or without Ctrl
        T->>T: cancelStroke restores prior mask
    else Release without Escape
        T->>T: Keep preview
    end
    Note over T: Selection stops here until Fill
    W->>T: Enter
    T->>R: PaintSheet with masked edits
    alt Rejected
        T->>T: Reload sheet and show error
    else Accepted
        T->>T: commitSheet
        W->>W: Undo and redo the edit
        W->>W: Save or report failure and retry
        W->>W: Discard later edit on close or switch
    end
```

```mermaid
flowchart LR
    editor --> tiles
    tiles --> interaction
    tiles --> edit
    tiles --> tile[romkit/tile]
    tiles --> history
```

Checked the Imports field of go list for editor and editor/tiles. The graph omits unrelated dependencies. Passing checks include [TestEditorSelectionTools and TestBlankResizeAndSparseSelection](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [TestFillActionPreservesSelection and TestEmptyFillKeepsWand](../../../../internal/smsengine/gui/editor/tiles/commands_test.go), [TestSharedSearchHistoryAcrossModes and TestSearchDebounce](../../../../internal/smsengine/gui/editor/tiles/search_test.go) and [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go). The original direct cancellation test bypasses keyboard matching. TestCancelTileToggleDrag now drives UpdateAt with both release orders, checks clean history and verifies all 192 pixel indices after Fill.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Accept Escape with Ctrl held during an active selection drag. Keep global shortcut matching exact. Add an UpdateAt test for both release orders. | Tiles input | Implemented | [Cancel handling](../../../../internal/smsengine/gui/editor/tiles/editor.go) and [TestCancelTileToggleDrag](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed. [S05](S05.gif) and [S06](S06.gif) verify the restored selection. |
| R02 | Workflow | Mention Ctrl-click to add or remove tiles in the Select tiles hover label. | Tiles toolbar | Implemented | [Toolbar label](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) uses the [configured modifier](../../../../internal/smsengine/gui/editor/tiles/toolbar.go). Readable in [S05](S05.gif) and [S06](S06.gif). |

## File review

S05 and S06 show both changes.

**Reviewer notes**

**Feedback log**

F01 · Chat · “apply the suggestion” · Applied both pending items R01 and R02. See S05 and S06.
