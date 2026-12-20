# M117 · Tile colors · 1

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Try a different project palette on the second artwork slot. Cancel, apply and reopen the project to check that slot 0 and the game palettes are unchanged.

## Starting point

Linux X11 EGL under Xvfb, b6900443 plus local M117 changes through the slot 0 tooltip fixes. Start from the [slot 0 fixture](../117-tile-colors-0/review.md) with disposable gotiles A and nested gopickuproom B, private settings and an empty library. Three cells share one pattern. Outer cells use slot 0 and the mirrored middle uses slot 1. Artwork IDs are [1,2], game slots [1,1]. Index 2 is red in Primary, green in Meadow and yellow in Sun. Clean project and history, no selection, Background, Pencil 1 px, L 1 and R 0. Zoom five steps.

## Control

Tiles → Editor → Tile colors → second dropdown (1 · Meadow). Click a project palette to preview, then Enter or Apply to confirm. Escape cancels. The dropdown has no dedicated shortcut.

## Expected behavior

Only the middle tile’s green highlights should turn yellow in preview. Cancel must restore Meadow with no edit. Apply should change only the second artwork palette ID to 3 in one edit. Rechoosing Sun should have no effect. Slot 0, game assignments, assets, pixel indices, orientation and cell slots must survive unchanged.

## Validation method

S01 at 1160 × 820 uses Escape to dismiss the menu and checks denied Save, retry and discard on Close. S02 at 848 × 620 uses a right-click to dismiss the menu and checks normal Save and replacement with B. Cancel a Sun preview, retry and confirm. Reselect Sun, undo and redo. After Save undo a draft, branch, attempt Redo, cancel discard then confirm and reopen. Compare each saved manifest with the expected JSON, each frame’s file with original or saved bytes, and all 192 displayed pixel centers at settled checkpoints. Compare B with its source. Record discrete X11 states at 800 ms per frame with pointer rings.

S03 at 848 × 620 adds nine palette assets for a total of twelve. Scroll the open slot 1 list to the bottom and back. Check whether an artist can tell there are more options and whether closing the menu preserves the sheet.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05 and S06 show the position indicator for both slots. S09 and S10 show that it disappears when every option fits. |
| Undo | Pass | One Undo restored Meadow and the green middle highlights after Apply and a repeated choice. |
| Redo | Pass | One Redo restored Sun. A new Pencil stroke replaced the undone draft. |
| Save | Pass | Both saves changed only slot 1 in the active set. Denied Save preserved the original file. |
| Discard changes | Pass | Escape retained the branch. S01 and S04 verified the saved drawing after discard and reopen. |
| Runtime calls | Pass | The observed transitions and direct pointer tests agree with the source sequence below. |
| Package imports | Pass | Direct imports checked with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | Frame 9 highlights Meadow. Frame 13 previews Sun in slot 1 with no hint from hidden controls. Frame 18 shows Primary and Sun together. |
| Repeated work | Choosing the assigned palette returns before cloning. Scrolling only changes the first visible option. |
| Undo unit | Opening, scrolling and cancelling do not commit artwork. Apply commits one edit. TestSheetSearchAndPaintShareHistory covers focus and search ordering. |
| Repeated activation | Rechoosing Sun produced no new dialog. TestArtworkPaletteIsolation checks repeated pointer input and revision. There is no dedicated shortcut. |
| Cancellation and focus | Escape and right-click dismissed the list. Escape cancelled the preview. The temporary long-list check also cancelled the menu and preview through [CancelGesture](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go), used on deactivation. |

## Scenarios

### S01 — Replace Meadow at 1160 × 820

**Steps** Fold Painting, open Tile colors, hover slot 1, open the list and press Escape. Choose Sun, cancel, repeat and confirm. Choose Sun again, undo and redo. Deny project writes, try Save, restore access and retry. Paint (18,5), undo, paint (17,5) and try Redo. Cancel Close, then confirm discard and reopen A.

![Slot 1 color changes with Save retry and Close](S01.gif)

**Result** Pass. All 36 manifest snapshots and 17 full chart checks matched. The middle highlights turned yellow. Slot 0 stayed Primary and game IDs stayed [1,1].

### S02 — Return through project replacement at 848 × 620

**Steps** Repeat S01 with right-click to dismiss the first list. Save normally and make the same branch. Open B, cancel discard, inspect A, repeat and confirm. Reopen A.

![Compact palette change and project replacement](S02.gif)

**Result** Partial. All 40 manifest snapshots and 16 chart checks matched, including the retained branch after Escape. B stayed byte-identical to its source. The capture session stopped just after reopening A. S04 completes the zoomed check. S01 and S02 were encoded from the captured frames afterward.

### S03 — Find the last project palette at 848 × 620

**Steps** Add Study 4 through Study 12 to A. Fold Painting, open Tile colors and expand slot 1. Scroll down twelve wheel steps, scroll back up twelve steps and press Escape.

![Compact palette list at both scroll limits](S03.gif)

**Result** Partial. The list moved from Primary through Study 4 to Study 9 through Study 12 and back. All ten manifest snapshots matched the original. The open list gives no visual indication of hidden options.

### S04 — Verify the saved compact project at 848 × 620

**Steps** Open the same project from S02 with fresh settings, zoom in, fold Painting and expand Tile colors.

![Reopened project with Primary and Sun](S04.gif)

