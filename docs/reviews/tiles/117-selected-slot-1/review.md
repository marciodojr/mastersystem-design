# M117 · Selected tiles · slot 1

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Use Select all to move the entire sheet to slot 1. Check assignment changes when the two artwork palettes differ and when they share one asset.

## Starting point

Linux X11 EGL on Xvfb, b6900443 with the local M117 changed-count confirmation. Isolated settings and library, disposable gotiles A with nested gopickuproom B. Start from the [Tile colors fixture](../117-tile-colors-header/review.md), three occurrences of one pattern, mirrored middle, slots [0,1,0]. Primary shows red at index 2 and Meadow shows green. Game slots are [1,1]. S01 uses artwork IDs [1,2]. S02 uses [1,1] with no Meadow asset. Clean history, no selection, Background and Pencil. Zoom five steps.

## Control

Tiles → Editor → Select tiles → Ctrl+A → Tile colors → Selected tiles → 1. Left-click the named slot. The button has no dedicated shortcut.

## Expected behavior

Select all should report Mixed. Only the first and third occurrences should change to slot 1. With different colors, preview two changes out of three, cancel, retry and confirm with Enter. With shared colors, expect immediate application and unchanged RGB. Repeat should do nothing. Undo and Redo should restore [0,1,0] and [1,1,1] in one step each. Preserve pixel indices, transforms, asset IDs and game assignments.

## Validation method

S01 at 1160 × 820 uses differently colored banks, denied Save and retry, then Close. S02 at 848 × 620 uses shared colors, normal Save and replacement with B. After saving, undo a draft, branch and attempt Redo. Cancel discard, confirm and reopen. Compare palette usage labels, chart colors, recorded file bytes and complete saved JSON. Check B against its source. Record discrete X11 states at 800 ms per frame with pointer rings. The capture process ended after both final frames. The GIFs were encoded separately from the complete frame sequences.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both selections went from Mixed to Slot 1. Only S01 needed confirmation. S03 and S04 verify the updated status when colors stay the same. |
| Undo | Pass | S01 frame 17 and S02 frame 14 show Mixed again with two tiles in slot 0 and one in slot 1. |
| Redo | Pass | S01 frame 18 and S02 frame 15 restore three in slot 1. After Save, a new mark replaced the undone branch. |
| Save | Pass | Denied Save preserved A. Retry and normal Save wrote [1,1,1] with no other JSON changes. |
| Discard changes | Pass | Escape kept the new mark. Both confirmed routes dropped it. Reopening restored the saved chart. |
| Runtime calls | Pass | The source paths below agree with direct checks and captured panel transitions. |
| Package imports | Pass | Direct imports checked with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | S01 shows “2 of 3 tiles will change” and the destination. S02 updates the selected button and counts immediately. Its status reads “Sheet updated.” |
| Repeated work | The selection scan collects only differing cells. Repeating the assignment returns before cloning the project. |
| Undo unit | Ctrl+A made no project edit. One Undo reversed both changed slots. TestSelectAllAfterSearchEscape checks focus after search. TestSheetSearchAndPaintShareHistory covers ordering with painting. |
| Repeated activation | A second click did not open another dialog. The permanent test measured one revision and one notification across five identical clicks. No shortcut directly assigns slot 1. |
| Cancellation and focus | S01 frame 11 shows the original selection after Escape. The temporary test cancelled three previews at each size using [CancelGesture](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go), also called when deactivating the editor. |

## Scenarios

### S01 — Assign Meadow at 1160 × 820

**Steps** Fold Painting, click Select tiles, press Ctrl+A and open Tile colors. Hover and choose 1 · Meadow. Cancel, retry, confirm and click again. Undo and redo. Clear selection, return to Pencil, deny directory writes and try Save. Restore access and retry. Paint (18,5), undo, paint (17,5) and try Redo. Cancel Close, then confirm discard and reopen.

![Three selected tiles assigned to Meadow with Save retry and Close](S01.gif)

**Result** Pass. The outer highlights changed from red to green while the mirrored middle stayed green. All 33 file snapshots and nine full chart checks matched. Retry saved only the two slot changes.

### S02 — Assign the shared Primary asset at 848 × 620

**Steps** Repeat the selection with 1 · Primary. Click again, undo and redo. Clear selection, switch to Pencil and save. Repeat the draft and branch sequence. Open B, cancel discard, inspect A and then confirm replacement. Reopen A.

![Shared Primary assignment, slot counts, replacement and reopen](S02.gif)

**Result** Pass. The highlights stayed red. The selected tile count, usage and saved slots confirmed the assignment despite identical colors. All 36 file snapshots and nine full chart checks matched. B stayed byte-identical to its source.

