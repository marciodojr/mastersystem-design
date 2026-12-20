# M118 · Groups · Whole set

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Return from a small drawing to the full sheet and fill every pixel, including intentional blank margins. Distinguish Whole set from a named group covering exactly the same area.

## Starting point

Revision feb2d48f with local changes through Name region. Linux X11 under Xvfb with private library and settings. Disposable gotiles A starts clean with empty history, Pencil and no selection. B is a gopickuproom copy. S01 and S02 reuse the Set bounds 4 × 3 fixture with mirrored artwork, Pair, one blank column and one blank row. S03 and S04 use one tile with a matching named group Gem.

## Control

Tiles → Editor → Groups → first thumbnail (Whole set). Click to select. Ctrl+A on the canvas offers an alternate full selection. Escape clears the selection. G applies Fill.

## Expected behavior

Select the entire matrix without editing or creating history. The preview and highlighted thumbnail should identify Whole set even when a named group shares its bounds. A fill with index 1 must cover all 768 pixels in the larger fixture in one history step. Preserve group definitions and palettes. Discard must restore the saved drawing.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 select Pair, hover and click Whole set twice, clear, select all and use the thumbnail again. Fill, undo, redo and save. Deny the first write in S01. Undo, branch with a pencil edit, try Redo, cancel discard then discard via Close or opening B. Reopen and select Whole set. Compare saved data. S03 and S04 at the same sizes compare Gem and Whole set on one tile. Record discrete X11 frames at 800 ms intervals.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05–S06 verify the corrected Whole set highlight and named actions. S03–S04 preserve the original failure. |
| Undo | Pass | One Undo restores the original drawing and six blank cells. Repeated thumbnail selection adds no revision. |
| Redo | Pass | Redo restores the full fill. A new pencil edit after Undo prevents replay. |
| Save | Pass | The failed write leaves the original unchanged. The saved sheet has 768 index-1 pixels. Pair, transforms, palettes and the allocated pattern remain intact. |
| Discard changes | Pass | Close and project replacement discard the later pencil edit. A reopens with the saved fill. |
| Runtime calls | Pass | Recordings and the editor probe trace the selection and reproduce the action mismatch below. |
| Package imports | Pass | Direct dependencies verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01–S02 center the selection, outline Whole set and show 4 × 3. S05–S06 show Whole set even when Gem covers the same rectangle. |
| Repeated work | Repeated clicks center the same rectangle. A temporary test checked unchanged project snapshots and revision after two rapid clicks and a 350 ms pause. |
| Undo unit | G fills the complete selection in one edit. TestSheetSearchAndPaintShareHistory covers shared search and paint history. |
| Repeated activation | Ctrl+A in Pencil mode selects the same area in pixels. Whole set reports dimensions in tiles. Repeating either selection does not paint. |
| Cancellation and focus | Escape clears the selection. M returns to pixel selection after cancelling discard. No naming draft is involved. |

## Scenarios

### S01 — Fill a sheet with blank margins at 1160 × 820

**Steps** Select Pair, hover Whole set, click twice and pause. Clear with Escape, select all, then click Whole set and press G. Undo and redo. Deny Save and retry. Undo, clear selection, paint one pixel and try Redo. Cancel Close, press M and close again. Discard, reopen and select Whole set.

![Complete sheet, denied save, retry and close](S01.gif)

**Result** Pass. Selection expands from 2 × 1 to 4 × 3. The right and bottom margins fill with the other cells. Reopening preserves the filled matrix.

### S02 — Fill and replace at 848 × 620

**Steps** Repeat the selection and fill sequence. Save directly. Undo, make the alternative pencil edit and try Redo. Cancel replacement with B, press M, then replace and discard. Check B accepts input. Reopen A and select Whole set.

![Compact selection, fill and project replacement](S02.gif)

**Result** Pass. The compact window exposes the first thumbnail. The filled drawing survives project replacement and reopening.

### S03 — Switch from Gem to Whole set at 1160 × 820

**Steps** Click Gem on the one-tile sheet. Hover and click Whole set twice. Clear selection, use Ctrl+A and click Whole set again.

![Wide one-tile group keeps the wrong highlight](S03.gif)

**Result** Fail. Expected the first thumbnail and Whole set preview. The second thumbnail and Gem remain active. No disk or history change occurs from selecting.

