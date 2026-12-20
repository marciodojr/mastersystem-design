# M115 · Dock · Set actions

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** R01–R03 implemented · Follow-up recordings ready

## Process

Use the six project tile set icons to inspect available actions, make a new sheet, then keep only a rename of Gem 2. Discard a later branch.

## Starting point

- Revision `7fda095` · Linux with Xvfb, private libraries and disposable projects. Includes local M115 selection, navigation, resize and wheel changes.
- Use the [selection fixture](../115-toggle-selection/review.md#starting-point) with just the first three cards. Start on Default Tile Set with no history, clean file, no artwork draft and normal dock height. Pick Gem 2.

## Control

Tiles → Editor → Project tile sets, right edge of the dock. The checklist treats this strip as one control. From left to right the action IDs are artwork, new_sheet, resize_sheet, rename, duplicate and remove. Hover and left click each.

## Expected behavior

Check all six right-aligned icons, hover labels and direct clicks.

Each icon identifies and opens its own action. Cancelling import, resize, rename, duplicate and removal leaves the project untouched. New immediately creates one 32 × 24 Tile set 01. Undo it before renaming Gem 2 to Lantern. Only the name of set 2 should differ on disk.

## Validation method

S01 at 1160 × 820 checks six hover labels, click routing, failure and retry and close. S02 repeats at 848 × 620 with project replacement. Use paced desktop frames, keyboard confirmation and cancellation, undo, redo, branching and whole-file comparisons. S03 at 848 × 620 checks Duplicate and Remove on an empty set, a second New click and Undo. Expect supported actions to work or explain unavailability before confirmation.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | All six icons opened the intended action. S05–S08 show the corrected dimensions and matching resume hints. |
| Undo | Pass | New disappears with one Undo. Undo after Rename restores Gem 2. |
| Redo | Pass | Redo restores one new set or the renamed set. Creating a different edit after Undo prevented Redo from restoring the abandoned New. |
| Save | Pass | S02 and S04 saved only the name change. S04 checked denied writes and retry. S01 recorded an incorrect text entry before Save. |
| Discard changes | Pass | S02 cancelled replacement then switched to B. S04 cancelled close then discarded. A reopened with the saved name. |
| Runtime calls | Pass | Direct desktop clicks, two temporary input probes and the source trace below. |
| Package imports | Pass | The graph covers direct dependencies checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Each icon shows its label. Import opens the picker, New opens the sheet immediately, Resize and Remove open dialogs, Rename and Duplicate replace the dock header with a name field. |
| Repeated work | Hovering causes no project edit. A probe held New down for ten updates per click. Each distinct click added one set and increased the revision once. No deferred job to flush. |
| Undo unit | Opening and cancelling prompts stayed clean. A committed creation and rename each used one step. TestSheetSearchAndPaintShareHistory covers the shared search and painting timeline. |
| Repeated activation | Two consecutive clicks with separate releases produced two sheets. The gap before New did nothing. A click at its former position during Rename did not create a set. No second New keyboard binding. |
| Cancellation and focus | Escape returned to Gem 2 from the initial picker and each prompt. Ctrl+A targeted the name field in S02 and S04. S01 missed that chord. OS focus loss was not tested. |

## Scenarios

The GIFs are paced X11 captures. Rings mark the pointer. The isolated environment used the built-in file picker. Open Gem 2. Hover and click Import, cancel, open Resize and increase the width once before cancelling. Open and cancel Rename, Duplicate and Remove. Click New, undo, redo and undo. Select Gem 2 again and rename it Lantern using Ctrl+A and Enter. Undo and redo the rename. Save. Click New again, undo, rename Lantern to Draft and try Redo. Cancel and repeat the discard route. Reopen A.

### S01 — Six targets and a missed select-all at 1160 × 820

**Steps** Follow the sequence above. Deny the first Save by removing directory write permission on A, restore permission and retry. Cancel close, then discard.

![Full-size dock actions followed by a rename with an unexpected prefix](S01.gif)

**Result** Partial. All six controls routed correctly. The simulated Ctrl+A left a literal “a” in the draft. The field showed “Gem 2aLantern” before confirmation. The file contained that name and no unrelated changes. The capture cannot establish why the modifier was missed. S04 repeats with a separate selection check.

### S02 — Compact dock and project replacement at 848 × 620

**Steps** Use the same actions, save directly, cancel opening B once and then discard to open B. Check M before reopening A.

![All six compact icons, cancelled drafts and saved rename](S02.gif)

**Result** Pass. The resize preview changed from 3 × 1 to 4 × 1 and cancellation preserved 3 × 1. New created Tile set 01 with 32 × 24 cells. The saved project matched the baseline with only set 2 renamed Lantern. Discard removed the later Draft name and left no extra set.

### S03 — Duplicate and remove a new sheet at 848 × 620

**Steps** Click New, accept the default Duplicate name and confirm Remove on the copy. Click New again and undo twice. Leave the disposable project unsaved.

![A 32 × 24 copied sheet has a removal prompt reporting zero tiles](S03.gif)

**Result** Partial. The duplicate and removal succeeded. The card showed **32 × 24 tiles**, but confirmation said **0 tiles**. The second New opened Tile set 02. Undo removed it and another Undo restored Tile set 01 Copy. The original file remained byte-identical.

### S04 — Verify the selected name and retry Save at 1160 × 820

**Steps** Repeat S01 with a pause and separate capture after Ctrl+A before typing each name. Verify the field, Save failure, retry, close cancellation and reopen.

![All six dock actions with an explicit select-all step before typing](S04.gif)

**Result** Pass. The saved file differed only in the name of set 2. The first write left the original file intact. After retry and discard, Lantern remained and Draft was gone.

### S05 — Remove and resume artwork at 1160 × 820

**Steps** With the local follow-up changes, inspect removal of Gem 2, cancel, create a blank set and duplicate it. Remove the copy, undo and redo. Return to Gem 2 and use the dock to import a disposable 9 × 9 PNG. A temporary desktop picker stub returns that file path. Hide the review by clicking Editor. Hover over both import controls, resume from the dock, hide it again and resume from the rail.

![Sheet dimensions, conditional ROM warning and matching resume hints in the larger window](S05.gif)

**Result** Pass. The 3 × 1 mapped set showed the numeric ROM warning. The 32 × 24 copy showed its full dimensions without that warning. Both controls displayed “Resume artwork import” and returned to the same review. Disk contents were unchanged.

### S06 — Compare labels at 848 × 620

**Steps** Repeat S05 in the compact window. An initial launch ended before any window appeared because gamepad initialization was interrupted. The retry used the default graphics environment.

![The compact import controls show the same hint, with a long removal status line](S06.gif)

**Result** Partial. Both hints and the dialog text were correct, and both controls resumed the artwork. The initial status repeated the dialog and clipped the final keyboard hint. S08 covers the shorter wording.

### S07 — Shorter removal status at 1160 × 820

**Steps** Check the revised status for Gem 2, cancel, create a sheet, duplicate it and confirm removal of the copy. Undo and redo.

![Removal of a new copy shows dimensions and keyboard shortcuts](S07.gif)

**Result** Pass. The dialog retains the warning for Gem 2. The status shows the set name, dimensions and both keys. Undo restores the copy and Redo removes it.

### S08 — Shorter removal status at 848 × 620

**Steps** Repeat S07 at the minimum window size. Check both lines before confirming and the status after removal.

![Both shortcut labels fit below the compact removal dialog](S08.gif)

**Result** Pass. Both fixture names, the dimensions and the two shortcuts fit. The success message reports the 32 × 24 dimensions. Neither S07 nor S08 saved any changes.

## Code and packages

The [action labels and order](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) feed [drawSetActions and sheetList](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go). Rendering and clicks share setButton bounds. [setAction](../../../../internal/smsengine/gui/editor/tiles/browser.go) dispatches the chosen ID. The strip uses 36 px icon buttons with 4 px gaps and a 10 px inset from the right edge of the dock.

| Action | Path and commit boundary |
|---|---|
| Import artwork | [openImport](../../../../internal/smsengine/gui/editor/tiles/modes.go) invokes the [workspace callback](../../../../internal/smsengine/gui/editor/assets.go). [startImport](../../../../internal/smsengine/gui/editor/import.go) resumes a hidden review or opens the [picker](../../../../internal/smsengine/gui/editor/import_picker.go). Opening alone makes no edit. |
| New tile set | [NewSheet](../../../../internal/romkit/tile/sheet_storage.go) chooses the first free numbered name. The editor installs the clone and marks it dirty on success. |
| Resize tile set | [arrangeInput](../../../../internal/smsengine/gui/editor/tiles/arrange.go) previews draft dimensions. Confirmation validates a resized copy before installing it. |
| Rename and Duplicate | [updateSetName](../../../../internal/smsengine/gui/editor/tiles/sets.go) calls [RenameSet or DuplicateSet](../../../../internal/romkit/tile/catalog.go). Rejected names leave the draft open. |
| Remove tile set | [confirmRemoval](../../../../internal/smsengine/gui/editor/tiles/removal.go) counts mapped slots. [confirmRemovalAccepted](../../../../internal/smsengine/gui/editor/tiles/editor.go) uses RemoveStoredSet for sheets without slots or [PlanRemoval](../../../../internal/romkit/projectassets/removal.go) for sets needing reference checks. |

S03’s old count described mapped slots, excluding cells stored on the sheet itself. The revised dialog uses SheetFor dimensions and uses the slot list only for the warning and removal path. The [rail](../../../../internal/smsengine/gui/editor/tiles/draw.go) and dock now share importArtworkHint. A temporary variant of [TestEditorRailResumesCorrectedImport](../../../../internal/smsengine/gui/editor/import_test.go) returned through the dock instead of the rail. At both sizes, the same correction, draft history and active set survived. S05 and S06 verify the revised labels on screen. S01–S04 start without a hidden draft.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant R as ROMKit
    W->>T: UpdateAt and sheetList hit test
    alt Gap or prompt owns input
        T->>T: No new set action
    else Import
        T->>W: Registered import callback
        W->>W: Resume draft or show picker
    else New
        T->>R: NewSheet on cloned project
        R-->>T: New ID or error
    else Resize, Rename, Duplicate or Remove
        T->>T: Show draft or confirmation
        alt Escape
            T->>T: Drop pending action
        else Confirm
            T->>R: Validate and apply operation
            R-->>T: Result or rejection
        end
    end
    opt Successful project change
        T->>T: Mark dirty
        W->>W: Undo, redo and branch
        W->>W: Save or report failure and retry
        W->>W: Discard later changes
    end
```

```mermaid
flowchart LR
    editor --> tiles
    editor --> ui[frontend/ui]
    tiles --> ui
    tiles --> interaction[frontend/interaction]
    tiles --> tile[romkit/tile]
    tiles --> projectassets[romkit/projectassets]
    projectassets --> tile
```

The callback in the sequence does not create a reverse package import. Verified with go list for editor, editor/tiles and romkit/projectassets. The temporary button probe used UpdateAt with three sets at both content sizes. Passing checks include [bounds](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go), [Import routing](../../../../internal/smsengine/gui/editor/tiles/commands_test.go), [resize, creation and name drafts](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [removal confirmation](../../../../internal/smsengine/gui/editor/tiles/dialog_test.go), [reference checks](../../../../internal/smsengine/gui/editor/tile_removal_test.go) and [shared history](../../../../internal/smsengine/gui/editor/sheet_test.go). Individual action workflows remain listed separately in the checklist.

The permanent [Set action tests](../../../../internal/smsengine/gui/editor/tiles/set_actions_test.go) cover both layouts through UpdateAt, held and repeated clicks, gaps, cancellation, unchanged drafts, hidden import state and mapped, stored and mixed sheet labels. S05–S08 use disposable projects and leave the files untouched.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Show the selected set name and sheet dimensions in the removal confirmation and status. Keep dependency warnings when relevant. | Tiles removal | Implemented | [Removal wording](../../../../internal/smsengine/gui/editor/tiles/removal.go) verified in [S07](S07.gif) and [S08](S08.gif), plus TestRemovalDescribesSheet. |
| R02 | Workflow | Share the rail’s “Resume artwork import” label with the dock whenever a hidden draft exists. | Tiles toolbar | Implemented | [Shared hint](../../../../internal/smsengine/gui/editor/tiles/modes.go) verified in [S05](S05.gif) and [S06](S06.gif), plus TestImportArtworkHintFollowsDraft. |
| R03 | Code | Add a table-driven UpdateAt test for all six click targets, gaps, held clicks and cancellation at both sizes. | Tiles tests | Implemented | [TestDockSetActions](../../../../internal/smsengine/gui/editor/tiles/set_actions_test.go) passed at both sizes. |

## File review

See S05 and S06 for the import routes and S07 and S08 for the final removal status.

**Reviewer notes**

**Feedback log**

F01 · Chat · “apply the suggestions” · Applied R01, R02 and R03. The compact follow-up exposed a clipped status line, shortened and checked again in S07 and S08.
