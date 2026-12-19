# M117 · Tile colors · 0

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Try a project palette on the active tile set’s first artwork slot. Compare both banks on the canvas, cancel the preview, then apply and save.

## Starting point

Linux X11 EGL on Xvfb, b6900443 with local M117 changes through Selected tiles · slot 1. Use the [three-cell fixture](../117-tile-colors-header/review.md) with disposable gotiles A, nested gopickuproom B, private settings and library. Start clean with no selection, Background, Pencil 1 px, L 1 and R 0. All three cells share a pattern. The mirrored middle cell uses artwork slot 1 and both outer cells use slot 0. Artwork IDs start at [1,2] and game slots at [1,1]. Primary has red at index 2, Meadow has green. Add asset 3, Sun, a copy of Primary with yellow at index 2 (SMS 0F). Zoom five steps.

## Control

Tiles → Editor → Tile colors → first dropdown (0 · Primary). Left-click a project palette to preview it. Escape and right-click dismiss the menu. Escape cancels the preview and Enter confirms. No dedicated shortcut opens the dropdown.

## Expected behavior

Only the outer cells should change from red to yellow during preview. Cancel should restore red without a history entry. Apply should commit one edit to artwork IDs [3,2]. Keep cell slots, transforms, pixel indices, palette assets and game assignments unchanged. Rechoosing Sun should do nothing.

## Validation method

S01 at 1160 × 820 covers the dropdown, preview, Undo, Redo, denied Save, retry and discard through Close. S02 at 848 × 620 repeats with ordinary Save and discard through opening B. Make a draft after Save, undo it, branch, attempt Redo, cancel discard then confirm and reopen. Compare all 192 displayed pixel centers at settled checkpoints and compare every A manifest with original or saved bytes. Verify the complete saved JSON and check B against its source. Record paced X11 frames at 800 ms per frame with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03 and S04 show clear fields, unobstructed menu options and only the active dialog hints. |
| Undo | Pass | One Undo restored Primary and the original red highlights. Cancelling and choosing the current asset introduced no intervening edit. |
| Redo | Pass | Redo restored Sun. A new Pencil stroke after undoing the draft replaced that branch. |
| Save | Pass | Denied Save left A intact. Retry and ordinary Save changed only the active set’s first palette ID. |
| Discard changes | Pass | Escape retained the branch. Confirmation removed it. Both reopened charts matched the saved palette assignment. |
| Runtime calls | Pass | Recorded behavior and direct tests agreed with the source paths below. |
| Package imports | Pass | Direct imports verified with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | Frames 7–9 show the hint, dropdown and selected row. Frames 12–14 show a yellow preview and its reversal. The tooltip problems are reproducible in both recordings. |
| Repeated work | Choosing the current ID or an unknown ID exits before cloning. Previewing a different valid ID creates a pending project. |
| Undo unit | Only Apply committed a palette edit. Undo and Redo each changed one assignment. TestSheetSearchAndPaintShareHistory checks search and drawing order. |
| Repeated activation | The temporary direct test repeated the current choice five times immediately after Apply. It measured one revision in total and no new dialog. No shortcut opens the menu. |
| Cancellation and focus | Escape in S01 and right-click in S02 dismissed the menu. Escape cancelled the preview. Three direct cancellations per size via [CancelGesture](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) cleared pending state and preserved revision. |

## Scenarios

### S01 — Preview Sun and retry Save at 1160 × 820

**Steps** Fold Painting, expand Tile colors and hover the first dropdown. Open and dismiss with Escape. Choose Sun, cancel the preview, retry and press Enter. Choose Sun again, undo and redo. Deny project directory writes, try Save, restore writes and retry. Paint (18,5), undo, paint (17,5) and try Redo. Cancel Close, then confirm discard and reopen A.

![Slot 0 preview, cancellation, Save retry and Close](S01.gif)

**Result** Partial. All 36 file snapshots and 17 full chart checks matched. Only the outer cells changed their highlight colors. Save retry persisted [3,2] and preserved the game slots. The trigger and hidden checkbox hints appeared over unrelated controls in frames 8 and 12.

### S02 — Preview Sun and replace the project at 848 × 620

**Steps** Repeat the palette workflow, using right-click to dismiss the first menu. Save normally, repeat the draft and branch sequence, then open B. Cancel discard, inspect A, repeat and confirm. Reopen A.

![Compact slot 0 preview, replacement and reopen](S02.gif)

**Result** Partial. All 42 file snapshots and 17 full chart checks matched. B remained byte-identical to its source. A reopened with Sun and Meadow and without the draft. The same two hint issues were visible at compact width.

### S03 — Verify both dropdowns and dialog hints at 1160 × 820

**Steps** Hover the slot 0 field, open its menu and hover Sun. Select Sun and leave the pointer still. Hover Cancel and Apply, then press Escape. Repeat for slot 1.

