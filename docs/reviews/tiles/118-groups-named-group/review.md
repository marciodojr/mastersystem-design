# M118 · Groups · Named group

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Select Pair by picture, extend its sheet above the original drawing and use the same thumbnail to return to Pair. Check the group after history navigation and reopening.

## Starting point

Revision feb2d48f with local changes through Whole set. Private X11 sessions under Xvfb, isolated library and settings. Disposable gotiles A starts clean with Pencil, no selection and empty history. The Set bounds fixture has a 4 × 3 sheet with a blank right column and bottom row. Pair (ID 1) at (1, 1) covers a mirrored occurrence followed by the original. B is a nested copy of gopickuproom.

## Control

Tiles → Editor → Groups → Pair thumbnail. Hover to identify it. Click to select its rectangle. Escape clears the selection. Pencil outside the top edge commits sheet growth on release.

## Expected behavior

Selection alone preserves project and history. Adding one row above moves Pair to (1, 2). Keep the same ID, name, dimensions, orientation, palettes and artwork. The preview should match before and after. Undo and Redo each move the group with its row. Save and reopen preserve that position.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 hover and select Pair twice. Clear selection and paint above the sheet. Reselect Pair after growth, Undo and Redo. Save, denying the first write in S01. Undo, change the mark and try Redo. Cancel discard, then discard via Close or replacement by B. Reopen A and select Pair. Compare snapshots and preview pixels. GIFs show discrete X11 states paced at 800 ms.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03–S04 verify the corrected name and dimensions before and after growth at both sizes. |
| Undo | Pass | One Undo removes the new row. Pair returns to (1, 1) after reselection. |
| Redo | Pass | Redo restores Pair at (1, 2). A different stroke after Undo prevents the old mark from returning. |
| Save | Pass | The denied write preserves A. Both successful saves add one row and translate the existing group without changing its artwork. |
| Discard changes | Pass | Both routes drop the alternative mark and preserve the saved row and group. |
| Runtime calls | Pass | Desktop recordings and an editor probe cover direct and filtered thumbnail selection across growth. |
| Package imports | Pass | Direct dependencies checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The second thumbnail gains a border and the canvas centers on the two selected tiles. The preview shows Pair, Default Tile Set and 2 × 1 tiles. The tooltip now shows Pair · 2 × 1 tiles. |
| Repeated work | Two quick clicks before and after a 350 ms pause preserve the project and revision. The grid and preview cache pictures until their inputs change. |
| Undo unit | Only the stroke adds a history step. TestSheetSearchAndPaintShareHistory covers shared search and paint ordering. |
| Repeated activation | Selecting Pair twice returns to the same region. A filtered Pair in the first visible slot still selects group ID 1. No separate named-group shortcut is bound. |
| Cancellation and focus | Escape clears the rectangle before painting. Cancelling discard keeps the branch and M switches to pixel selection. |

## Scenarios

### S01 — Grow above Pair and close at 1160 × 820

**Steps** Hover Pair, select twice, press Escape and paint at pixel (3, −4) relative to the original sheet. Click Pair after growth, Undo and Redo. Deny Save, restore access and retry. Undo, paint at (12, −4) and try Redo. Cancel Close, use M and close again. Discard, reopen and select Pair.

![Wide selection and growth with denied save, retry and close](S01.gif)

**Result** Partial. Pair moves down one row while preserving the original two tiles. Frame 5 shows the name-only tooltip. The preview after selection includes dimensions. Reopening returns to the saved drawing.

### S02 — Grow above Pair and replace at 848 × 620

**Steps** Repeat the same growth and history sequence. Save directly. Undo, move the mark and try Redo. Cancel opening B, press M, then accept replacement. Check B accepts input. Reopen A and click Pair.

![Compact selection and growth with project replacement](S02.gif)

**Result** Partial. The compact preview and selected drawing survive growth and replacement. The thumbnail also omits the size here.

### S03 — Check thumbnail dimensions at 1160 × 820

**Steps** Hover Pair, select it twice, clear selection and add a row above the sheet. Hover again. Select Pair after growth, Undo and Redo.

