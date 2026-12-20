# M118 · Set · Resize tile set (`resize_sheet`)

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure) · [Saved layout](../118-saved-set-layout/review.md)

**Review status** Follow-up verified

## Process

Add room to an existing drawing without moving the artwork or its named regions. Check that shrinking cannot silently remove part of a group.

## Starting point

Revision feb2d48f with local changes through New tile set. Linux X11 under Xvfb with private settings, library and disposable gotiles A and nested gopickuproom B. A starts clean in Tiles with one 3 × 2 sheet, no selection or history. Its top row contains an asymmetric tile, a real blank and a horizontal flip. The second row contains a 90° rotation, a blank named Step and a repeated tile named Idle at (2, 1).

## Control

Tiles → Editor → Project tile sets → Resize tile set (resize_sheet). The third icon opens a preview for the active set. The arrow keys adjust columns and rows. Enter confirms and Escape cancels. This review focuses on opening the correct set and preserving retained cells. Individual slider and dialog actions have separate checklist entries.

## Expected behavior

Opening and cancelling should leave project data and history alone. Reject 2 × 2 because it cuts off Idle. Growing to 4 × 3 keeps all six cells at their original coordinates with the same references, transforms, palettes and groups. Add six blank sheet-only cells on the right and bottom. One Undo should restore the original and Redo should recover the growth.

## Validation method

S01 at 1160 × 820 previews a shrink and cancels. S02 at 848 × 620 tries to confirm that shrink before cancelling. Reopen, grow with Right and Down, confirm, undo, redo and save. Deny the first write in S01. Undo and branch with a width-only resize, try Redo, cancel discard once and discard via Close (S01) or opening B (S02). Reopen Resize to inspect saved positions. Compare every recorded manifest snapshot, the original artwork and B. Capture discrete desktop states at 800 ms per frame.

S03 and S04 repeat rejection at both sizes, try a narrower invalid width, cancel, correct a second rejection to the original size, then grow and confirm. Check the footer and unchanged project file throughout.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03 and S04 verify the fix for S02. Warnings track the affected group and clear on correction or cancellation. |
| Undo | Pass | One Undo returns 4 × 3 to 3 × 2. The second-set probe compares the complete snapshot. |
| Redo | Pass | Redo restores the six added cells. A new 4 × 2 resize after Undo replaces that history branch. |
| Save | Pass | The denied write kept the original bytes. Both successful saves match the expected project including all six retained references and six new blanks. |
| Discard changes | Pass | Cancelling discard keeps the 4 × 2 branch editable. Both discard routes leave the saved 4 × 3 project intact. |
| Runtime calls | Pass | Desktop runs and the second-set probe match the proposal, validation and commit paths below. |
| Package imports | Pass | Direct imports verified with go list for editor, tiles and tile. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The dialog opens at 3 × 2. Right and Down grow the preview. Success reports 4 × 3. S03 and S04 show the current validation result before confirmation. |
| Repeated work | drawArrangement caches the preview. Changing dimensions invalidates it. Repeated frames at the same size reuse it. |
| Undo unit | Preview changes, rejection, cancellation and confirming unchanged dimensions produce no history entry. The workspace probe checks a single revision on confirmation. Shared search and paint tests passed. |
| Repeated activation | TestDockSetActions checks a held click. While open, UpdateAt routes input to the dialog. Reopening after Escape starts from the saved dimensions. |
| Cancellation and focus | Escape releases the dialog and a second click works. Both Escape and confirming the original size after a rejection leave an obsolete error in the footer. |

## Scenarios

### S01 — Grow and discard a later resize at 1160 × 820

**Steps** Hover Resize tile set and open it. Press Left and Escape. Reopen, press Right, Down and Enter. Undo and redo. Deny a Save attempt, restore access and save with Ctrl+S. Undo and confirm only a width increase, then try Redo. Cancel Close once and then discard. Reopen A and inspect Resize.

![Wide resize, save retry and close](S01.gif)

**Result** Pass. Cancelling left 3 × 2 intact. The saved 4 × 3 drawing keeps the flip, rotation, repetitions, blanks and named regions. The final width-only change was discarded.

### S02 — Protect Idle and retry at 848 × 620

**Steps** Press Left and Enter to attempt 2 × 2. Check the error, press Escape, reopen and grow to 4 × 3. Undo, redo and save. Repeat the width-only branch, cancel opening B, then open B with discard. Reopen A and inspect Resize.

![Compact invalid shrink, correction and project replacement](S02.gif)

