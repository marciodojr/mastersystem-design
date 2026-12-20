# M118 · Save · Pattern summary

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Edit one occurrence of a repeated pattern and verify that Save reports how much artwork can still be reused.

## Starting point

Revision feb2d48f with local editor changes through Pose only. Isolated X11 under Xvfb with private settings, library and disposable projects gotiles A and gopickuproom B. A starts clean with empty history, Pencil active and no selection. Default Tile Set has two rows of three cells. Each row contains the same asymmetric pattern, its horizontal mirror and the original. Step and Idle name the last two cells.

## Control

Workspace Save (button or Ctrl+S) → Log → TILES → Saved artwork. This automatic entry belongs to a successful save of a changed sheet.

## Expected behavior

Paint one pixel in the last occurrence. Expect six cells, two unique patterns, four reused cells including two flipped matches. No other pixels, groups or palettes should change. Failed and unchanged saves should add no summary. History changes artwork only. Discard returns to the saved drawing.

## Validation method

S01 at 1160 × 820 denies the first write, checks Log and retries. S02 at 848 × 620 checks the compact Log. Both paint, undo, redo, save, inspect Log, save again and check for duplicates. Undo and branch with a different pixel, try Redo, cancel discard and then discard by Close or replacement with B. Reopen and compare manifests. Use focused tests for multiple sets and rapid repeats. Desktop GIFs show discrete 800 ms X11 snapshots.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both windows report 6 cells, 2 unique, 4 reused and 2 flipped. S04 verifies the compact wrap fix after S02 split “reused”. |
| Undo | Pass | One Undo removes the pixel, including after visiting Log and saving. |
| Redo | Pass | Redo restores the pixel. After a different edit it leaves the new drawing alone. |
| Save | Pass | The denied write emits an error only. Retry reports the changed set once. Unchanged saves add no duplicate. |
| Discard changes | Pass | Both routes keep the original saved pixel and drop the later edit. |
| Runtime calls | Pass | Saved files and Log entries agree with the save and counting paths below. |
| Package imports | Pass | Direct dependencies verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The status confirms the project save. Open Log to see Saved artwork just above Project saved. |
| Repeated work | The workspace checks changed sets before counting. In a temporary test immediate and delayed saves with no edits emitted zero additional entries. |
| Undo unit | Saving and reading the summary add no artwork step. TestSheetSearchAndPaintShareHistory covers search and paint ordering. |
| Repeated activation | S01 retries with Ctrl+S after a denied button click. S02 uses the button then Ctrl+S. Each has one successful artwork report. |
| Cancellation and focus | No summary draft exists. Escape cancels discard, M switches to pixel selection and the alternative pixel remains until discard. |

## Scenarios

### S01 — Deny Save and retry at 1160 × 820

**Steps** Zoom in and paint sheet pixel (17, 9). Undo and redo. Hover Save, deny the directory write and click Save. Inspect Log. Restore access and press Ctrl+S. Check Log, repeat Save and inspect again. Undo, paint (20, 14), try Redo, cancel Close, use M and close again. Discard and reopen A.

![Failed save, successful retry, single summary and close](S01.gif)

**Result** Pass. Permission denied produced no success entry. Retry added one line for Default Tile Set with all four expected values. Repeating Save left that entry alone.

### S02 — Read a compact summary at 848 × 620

**Steps** Paint (17, 9), undo and redo. Click Save, read Log, return to Tiles and press Ctrl+S. Compare Log. Undo, paint the alternative pixel and try Redo. Cancel opening B, press M, then replace A with B and discard. Check B accepts input and reopen A.

![Compact pattern counts, repeated save and project replacement](S02.gif)

**Result** Pass. The values match S01. The first line ends with “r” and the next begins with “eused=4 flipped=2”. The repeated save adds no summary.

### S03 — Wide Log after wrapping changes at 1160 × 820

**Steps** Paint (17, 9), save, open Log, select all and invoke Copy.

![Wide Log preserves the single summary row](S03.gif)

