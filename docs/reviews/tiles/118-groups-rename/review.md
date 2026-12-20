# M118 · Groups · Rename

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Rename Northwest tree to Cedar, then reopen the project and locate the same drawing.

## Starting point

Revision feb2d48f with local changes through Zoom to. Linux X11 on private Xvfb displays, temporary settings, library and copies of gopickuproom A and gotiles B. Start in Tiles with a clean project, no selection and empty history. Northwest tree is group 2 at (3, 1), spanning 8 × 8 tiles.

## Control

Tiles → Groups → Rename (renameGroup). Select a named thumbnail to enable the button. Edit the prefilled name with the keyboard, press Enter to commit or Escape to cancel.

## Expected behavior

Reject duplicate names without losing the draft. Cancel and unchanged names leave history untouched. A valid rename changes only the name, in one undoable step. Keep ID, source cells, bounds and unrelated assets intact.

## Validation method

S01 at 1160 × 820 tries disabled Rename, cancellation, a duplicate, correction, Undo, Redo, denied Save, retry and discard via Close. S02 at 848 × 620 checks an unchanged name and discard via opening B. In both runs type rapidly, pause, branch after Undo and try Redo, cancel discard once, then discard and reopen. Compare manifest snapshots with a clean editor save and inspect the group preview. Capture discrete desktop states at 800 ms per frame.

S03 repeats the wide history and failed write checks with longer key holds and an isolated run. Cancel after duplicate validation, reopen Rename, use Cedar, undo and redo, try saving in a read-only directory and retry. Check the preview at each step.

S04 (848 × 620) and S05 (1160 × 820) repeat duplicate rejection and Escape after the change. Verify the cancellation and named success messages, Undo, Redo and Save.
S06 repeats S05 alone at 1160 × 820 with longer Ctrl+A holds. Check the selected text before typing.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S04 and S06 verify cancellation and named confirmation after the S03 fix. |
| Undo | Pass | S02 restores Northwest tree in one step. The workspace probe also checks the complete project. |
| Redo | Pass | S02 restores Cedar. After Undo and a new rename to Pine, Redo leaves Pine in place. |
| Save | Pass | Both saved manifests differ from an ordinary editor save only at the name of group 2. See S03 for retry. |
| Discard changes | Pass | Close and replacement leave the saved A intact. Both reopen with Cedar. S02 shows both prompts. |
| Runtime calls | Pass | Draft, rejection, commit and history paths checked against the handlers and focused tests below. |
| Package imports | Pass | Direct imports checked with go list. The tile model has no GUI dependency. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The bottom field starts with Northwest tree. The preview shows Cedar on submission. |
| Repeated work | Typing and pausing change only the draft. An unchanged name now exits before WithGroups clones and validates the project. |
| Undo unit | One revision per changed name. Duplicate, cancelled and unchanged names add none. See the workspace probe and shared history tests below. |
| Repeated activation | While the field is open it owns input. S02 confirms the original name without an edit. The probe submits unchanged and changed names consecutively. |
| Cancellation and focus | Escape releases text input. S03 exposed a stale error. S04 verifies the cancellation message replaces it. |

## Scenarios

### S01 — Cancel, correct and close at 1160 × 820

**Steps** Try Rename before selecting a group, then select Northwest tree. Hover Rename, cancel Draft, submit Northeast tree and correct it to Cedar. Try Undo, Redo, Save with write access denied and Ctrl+S after restoring access. Undo, rename to Pine, try Redo, cancel Close, then close with discard and reopen.

![Wide rename and close](S01.gif)

**Result** Partial. Cedar persisted and Pine was discarded. The first Undo, denied write feedback and Close prompts were unclear in these frames. S03 repeats history and failure checks with longer waits. The Close tests below cover cancellation and exit.

### S02 — Confirm unchanged and replace at 848 × 620

**Steps** Confirm the existing name. Reopen Rename, submit Northeast tree, correct it to Cedar and use Undo and Redo. Save, undo, rename to Pine and try Redo. Cancel opening B, then open B with discard and reopen A.

![Compact rename, history and project replacement](S02.gif)

**Result** Pass. The thumbnail preview follows Cedar → Northwest tree → Cedar. Pine survives the attempted Redo and cancelled replacement. B opens and accepts input. Reopened A shows Cedar at the original bounds. B remains byte-identical to gotiles.

### S03 — Cancel an invalid rename at 1160 × 820

**Steps** Submit the duplicate Northeast tree, then press Escape. Inspect the bottom status, rename to Cedar and check Undo, Redo, failed Save and retry.

![Wide rejection, cancellation and retry](S03.gif)

**Result** Fail. The field closes, yet the error still says a group with that name already exists. The user has no pending name to correct. The repeat confirmed one-step Undo and Redo. A denied write preserved the original file and unsaved state. Ctrl+S then persisted only Cedar.

