# M116 · Select tiles (`select_tiles`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

**Resolved in S08 and S09.** Escape cancels an active selection drag in Editor and Import whether Ctrl is held or released. The earlier recordings retain the original failure.

## Process

Select two separated tiles by toggling an overlapping rectangle. Compare the same gestures in Editor and Import. Fill or clear the two outer tiles in one step and keep the mirrored middle tile unchanged.

## Starting point

- Revision `79a99beb`, clean application sources. Linux Xvfb with X11 EGL. Use disposable gotiles copies A, each with a nested gopickuproom copy B, a private library and a clean history. Start in Tiles with Pencil, primary ink 1 and no selection.
- Reuse the [Wand fixture](../116-editor-wand/review.md). Repeat tile 1 in slot 0 three times on a 3 × 1 sheet, flipping the middle cell horizontally. Pattern 1 is blue (4) except red (2) at row-major positions 29, 30, 31 and 36. Zoom five steps in Editor. For Import use a 24 × 8 opaque PNG of the same displayed pixels. A private picker script supplies that file. Enable Original size in Indexed.

## Control

**Tiles → Editor → Select tiles** (`tile.editor.select_tiles`, Shift+M) beside Select pixels. Compare the corresponding Indexed toolbar control (`tile.import.select_tiles`). Activate with no text field focused. Ctrl toggles the touched cells.

## Expected behavior

From tile 1 to 2, select an inclusive rectangle. Ctrl-drag across tiles 2 and 3. The overlap drops out and tile 3 joins. Cancel a drag to restore the previous region. A plain drag replaces it. Selection makes no edit. The first edit affects exactly 128 outer pixels. The center, shared source, palettes and B must stay unchanged. Editor owns project edits. Import stays in draft history until Apply.

## Validation method

For F01, S08 (1160 × 820) and S09 (848 × 620) repeat S06 on the revised build. Check the configured toggle and shortcut in Import. Cancel once with Ctrl held and once with Ctrl released. Both must retain the first pair. Retry once, delete the outer cells and exercise draft history without changing the project.

Capture paced X11 window states with pointer rings and one manifest snapshot per frame. Test rapid activation, pause, cancellation, Undo, Redo, branching, Save and both discard routes. Compare the full saved JSON against independently specified indices and IDs. Reuse the [tile rectangle review](../116-paint-tile-rectangle/review.md) for adjacent selection context.

- S01 at 1160 × 820 and S02 at 848 × 620 use the Editor button and shortcut. Replace the first fill with yellow after Undo. Deny a write and retry in S01. Discard a later deletion on close and on project replacement respectively.
- S03 and S04 repeat the selection on the corresponding Import canvases. Delete and restore the outer cells in the draft. The project must stay byte-identical.

- S05 repeats wide Editor using the button alone after the first rapid keyboard run switched to pixels. S06 uses the wide Import button alone and holds Ctrl through Escape. S07 releases Ctrl before Escape in compact Import, then presses Ctrl again for the retry. Use longer key holds and compare the highlighted unit before dragging.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S08 and S09 match S05. Both Ctrl states preserve the original region and retry selects the outer pair. |
| Undo | Pass | Editor restored the original strip in one step with the region retained. Import reversed a single draft deletion. |
| Redo | Pass | Editor reapplied white. After branching to yellow, Redo could not bring back white. Draft Redo restored the deletion. |
| Save | Pass | S02 saved on frame 26. In S05 the write failed safely on frame 26 and succeeded on frame 27. Both reopened with only the outer cells yellow. |
| Discard changes | Pass | Both prompts cancelled once and preserved the draft. Confirming close in S05 or replacement in S02 dropped the later deletion. |
| Runtime calls | Pass | The source trace and controlled input check explain the failed cancellation. |
| Package imports | Pass | Verified selected direct edges with go list. Both diagrams rendered with Mermaid 11.12. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Both editors shade whole cells while dragging. Both hints show the configured toggle and shortcut in S05, S08 and S09. |
| Repeated work | Crossing back over the same tile during the Ctrl drag recomputes from the press region. Pausing before painting left the mask unchanged. No performance timing was collected. |
| Undo unit | Only Fill or Delete changed artwork. [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) separately checks search and painting in both orders. |
| Repeated activation | The rapid Shift+M sequence ended in pixels in S01 and tiles in S02. The button-only S05 isolates the intended tool. No duplicate fills occurred. |
| Cancellation and focus | S06 reproduced the Ctrl-held failure without a tool shortcut. S08 and S09 confirm the fix for both modifier states. M worked after cancelling the Editor discard dialogs. |

## Scenarios

### S01 — Rapid Editor activation at 1160 × 820

