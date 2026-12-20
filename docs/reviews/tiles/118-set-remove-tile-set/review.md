# M118 · Set · Remove tile set (`remove`)

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Remove an unused copy while keeping the drawing used by the Map. Save, discard a later change and verify the project after reopening.

## Starting point

Revision feb2d48f with local work through Duplicate. Linux Xvfb, private settings and library, disposable gotiles A and nested gopickuproom B. Use the saved S05 Duplicate fixture with Default Tile Set (slot 0) and elm (slot 1). Both are 3 × 2 with Step and Idle, a flip and a rotation. Only elm has the painted blank. Start clean on Default Tile Set with no selection or history.

## Control

Tiles → Editor → Project tile sets → Remove tile set. The last icon opens a confirmation for the active drawing. Enter confirms and Escape cancels. Check the mouse actions separately and compare Delete with this button.

## Expected behavior

Try removal with dependencies and a removable copy.

Block referenced removal without changing history or data. Identify the set before confirmation. Cancelling should keep it active. Removing elm should leave the original artwork, groups, palettes and references intact. Undo must recover the complete copy and Redo remove it again.

## Validation method

Paced X11 captures. S01 at 1160 × 820 checks hover, dependency rejection, cancellation and removal of elm, Undo, Redo, denied Save and retry. Undo, branch, cancel Close and discard. S02 at 848 × 620 repeats with normal Save and project replacement. Compare complete manifests, the reopened project and independent workspace assertions for stored drawings and repeated input.

S01 and S02 revealed that gotiles has no saved map. They check removal of the first set and rejection of the last slot. S03 and S04 repeat the planned dependency and unused-copy checks with a saved 32 × 24 base map referencing tile ID 1 throughout.

S05 and S06 use the mapped fixture with a 96-character source name (spaced at 1160 × 820 and unbroken at 848 × 620). Reject removal of the source. Cancel and confirm removal of elm with the mouse, undo, redo and undo again. Paint and save to verify only elm changes.

S07 and S08 repeat the follow-up with corrected pointer positions at the button centers. S05 and S06 clicked above the actions.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S07 and S08 keep long warnings inside the dialog and verify both pointer actions. Delete documentation now matches the command. |
| Undo | Pass | S07 and S08 restore and select elm. Only the restored drawing receives the next stroke. |
| Redo | Pass | Redo removes only the original target. Creating a new drawing after Undo supersedes Redo. |
| Save | Pass | S01 and S03 preserve the original file on write failure. Retry, normal Save and reopen match the expected manifests. |
| Discard changes | Pass | Close and Open both preserve the draft on cancellation and discard only the later branch on confirmation. |
| Runtime calls | Pass | The probe checks revisions, active IDs, cancellation and complete snapshots. Reference tests exercise room and sprite conflicts. |
| Package imports | Pass | The direct package edges below match go list for editor, editor/tiles and romkit/projectassets. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The prompt names the drawing and dimensions. The warning overflow in S01–S04 is resolved in S07 and S08. The footer reports cancellation or the blocking room and cell. |
| Repeated work | Opening and pausing leaves data unchanged. The slot list is collected on opening. Only confirmation plans removal and checks references. The probe measured one revision after repeated Enter. |
| Undo unit | One change per accepted removal. TestSheetSearchAndPaintShareHistory covers both focus orders. Neither cancelling a dialog after Undo nor opening it adds history. |
| Repeated activation | The workspace probe double-clicked, cancelled, reopened and sent Enter twice. Exactly one set disappeared. S03 and S04 successfully retried on a different drawing after rejection. |
| Cancellation and focus | Escape retains elm in S03 and S04. Deactivation calls CancelRemoval by inspection. Delete did not open removal in the probe. It is bound to Clear pixels in the editor. |

## Scenarios

### S01 — Remove an unreferenced original at 1160 × 820

**Steps** Hover Remove, click it and confirm Default Tile Set. Click the former second-card location. Open removal for the remaining drawing, cancel, retry and confirm. Undo and redo. Deny directory writes, try Save, restore access and retry. Undo, create a new set and try Redo. Cancel Close, press M, close again with discard and reopen A.

![Wide removal, last-slot guard, failed Save and Close](S01.gif)

**Result** Partial. The intended dependency was absent because the fixture had no saved map. Removing the original was allowed. The last-slot guard then protected elm. Save preserved elm including its painted blank and both groups. The warning overflowed the dialog.