### S03 — Immediate assignment feedback at 1160 × 820

**Steps** Use separate Primary and Meadow assets with identical color arrays. Select all three tiles. Apply slot 1 twice, undo, redo and undo. Apply slot 0 and undo.

![Status messages for both slot assignments at 1160 × 820](S03.gif)

**Result** Pass. Frame 11 shows “Slot 1 applied to 2 tiles · Colors unchanged” and frame 18 shows “Slot 0 applied to 1 tile · Colors unchanged”. Both messages fit. All 192 displayed pixel centers matched frame 8 at seven subsequent checkpoints. All 19 manifest snapshots matched the original.

### S04 — Immediate assignment feedback at 848 × 620

**Steps** Use the same Primary asset in both artwork slots. Select all three tiles. Apply slot 1 twice, undo, redo and undo. Apply slot 0 and undo.

![Status messages for both slot assignments at 848 × 620](S04.gif)

**Result** Pass. Frame 11 shows “Slot 1 applied to 2 tiles · Colors unchanged” and frame 18 shows “Slot 0 applied to 1 tile · Colors unchanged”. Both messages fit. All 192 displayed pixel centers matched frame 8 at seven subsequent checkpoints. All 19 manifest snapshots matched the original.

## Code and packages

[Select all](../../../../internal/smsengine/gui/editor/tiles/commands.go) takes the full region, clears the mask and uses a tile-sized step. The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) supplies both artwork banks. [applySlot](../../../../internal/smsengine/gui/editor/tiles/slot_controls.go) compares their color arrays, independently of the palette IDs. [WithSheetPalette](../../../../internal/romkit/tile/sheet_edit.go) clones the project and changes only the supplied occurrences.

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant ROMKit
    Artist->>Tiles: Select tiles then Ctrl+A
    Tiles->>Tiles: Select sheet bounds at tile step
    Artist->>Tiles: Click slot 1
    alt Sprite, empty selection or no differing cells
        Tiles-->>Artist: No edit
    else Changed cells
        Tiles->>ROMKit: WithSheetPalette(set, changed cells, 1)
        alt Validation error
            Tiles-->>Artist: Restore sheet and report error
        else Same colors
            Tiles->>Tiles: Commit immediately
        else Different colors
            Tiles-->>Artist: Preview changed count and palette
            alt Cancel
                Tiles->>Tiles: Reload original sheet
            else Apply
                Tiles->>Tiles: Commit pending project
            end
        end
    end
```

The [preview handler](../../../../internal/smsengine/gui/editor/tiles/editor.go) and the immediate path both use [commitSheetWithStatus](../../../../internal/smsengine/gui/editor/tiles/sheet.go). [Workspace history](../../../../internal/smsengine/gui/editor/history.go) restores a [Tiles snapshot](../../../../internal/smsengine/gui/editor/tiles/history.go). The sequence follows source inspection. The graph shows direct imports.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    T --> C[command]
    T --> R[romkit/tile]
```

### Supporting checks

A temporary Go test used the [two-bank fixture](../../../../internal/smsengine/gui/editor/tiles/primary_swatches_test.go) at both sizes. It verified no edits with an empty selection or Sprite view, then cancelled three pending previews. It gave different palette IDs identical colors and applied slot 1 five times. The result was one revision, no dialog, unchanged patterns and correct usage after history restoration. This covers a distinct case from the single shared ID in S02.

The permanent [selection tests](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [map placement regression](../../../../internal/romkit/tilemap/stamp_test.go) passed. Repeat from the repository root.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/romkit/tilemap -run 'TestSlotAssignmentIdenticalColors|TestSelectedTileSlots|TestSlotPreviewCounts|TestSelectAllAfterSearchEscape|TestPlacementPalettesAfterSheetReassignment'
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the distinct-ID, identical-color case in the permanent tests. Assert no dialog, one revision across repeats and accurate Undo and Redo counts. | gui/editor/tiles | Implemented | [TestSlotAssignmentIdenticalColors](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed for both slots with distinct IDs, one revision and one notification. It checks usage after Undo and Redo. |
| R02 | Workflow | For immediate assignments, show the destination, changed count and why the canvas looks the same, for example “Slot 1 applied to 2 tiles · Colors unchanged”. | Tiles | Implemented | [Immediate assignments](../../../../internal/smsengine/gui/editor/tiles/slot_controls.go) report only tiles that changed. S03 and S04 confirm both messages at both sizes. |

## File review

See frames 11 and 18 of S03 and S04 for the updated messages.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement the suggestions” · Added the permanent regression and the status messages for immediate assignments. See S03 and S04.