### S04 — Verify cancellation and success at 848 × 620

**Steps** Repeat S03 after the fix. Check the status after Escape and after renaming Northwest tree to Cedar. Undo, redo, deny Save and retry.

![Compact rename feedback after the fix](S04.gif)

**Result** Pass. “Rename cancelled.” replaces the error. “Renamed Northwest tree to Cedar.” fits in the status bar. Undo and Redo work and the saved project differs from the clean save only by name.

### S05 — Wide input capture at 1160 × 820

**Steps** Repeat the S04 sequence on a separate disposable project while both windows are being recorded.

![Wide run with a missed text selection](S05.gif)

**Result** Partial. Ctrl+A did not select the original text. The appended name was unique, so Enter committed it. Subsequent input reached the canvas and changed artwork in this disposable copy. This run cannot verify duplicate rejection. S06 repeats the intended actions.

### S06 — Repeat the wide rename at 1160 × 820

**Steps** Run S04 alone with longer shortcut holds. Verify the original text is selected before typing the duplicate, then cancel and rename to Cedar.

![Wide rename after selecting the full name](S06.gif)

**Result** Pass. Escape replaces the duplicate error with “Rename cancelled.” The successful edit shows “Renamed Northwest tree to Cedar.” in full.

## Code and packages

The sequence follows [group actions](../../../../internal/smsengine/gui/editor/tiles/groups.go), [draft input](../../../../internal/smsengine/gui/editor/tiles/sets.go), [WithGroups](../../../../internal/romkit/tile/group.go), [ValidateGroups](../../../../internal/romkit/tile/sheet.go) and [sheet commit](../../../../internal/smsengine/gui/editor/tiles/sheet.go). The calls are traced from source. The recordings show visible results.

```mermaid
sequenceDiagram
    participant G as groupPanel
    participant D as updateSetName
    participant A as acceptGroupName
    participant P as tile.Project
    participant S as Sheet editor
    G->>G: groupAction stores group ID and focuses name
    alt Escape
        D->>D: Drop draft and report cancellation
    else Enter
        D->>A: Submit draft
        A->>A: Trim name and locate group by ID
        alt Same name
            A->>A: Close and report unchanged
        else Changed
            A->>P: WithGroups validates a copy
            alt Invalid
                P-->>A: Validation error
                A->>A: Report and retain focus
            else Valid
                A->>S: commitSheetWithStatus
                S->>S: Reload, mark dirty, report both names
            end
        end
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> M[romkit/tile]
    T --> H
```

### Supporting checks

- [TestGroupNameCreateAndRename](../../../../internal/smsengine/gui/editor/tiles/groups_test.go) and [TestSheetGroupValidation](../../../../internal/romkit/tile/group_test.go) passed. The test now checks cancellation, both names on success and unchanged confirmation after rejecting a duplicate at both sizes.
- The permanent [TestGroupRenameHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) checked the entire project with a flipped cell and a second pose-only group. An unchanged submission and a valid rename produced one revision total. Cancelling a duplicate preserved Redo. Committing Pine after Undo cleared it.
- TestSheetSearchAndPaintShareHistory, TestSharedSearchHistoryAcrossModes, [TestTilesSaveFailureRetryAndCleanRepeat and TestCloseCancelKeepsUndoAndRedo](../../../../internal/smsengine/gui/editor/project_history_test.go) and [TestCloseDiscardChangesExitsWithoutSaving](../../../../internal/smsengine/gui/editor/import_discard_test.go) passed.
- For the successful rename scenarios, compared parsed A against a clean editor save to account for normal actor library normalization. Only tiles/catalog/sheets/0/groups/1/name changed. Snapshot bytes matched the source until Save and the saved copy thereafter.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the workspace probe as a regression covering a transformed cell, an unrelated group, cancelled validation and redo branching. | editor | Implemented | Added [TestGroupRenameHistory](../../../../internal/smsengine/gui/editor/sheet_test.go). The editor suite passed. |
| R02 | Workflow | Replace the stale error on Escape with “Rename cancelled.” Clear it on unchanged confirmation too. | editor/tiles | Implemented | [Draft cancellation](../../../../internal/smsengine/gui/editor/tiles/sets.go) and [unchanged submission](../../../../internal/smsengine/gui/editor/tiles/groups.go) passed the group name tests and S04. |
| R03 | Workflow | Confirm a change with “Renamed Northwest tree to Cedar.” | editor/tiles | Implemented | [Rename commit](../../../../internal/smsengine/gui/editor/tiles/groups.go) shows both names in S04 and S06. |

## File review

The revised cancellation and success messages are visible in S04 and S06.

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement” · Approved R01–R03. Added permanent workspace coverage and updated Rename feedback.
