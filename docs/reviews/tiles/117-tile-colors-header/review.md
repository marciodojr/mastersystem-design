# M117 · Tile colors header

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Inspect a selection spanning both artwork palettes, close and reopen Tile colors, then make one small edit without recoloring adjacent tiles.

## Starting point

Linux Xvfb with X11 EGL, b6900443 plus local M117 header and brush changes. Private settings and library. Copy gotiles A and nested gopickuproom B using the [Painting fixture](../117-painting-header/review.md). Add palette asset 2 named Meadow with index 2 green. Assign artwork pair [1,2] and cell slots [0,1,0]. Keep game slots [1,1]. The mirrored middle cell should show green where its neighbors show red. Start clean in Background, Pencil, ink 1, 1 px, no selection. Zoom five steps.

## Control

Tiles → Editor → Tile colors header (tile_colors). Left-click the marker or title. No dedicated shortcut. Fold Painting first for identical access at both sizes.

## Expected behavior

The header should toggle once per press without changing the selection, palette pair, cell slots, game slots, dirty state or history. Both selected-slot buttons should be available with neither slot applied uniformly. After clearing the selection, painting (20,4) should change offset 36 of the third cell to index 1 on release. The other cells must retain their colors and original pattern.

## Validation method

Select all three tiles with Shift+M and Ctrl+A. Toggle the header three times. Clear the selection, draw, undo, toggle twice and redo. S01 at 1160 × 820 tests denied Save, retry and Close. S02 at 848 × 620 tests normal Save and replacement with B. Undo a draft, branch, try Redo, cancel discard, then confirm and reopen. Compare complete manifests and displayed pixels.

The GIFs show paced X11 frames at 800 ms per frame. Rings identify pointer targets. The first shortcut sequence produced a pixel selection at both sizes. S03 and S04 use the toolbar to select whole tiles explicitly. Compare the resulting panel contents, selection boundaries and slot buttons before and after reopening. Check A at every frame and B against its source. Sample 192 pixel centers at each unobstructed drawing checkpoint in S01 and S02.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03 and S04 exercise whole tiles. Both choices are neutral for a mixed selection. The usage counts describe the sheet. |
| Undo | Pass | One Undo removed the Pencil mark. No header action intervened. |
| Redo | Pass | Two header toggles preserved Redo. A new stroke replaced the undone draft. |
| Save | Pass | The failed save preserved A. Retry and ordinary Save changed only the third cell, its private pattern and the next ID. |
| Discard changes | Pass | Escape kept the branch. Close and replacement discarded it after confirmation. A reopened with only the saved mark. |
| Runtime calls | Pass | Desktop recordings and an UpdateAt test confirm the visible transitions. Call order follows source. |
| Package imports | Pass | Checked direct imports using go list. Visibility belongs to the inspector. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The marker changes and the panel reveals both palette names, usage counts and overlay checkbox. Whole-tile selection also exposes the assignment buttons. |
| Repeated work | A press recomputes layout and scroll. No asset write or deferred job runs on this path. |
| Undo unit | Only the drawing enters history. TestSheetSearchAndPaintShareHistory checks query and drawing order across focus changes. |
| Repeated activation | Six consecutive press, held frame and release sequences per size toggled once each in a temporary test. No separate keyboard route targets this header. |
| Cancellation and focus | The header opens no draft. Escape clears the selection. Pencil and history keys work after header clicks. TestPencilGestureSwitchAndModal checks active drawing cancellation. |

## Scenarios

### S01 — History around the header at 1160 × 820

**Steps** Fold Painting. Send Shift+M and Ctrl+A. Open Tile colors using the marker, close and reopen using its title. Clear the selection and paint (20,4). Undo, close and reopen the panel, then redo. Deny directory writes for Save, restore access and retry. Paint (18,5), undo, paint (17,5) and attempt Redo. Cancel Close, then confirm and reopen A.

![Wide inspector, pixel selection, history and save retry](S01.gif)

**Result** Partial. The selection read 24 × 8 px. The header and drawing sequence worked, but the tile assignment buttons were absent. All 39 disk snapshots and nine 192-pixel checks matched. S03 covers the intended whole-tile selection.

### S02 — Compact inspector and replacement at 848 × 620

**Steps** Repeat S01 through Redo, save normally and repeat the branch. Open B, cancel the prompt, then retry and confirm. Reopen A.

![Compact inspector with pixel selection and project replacement](S02.gif)

**Result** Partial. The same shortcut sequence selected pixels. Both palette names and sheet counts remained visible after reopening. All 45 disk snapshots and nine 192-pixel checks matched. B stayed byte-identical to the source in both runs. S04 covers the whole-tile controls. These runs do not establish why the shortcut produced pixel mode.

### S03 — Mixed whole tiles at 1160 × 820

**Steps** Fold Painting. Click the tile selection icon and press Ctrl+A. Inspect the three-tile selection. Open, close and reopen Tile colors. Clear the selection and switch to Pencil.

![Wide inspector with a mixed selection and both slot buttons](S03.gif)

**Result** Pass. The selection stayed at 3 × 1 tiles. Primary and Meadow were present with neither assignment button highlighted. All 17 manifest snapshots matched the starting file.

### S04 — Mixed whole tiles at 848 × 620

