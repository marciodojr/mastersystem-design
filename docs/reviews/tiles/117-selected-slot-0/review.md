# M117 · Selected tiles · slot 0

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Select two adjacent tiles using different artwork palettes. Preview slot 0, cancel, then apply. Compare a placement made before the change with a fresh stamp using source colors.

## Starting point

Linux X11 EGL under Xvfb, b6900443 with local M117 changes through Open primary ink. Use disposable gotiles A and nested gopickuproom B, private settings and library. Follow the [Tile colors fixture](../117-tile-colors-header/review.md) with one change. Set the last cell to slot 1 for slots [0,1,1]. All three share a pattern. Only the middle cell is mirrored. Index 2 is red in Primary and green in Meadow. Game slots remain [1,1]. Start clean, Background, Pencil, no selection. Zoom five steps.

## Control

Tiles → Editor → Tile colors → Selected tiles → 0 · Primary. Use Select tiles, then left-click the named button. No dedicated shortcut. Escape cancels the preview and Enter applies it.

## Expected behavior

The selection starts Mixed. Only the mirrored middle tile should change from green to red at index 2. The first stays in slot 0 and the unselected third stays in slot 1. Applying commits one edit. Reapplying does nothing. Keep all pattern indices, transforms, artwork IDs and game assignments unchanged. Existing map placements keep [0,1,1]. New placements without a brush override should use [0,0,1].

## Validation method

S01 at 1160 × 820 checks cancellation, application, repeat, Undo, Redo, denied Save and retry, then discard on Close. S02 at 848 × 620 repeats with ordinary Save and discard on opening B. After Save, undo a draft, branch, attempt Redo, cancel discard then confirm and reopen A. Inspect 800 ms X11 frames and compare manifest snapshots with the original and expected saved file. Check displayed pixels after deselection and reopen. Compare old and new placements separately through the map stamp and paint code using a temporary test.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Mixed became Slot 0. S03 and S04 distinguish changed and selected counts. |
| Undo | Pass | One Undo after reapplying restored [0,1,1]. Cancelling the preview had left the original drawing clean. |
| Redo | Pass | Redo restored [0,0,1]. After Save a new Pencil mark replaced the undone branch. |
| Save | Pass | Denied Save left the file intact. Retry and normal Save changed only the middle cell’s palette field. |
| Discard changes | Pass | Escape kept the new branch. Close and replacement discarded it on confirmation. |
| Runtime calls | Pass | Desktop states, temporary tests and source inspection agree on the preview, commit and stamping paths. |
| Package imports | Pass | Direct dependencies checked with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | Frames 9–16 show Mixed, the hover hint, pending colors, cancellation and Slot 0. The selection overlay tints the colors. After deselection the central highlights use Primary red. |
| Repeated work | A uniform selection already in slot 0 returns before cloning the project. A mixed selection creates a pending copy. |
| Undo unit | Only confirmation commits this preview. One Undo restored the original colors. TestSheetSearchAndPaintShareHistory checks ordering with text edits. |
| Repeated activation | The same button after Apply opened no second dialog. TestSelectedTileSlots checks revision stability on repeat. There is no shortcut for the button itself. |
| Cancellation and focus | Escape retained the mixed selection. The temporary direct test cancelled three previews per size through CancelGesture, the path used by [Deactivate](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go). It also verified no edits with an empty selection or in Sprite view. |

## Scenarios

### S01 — Preview and apply Primary at 1160 × 820

**Steps** Fold Painting, choose Select tiles, drag from (2,3) to (11,3) and expand Tile colors. Hover and click 0 · Primary. Cancel with Escape, retry and press Enter. Click the active button again. Clear the selection, switch to Pencil, undo and redo. Deny project directory writes, try Save, restore access and retry. Paint (18,5), undo, paint (17,5) and try Redo. Cancel Close, then discard and reopen.

![Mixed selection, palette preview, Save retry and Close](S01.gif)

**Result** Pass. The middle highlight changed from green to red in the preview, reverted on Escape and returned after Apply. The third stayed green. Save retry persisted [0,0,1]. All 33 file snapshots and 11 full chart checks matched, including the cancelled discard and reopened drawing.

### S02 — Reassign and replace the project at 848 × 620

**Steps** Repeat the same selection, cancel, apply, repeat and history checks. Save normally, create the same branch and open B. Cancel discard, inspect A, repeat and confirm. Reopen A.

![Compact selection and discard through opening another project](S02.gif)

**Result** Pass. The same preview and one-step history behavior held at compact width. All 39 file snapshots and 11 full chart checks matched. B remained byte-identical to its source and A reopened without the draft.

### S03 — Confirm changed counts at 1160 × 820

**Steps** Select the first two cells and preview Primary. Cancel, clear the selection and select the final two cells. Preview Primary, confirm and undo.

![Mixed and fully changing selection at 1160 × 820](S03.gif)