![Palette menu and dialog feedback at 1160 × 820](S03.gif)

**Result** Pass. Frames 7–9 and 15–17 show the trigger hint above Tile colors, the open menu without that hint and the option hint for Sun. Frames 11 and 19 show no underlying hints. Both button hints appeared in each preview. All 22 manifest snapshots were identical.

### S04 — Verify both dropdowns and dialog hints at 848 × 620

**Steps** Hover the slot 0 field, open its menu and hover Sun. Select Sun and leave the pointer still. Hover Cancel and Apply, then press Escape. Repeat for slot 1.

![Palette menu and dialog feedback at 848 × 620](S04.gif)

**Result** Pass. Frames 7–9 and 15–17 show the trigger hint above Tile colors, the open menu without that hint and the option hint for Sun. Frames 11 and 19 show no underlying hints. Both button hints appeared in each preview. All 22 manifest snapshots were identical.

## Code and packages

The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) draws Tile colors. [tileColors, updateChoices and previewPalette](../../../../internal/smsengine/gui/editor/tiles/palette_choices.go) use the [shared dropdown](../../../../internal/frontend/ui/dropdown.go) and the active set’s palette IDs. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes confirmation before ordinary editor input. [sheetPalette](../../../../internal/smsengine/gui/editor/tiles/sheet.go) reads the pending copy for display. The sequence is source-derived.

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant Menu as UI dropdown
    participant Project
    Artist->>Tiles: Open artwork slot 0
    Tiles->>Menu: Position rows and highlight current ID
    alt Escape, right click or outside click
        Tiles-->>Artist: Close without edit
    else Choose row
        Tiles->>Menu: RowAt(pointer)
        alt Current or missing palette ID
            Tiles-->>Artist: Keep current assignment
        else New valid ID
            Tiles->>Project: Clone project
            Tiles->>Tiles: Set pending active set palette ID 0
            Tiles-->>Artist: Render pending sheet colors
            alt Cancel
                Tiles->>Tiles: Reload original sheet
            else Apply
                Tiles->>Tiles: Commit copy and mark dirty
            end
        end
    end
```

[Draw](../../../../internal/smsengine/gui/editor/tiles/draw.go) paints the inspector before the custom preview dialog. [Hint](../../../../internal/frontend/ui/hint.go) records hover text in drawing order. The [standard dialog](../../../../internal/frontend/ui/dialog.go) resets cursor feedback before drawing. The custom palette preview and menu now reuse [ResetModalCursor](../../../../internal/frontend/ui/cursor.go) before registering their own controls. The graph shows direct imports, including the workspace that owns [history](../../../../internal/smsengine/gui/editor/history.go).

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    T --> A[romkit/projectassets]
    T --> R[romkit/tile]
```

### Supporting checks

A temporary Go test created two tile sets using the same project palette. At both editor sizes it rejected a missing ID and the current choice, cancelled three previews, clicked Apply and repeated the new choice five times. Comparing the complete project and palette catalog confirmed that only the active set’s slot 0 changed. The test called previewPalette directly and used pointer input for Apply. The recordings cover the menu and keyboard confirmation.

The existing [palette](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go), [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) and [workspace](../../../../internal/smsengine/gui/editor/palettes_test.go) checks passed. Run the permanent checks from the repository root.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'TestArtworkPaletteIsolation|TestMixedSheetBrushAndFill|TestSingleBankFollowsAssignmentAndUndo|TestDrawingInspector|TestInspectorHeaderTogglesOncePerPress|TestTileUndoPreservesPaletteEdits|TestSheetSearchAndPaintShareHistory|TestArtworkPaletteHistoryAndOfflineReopen|TestGamePaletteAssignmentHistory'
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a permanent two-set regression for both artwork dropdowns. Verify preview, cancellation, Apply and repeated choices against the full project and game palette catalog. | gui/editor/tiles | Implemented | [TestArtworkPaletteIsolation](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) passed using pointer input for both dropdowns, cancellation, Apply and repeat at both sizes. |
| R02 | Workflow | Position the trigger hint above Tile colors and suppress it while its menu is open. Preserve individual option hints. | Tiles | Implemented | [Dropdown positioning](../../../../internal/smsengine/gui/editor/tiles/palette_choices.go) passed S03 and S04 for both slots. |
| R03 | Workflow | Clear underlying hover feedback when the palette preview opens. Keep Cancel and Apply hints available. | Tiles and frontend/ui | Implemented | The [preview](../../../../internal/smsengine/gui/editor/tiles/palette_choices.go) uses the standard modal cursor reset. S03 and S04 verify stationary pointer and button hints. |

## File review

S03 and S04 show the revised dropdown and preview behavior.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01–R03 · “implement that.” · Added the permanent isolation test and corrected the trigger and preview hints. See S03 and S04.