### S02 — Remove the first set and replace A at 848 × 620

**Steps** Repeat S01 through Redo. Save normally, undo, create another drawing and try Redo. Open B, cancel discard and check keyboard input. Retry, confirm discard, inspect B and reopen A.

![Compact removal, last-slot guard and project replacement](S02.gif)

**Result** Partial. The same fixture limitation and overflow occurred. The compacted slot still referred to elm’s original pattern ID 3. The saved project reopened with elm alone.

### S03 — Protect a mapped drawing and remove elm at 1160 × 820

**Steps** With the saved map, confirm removal of Default Tile Set. Check the error and both cards. Select elm, cancel its removal and retry. Undo, inspect the highlighted card, redo and repeat the denied Save, retry, branch and Close sequence from S01.

![Wide map dependency, unused copy removal and history](S03.gif)

**Result** Partial. The error identified main, base row 1, column 1 and tile 1. Both cards survived rejection. Escape retained elm. Confirmation removed elm alone. Undo restored its card but kept Default Tile Set selected. Redo and Save retained the original sheet and the full map.

### S04 — Protect the map and switch projects at 848 × 620

**Steps** Repeat S03 through Redo. Save, undo and create another drawing. Attempt Redo and repeat the replacement and reopening checks from S02.

![Compact map dependency, removal, Undo, Redo and replacement](S04.gif)

**Result** Partial. The map guard worked. Frames 9–11 show the surviving selection before, during and after Undo. The restored elm card was available but inactive. The later branch was discarded. The saved drawing and map remained intact.

### S05 — Check a spaced name at 1160 × 820

**Steps** Attempt to remove the mapped set with a 96-character name. Select elm and try Cancel and Remove with the mouse. Undo, redo, undo, paint and save.

![Removal prompt and selection at 1160 × 820](S05.gif)

**Result** Partial. The full warning fits. The pointer landed just above the buttons, leaving the dialog open. No edit occurred and the file remained unchanged. The corrected run is S07.

### S06 — Check an unbroken name at 848 × 620

**Steps** Attempt to remove the mapped set with a 96-character name. Select elm and try Cancel and Remove with the mouse. Undo, redo, undo, paint and save.

![Removal prompt and selection at 848 × 620](S06.gif)

**Result** Partial. The full warning fits. The pointer landed just above the buttons, leaving the dialog open. No edit occurred and the file remained unchanged. The corrected run is S08.

### S07 — Check a spaced name at 1160 × 820

**Steps** Attempt to remove the mapped set with a 96-character name. Select elm and try Cancel and Remove with the mouse. Undo, redo, undo, paint and save.

![Removal prompt and selection at 1160 × 820](S07.gif)

**Result** Pass. The full name and warning fit. Cancel kept elm active. Remove selected the survivor. Undo selected elm, Redo selected the survivor and a second Undo selected elm. The saved project differed only by one pixel in elm. All 768 map references were unchanged.

### S08 — Check an unbroken name at 848 × 620

**Steps** Attempt to remove the mapped set with a 96-character name. Select elm and try Cancel and Remove with the mouse. Undo, redo, undo, paint and save.

![Removal prompt and selection at 848 × 620](S08.gif)

**Result** Pass. The full name and warning fit. Cancel kept elm active. Remove selected the survivor. Undo selected elm, Redo selected the survivor and a second Undo selected elm. The saved project differed only by one pixel in elm. All 768 map references were unchanged.

## Code and packages

[The browser](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) calls [setAction](../../../../internal/smsengine/gui/editor/tiles/browser.go). [confirmRemoval](../../../../internal/smsengine/gui/editor/tiles/removal.go) captures the label and slot list. [The shared dialog](../../../../internal/frontend/ui/dialog.go) measures wrapped lines on opening and when the available width changes. The same layout supplies both button hit targets. [UpdateAt and confirmRemovalAccepted](../../../../internal/smsengine/gui/editor/tiles/editor.go) route cancellation and confirmation.

[RemoveStoredSet](../../../../internal/romkit/tile/sheet_storage.go) handles sets with no slots. For other drawings, [PlanRemoval](../../../../internal/romkit/projectassets/removal.go) calls [WithoutSlots](../../../../internal/romkit/tile/catalog.go). The [workspace callback](../../../../internal/smsengine/gui/editor/tile_removal.go) checks all rooms and sprite parts before applying the remap. [PrepareSheetRestore](../../../../internal/smsengine/gui/editor/tiles/history.go) normally keeps a surviving tab. [Workspace history](../../../../internal/smsengine/gui/editor/history.go) explicitly restores sheet focus for duplication and removal. [Save](../../../../internal/smsengine/gui/editor/assets.go) snapshots the resulting project. The call sequence is from source inspection. The recordings and tests provide behavioral evidence.