**Result** Pass. The complete summary still fits on one row. All four counts are unchanged.

### S04 — Compact Log after wrapping changes at 848 × 620

**Steps** Repeat the edit, save and open Log. Inspect the continuation, select all and invoke Copy.

![Compact Log keeps the reused and flipped fields intact](S04.gif)

**Result** Pass. The second row starts with “reused=4 flipped=2”. Both runs saved the same expected drawing. Selection content was verified by automated test, without reading the system clipboard.

## Code and packages

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant P as Project
    participant R as ROMKit tile
    participant L as Log
    W->>T: CommitGesture and Snapshot
    W->>P: SaveConfig
    alt Write fails
        P-->>W: Error
        W->>L: Project save failed
    else Successful write with Tiles edits
        loop Each existing sheet
            W->>T: SheetChanged
            opt Changed sheet
                W->>R: SheetUsage
                R->>R: SheetPixels then MatchFlips
                R-->>W: Cells, Unique, Flipped
                W->>L: Saved artwork including Cells minus Unique
            end
        end
        W->>T: MarkSaved
    end
```

[Workspace save](../../../../internal/smsengine/gui/editor/assets.go) checks [per-set changes](../../../../internal/smsengine/gui/editor/tiles/sheet_tabs.go) only after [SaveConfig](../../../../internal/smsengine/gui/editor/project/project.go) succeeds. [SheetUsage](../../../../internal/romkit/tile/sheet_edit.go) compares displayed pixel patterns within one sheet. [MatchFlips](../../../../internal/romkit/tile/transform.go) tries identity, horizontal, vertical and both flips. The two flipped matches are included in the four reused cells. These counts do not measure the whole game's ROM usage.

[Log events](../../../../internal/smsengine/gui/editor/logs/events.go) retain the original text. [WrapLog](../../../../internal/smsengine/gui/editor/logs/text.go) and the append path share wrappedLogRows to break at spaces when possible and count displayed rows consistently.

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> P[editor/project]
    W --> R[romkit/tile]
    W --> L[editor/logs]
    W --> H[smsengine/history]
    T --> R
    L --> U[frontend/ui]
```

### Supporting checks

All 61 recorded manifest snapshots matched the original bytes before successful Save or the saved bytes afterward. In both projects the last cell references a new sheet-only pattern with pixel 9 changed from 4 to 1. The next ID advances to 3. All other data, including Step, Idle and palettes, matched the original. B stayed byte-identical.

A temporary workspace test changed two sets. The original mirrored set reported 6 / 1 / 5 / 2 and Blank reported 4 / 1 / 3 / 0 in cells / unique / reused / flipped order. An immediate Save and another after 350 ms added no reports. Resizing Blank alone emitted only Blank with 6 / 1 / 5 / 0.

Nine existing tests passed covering [workspace Save and history](../../../../internal/smsengine/gui/editor/sheet_test.go), [orientation and storage](../../../../internal/romkit/tile/sheet_edit_test.go), [event formatting](../../../../internal/smsengine/gui/editor/logs/events_test.go) and [Log selection and scrolling](../../../../internal/smsengine/gui/editor/logs/text_test.go).

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a permanent multi-set regression checking all four counts, unchanged saves and a subsequent edit to only one set. | gui/editor | Implemented | [TestSaveReportsOnlyChangedTileSets](../../../../internal/smsengine/gui/editor/sheet_test.go) passed for both sets, an unchanged save and a resize of Blank alone. |
| R02 | Workflow | Wrap Log rows at spaces when possible so short fields such as reused=4 stay together. Keep long tokens readable by splitting when required. Verify copying and scroll position using the same row calculation. | gui/editor/logs | Implemented | S03–S04 and [Log tests](../../../../internal/smsengine/gui/editor/logs/text_test.go) verify field boundaries, Unicode selection offsets and reading position. |

## File review

Are the counts clear, particularly that flipped matches are included in reused?

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Added permanent multi-set coverage and shared Log wrapping. Both editor and Log packages passed in full.
