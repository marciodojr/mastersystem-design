# M117 · Selection header

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Inspect the size of a selection across a tile join. Fold and reopen Selection, then clear it and check how painting changes the active tile details.

## Starting point

Linux Xvfb with X11 EGL, b6900443 plus the preceding local M117 changes. Use the [Tile colors fixture](../117-tile-colors-header/review.md) with disposable gotiles A and nested gopickuproom B, private settings and library. Three cells share a two-ink pattern. The middle is mirrored. Cell slots are 0, 1, 0. Start clean in Background with Pencil at 1 px, ink 1 and no selection. Zoom five steps and fold Painting.

## Control

Tiles → Editor → Selection header (selection). Left-click its marker or text. No dedicated shortcut. Select all inside the panel is a separate action.

## Expected behavior

One press toggles the panel without changing the selection, drawing, inks or history. Dimensions should use the active selection unit. Active tile coordinates are one-based. Painting (20,4) in column 3 should increase the active tile from two to three inks, set offset 36 to index 1 on release and leave its neighbors and palettes unchanged.

## Validation method

S01 at 1160 × 820 selects pixels from (5,2) through (13,5), expecting 9 × 4 pixels. S02 at 848 × 620 selects whole tiles from (2,3) through (11,3), expecting 2 × 1 tiles and Mixed. Open, close and reopen. Clear the selection, paint, undo, toggle twice and redo. Deny Save and retry in S01. Save normally in S02. Undo a draft, branch and try Redo. Cancel discard, then confirm via Close or opening B. Reopen A and compare complete manifests and displayed pixels.

Paced X11 GIFs use 800 ms per frame. Rings mark pointer targets. Compare selected outlines and caption rows before closing and after reopening. Move over the third cell without clicking to distinguish the active tile from the pointer. Compare all 192 displayed pixel centers at unobstructed checkpoints. Check each recorded A manifest against its original bytes or the verified saved version. Compare B to its source.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Dimensions and active tile details matched. S03 and S04 verify the shortened hint after the clipping seen in S02. |
| Undo | Pass | One Undo removed the mark and changed the active tile from three inks back to two. |
| Redo | Pass | Redo restored the mark after two toggles. A new stroke replaced the undone draft. |
| Save | Pass | Denied Save left A intact. Retry and normal Save changed only the third cell, private pattern and next ID. |
| Discard changes | Pass | Escape preserved the branch. Confirming either discard path and reopening A restored the saved mark alone. |
| Runtime calls | Pass | Desktop captures and a temporary UpdateAt test exercise the header. The diagram follows the source. |
| Package imports | Pass | Direct package edges checked with go list. The header changes inspector state only. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The marker and body change together. Hover describes the next action. Moving onto the sheet without clicking leaves the active tile unchanged. |
| Repeated work | Pressing recomputes layout and scroll. Rendering the open details scans the active tile’s 64 indices. There is no deferred work. |
| Undo unit | The Pencil stroke enters history. Header toggles do not. TestSheetSearchAndPaintShareHistory covers search and drawing in shared history. |
| Repeated activation | Six press, hold and release cycles per size toggled once per press with two disconnected tiles selected. No competing shortcut targets the header. |
| Cancellation and focus | Escape cleared the selection and left the panel open. Pencil and Undo worked after header clicks. TestPencilGestureSwitchAndModal checks drawing interruption. |

## Scenarios

### S01 — Inspect a pixel rectangle at 1160 × 820

**Steps** Choose Select pixels. Drag from (5,2) to (13,5). Open Selection with the marker. Close and reopen with the title. Hover over the third cell. Clear with Escape, press B and paint (20,4). Undo, toggle twice and redo. Deny directory writes for the first Save, restore access and retry. Paint (18,5), undo, paint (17,5) and try Redo. Cancel Close, then confirm and reopen.

![Pixel dimensions, active tile details, drawing history, denied save and retry](S01.gif)

**Result** Pass. The panel retained 9 × 4 pixels. Hovering the third tile left column 1 active. Painting changed the details to column 3, row 1 and three inks. Undo restored two inks. All 42 disk snapshots and nine full canvas checks matched.

### S02 — Inspect a mixed tile rectangle at 848 × 620

**Steps** Choose Select tiles. Drag from (2,3) to (11,3) and repeat the header and drawing sequence. Save normally. After branching, open B, cancel the prompt and retry. Confirm discard and reopen A.

