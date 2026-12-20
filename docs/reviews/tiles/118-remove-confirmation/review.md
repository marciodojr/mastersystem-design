# M118 · Remove confirmation

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Delete an unused drawing, verify that the Map still points to the surviving artwork and check recovery before and after saving.

## Starting point

Revision feb2d48f with local work through Cancel stroke. Linux Xvfb with EGL_PLATFORM=x11, separate home and private library per run. Copy gotiles to A and gopickuproom to A/B. Use the [Duplicate fixture](../118-set-remove-tile-set/review.md) with 3 × 2 drawings Default Tile Set and elm, repeated flipped and rotated artwork, Step and Idle groups, and next tile ID 6. Start clean in Tiles on Default Tile Set with empty history and no region selected.

## Control

Tiles → Project tile sets → Remove tile set → Remove. Click the dialog action or press Enter. Escape dismisses the prompt. The [opener review](../118-set-remove-tile-set/review.md) covers locating the button.

## Expected behavior

Opening the dialog must leave the project unchanged. Confirmation must reject referenced artwork or remove exactly the named set in one edit. Preserve surviving IDs, transforms, stored pixels, palette assignments, groups and Map references. Undo restores the complete set. Redo reapplies the removal. Save persists it while discarding a later branch keeps the deletion.

## Validation method

S03 at 1160 × 820 and S04 at 848 × 620 repeat the S02 rejection. Check that the complete explanation fits, the original set remains selected and a second Remove opens the same prompt. Cancel and verify that the manifest stays unchanged.

S01 at 1160 × 820 maps all 768 base cells to ID 3 in elm. Remove the first allocated set with the mouse. Expect ID 3 to move from slot 1 to 0 without changing any Map IDs. S02 at 848 × 620 maps all cells to ID 1. Convert elm's ID 3 to stored artwork in the starting fixture. Try deleting the referenced source first, then confirm removal of elm with Enter. Expect no allocation changes.

Use paced X11 captures with pointer rings. Pause over Remove, check cancellation and retry, rapid repeated confirmation, Undo, Redo, denied Save and retry in S01, normal Save in S02, then undo and create a new branch. Cancel the discard prompt and check shortcut recovery. Discard via Close or Open and reopen A. Compare full manifest snapshots and check the other project and private library.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 removed the intended set. S03 and S04 explain why stored artwork cannot satisfy the last allocated tile requirement. |
| Undo | Pass | One step restored the removed set. The input probe also restored base, scenery and sprite slot references together. |
| Redo | Pass | Redo reapplied deletion once. Creating Tile set 01 after Undo replaced that branch. |
| Save | Pass | S01 retained Unsaved after write denial. Retry and S02 persisted the intended catalog and Map IDs. |
| Discard changes | Pass | Close and Open both allowed cancellation and subsequent input. Discard kept the saved deletion. |
| Runtime calls | Pass | A temporary dispatch test checked the paused dialog, revision count and live references at both sizes. |
| Package imports | Pass | Checked the direct edges below with go list for editor, editor/tiles and projectassets. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Both dialogs name the drawing and dimensions. Only S01 warns about numeric ROM references. Confirmation names the removed set and marks the project unsaved. |
| Repeated work | Twenty idle dispatches while the dialog was open left the full tile snapshot and revision unchanged. |
| Undo unit | Two successive Enter presses produced one revision. TestSheetDeleteAndSearchShareHistory checks both search and drawing orders separately. |
| Repeated activation | Escape and reopening worked at both sizes. S02 accepted the stored deletion after a rejected attempt on the source. |
| Cancellation and focus | TestRemoveTileSetHistory checks Escape preserves selection and Redo. After declining discard, M changed tools in A. |

## Scenarios

### S01 — Remove the first allocated set at 1160 × 820

**Steps** Open Remove on Default Tile Set. Hover, cancel, reopen and click Remove. Undo, redo, deny write access and retry Save after restoring access. Undo and create a new set. Try Redo. Cancel Close, press M, close again and discard. Reopen and inspect the remaining set.

![Mouse confirmation, slot compaction, failed save, retry and discard](S01.gif)

**Result** Pass. The allocation dropped from two slots to one. Tile ID 3 moved to slot 0. All 768 Map cells retained ID 3. The first Save left the original file intact. After reopening, the prompt identified elm.

### S02 — Remove a stored drawing at 848 × 620

**Steps** Try confirming deletion of Default Tile Set. Select elm, inspect Remove, cancel, reopen and press Enter twice. Undo, redo and save. Undo again, create a set and try Redo. Cancel Open, press M, repeat Open and discard into B. Reopen A.

![Last slot rejection, stored deletion, history, save and project replacement](S02.gif)

**Result** Partial. Frame 3 correctly blocked removal of the final allocated tile. Its message did not explain why the six positions in elm could not satisfy that requirement. The stored deletion succeeded once. The original slot, all Map cells and the remaining sheet stayed intact.

