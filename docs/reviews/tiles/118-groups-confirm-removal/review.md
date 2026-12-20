# M118 · Groups · Confirm removal

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Remove a named pose while keeping its mirrored artwork and an unrelated group. Reopen the project to check exactly what survived.

## Starting point

Revision feb2d48f with local sheet, Groups and Slice sheet changes. Linux X11 under Xvfb with private settings, library and disposable copies of gotiles A and gopickuproom B. A starts clean with no selection or history. Its 3 × 2 sheet repeats an asymmetric tile with a mirrored middle column. Gem (ID 1, pose only) occupies (1, 1). Coin (ID 2) occupies (2, 1).

## Control

Tiles → Editor → Groups → Remove (removeGroup) → Remove group? (confirmRemove) → Remove. Select a matching group first. Click Remove or press Enter to commit. Escape dismisses the proposal.

## Expected behavior

Only the confirmed group disappears. Keep every pixel, transform, palette, sheet cell and other group. Cancellation preserves the selection and history. One Undo restores the original group and Redo removes it again. Save and reopen should preserve the deletion. Discard should restore the saved state.

## Validation method

S03 (wide) and S04 (compact) repeat cancellation, confirmation, Undo and Redo. Remove Coin next to verify that the status uses the correct name each time.

S05 retries compact input with a longer pause after each action to capture settled messages.

S01 at 1160 × 820 uses pointer confirmation, denied Save and retry, then Close. S02 at 848 × 620 uses Enter and replacement with B. Hover without a selection, select Gem, cancel, retry, confirm, undo, redo and save. Undo and remove Coin instead, try Redo, cancel discard, then discard and reopen. Inspect both positions and compare full saved JSON. Record discrete X11 states paced at 800 ms with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01–S02 name Gem and say its artwork will be kept. The preview changes from Gem · Pose to Selection after confirmation. |
| Undo | Pass | One Undo restores Gem with its pose flag and the original ordering. |
| Redo | Pass | Redo removes Gem again. Removing Coin after Undo clears the original Redo. |
| Save | Pass | S01 denied write leaves A unchanged. Both saves remove only Gem. |
| Discard changes | Pass | S01 closes and S02 replaces A with B after cancelling discard once. A reopens with Coin intact. |
| Runtime calls | Pass | S01–S02 and the temporary editor test cover confirmation, cancellation and restoration. |
| Package imports | Pass | Direct dependencies checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Remove is unavailable without a matching selection. After confirmation the thumbnail disappears and the rectangle remains selected. |
| Repeated work | The pending proposal remains stable during hover and a 350 ms pause. Only a new removal request builds another copy. |
| Undo unit | The temporary test confirms a single revision. S01–S02 undo and redo once before saving. |
| Repeated activation | Simultaneous click and Enter, hold and release remove Gem once in the temporary test. Both desktop runs accept a deliberate retry. |
| Cancellation and focus | Escape leaves Gem selected. The same button reopens the dialog. Cancelling discard returns keyboard control to Tiles. |

## Scenarios

### S01 — Confirm by pointer at 1160 × 820

**Steps** Select Gem, inspect the dialog, press Escape and retry. Confirm by pointer. Undo and redo, deny a save, restore write access and retry. Undo and remove Coin instead. Try Redo. Cancel Close, then discard and reopen A. Select each original position.

![Pointer removal, retry, alternate deletion and close](S01.gif)

**Result** Pass. The denied save preserved the original file. Retry removed only Gem. The alternate deletion left Gem available until discard. Reopening showed the original mirrored artwork and Coin.

### S02 — Confirm with Enter at 848 × 620

**Steps** Repeat the confirmation with Enter, undo, redo and save. Undo, remove Coin and try Redo. Open B, cancel discard, then retry and accept. Reopen A and inspect both positions.

![Compact removal, project replacement and reopening](S02.gif)

**Result** Pass. The same one-group change persisted. All 70 file snapshots across S01–S02 matched the expected save states. Coin retained ID 2 and its original position. B stayed byte-identical.

### S03 — Confirm two named removals at 1160 × 820

