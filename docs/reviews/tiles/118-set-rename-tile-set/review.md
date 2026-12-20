# M118 · Set · Rename tile set (`rename`)

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Give a drawing a useful name and keep all references intact across project changes.

## Starting point

Revision feb2d48f with local work through Resize tile set. Linux Xvfb with private settings and library. Use disposable gotiles A and nested gopickuproom B. Start clean with empty history and no selection. A contains Default Tile Set (ID 1), a 3 × 2 sheet with a flipped and a rotated reference, blank cells and groups Step and Idle. Keep a byte copy before launch.

## Control

Tiles → Editor → Project tile sets → Rename tile set. Click the fourth icon (pencil) for the active set. Use Ctrl+A and type, Enter to commit or Escape to cancel.

## Expected behavior

Rename a collection and verify references.

Only a valid changed name should create an edit. Reject blank names, keep the draft editable and allow cancellation. Undo and Redo should restore the name in one step. Save and reopen should preserve all IDs, pixels, groups and palette assignments.

## Validation method

Record paced X11 window frames. S01 at 1160 × 820 checks hover, blank rejection, cancellation, typing forest, Undo, Redo, denied Save and retry. Undo and branch to cave, try Redo, cancel Close, discard and reopen. S02 at 848 × 620 repeats the rename with normal Save and replacement by B. Compare each manifest against the baseline and inspect the draft after reopening. Probe repeated activation and unchanged confirmation in workspace tests.

S03 and S04 check the fix at both sizes. Reject blank input, cancel, repeat and correct with a padded name. Undo, confirm unchanged and verify Redo restores the trimmed name. Confirm the file stays unchanged before Save.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03 and S04 replace stale errors with cancellation or correction feedback and display the stored name. |
| Undo | Pass | One Undo restores the original. Confirming it again leaves revision and dirty state unchanged. |
| Redo | Pass | S03 and S04 restore forest after unchanged confirmation. A case change branches once in TestRenameSecondTileSet. |
| Save | Pass | S01 denied write, retry and reopen. S02 normal Save. Only the name changed. |
| Discard changes | Pass | Close in S01 and replacement in S02. Both reopen with forest. |
| Runtime calls | Pass | Workspace probe checked revisions, actual catalog deltas and history at both sizes. See the source trace below. |
| Package imports | Pass | Checked the diagram against go list for the editor and Tiles packages. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The field takes over the browser header and shows the current name. The card keeps its previous caption until Enter. |
| Repeated work | Ctrl+A and a burst of text followed by a pause leave the card unchanged. After rejection, changed text also triggers a read-only catalog check. The probe measured one revision for a valid submission. |
| Undo unit | TestSheetSearchAndPaintShareHistory covers both orders. TestRenameSecondTileSet verifies exact and whitespace-only confirmations preserve Redo. |
| Repeated activation | Two button clicks, duplicate rejection, correction and two Enter events produced one rename in the probe. The button is hidden during editing. No separate rename shortcut was found. |
| Cancellation and focus | Escape closes the draft and reports cancellation. Deactivate blurs the stored field and Activate refocuses it by source inspection. |

## Scenarios

### S01 — Rename, retry Save and discard on Close at 1160 × 820

**Steps** Hover the pencil, open it, select all, delete and press Enter. Escape, reopen and type forest. Confirm, undo, redo and attempt Save with the project directory read-only. Restore write access and retry. Undo, rename to cave and try Redo. Cancel Close, check keyboard input, then discard on Close and reopen A.

![Wide rename, rejected blank draft, Save retry and Close](S01.gif)

**Result** Partial. The blank-name warning outlives cancellation and remains during the next draft. The failed write leaves the file intact. Retry saves forest. The branch keeps cave until discard. Reopening shows forest.

### S02 — Rename and replace the project at 848 × 620

**Steps** Repeat blank rejection and cancellation. Rename to forest, undo, redo and save. Undo, rename to cave and try Redo. Open B, cancel discard and check editor input. Repeat and confirm discard. Reopen A and inspect the name field.

![Compact rename, Save and project replacement](S02.gif)

**Result** Partial. The same warning remains visible after Escape. The saved name survives project replacement. B remains unchanged.

### S03 — Preserve Redo at 1160 × 820

**Steps** Submit a blank name and cancel. Reopen, reject another blank and type forest with two spaces on each side. Confirm and undo. Reopen Rename, press Enter without editing and redo.

![Correct a blank name and preserve Redo at 1160 × 820](S03.gif)

**Result** Pass. The Escape frame still shows the open field. The next frame shows the restored name and cancellation feedback on reopening. Correction shows “Name available” and confirmation reports forest without padding. Confirming Default Tile Set leaves the project clean. Redo restores forest. The file stays byte-identical to its initial state.