```mermaid
sequenceDiagram
    participant B as Project tile sets
    participant T as Tiles editor
    participant P as ROMKit
    participant W as Workspace
    B->>T: setAction(remove)
    T->>T: Capture active name, size and slots
    T->>T: Measure wrapped prompt and lay out actions
    alt Cancel
        T->>T: Drop pending removal
    else Confirm
        alt No slots
            T->>P: RemoveStoredSet
        else Has slots
            T->>P: PlanRemoval and WithoutSlots
            opt Plan valid
                T->>W: remapRemovedTiles callback
                W->>P: ApplyReferences for rooms then sprites
            end
        end
        alt Last slot or dependency conflict
            T->>T: Report error without publishing an edit
        else Accepted
            T->>T: Select surviving set and markDirty
            T-->>W: Publish one change
            opt Undo and Redo
                W->>T: Undo restores removed drawing and selects it
                W->>T: Redo selects surviving drawing
            end
            alt Save
                W->>T: Snapshot
                W->>W: Write project or report failure
            else Discard
                W->>W: Close or replace without writing
            end
        end
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    W --> A[romkit/projectassets]
    T --> A
    T --> P[romkit/tile]
    A --> P
    A --> M[romkit/tilemap]
    A --> S[romkit/actor]
```

### Supporting checks

- [TestRemoveTileSetHistory](../../../../internal/smsengine/gui/editor/tile_removal_test.go) exercises stored and slot-backed sets, reference rejection, cancellation, history focus and painting after Undo at both sizes. [TestWrappedConfirmation](../../../../internal/frontend/ui/dialog_test.go) checks text bounds, short prompts, resize, long names and hit targets. [TestSheetDeleteAndSearchShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) checks Delete in the canvas and in Search.

- Before the fix, a temporary workspace test at both sizes created a second 3 × 2 sheet with a group and no slots. It checked repeated activation, cancellation, one revision, exact project restoration, retained Redo and rejection of the last hardware tile. After Undo the active ID was 1 instead of the restored 2.
- [Mouse confirmation](../../../../internal/smsengine/gui/editor/tiles/dialog_test.go), [mixed and stored sheet descriptions](../../../../internal/smsengine/gui/editor/tiles/set_actions_test.go), [reference checks](../../../../internal/romkit/projectassets/removal_test.go), [multi-room protection](../../../../internal/smsengine/gui/editor/map_rooms_test.go), [sprite remapping and Save retry](../../../../internal/smsengine/gui/editor/tile_removal_test.go), [shared history](../../../../internal/smsengine/gui/editor/sheet_test.go), [replacement](../../../../internal/smsengine/gui/editor/project_history_test.go) and [Close](../../../../internal/smsengine/gui/editor/import_discard_test.go) passed.
- Compared each captured file with initial or saved bytes. The reconstructed saved project drops exactly the target sheet, set, slot and pattern, records the removed set ID and preserves the next tile ID. B and the private library were unchanged.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend the duplication history mechanism to removal. Undo should select the restored set and Redo should return to the survivor. Retain a workspace regression for stored and mapped sets, including rejected removal. | editor/tiles and smsengine/history | Implemented | [Sheet focus restoration](../../../../internal/smsengine/gui/editor/history.go), TestRemoveTileSetHistory and S07–S08 verify the edit target. |
| R02 | Workflow | Keep the set name, dimensions and ROM warning within the confirmation dialog. Wrap long text and check the longest supported names. | editor/tiles and frontend/ui | Implemented | [Wrapped prompt](../../../../internal/frontend/ui/dialog.go), TestWrappedConfirmation and S07–S08 verify layout and clicks. |
| R03 | Workflow | Correct the [manual](../../../user-manual.md) to distinguish Remove tile set from Delete, which clears selected pixels. | Documentation | Implemented | [Manual](../../../user-manual.md) checked against [bindings](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml), the [workspace guide](../../../guides/smsengine-workspace.md) and TestSheetDeleteAndSearchShareHistory. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement” approved R01–R03. All three implemented and verified.