![Mixed tile dimensions, compact shortcut hint, project replacement and reopen](S02.gif)

**Result** Partial. The panel retained 2 × 1 tiles · Mixed. The last letter of “Esc deselects” lost its rightmost two pixels compared with S01. Dimensions and tile details fit. All 48 disk snapshots and nine full canvas checks matched. B stayed byte-identical to its source in both runs.

### S03 — Recheck the shortcut line at 1160 × 820

**Steps** Repeat the S01 pixel selection. Open, close and reopen Selection, hover over the third tile and clear with Escape.

![Full shortcut text and retained pixel dimensions in the wide panel](S03.gif)

**Result** Pass. The full text reads “Ctrl toggles · Del erases · Esc deselects”. The panel matched pixel for pixel before and after reopening. All 19 manifest snapshots matched the starting file.

### S04 — Recheck the compact hint at 848 × 620

**Steps** Repeat the S02 mixed tile selection and the S03 header sequence. Compare the hint with the wide view.

![Complete shortcut hint alongside the compact mixed selection details](S04.gif)

**Result** Pass. The last letter now ends at the same horizontal offset as in S03, with about 17 pixels remaining. The panel matched pixel for pixel after reopening. All 19 manifest snapshots matched the starting file.

## Code and packages

The [manifest](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) starts Selection closed. [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) routes the press to [inspect](../../../../internal/smsengine/gui/editor/tiles/inspector.go). The visible header branch returns before Select all can run. [DrawExpansion](../../../../internal/frontend/ui/expansion.go) draws the marker and next-action hint.

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant Inspector
    participant UI
    Artist->>Tiles: Press in inspector
    Tiles->>Inspector: Resolve clip and section bounds
    alt Visible left click on Selection
        Inspector->>Inspector: Toggle closed flag and adjust scroll
        Inspector-->>Tiles: Return before body actions
    else Held or clipped press
        Inspector-->>Tiles: Leave visibility unchanged
    end
    Note over Tiles,Inspector: No change to selection, project or history
    Inspector->>UI: DrawExpansion on next draw
    opt Expanded
        Inspector->>Inspector: Resolve dimensions or count and palette mask
        Inspector->>Inspector: Count distinct indices in active cell
        Inspector->>UI: Draw selection and tile details
    end
```

The selection label uses [selectedSlots](../../../../internal/smsengine/gui/editor/tiles/slot_controls.go) for the Mixed indicator. Rectangles show dimensions and disconnected selections show counts. The tile details use [locateCell](../../../../internal/smsengine/gui/editor/tiles/sheet.go) and the active cell’s displayed indices. The [shortcut text](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) is drawn on a single clipped line by [DrawCaption](../../../../internal/frontend/ui/canvas.go). [History](../../../../internal/smsengine/gui/editor/tiles/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard checks](../../../../internal/smsengine/gui/editor/workspace_dialog.go) do not store the header state.

```mermaid
flowchart LR
    W[gui/editor] --> T[gui/editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> R[romkit/tile]
```

The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go), [selection](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [history](../../../../internal/smsengine/gui/editor/sheet_test.go) checks passed. Run from the repository root.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor ./internal/frontend/ui -run 'TestDrawingInspector|TestInspectorHeaderTogglesOncePerPress|TestSheetInspectorActions|TestEditorSelectionTools|TestSelectedTileSlots|TestModesKeepSelectionAndPreviewState|TestSheetSearchAndPaintShareHistory|TestSearchSaveOnlyPersistsArtwork|TestExpansionMatchesImportArtwork|TestPencilGestureSwitchAndModal'
```

A temporary overlay exercised a disconnected first and third tile with different slots, Painting open and the inspector scrolled down. Each cycle preserved the exact selection mask, “2 tiles · Mixed” text, active third cell and palette state. Revision, clean state, captured history, inks and width remained unchanged.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend the shared header regression test with a disconnected selection spanning both slots. | gui/editor/tiles | Implemented | [TestInspectorHeaderTogglesOncePerPress](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) checks the exact mask, active cell, mixed count and history at both sizes. |
| R02 | Workflow | Shorten the shortcut line to “Ctrl toggles · Del erases · Esc deselects”. | Tiles | Implemented | [Updated hint](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) verified in S03 and S04. |

## File review

Review the shortened shortcut hint in S03 and S04.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement them” · Extended the shared regression test and shortened the hint. Both window sizes passed.
