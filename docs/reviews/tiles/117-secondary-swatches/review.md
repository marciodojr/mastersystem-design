# M117 · Secondary swatches

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Paint a two-row color chart using every secondary swatch, then check that picking a different ink leaves Redo available and the saved chart intact.

## Starting point

Linux X11 EGL under Xvfb, b6900443 plus preceding local M117 changes. Use private settings, library and disposable gotiles A with nested gopickuproom B. Start from the [Painting fixture](../117-painting-header/review.md) with three cells sharing one pattern, mirrored middle. Also set offset 4 of the source pattern to red so each of the 16 marks changes a pixel. Background, slot 0, Pencil at 1 px, left ink 1, right ink 0, no selection and clean history. Zoom five steps.

## Control

Tiles → Editor → Painting → secondary swatches. Right-click indices 0 through F. Use right Pencil presses with no selection. No direct shortcut per index.

## Expected behavior

Picking updates the right ink and its marker without changing the left ink, history or project. Paint each index at its matching position in the third cell’s first two rows. At release each mark should be a separate edit. Background zero should show palette entry zero. Saving should isolate the edited cell with offsets 0–15 equal to 0–15. Keep all other indices, neighboring cells and palettes unchanged.

## Validation method

S01 at 1160 × 820 checks the complete chart, denied Save and retry, and Close. S02 at 848 × 620 checks the same chart, normal Save and replacement with B. Undo the final mark, choose ink 3 twice, then redo. Save, make a draft, undo and branch. Attempt Redo, cancel discard, confirm and reopen A.

Recordings use paced X11 states at 800 ms per frame. Rings indicate pointer targets. A temporary overlay logs right button samples, ink and gesture transitions. Wait for button samples during presses and releases. After each stroke sample both ink previews and all 192 displayed pixel centers. Convert each SMS color channel to RGB with levels 0, 85, 170 and 255. Check raw stored indices separately, since matching RGB alone cannot prove index identity. Compare each recorded A manifest with the starting or saved bytes, check the complete expected JSON and compare B with its source.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | [Combined swatch follow-up](../../../milestones/117-colors-and-previews.md) · All 16 right-button indices matched at both sizes. The shared-to-separate assignment and Sprite zero checks passed at both widths in S05 and S06 of the combined check. Earlier misses remain recorded below. |
| Undo | Pass | Undo restored the prior pixel at F and kept the first 15 marks. |
| Redo | Pass | Picking 3 twice preserved Redo for F. A new stroke replaced the undone branch. |
| Save | Pass | Both saves matched the expected manifest. Denied Save left the file unchanged. |
| Discard changes | Pass | Escape retained the branch. After confirmation both reopened charts matched Save. |
| Runtime calls | Pass | Right press traces and the temporary input test verify ink, button, bank, gesture and revision. The intermediate calls below come from source inspection. |
| Package imports | Pass | Verified the diagram against direct imports with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | Frame 7 in both recordings shows L 1 and R 1. The bottom and right markers meet on swatch 1. Hover shows the palette name, index, RGB and button instructions. |
| Repeated work | The inspector stores the secondary index and Background bank on press. No palette conversion or file access happens on a pick. |
| Undo unit | The pick leaves captured drawing history and revision intact. A changed Pencil stroke commits once on release. |
| Repeated activation | The direct test repeated each pick twice with held input. Primary ink 10 and its bank stayed fixed. |
| Cancellation and focus | The pick has no pending gesture. Right-click with a selection opens the clipboard menu on occupied cells. The chart uses Pencil without a selection. TestPencilGestureSwitchAndModal covers interrupted strokes. |

## Scenarios

### S01 — Paint all secondary inks and retry Save at 1160 × 820

**Steps** Right-click each ink and paint its position with the right button. Undo F, pick 3 twice and redo. Deny project directory writes, try Save, restore writes and retry. Paint at (18,5), undo, paint at (17,5) and attempt Redo. Cancel Close once, then discard and reopen A.

![Right-button chart with Save retry and Close](S01.gif)

**Result** Pass. All 16 chart releases advanced revision once each. The permission error left the chart editable. Retry saved offsets 0–15 as 0–15 in a private pattern for the third cell. All 52 file snapshots and 23 full chart checks matched, including the unsaved branch after Escape and the saved chart on reopen.

### S02 — Replace the project at 848 × 620

**Steps** Repeat the chart and history checks. Save normally and make the same branch. Open B, cancel discard and check A. Open B again, confirm discard and reopen A.

![Compact secondary chart with replacement and reopen](S02.gif)

**Result** Pass. All 16 strokes captured the selected secondary ink. The 58 file snapshots and 23 full chart checks matched. B stayed byte-identical to its source. A reopened without the branch. Both runs waited for input samples, so these results do not resolve the intermittent compact clicks in the [primary review](../117-primary-swatches/review.md).

### S03 — Check shared and separate assignments at 1160 × 820

**Steps** Right-click 1 and hover it. Hover unassigned 2, right-click it and inspect both swatches. Switch to Sprite and assign zero to the right button.