### S04 — Preserve Redo at 848 × 620

**Steps** Submit a blank name and cancel. Reopen, reject another blank and type forest with two spaces on each side. Confirm and undo. Reopen Rename, press Enter without editing and redo.

![Correct a blank name and preserve Redo at 848 × 620](S04.gif)

**Result** Pass. Escape closes the field and shows “Rename cancelled.” Correction shows “Name available” and confirmation reports forest without padding. Confirming Default Tile Set leaves the project clean. Redo restores forest. The file stays byte-identical to its initial state.

## Code and packages

The following sequence traces the source. Recordings show visible state, and the probe checks the resulting data and revisions.

[Sheet list](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) dispatches the clicked icon to [setAction](../../../../internal/smsengine/gui/editor/tiles/browser.go). It stores the active ID and name and focuses the field. [updateSetName](../../../../internal/smsengine/gui/editor/tiles/sets.go) owns submission. [RenameSet and ValidateSetName](../../../../internal/romkit/tile/catalog.go) trim the draft, reject blank or conflicting names and replace the matching catalog name by ID.

[markDirty and advanceRevision](../../../../internal/smsengine/gui/editor/tiles/editor.go) publish an edit only when the stored name changes. [History](../../../../internal/smsengine/gui/editor/history.go) restores checkpoints. [Save](../../../../internal/smsengine/gui/editor/assets.go) snapshots graphics. [Project dialogs](../../../../internal/smsengine/gui/editor/workspace_dialog.go) handle replacement and [requestClose](../../../../internal/smsengine/gui/editor/workspace.go) guards closing.

```mermaid
sequenceDiagram
    participant B as Sheet list
    participant T as Tiles editor
    participant P as Tile project
    participant W as Workspace
    B->>T: setAction(rename)
    T->>T: Focus draft with active set ID
    alt Escape
        T->>T: Drop draft and report cancellation
    else Enter
        T->>P: RenameSet(id, draft)
        P->>P: ValidateSetName
        alt Blank or duplicate
            P-->>T: Error, keep draft
            opt Draft changes after rejection
                T->>P: ValidateSetName without writing
                T->>T: Refresh warning or acknowledge valid name
            end
        else Stored name unchanged
            T->>T: Close draft and preserve history
        else Changed name
            P-->>T: Success
            T->>T: Report stored name and markDirty
            T-->>W: Publish edit through callback
            opt Undo or Redo
                W->>T: Restore checkpoint
            end
            alt Save
                W->>T: Snapshot graphics
                W->>W: Write project or report failure
            else Confirm discard
                W->>W: Replace or close without writing
            end
        end
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> P[romkit/tile]
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
```

### Supporting checks

The original findings below describe S01 and S02. The permanent regression and S03 and S04 verify the fixes.

- A temporary workspace test opened the bottom button twice on a second set at each size. The first set’s name was rejected as a duplicate. Correcting to Fox with surrounding spaces stored Fox. Comparing the entire project to a clone with just that name changed verified all references, including the Idle group. The success message echoed the untrimmed draft.
- After Undo, opening Rename and pressing Enter without typing advanced the revision by one, marked the project dirty and removed Redo at both sizes. This is a behavioral finding from the probe, separate from the recorded branch to cave.
- [Dock actions](../../../../internal/smsengine/gui/editor/tiles/set_actions_test.go), [draft selection and Save availability](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [shared history](../../../../internal/smsengine/gui/editor/sheet_test.go) and [Save retry](../../../../internal/smsengine/gui/editor/project_history_test.go) passed.
- Compared the manifest at each captured frame. Before Save it matched the original bytes. After Save it matched the saved bytes. The entire parsed project differed only at tiles.catalog.sets[0].name. B was byte-identical to the example and the private library stayed empty.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Use the validated, trimmed name to detect unchanged confirmation before publishing an edit. Add a permanent second-set regression for duplicate rejection, reference preservation and unchanged confirmation after Undo. | editor/tiles and editor | Implemented | [TestRenameSecondTileSet](../../../../internal/smsengine/gui/editor/sheet_test.go) verifies both sizes, preserved Redo, a case-only branch and the full project delta. S03 and S04 show Redo working. |
| R02 | Workflow | Clear rejected-name feedback on correction or Escape, acknowledge unchanged confirmation and show the stored name on success. | editor/tiles | Implemented | [Rename feedback](../../../../internal/smsengine/gui/editor/tiles/sets.go) verified in S03 and S04. The regression also checks duplicate-to-blank correction. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement” approved R01 and R02. Both implemented and verified.