### S03 — Last allocated tile at 1160 × 820

**Steps** Use the S02 fixture. Confirm deletion of Default Tile Set with Enter, read the warning, reopen Remove and press Escape.

![Last allocated tile warning and unchanged selection at 1160 × 820](S03.gif)

**Result** Pass. “Keep at least one allocated tile. Stored artwork doesn’t count.” fit the status bar. The second prompt still named Default Tile Set. All five manifest snapshots were identical.

### S04 — Last allocated tile at 848 × 620

**Steps** Use the S02 fixture. Confirm deletion of Default Tile Set with Enter, read the warning, reopen Remove and press Escape.

![Last allocated tile warning and unchanged selection at 848 × 620](S04.gif)

**Result** Pass. “Keep at least one allocated tile. Stored artwork doesn’t count.” fit the status bar. The second prompt still named Default Tile Set. All five manifest snapshots were identical.

## Code and packages

[confirmRemoval](../../../../internal/smsengine/gui/editor/tiles/removal.go) captures the set label and slot list. [UpdateAt and confirmRemovalAccepted](../../../../internal/smsengine/gui/editor/tiles/editor.go) consume the [shared dialog action](../../../../internal/frontend/ui/dialog.go) and clear the pending request before mutation. [RemoveStoredSet](../../../../internal/romkit/tile/sheet_storage.go) drops a stored drawing directly. Allocated removal uses [PlanRemoval and ApplyReferences](../../../../internal/romkit/projectassets/removal.go). [WithoutSlots](../../../../internal/romkit/tile/catalog.go) rejects zero remaining slots before the [workspace callback](../../../../internal/smsengine/gui/editor/tile_removal.go) can check Map dependencies. [History](../../../../internal/smsengine/gui/editor/history.go) restores the referenced assets together. [Save](../../../../internal/smsengine/gui/editor/assets.go) persists the accepted project.

The editor translates ErrLastTileSlot into a [Tiles message](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) and passes other errors through unchanged. The sequence follows source inspection. The probe observed revisions and references at dispatch boundaries. The return to the workspace for reference checks is a callback.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant D as ConfirmDialog
    participant P as ROMKit
    T->>D: Show name, dimensions and applicable warning
    D-->>T: Remove click or Enter
    T->>T: Clear pending removal
    alt No allocated slots
        T->>P: RemoveStoredSet
    else Allocated slots
        T->>P: PlanRemoval
        opt Plan retains at least one slot
            T->>W: Validate and remap via callback
            W->>P: ApplyReferences for rooms and actors
        end
    end
    alt Rejected
        T->>T: Report reason and retain original data
    else Accepted
        T->>T: Select survivor and mark dirty
        T-->>W: Publish one revision
        W->>W: Undo or redo with references
        W->>W: Save or retain changes for retry
        W->>W: Discard later branch on Close or Open
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    T --> P[romkit/projectassets]
    W --> P
    T --> A[romkit/tile]
    P --> A
    P --> M[romkit/tilemap]
    P --> S[romkit/actor]
```

### Supporting checks

- All 49 original manifest snapshots matched the original or saved bytes at the expected step. Full saved objects matched the expected removals and last-set counters. Next tile ID remained 6. B and the private libraries remained unchanged.
- The temporary workspace test started with two allocated slots and references to slot 1 in base, scenery and a sprite part. All three went to 0 on confirmation, back to 1 on Undo and to 0 on Redo at both sizes.
- Focused [dialog](../../../../internal/smsengine/gui/editor/tiles/dialog_test.go), [description](../../../../internal/smsengine/gui/editor/tiles/set_actions_test.go), [workspace](../../../../internal/smsengine/gui/editor/tile_removal_test.go), [search history](../../../../internal/smsengine/gui/editor/sheet_test.go) and [reference](../../../../internal/romkit/projectassets/removal_test.go) tests passed. The mapped workspace test covers a Map dependency with another slot available.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Turn the temporary first-slot test into a permanent confirmation, Undo and Redo test for base, scenery and sprite references. | gui/editor | Implemented | [TestRemoveFirstSetRestoresReferences](../../../../internal/smsengine/gui/editor/tile_removal_test.go) passed at both sizes with repeated Enter, one revision and all three consumers restored through Undo and Redo. |
| R02 | Workflow | Explain the last-slot rejection with “Keep at least one allocated tile. Stored artwork doesn’t count.” | editor/tiles | Implemented | [S03](S03.gif) and [S04](S04.gif) verify the [warning](../../../../internal/smsengine/gui/editor/tiles/removal.go). TestRemoveTileSetHistory checks rejection leaves selection, history and saved state intact. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Added permanent reference coverage and clarified the last allocated tile warning. Verified both window sizes.
