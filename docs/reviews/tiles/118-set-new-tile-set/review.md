# M118 · Set · New tile set (`new_sheet`)

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Create two blank drawings, verify their separate history steps and rename the second to reserve a future number. Create two more and check the saved layouts.

## Starting point

Revision feb2d48f with local changes through Set → Import artwork. Linux X11 under Xvfb, isolated settings and private library. A disposable gotiles A starts with Default Tile Set selected, one 1 × 1 drawing, no pixel selection, empty history and no unsaved changes. A nested copy of gopickuproom serves as project B.

## Control

Tiles → Editor → Project tile sets → New tile set (new_sheet). Click the plus icon next to Import artwork. Each click creates and opens a set immediately. No name or size dialog should appear.

## Expected behavior

The first two clicks create Tile set 01 and Tile set 02. Undo and Redo move one creation at a time. Rename the second to TILE SET 03. The next two names should be Tile set 02 and Tile set 04. Each new drawing should contain 32 × 24 blank cells with independent IDs, no padding and no additional hardware slots. Existing artwork, palettes and other assets should survive.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 hover New tile set, create twice, undo twice and redo twice. Select the second new drawing, rename, create twice and save. S01 denies the first write. Undo the fourth creation and branch with a stroke. Try Redo. Cancel discard, then discard via Close (S01) or opening B (S02). Reopen A and inspect the saved sets. Compare manifest snapshots, including B. Use paced X11 frames at 800 ms and a workspace input probe for rapid clicks.

S03 at 1160 × 820 and S04 at 848 × 620 repeat creation and number reuse with the revised footer. Check the message after each click and verify the project remains unwritten.
S05 and S06 repeat S03 and S04 with the corrected executable path.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Two clicks open two numbered drawings without prompts. After the rename, 02 is reused and 03 is skipped. S05 and S06 confirm the new name and dimensions in the footer. |
| Undo | Pass | One Undo per creation. The second Undo restores the original project and clean state. |
| Redo | Pass | Redo restores one card per step and leaves the current editor tab alone. A new stroke after Undo prevents Redo of the fourth creation. |
| Save | Pass | S01 retains the original bytes on denied Save. Both successful saves contain exactly 3,072 new blank cells and no extra hardware slots. |
| Discard changes | Pass | Both discard routes retain the four saved sets and drop the alternative stroke. |
| Runtime calls | Pass | Click, hold, rapid activation, failure and history checks agree with the handlers below. |
| Package imports | Pass | Verified the direct imports with go list for editor, tiles, history and tile. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The new tab, title and selected card show the number and dimensions. The status now confirms each creation, including the reused number. |
| Repeated work | Hover creates nothing. The action clones the project and allocates 768 sheet cells per click. Holding the pointer adds no extra set in TestDockSetActions. |
| Undo unit | The workspace probe recorded exactly two revisions for consecutive clicks and checked the complete history snapshots after Undo and Redo. Shared search and paint history tests also passed. |
| Repeated activation | Intentional repeats create separate sets. The name lookup ignores case and fills the lowest available number. There is no creation shortcut. |
| Cancellation and focus | Creation is immediate. Undo reverses it. Cancelling discard returns keyboard control to the editor. Exhausting tile IDs in a temporary test left the project and revision untouched. |

## Scenarios

### S01 — Reserve a number and retry Save at 1160 × 820

**Steps** Hover the plus icon and create two sets. Undo twice, redo twice and click the Tile set 02 card. Rename it TILE SET 03, then create two more. Deny Save, restore access, save twice and undo one creation. Paint, try Redo, cancel Close, then close with discard. Reopen A and inspect the browser.

![Wide creation, numbering, save failure and discard](S01.gif)

**Result** Pass. Tile set 01 and Tile set 02 opened directly. The two later clicks used 02 and 04. The failed write left A untouched. The saved project kept the original drawing and all four new sets.

### S02 — Follow the new card at 848 × 620

**Steps** Repeat S01 with write access. Check the fifth card as it moves onto a new row. After the alternate stroke, cancel opening B, then open B with discard. Reopen A and select the first created set.

![Compact creation and project replacement](S02.gif)

**Result** Pass. The browser scrolled to Tile set 04. The footer below that card still said “Tile set renamed: TILE SET 03”. The compact and wide saves contained the same data.

### S03 — Previous executable at 1160 × 820

**Steps** Create two sets, rename the second to TILE SET 03, then create twice more and check the footer.