**Steps** Hover and click Select tiles. Send three rapid M presses with Shift held. Drag from (13,5) to (2,2). Ctrl-drag from (10,3) to (20,4) via (8,7), try Escape and repeat. Use Enter, undo, redo and undo. Choose yellow (5), press G, try Redo, undo and redo. Deny writes, retry Save, delete, cancel close and finally discard on close. Reopen.

![The active button switches to pixels after the rapid input](S01.gif)

**Result** Partial. The button initially selected tiles but the rapid input ended in pixels. The saved drawing contained 76 yellow pixels across all three tiles. The observed mask matches the first pixel rectangle toggled with (8,4)–(20,7). This is a reconstruction of the result, not the intended coordinates. Input timing was not instrumented. S05 repeats the tile path without the burst.

### S02 — Editor shortcut and project replacement at 848 × 620

**Steps** Click Select tiles, press M, then send the same Shift+M burst. Repeat the selection, cancellation, retry and yellow history branch. Save with Ctrl+S. Delete, open B, cancel and press M. Open B again, discard, check M in B and reopen A.

![Two outer tiles filled together with project replacement and reopen](S02.gif)

**Result** Pass. The selection snapped to tiles. Escape restored tiles 1 and 2. The repeated Ctrl drag left tiles 1 and 3. The saved yellow fill affected exactly 128 pixels.

### S03 — Indexed toolbar and shortcut at 1160 × 820

**Steps** Open the PNG through Import, enable Original size, hover and click Select tiles, then press Shift+M. Repeat the reverse selection and Ctrl drag. Press Escape while holding Ctrl, release, retry and pause. Delete, undo, redo, undo and press Escape.

![Wide Import selection and draft deletion after a tool shortcut](S03.gif)

**Result** Partial. The preview used pixels after shortcut input. The second toggle returned to the original rectangle. The project stayed clean. S06 isolates the failure with tile mode visibly active.

### S04 — Indexed toggle at 848 × 620

**Steps** Repeat S03 with M before Shift+M. Compare the highlighted tool and the selected cells after each release.

![Compact Import keeps the toggled region on Escape and the retry selects the wrong pair](S04.gif)

**Result** Fail. Tile mode was active. Escape left the outer pair selected after release. Retrying toggled back to tiles 1 and 2. Delete cleared that pair in the draft.

### S05 — Editor button and save retry at 1160 × 820

**Steps** Use only the toolbar button. Select tile 3, replace it by dragging from tile 2 to 1, then Ctrl-drag across 2 and 3. Hold Escape for 650 ms before releasing the mouse with Ctrl still down. Retry the drag, execute the S01 fill and save sequence, discard and reopen.

![Editor restores the first pair on cancellation and saves only the outer pair](S05.gif)

**Result** Pass. Editor restored the first pair before mouse release. The retry selected only the outer tiles. The permission failure kept the dirty state. The retry saved the expected drawing and the later deletion was discarded.

### S06 — Indexed button with Ctrl held at 1160 × 820

**Steps** Enable Original size and use only the toolbar button. Repeat the S05 selection steps. Check the preview during Escape, release and retry. Delete, undo, redo, undo and clear the selection.

![Import retains the pending toggle through Escape while Ctrl remains down](S06.gif)

**Result** Fail. Frames 14 and 15 show that Escape and release kept the outer cells. The retry reversed the toggle. Delete cleared the first pair. Draft Undo and Redo worked.

### S07 — Release Ctrl before Escape at 848 × 620

**Steps** Repeat S06, releasing Ctrl just before Escape and pressing it again before mouse release. Retry, Delete, undo, redo, undo and clear the selection.

![Releasing Ctrl before Escape restores the prior pair in compact Import](S07.gif)

**Result** Pass. Release restored tiles 1 and 2. The retry selected tiles 1 and 3, leaving the mirrored middle intact during Delete. No project data changed.

### S08 — Import cancellation after the fix at 1160 × 820

**Steps** Hover Select tiles, then repeat S06. During the first Ctrl-drag press Escape with Ctrl held. Cancel a second drag after releasing Ctrl. Retry once, Delete, undo, redo, undo and clear the selection.

![The wide Import hint and cancellation with Ctrl held and released](S08.gif)

**Result** Pass. The hint included Ctrl-click and Shift+M. Frames 14–15 and 18–19 retained the first pair. The final toggle selected the outer tiles once. The draft deletion left the center unchanged.

### S09 — Compact Import after the fix at 848 × 620

**Steps** Repeat S08 on the compact canvas. Check that both key labels fit and the middle tile survives the deletion and history sequence.

![The compact hint and successful cancellation followed by a single toggle](S09.gif)

**Result** Pass. Both cancellations restored tiles 1 and 2. The retry selected tiles 1 and 3. Undo and Redo affected only the draft. The project stayed byte-identical across all 56 follow-up frames.

**Supporting checks**