**Steps** Cancel Gem removal, retry and confirm by pointer. Undo and redo, then select Coin and confirm with Enter. Leave the project unsaved.

![Wide named status after each confirmation](S03.gif)

**Result** Pass. Escape left the previous status intact. Confirmation showed “Removed Gem. Artwork kept.” Undo and Redo affected Gem alone. Removing Coin then named Coin and left all six cells visible.

### S04 — Capture compact feedback at 848 × 620

**Steps** Repeat S03 using Enter for both confirmations.

![Compact confirmation and second named result](S04.gif)

**Result** Partial. The captured frames still showed the Gem dialog after Escape and Enter. Undo and Redo showed the expected changes and the final status named Coin. S05 repeats this check with more time between actions.

### S05 — Verify both names at 848 × 620

**Steps** Repeat the keyboard confirmation run with a longer pause before each screenshot.

![Compact cancellation and both named messages](S05.gif)

**Result** Pass. Cancelling left the previous status intact. Both “Removed Gem. Artwork kept.” and “Removed Coin. Artwork kept.” fit in the status bar. All 51 snapshots in S03–S05 matched the original files.

## Code and packages

[Groups](../../../../internal/smsengine/gui/editor/tiles/groups.go) looks for an exact rectangle, preferring the focused group ID when bounds match. The action copies the group list and removes one entry. [WithGroups](../../../../internal/romkit/tile/group.go) validates a project copy. [ConfirmDialog](../../../../internal/frontend/ui/dialog.go) returns one action to the [editor](../../../../internal/smsengine/gui/editor/tiles/editor.go). Only confirmation calls [commitSheetWithStatus](../../../../internal/smsengine/gui/editor/tiles/sheet.go). [Cancellation](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) reloads the live sheet and clears the pending confirmation message. [History](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go) belong to the workspace.

The sequence follows the handlers. Screenshots and snapshot comparisons verify outcomes. The import graph includes only direct edges checked with go list.

```mermaid
sequenceDiagram
    participant A as Artist
    participant T as Tiles
    participant R as ROMKit tile
    participant D as ConfirmDialog
    participant W as Workspace
    A->>T: Remove
    alt No matching group
        T-->>A: Disabled
    else Gem selected
        T->>R: WithGroups on copy without Gem
        alt Validation fails
            R-->>T: Report error, no proposal
        else Valid
            R-->>T: Candidate with Coin and original cells
            T->>D: Request removal of Gem
            alt Escape
                D-->>T: Cancel and reload original
            else Click Remove or press Enter
                D-->>T: Confirm
                T->>T: Commit candidate once
                T-->>W: Publish tile change
                A->>W: Undo or Redo
                W->>T: Restore tile checkpoint
                A->>W: Save or discard changes
            end
        end
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> R[romkit/tile]
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    U --> I
    T --> P[romkit/projectassets]
    W --> P
```

### Supporting checks

The permanent [TestConfirmGroupRemovalHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) checks cancellation, simultaneous click and Enter, a single revision, the named result, all sheet pixels and the complete project through Undo and Redo. The surviving pose has ID 17.

A temporary TestConfirmRemovalReview used UpdateAt at both widths. It compared the entire project after removal with a clone missing only Gem, checked all mirrored pixels and verified that one revision was committed. It restored both history snapshots and round-tripped through ROMKit Save and Load. [TestGroupFillAndBounds](../../../../internal/smsengine/gui/editor/tiles/groups_test.go), [TestSheetSearchAndPaintShareHistory and TestShowInMapHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a dedicated regression for removing one of two groups, comparing the full project, remaining group ID, pixels and single revision through Undo and Redo. | gui/editor/tiles | Implemented | [TestConfirmGroupRemovalHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) passed along with the Tiles and editor packages. |
| R02 | Workflow | Replace “Sheet updated.” after confirmation with “Removed Gem. Artwork kept.” using the actual group name. | gui/editor/tiles | Implemented | [Removal status](../../../../internal/smsengine/gui/editor/tiles/groups.go) verified with two names and cancellation in S03 and S05. |

## File review

The original rectangle remains selected after removal.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement those” · Added the workspace regression and named feedback on confirmation. S03 and S05 cover both widths.