![Previous wide executable showing stale status](S03.gif)

**Result** Partial. The recording script opened the earlier executable. The footer retained the rename message. S05 repeats the check on the rebuilt editor.

### S04 — Previous executable at 848 × 620

**Steps** Repeat S03 at the compact width.

![Previous compact executable showing stale status](S04.gif)

**Result** Partial. The same executable path produced the previous behavior. S06 supersedes this recording.

### S05 — Creation confirmation at 1160 × 820

**Steps** Launch the updated build, create two sets and check each message. Rename Tile set 02 to TILE SET 03. Create twice more.

![Wide creation confirmations after renaming](S05.gif)

**Result** Pass. The footer shows the newly created names in order, 01, 02, 02 and 04, each with 32 × 24 tiles. The first creation after Rename immediately replaces the previous message.

### S06 — Creation confirmation at 848 × 620

**Steps** Repeat S05. Inspect the footer as the fifth card moves to the next browser row.

![Compact creation confirmations after renaming](S06.gif)

**Result** Pass. The full “Created Tile set 04 · 32 × 24 tiles.” message fits beside the unsaved indicator. Neither follow-up changed the project file.

## Code and packages

The [bottom row](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) dispatches [setAction](../../../../internal/smsengine/gui/editor/tiles/browser.go) on a click. [NewSheet and SizeSheet](../../../../internal/romkit/tile/sheet_storage.go) own numbering and dimensions. [openSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go) opens the resulting drawing. [Workspace input](../../../../internal/smsengine/gui/editor/workspace.go) brackets the click for [history](../../../../internal/smsengine/history/history.go). The trace follows source calls. Tests and recordings verify the visible results.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant H as History
    participant E as Tiles editor
    participant P as tile.Project
    W->>H: Begin Tiles edit
    W->>E: Dispatch pointer input
    alt Hover or held button
        E->>E: No new activation
    else Click New tile set
        E->>P: Clone then NewSheet
        P->>P: Find free name and SizeSheet 32 × 24
        alt Error
            P-->>E: Report error and discard clone
        else Success
            P-->>E: New set ID
            E->>E: Adopt clone, openSheet and markDirty
            E->>E: Report opened name and dimensions
        end
    end
    W->>H: Finish on release if revision changed
    opt Undo or Redo
        W->>H: Restore
        H->>W: PrepareRestore callback
        W->>E: Restore project and prune obsolete tabs
    end
```

[History restoration](../../../../internal/smsengine/gui/editor/history.go) calls the [Tiles restore handler](../../../../internal/smsengine/gui/editor/tiles/history.go). The graph shows direct imports only.

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> P[romkit/tile]
    T --> A[romkit/projectassets]
    H --> P
```

### Supporting checks

- [TestNewTileSetOneClick, TestBlankResizeAndSparseSelection and TestSheetGrowthAndNewSheetSlots](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [TestDockSetActions](../../../../internal/smsengine/gui/editor/tiles/set_actions_test.go) passed. Workspace save retry, Close, search history and sparse layout checks passed.
- The permanent [workspace history test](../../../../internal/smsengine/gui/editor/sheet_test.go) covers both sizes with no pause between clicks. The total set count went 1 → 2 → 3 → 2 → 1 → 2 → 3. Redo did not reopen the tabs. A new creation after Undo cleared Redo. TestNewTileSetAllocationFailure leaves only three IDs available and checks that an interrupted allocation changes no project data, active set, dirty state or history.
- Built the expected manifest from the original by adding sets 2–5, four 32 × 24 layouts, blank sheet-only patterns 2–3073 and next ID 3074. The full parsed manifests matched. Every captured file matched the initial bytes until Save and the saved bytes thereafter. B remained unchanged.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the two-click workspace regression. Verify separate revisions, complete Undo and Redo, no tab reopening, branching and failure without partial creation. | editor | Implemented | [TestNewTileSetHistory and TestNewTileSetAllocationFailure](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. |
| R02 | Workflow | Replace stale feedback with “Created Tile set 04 · 32 × 24 tiles” using the actual name and dimensions. | editor/tiles | Implemented | [Creation status](../../../../internal/smsengine/gui/editor/tiles/browser.go) uses the opened set name and dimensions. Verified in S05 and S06. |

## File review

S05 and S06 show the updated footer after the number 02 becomes available again.

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement” · Approved R01 and R02. Added permanent workspace coverage and confirmed the new creation status in S05 and S06.