![Shared assignment and transparent right ink in the wide editor](S03.gif)

**Result** Partial. Index 1 showed L + R and unassigned 2 had no suffix. The second press left R at 1, so both hints still matched the displayed inks but the split state was missing. Sprite zero showed R and Transparent. This run had no input trace.

### S04 — Check hover clearance at 848 × 620

**Steps** Repeat S03 at compact width and check the previews, grid and transparent ink.

![Compact hints for both buttons, separate buttons and transparency](S04.gif)

**Result** Pass. Frame 4 shows L + R. Frame 5 shows no assignment on 2. Frames 7 and 8 show L on 1 and R on 2. Frame 12 shows R and Transparent on Sprite zero. The hints stayed above both previews and the grid.

### S05 — Repeat the wide check at 1160 × 820

**Steps** Repeat S03 on its own display with a 1.4 second right press and extra hover time. Compare the hints with the active inks.

![Wide editor hover check with longer presses](S05.gif)

**Result** Pass for the assignment check. Frames 4–8 show L + R on 1, no label on 2, then L on 1 and R on 2. Both previews and the grid remained clear. The run terminated after frame 8, before a repeat of Sprite zero. S03 covers that state at this size. All three hover runs left the project file unchanged.

## Code and packages

[Painting](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) uses [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) and [inspect](../../../../internal/smsengine/gui/editor/tiles/inspector.go). The selected bank follows the swatch row in Background. [inkSlot](../../../../internal/smsengine/gui/editor/tiles/slot_controls.go) uses slot 1 in Sprite view. [DrawInk](../../../../internal/frontend/tilepreview/transparency.go) uses a checkerboard for Sprite zero.

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant Inspector
    participant ROMKit
    Artist->>Tiles: Right press in Painting
    Tiles->>Inspector: Hit test visible swatch
    alt Inside swatch
        Inspector->>Inspector: Set secondary index and Background bank
        Inspector-->>Artist: Right preview and side marker
    else Gap or clipped
        Inspector->>Inspector: Keep ink choices
    end
    Note over Tiles,Inspector: Picking ends without history or persistence
    Artist->>Tiles: Right Pencil press on canvas with no selection
    Tiles->>Tiles: Capture secondary index and slot
    opt Different Background slot
        Tiles->>ROMKit: Resolve brush color
    end
    alt Compatible stroke released
        Tiles->>ROMKit: PaintSheet
        ROMKit-->>Tiles: Updated sheet for one edit
    else Palette conflict
        Tiles->>Tiles: Restore sheet and report conflict
    end
```

[startStroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go) captures the secondary ink for right presses. [resolveInk](../../../../internal/smsengine/gui/editor/tiles/sheet.go) keeps indices in the same bank. Across banks [BrushInk](../../../../internal/romkit/tile/ink.go) handles empty cells and matching colors. [CaptureHistory](../../../../internal/smsengine/gui/editor/tiles/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard checks](../../../../internal/smsengine/gui/editor/workspace_dialog.go) operate on edits independently of swatch choices.

```mermaid
flowchart LR
    T[gui/editor/tiles] --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> P[frontend/tilepreview]
    T --> H[smsengine/history]
    T --> R[romkit/tile]
    P --> U
    P --> R
```

The [shared input test](../../../../internal/smsengine/gui/editor/tiles/primary_swatches_test.go) passed for both buttons at both editor sizes. It covers 192 strokes across all indices in both Background rows and Sprite view. Each case checks the untouched ink and bank, effective stroke bank, mouse button, painted index and one edit per release. These direct checks bypass desktop event delivery. The complete Tiles package also passed.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'TestPrimarySwatch|TestSecondarySwatch|TestDrawingInspector|TestMixedSheetBrushAndFill|TestPickMirroredInk|TestSheetSearchAndPaintShareHistory|TestSearchSaveOnlyPersistsArtwork|TestPencilGestureSwitchAndModal'
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Run the permanent all-index test for both buttons using one shared fixture. Check the other ink, bank, right stroke flag and one edit per release. | gui/editor/tiles | Implemented | Both button cases passed in the [shared fixture](../../../../internal/smsengine/gui/editor/tiles/primary_swatches_test.go). |
| R02 | Workflow | Include current assignments in the hover hint using L, R or L + R beside the index. | Tiles | Implemented | The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) uses the same assignment checks for markers and hints. S04 and S05 verify shared and separate assignments. S03 and S04 verify Sprite zero. |

## File review

See S03–S05 for the hover changes and the separate desktop input discrepancy.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement the suggestions” · Shared the regression fixture and added assignment labels to the existing hover text. See S03–S05.

F02 · Chat · “implement that so” · Rechecked both mouse buttons with workspace and gesture tracing. All 16 right-button indices matched at both sizes. The shared-to-separate assignment and Sprite zero checks passed at both widths in S05 and S06 of the combined check. See the [M117 integration record](../../../milestones/117-colors-and-previews.md). The original missed press was not reproduced.