### S04 — Switch from Gem at 848 × 620

**Steps** Repeat the one-tile comparison at the compact size, checking the tooltip, selected thumbnail and group actions.

![Compact one-tile group remains active](S04.gif)

**Result** Fail. The same mismatch leaves Pose only, Rename and Remove enabled for Gem.

### S05 — Explicit Whole set at 1160 × 820

**Steps** Switch from Gem to Whole set twice, clear and select all, then click Whole set. Try Pose only, switch to Gem and back, fill and undo.

![Wide Whole set and Gem selection after the fix](S05.gif)

**Result** Pass. The first thumbnail stays highlighted, the preview says Whole set and Pose only is disabled. Picking Gem restores its actions. Fill and Undo work on the complete tile.

### S06 — Explicit Whole set at 848 × 620

**Steps** Repeat the Gem and Whole set comparison at compact size. Check the disabled hint, reselect Gem, return to Whole set, fill and undo.

![Compact selection, disabled Pose only, Fill and Undo](S06.gif)

**Result** Pass. The highlight tracks the clicked thumbnail. Fill covers the tile and Undo restores it. Both follow-up runs kept the saved files unchanged.

## Code and packages

```mermaid
sequenceDiagram
    participant B as Group browser
    participant T as Tiles
    participant R as ROMKit tile
    participant W as Workspace
    B->>T: groupAt slot zero returns entire matrix and ID zero
    T->>T: focusGroup selects and centers the rectangle
    alt Explicit Whole set
        T->>B: Highlight first thumbnail and disable named actions
    else Named group or canvas rectangle
        T->>B: Match focused ID then bounds
    end
    opt User presses G
        T->>R: finishPaint calls PaintSheet
        R-->>T: Updated project
        T->>T: commitSheet and markDirty
        W->>T: Snapshot for Save
    end
```

[Thumbnail input](../../../../internal/smsengine/gui/editor/tiles/group_browser.go) resolves the filtered slot, records the group ID and calls [focusGroup](../../../../internal/smsengine/gui/editor/tiles/groups.go). Whole set is a synthetic choice with ID zero. The editor tracks explicit Whole set selection separately. The panel skips the matching named group in that state. Canvas Select all uses the same rule. A new manual selection resumes matching by bounds. Cancelling a drag restores the previous choice.

[Fill](../../../../internal/smsengine/gui/editor/tiles/pixels.go) writes to selected positions. [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) delegates to [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). The [workspace](../../../../internal/smsengine/gui/editor/assets.go) saves the resulting project.

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    W --> P[editor/project]
    T --> R[romkit/tile]
    T --> G[editor/groupgrid]
    G --> R
    G --> U[frontend/ui]
```

### Supporting checks

All 90 recorded manifest snapshots matched the expected bytes before and after Save. Both fills preserved the allocated source pattern and slot, reused the six blank stored cells and assigned six independent sheet-only IDs to the repeated source occurrences. All 12 cells contain index 1 throughout. Pair, palettes, transforms and B remained unchanged.

Eight existing tests passed covering group browsing, overlapping groups, filling, Select all after search, shared history, reopened previews and grid geometry. Before the fix, a temporary editor test exercised single tiles with and without a named group at both sizes. Two rapid Whole set clicks left the correct 1 × 1 selection, focus ID zero and unchanged project history. With Gem present, clicking Pose only then changed Gem’s visibility at both sizes. This diagnostic was performed on disposable in-memory copies.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Track explicit Whole set focus separately from a free canvas selection. Test equal bounds on one-tile and larger sheets, including switching back to a named group. | gui/editor/tiles | Implemented | [TestWholeSetAndNamedGroupWithIdenticalBounds](../../../../internal/smsengine/gui/editor/tiles/group_browser_test.go) passed for 1 × 1 and 4 × 3, including cancelled and committed canvas selections. |
| R02 | Workflow | Keep the first thumbnail highlighted and show Whole set after clicking it. Disable Pose only, Rename and Remove until a named group is selected. Keep Fill available. | gui/editor/tiles | Implemented | [Group panel](../../../../internal/smsengine/gui/editor/tiles/groups.go) verified in S05–S06. |

## File review

When both choices cover the same rectangle, should clicking Whole set keep named actions disabled until the user picks the named group?

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Applied explicit Whole set selection and guarded named actions. Verified in S05–S06.