**Result** Pass. The complete 144 × 48 canvas crop matched the saved frame in S02. The fields showed 0 · Primary and 1 · Sun. All six file snapshots matched the save point.

### S05 — Scroll both artwork dropdowns at 1160 × 820

**Steps** Open the twelve-palette fixture from S03. Open slot 0, scroll down three steps, scroll past the end and return to the top. Press Escape and repeat for slot 1.

![Long dropdowns at 1160 × 820 showing the scroll position](S05.gif)

**Result** Pass. The menu showed seven rows in each dropdown. The indicator followed the first visible option from the top to the bottom and back. Both lists reached Study 12. No palette assignment changed.

### S06 — Scroll both artwork dropdowns at 848 × 620

**Steps** Open the twelve-palette fixture from S03. Open slot 0, scroll down three steps, scroll past the end and return to the top. Press Escape and repeat for slot 1.

![Long dropdowns at 848 × 620 showing the scroll position](S06.gif)

**Result** Pass. The menu showed six rows in slot 0 and four in slot 1. The indicator followed the first visible option from the top to the bottom and back. Both lists reached Study 12. No palette assignment changed.

### S07 — Check the short list at 1160 × 820

**Steps** Use the original three-palette fixture. Open each dropdown and dismiss with Escape.

![Three-palette dropdowns at 1160 × 820](S07.gif)

**Result** Partial. Both menus showed all three choices without an indicator. The capture ended during the second menu. S09 repeats the complete check.

### S08 — Check the short list at 848 × 620

**Steps** Use the original three-palette fixture. Open each dropdown and dismiss with Escape.

![Three-palette dropdowns at 848 × 620](S08.gif)

**Result** Partial. Slot 0 showed all three choices without an indicator. The capture ended before opening slot 1. S10 repeats the complete check.

### S09 — Repeat the short list check at 1160 × 820

**Steps** Use the original three-palette fixture. Open each dropdown and dismiss with Escape.

![Three-palette dropdowns at 1160 × 820](S09.gif)

**Result** Pass. Frames 7 and 10 show Primary, Meadow and Sun without an indicator in either dropdown. The project file stayed unchanged.

### S10 — Repeat the short list check at 848 × 620

**Steps** Use the original three-palette fixture. Open each dropdown and dismiss with Escape.

![Three-palette dropdowns at 848 × 620](S10.gif)

**Result** Pass. Frames 7 and 10 show Primary, Meadow and Sun without an indicator in either dropdown. The project file stayed unchanged.

## Code and packages

The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) supplies the visible area. [tileColors](../../../../internal/smsengine/gui/editor/tiles/palette_choices.go) uses the [shared dropdown](../../../../internal/frontend/ui/dropdown.go) to fit at most seven rows. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes the menu and preview before canvas input. [sheetPalette](../../../../internal/smsengine/gui/editor/tiles/sheet.go) reads the pending artwork ID for the middle cell. The sequence follows source inspection.

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant Menu as UI dropdown
    participant Project
    Artist->>Tiles: Open artwork slot 1
    Tiles->>Menu: Fit rows and reveal current assignment
    opt Wheel input
        Tiles->>Tiles: Clamp first visible palette
    end
    alt Escape, right click or outside click
        Tiles-->>Artist: Close without editing
    else Choose option
        Tiles->>Menu: RowAt(pointer)
        Tiles->>Tiles: Resolve palette at first plus row
        alt Same or missing ID
            Tiles-->>Artist: Keep existing pair
        else Valid new ID
            Tiles->>Project: Clone current project
            Tiles->>Tiles: Change pending slot 1 for active set
            Tiles-->>Artist: Draw pending colors
            alt Cancel
                Tiles->>Tiles: Reload original assignment
            else Apply
                Tiles->>Tiles: Commit one sheet edit
            end
        end
    end
```

The [palette catalog](../../../../internal/romkit/projectassets/artwork.go) resolves the artwork pair separately from game assignments. The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go). Direct imports relevant to the flow are shown below.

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

A temporary Go test sent wheel input through UpdateAt with 12 project palettes. It measured seven visible rows at wide size and four at compact size. The first visible index stopped at 5 and 8 respectively. Selecting the last row, cancelling, retrying and applying focused the twelfth asset. Reopening showed that choice. Scrolling back to the beginning stopped at zero. Slot 0 and the entire palette catalog stayed unchanged.

The permanent [two-set test](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) exercised both dropdowns and both sizes. [Inspector](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) and workspace suites also passed. Repeat the relevant checks from the repository root.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/frontend/ui ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a permanent long-list regression for both dropdowns. Scroll past each limit, preview the last asset, cancel, apply and reopen with the active row visible. | gui/editor/tiles | Implemented | [TestLongArtworkPaletteDropdown](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) passed for both dropdowns and sizes, including unchanged game assignments and the other artwork ID. |
| R02 | Workflow | Add a slim scroll indicator to the palette list only when choices extend beyond the visible rows. | Tiles | Implemented | The [indicator](../../../../internal/smsengine/gui/editor/tiles/palette_choices.go) passed S05–S06 and S09–S10. TestPaletteScrollIndicator covers lists that open upward and downward, including an exact fit. |

## File review

Compare the long lists in S05 and S06 with the short lists in S09 and S10.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement that.” · Added permanent scrolling checks and a position indicator for both artwork dropdowns. See S05–S10.