**Steps** Repeat S03 and check that the palette names, usage counts and both assignment buttons fit. Compare the compact panel with S02.

![Compact mixed tile selection before and after toggling](S04.gif)

**Result** Pass. Both buttons fit and stayed neutral. The selection and both slot counts survived reopening. All 17 manifest snapshots matched the starting file.

### S05 — Compare selection and sheet counts at 1160 × 820

**Steps** Hold Shift down before pressing M, release M before Shift and verify the active tool. Drag across the first two tiles only. Open, close and reopen Tile colors, then clear the selection.

![Two selected tiles with different slots while totals describe all three tiles](S05.gif)

**Result** Pass. With explicit modifier timing, Shift+M selected tiles. The two-tile selection included one tile per slot. The usage row still counted two tiles in slot 0 and one in slot 1 across the sheet. Both assignment buttons stayed neutral. All 18 manifest snapshots matched.

### S06 — Distinguish totals and selection at 848 × 620

**Steps** Select the first two tiles with the toolbar. Open, close and reopen Tile colors. Clear the selection, select the middle tile, then select the first tile alone. Clear again and switch to Pencil.

![Compact panel with mixed slots, no selection and single-slot selections](S06.gif)

**Result** Pass. The Tile set row stayed at two tiles in slot 0 and one in slot 1. Selected tiles showed Mixed, Slot 1 and Slot 0 as appropriate. Clearing the selection displayed a prompt and disabled the assignment buttons. Both buttons fit at compact width. All 24 snapshots matched the original manifest.

### S07 — Verify assignment feedback at 1160 × 820

**Steps** Repeat S06 at the wide size. Compare the selected slot text with the highlighted button.

![Wide panel with stable totals and changing selection labels](S07.gif)

**Result** Pass. The two-slot selection left both buttons neutral. The single-slot labels matched the highlighted buttons. The totals never changed. All 24 snapshots matched the original manifest.

## Code and packages

The [inspector manifest](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) starts Tile colors closed. [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) routes inspector events to [inspect](../../../../internal/smsengine/gui/editor/tiles/inspector.go). Header clicks return before the body handles palette choices. [DrawExpansion](../../../../internal/frontend/ui/expansion.go) supplies the shared marker and hover action.

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant Inspector
    participant UI
    Artist->>Tiles: Press in inspector
    Tiles->>Inspector: Resolve clip and header
    alt Visible header and left click
        Inspector->>Inspector: Toggle closed flag and adjust scroll
        Inspector-->>Tiles: Return before palette input
    else Held press or clipped header
        Inspector-->>Tiles: No header change
    end
    Note over Tiles,Inspector: No palette mutation or history entry
    Tiles->>UI: DrawExpansion
    opt Expanded
        Tiles->>UI: Draw palette names and sheet usage
        opt Background tile selection
            Tiles->>UI: Draw assignment buttons from selection mask
        end
    end
```

[Select all](../../../../internal/smsengine/gui/editor/tiles/commands.go) uses the current selection unit. [tileColors](../../../../internal/smsengine/gui/editor/tiles/palette_choices.go) reads sheet usage. [selectedSlots](../../../../internal/smsengine/gui/editor/tiles/slot_controls.go) computes the selected count and mask separately. A mixed mask of 3 highlights neither individual slot. Only a separate assignment click reaches applySlot. [CaptureHistory](../../../../internal/smsengine/gui/editor/tiles/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard checks](../../../../internal/smsengine/gui/editor/workspace_dialog.go) operate independently of expansion state.

```mermaid
flowchart LR
    W[gui/editor] --> T[gui/editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> R[romkit/tile]
```

Focused [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go), [selection](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [palette](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) and [history](../../../../internal/smsengine/gui/editor/sheet_test.go) checks passed. Run from the repository root.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor ./internal/frontend/ui -run 'TestDrawingInspector|TestInspectorHeaderTogglesOncePerPress|TestSelectedTileSlots|TestMixedSheetBrushAndFill|TestSingleBankFollowsAssignmentAndUndo|TestSheetSearchAndPaintShareHistory|TestSearchSaveOnlyPersistsArtwork|TestExpansionMatchesImportArtwork|TestPencilGestureSwitchAndModal'
```

A temporary overlay tested both sizes with Painting open and the inspector scrolled down. After each press cycle the selection stayed at three tiles with mask 3. No dropdown, palette draft or overlay appeared. Captured history, revision, dirty state, inks, width and selection matched the initial state after all six cycles.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the mixed-selection header test alongside the existing inspector regressions. | gui/editor/tiles | Implemented | [TestInspectorHeaderTogglesOncePerPress](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) now checks the mixed selection, held presses and palette state at both sizes. |
| R02 | Workflow | Label the sheet counts “Tile set” and show “Selected tiles · Mixed” above the assignment buttons when both slots are selected. | Tiles | Implemented | [Sheet totals](../../../../internal/smsengine/gui/editor/tiles/palette_choices.go) and [selection captions](../../../../internal/smsengine/gui/editor/tiles/slot_controls.go) verified in S06 and S07. |

## File review

Review the updated totals and selection captions in S06 and S07.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement it.” Added the mixed-selection regression and distinguished tile set totals from the current selection. Both window sizes passed.