![Wide Pair tooltip and selection through growth](S03.gif)

**Result** Pass. The tooltip reads “Pair · 2 × 1 tiles” before and after growth. Each selection returns to the same artwork.

### S04 — Check thumbnail dimensions at 848 × 620

**Steps** Repeat the hover and selection checks at compact size. Compare the preview after growth, Undo and Redo.

![Compact Pair tooltip before and after adding a row](S04.gif)

**Result** Pass. The complete tooltip fits. At each size all five captured previews matched pixel for pixel. The two follow-up runs left the on-disk projects unchanged.

## Code and packages

```mermaid
sequenceDiagram
    participant G as Group grid
    participant T as Tiles
    participant R as ROMKit tile
    participant W as Workspace
    G->>T: Resolve thumbnail through filtered slots
    T->>T: Record group ID and focusGroup on current bounds
    T->>T: Clear selection and paint above sheet
    T->>R: PaintSheet with outside mark
    R->>R: Expand bounds and translate group origins
    R-->>T: Updated project
    T->>T: Reload sheet and preserve camera
    W->>T: Restore saved or historical project
    G->>T: Resolve Pair again from current sheet
    T->>G: Preview current region and mark selected picture
```

[Thumbnail input](../../../../internal/smsengine/gui/editor/tiles/group_browser.go) converts a position in the filtered grid into a sheet group. [focusGroup](../../../../internal/smsengine/gui/editor/tiles/groups.go) selects the rectangle in pixels, locates the first cell and centers the canvas. [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) shifts the previous rows and subtracts the new minimum tile coordinate from each group origin. [Sheet reload](../../../../internal/smsengine/gui/editor/tiles/sheet.go) refreshes dimensions and pixels after an edit or [history restore](../../../../internal/smsengine/gui/editor/tiles/history.go).

The [grid](../../../../internal/smsengine/gui/editor/groupgrid/grid.go) requests a hint only for the hovered picture. Tiles includes the group size using the preview formatter. Map keeps its original name label. Search still uses the group name. The [preview](../../../../internal/smsengine/gui/editor/groupgrid/controls.go) already formats dimensions. The preview and grid share [region rendering](../../../../internal/smsengine/gui/editor/groupgrid/source.go).

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> R[romkit/tile]
    T --> G[editor/groupgrid]
    T --> I[frontend/interaction]
    G --> R
    G --> U[frontend/ui]
```

### Supporting checks

All 76 manifest snapshots matched the original bytes before Save or the saved bytes afterward. The expected project adds four sheet-only cells (IDs 8–11), one index-1 pixel at (3, 4) in the new row and the translated group origin. B stayed byte-identical. At each size all six captures of the preview and its labels matched pixel for pixel, including after reopening.

Ten existing tests passed in Tiles, workspace, group grid and ROMKit tile. They cover group browsing, growth history, overlapping bounds, Whole set, search and paint history, preview geometry and persistence.

A temporary editor test applied the mixed-case filter pAiR at both sizes. It checked the first visible picture before growth, after growth, after Undo and after Redo. Group ID 1 and the mirrored and original pixel arrays stayed identical. The first selected cell moved from index 5 to 9, back to 5 and then to 9. Repeated clicks changed neither the tile project nor its edit revision.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a permanent regression for a filtered named group after upward growth, Undo and Redo. Check ID, bounds, first cell, transformed pixels and revision. | gui/editor/tiles | Implemented | [TestFilteredNamedGroupAfterSheetGrowth](../../../../internal/smsengine/gui/editor/tiles/group_browser_test.go) passed at both sizes, including repeated selection and history restoration. |
| R02 | Workflow | Include the size in the Tiles thumbnail tooltip, for example “Pair · 2 × 1 tiles”. Reuse the preview’s dimension formatting and keep search based on the name. | gui/editor/tiles and groupgrid | Implemented | [ThumbnailHint](../../../../internal/smsengine/gui/editor/groupgrid/controls.go) verified in S03–S04. Tests cover singular and plural hints and the separate search name. |

## File review

Does the group remain easy to locate after the sheet grows?

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Added the filtered selection regression and dimension hints. Verified with S03–S04.