**Result** Pass. Frames 12 and 18 show “1 of 2 tiles will change” and “2 of 2 tiles will change” respectively. Both identify Palette 0 · Primary. Apply changed the usage to three in slot 0 and Undo restored one in slot 0 and two in slot 1.

### S04 — Confirm changed counts at 848 × 620

**Steps** Select the first two cells and preview Primary. Cancel, clear the selection and select the final two cells. Preview Primary, confirm and undo.

![Mixed and fully changing selection at 848 × 620](S04.gif)

**Result** Pass. Frames 12 and 18 show “1 of 2 tiles will change” and “2 of 2 tiles will change” respectively. Both identify Palette 0 · Primary. Apply changed the usage to three in slot 0 and Undo restored one in slot 0 and two in slot 1.

## Code and packages

The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) provides the buttons. [selectedSlots and applySlot](../../../../internal/smsengine/gui/editor/tiles/slot_controls.go) filter selected occupied cells and detect a uniform slot. [WithSheetPalette](../../../../internal/romkit/tile/sheet_edit.go) clones and validates the result. [sheetPalette](../../../../internal/smsengine/gui/editor/tiles/sheet.go) renders the pending colors before the [dialog](../../../../internal/smsengine/gui/editor/tiles/palette_choices.go) resolves in [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go).

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant Project
    participant Map
    Artist->>Tiles: Click 0 · Primary
    alt Sprite, empty or already slot 0
        Tiles-->>Artist: No edit
    else Eligible selection
        Tiles->>Project: WithSheetPalette(set, cells, 0)
        alt Validation error
            Tiles-->>Artist: Reload original and report error
        else Different palette colors
            Tiles-->>Artist: Preview pending copy
            alt Cancel
                Tiles->>Tiles: Reload original sheet
            else Apply
                Tiles->>Tiles: commitSheet and mark dirty
            end
        else Identical palette colors
            Tiles->>Tiles: Commit slot change directly
        end
    end
    opt Later placement after commit
        Artist->>Map: Place group using source colors
        Map->>Project: Read updated sheet for SheetStamp
        Map->>Map: Paint only the new destination
    end
```

This sequence follows the source. Map placement is a subsequent operation. The [Map brush](../../../../internal/smsengine/gui/editor/maps/placement.go) builds a [stamp](../../../../internal/romkit/tilemap/stamp.go) from current cell slots unless a palette override is active. The graph shows relevant direct imports.

```mermaid
flowchart LR
    T[gui/editor/tiles] --> U[frontend/ui]
    T --> I[frontend/interaction]
    T --> H[smsengine/history]
    T --> R[romkit/tile]
    T --> S[romkit/tilemap]
    M[gui/editor/maps] --> S
    M --> R
    S --> R
```

### Supporting checks

The map comparison used a temporary Go test, separate from the desktop recordings. It placed a three-cell group with a mirrored middle occurrence on base and scenery layers, reassigned the first two cells and stamped into a new row. On both layers the old row kept [0,1,1], the new row had [0,0,1] and an explicit slot 1 override produced [1,1,1]. All other placement fields matched. This checks stored slot numbers. The desktop fixture assigns the same game asset to both slots, so a rendered map color alone would be inconclusive.

The existing [selection](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [shared pattern](../../../../internal/romkit/tile/sheet_edit_test.go), [group source](../../../../internal/smsengine/gui/editor/maps/groups_test.go) and [placement](../../../../internal/romkit/tilemap/stamp_test.go) tests passed. Repeat the permanent checks from the repository root.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor/maps ./internal/romkit/tile ./internal/romkit/tilemap ./internal/smsengine/gui/editor -run 'TestSlotPreviewCounts|TestPlacementPalettesAfterSheetReassignment|TestSelectedTileSlots|TestSheetPaletteOnlyChangesSelectedOccurrences|TestInitialPaletteAndGroupSourceBanks|TestGroupPlacementsFollowPosition|TestSheetSearchAndPaintShareHistory|TestTileUndoPreservesPaletteEdits|TestPencilGestureSwitchAndModal'
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a permanent placement regression covering a shared pattern, mirrored occurrence, both layers and an explicit override. | romkit/tilemap | Implemented | The [permanent stamp test](../../../../internal/romkit/tilemap/stamp_test.go) passed for both directions and layers, including a brush override. |
| R02 | Workflow | Show the changed count separately from the selection count in the confirmation, for example “1 of 2 tiles will change” with the destination palette visible. | Tiles | Implemented | The [confirmation](../../../../internal/smsengine/gui/editor/tiles/slot_controls.go) counts only cells with a different slot. S03 and S04 verify both sizes. [Direct checks](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) include single and disconnected selections. |

## File review

See frames 12 and 18 in S03 and S04 for the updated counts.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement that” · Added both directions to the placement regression and clarified the confirmation count. See S03 and S04.