**Result** Partial. The editor blocks removal of Idle. The error remains visible after cancellation and during the next valid preview. Successful confirmation finally replaces it. A retains the saved 4 × 3 layout and B is unchanged.

### S03 — Correct a rejected resize at 1160 × 820

**Steps** Try 2 × 2, confirm, narrow to 1 × 2 and cancel. Reopen, reject 2 × 2 again, restore 3 × 2 and confirm. Reopen and grow to 4 × 3.

![Resize feedback at 1160 × 820](S03.gif)

**Result** Pass. The warning changes from Idle to Step before Escape reports cancellation. Restoring the original width shows that all groups fit. Confirmation reports unchanged dimensions. Growth reports 4 × 3 and the project file stays unchanged before Save.

### S04 — Correct a rejected resize at 848 × 620

**Steps** Try 2 × 2, confirm, narrow to 1 × 2 and cancel. Reopen, reject 2 × 2 again, restore 3 × 2 and confirm. Reopen and grow to 4 × 3.

![Resize feedback at 848 × 620](S04.gif)

**Result** Pass. The warning changes from Idle to Step before Escape reports cancellation. Restoring the original width shows that all groups fit. Confirmation reports unchanged dimensions. Growth reports 4 × 3 and the project file stays unchanged before Save.

## Code and packages

[The bottom browser](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) routes a click to [setAction](../../../../internal/smsengine/gui/editor/tiles/browser.go). [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) gives the open dialog priority. The [resize dialog](../../../../internal/smsengine/gui/editor/tiles/arrange.go) draws the proposed size from the original pixels. [SizeSheet](../../../../internal/romkit/tile/sheet_storage.go) checks [group bounds](../../../../internal/romkit/tile/sheet.go) and copies each retained cell by coordinate. [commitSheetWithStatus](../../../../internal/smsengine/gui/editor/tiles/sheet.go) installs the validated result. The trace follows source calls. The recordings show the visible outcomes.

```mermaid
sequenceDiagram
    participant B as Project tile sets
    participant D as Resize dialog
    participant P as tile.Project
    participant E as Tiles editor
    B->>P: SheetFor active set
    B->>D: Store layout proposal
    D->>D: Adjust dimensions and redraw preview
    opt Dimensions changed after group rejection
        D->>P: ValidateGroups with proposed bounds
        D->>E: Report affected group or confirm fit
    end
    alt Cancel or unchanged
        D->>E: Acknowledge dismissal after rejection
        D->>D: endArrangement releases preview
    else Confirm a change
        D->>P: Clone and SizeSheet
        P->>P: ValidateGroups before resizing
        alt Invalid proposal
            P-->>D: Report error and keep dialog open
        else Valid proposal
            P-->>D: Retained references plus new blank cells
            D->>E: Validate then commitSheetWithStatus
            E->>E: Reload and mark one edit
        end
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> M[romkit/tile]
    T --> U[frontend/ui]
    T --> R[frontend/tilepreview]
```

### Supporting checks

- [Dock activation](../../../../internal/smsengine/gui/editor/tiles/set_actions_test.go), [partial row and sparse drawing](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [unchanged resize and cancellation](../../../../internal/smsengine/gui/editor/sheet_test.go), [group protection](../../../../internal/romkit/tile/group_test.go), search history, Save retry and Close tests passed.
- A temporary workspace test opened Resize from the bottom row on a second set at both sizes. The initial fixture omitted the new set’s palette bindings and triggered a history conflict. Binding the project palettes as normal creation does fixed the setup. The test verified rejection, cancellation, growth, complete Undo and Redo, and shrinking back to the original layout. A rotated cell on palette 1 and its displayed pixels survived. The first set stayed unchanged. The error remained after both cancellation and unchanged confirmation.
- Compared parsed manifests against a copy of the original with the six retained cells at the same coordinates and blank IDs 3–8 added at the right and bottom. The new ID counter was 9. Both complete projects matched. Captured files matched the initial bytes until Save and the saved bytes thereafter.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the second-set test as a permanent workspace regression for the bottom Resize button, including group protection, retained pixels and a valid shrink. | editor | Implemented | [TestResizeSecondTileSet](../../../../internal/smsengine/gui/editor/sheet_test.go) covers both sizes, retained artwork, group protection, cancellation and history. |
| R02 | Workflow | Clear the obsolete error when the dimensions become valid. After a rejected resize, acknowledge cancellation or unchanged confirmation without creating an edit. | editor/tiles | Implemented | [Resize feedback](../../../../internal/smsengine/gui/editor/tiles/arrange.go) verified in S03 and S04. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement” approved R01 and R02. Both verified at both window sizes.