The original 202 frame snapshots matched the initial manifest or the saved bytes at the recorded boundary. In S02 and S05, compare the full original JSON with just these edits. Assign private IDs 2 and 3 to the outer occurrences, store 64 indices of 5 in each and set the next ID to 4. The middle cell retains ID 1 and its horizontal flip. B was unchanged throughout. No Import run used Apply.

The existing focused tests passed, including [grid bounds](../../../../internal/edit/grid_test.go), [TestCancelTileToggleDrag](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [TestImportSelectionScope and TestImportSelectionHistory](../../../../internal/smsengine/gui/editor/import_test.go). Before the fix, a temporary Go test overlay repeated the Import scope test with one selected cell. Press Ctrl on the second cell, send Escape with the mouse still down, then release. With Primary false at Escape the preview cleared and one cell remained. With Primary true the preview persisted and two cells remained, failing the assertion. The new [TestImportCancelTileToggleDrag](../../../../internal/smsengine/gui/editor/import_test.go) exercises both modifier states, retry and unchanged history. The full interaction, Tiles and workspace package tests passed.

## Code and packages

The recordings and complete manifests verify visible behavior and persistence. This source trace uses selected direct imports checked with go list. The calls were not instrumented.

- [Editor commands](../../../../internal/smsengine/gui/editor/tiles/commands.go) require editor focus. [startStroke and selectShape](../../../../internal/smsengine/gui/editor/tiles/pixels.go) record the prior region and use an eight-pixel step. [Import input](../../../../internal/smsengine/gui/editor/import_input.go) uses [previewSelection and commitSelection](../../../../internal/smsengine/gui/editor/import_draft.go) on the indexed grid.
- Both use [GridRectangle](../../../../internal/edit/grid.go) for inclusive cell bounds and [ToggleCells](../../../../internal/edit/selection.go) for Ctrl. Each preview starts from the original region. Editor can store a solid rectangle without a mask. Import keeps draft cells separate until release.
- [Editor gesture routing](../../../../internal/smsengine/gui/editor/tiles/editor.go) and [Import](../../../../internal/smsengine/gui/editor/import_input.go) now use [CancelGesture](../../../../internal/frontend/interaction/shortcuts.go) during selection drags. Only the configured toggle modifier is ignored for cancellation. Import drops the pending preview and retains the committed region.
- [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) sends changed cells to [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). The workspace observes the revision and owns [history](../../../../internal/smsengine/gui/editor/history.go), [save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go). Import Delete records local corrections only.

```mermaid
sequenceDiagram
    actor A as Artist
    participant T as Tiles Editor
    participant I as Import in workspace
    participant E as edit
    participant R as ROMKit
    A->>T: Select tiles or Shift+M
    alt Text input has focus
        T-->>A: Ignore tool shortcut
    else Editor ready
        T->>E: GridRectangle and optional ToggleCells
        E-->>T: Whole cells
        alt Escape during Ctrl drag
            T-->>A: Restore previous selection
        else Release
            T-->>A: Keep region without editing
            A->>T: Fill
            T->>R: PaintSheet
            R-->>T: Updated project
            A->>I: Workspace Undo and Redo
            I->>T: Restore checkpoint
            A->>I: Save and discard a later edit
        end
    end
    A->>I: Indexed Select tiles and Ctrl drag
    I->>E: GridRectangle and ToggleCells
    E-->>I: Preview cells
    alt Escape with Ctrl held or released
        I-->>A: Drop preview and keep original region
    else Release without cancellation
        I-->>A: Commit toggled region once
    end
    A->>I: Delete then Undo
    I-->>A: Restore draft without a project edit
```

The workspace node includes Import Artwork. Draft history is implemented in edit. Project history is a separate package.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    W --> E[internal/edit]
    W --> I[frontend/interaction]
    W --> A[romkit/artwork]
    T --> E
    T --> I
    T --> H
    T --> R[romkit/tile]
    H --> E
    H --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Make Escape cancel a pending Import toggle even with Ctrl held. Share the Editor modifier handling and add regression cases for both modifier states. | gui/editor and editor/tiles | Implemented | S08–S09 and [Import regression](../../../../internal/smsengine/gui/editor/import_test.go) pass. [Interaction test](../../../../internal/frontend/interaction/input_test.go) checks unrelated modifiers and original bindings. |
| R02 | Workflow | Use the Editor’s configured Ctrl toggle hint in Import, including the Shift+M shortcut. | Tiles toolbar | Implemented | S08 and S09 show the [shared hint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go). [TestSelectTilesHints](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) verifies the configured keys. |

## File review

Review the cancellation and hint in S08 and S09.

**Reviewer notes**

**Feedback log**

F01 · Chat, R01 and R02 · “implement the suggestions.” · Both implemented and verified. See the linked fixes above and recordings S08 and S09.

F02 · Chat, S08 and S09 · “approved let's continue” · Accepted. Proceed to Select pixels.
