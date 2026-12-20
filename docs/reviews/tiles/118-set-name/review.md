# M118 · Set name

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Name a drawing without losing another set or accidentally saving a draft. Distinguish confirmation of the name from writing the project.

## Starting point

Revision feb2d48f with local changes through Remove tile set. Linux Xvfb with isolated settings and library. A is the two-set gotiles fixture saved by Duplicate S05. Default Tile Set is active and elm is the other 3 × 2 drawing. Both have Step and Idle, transformed cells and a blank. B is a nested copy of gopickuproom. Start clean with empty history and no selection.

## Control

Tiles → Editor → Project tile sets → Set name. Rename and Duplicate replace the browser header with this field. Hover, click, select with Ctrl+A, type, delete, move the caret, confirm with Enter and abandon with Escape. New tile set assigns its name automatically.

## Expected behavior

Enter and confirm a name. Retry an invalid name and Escape.

Keep invalid drafts editable and prevent conflicting names. Escape, typing and editing shortcuts must leave committed assets and history intact. A confirmed change creates one edit. Save alone writes to disk. Preserve all unrelated data through Undo, Redo and discard.

## Validation method

Record paced X11 frames. S01 at 1160 × 820 covers the Duplicate field, blank rejection, Escape, Rename conflict with elm, valid correction, history, denied Save and retry. Branch after Undo, cancel Close and discard. S02 at 848 × 620 repeats with normal Save and opening B. Inspect hover, rapid input and a pause, draft shortcuts, reopened names and manifest bytes. Probe character limits and pointer editing separately.

S03 and S04 exercise the 96-character boundary at both window sizes. Type a known 96-character value in one burst, try a distinct suffix, then inspect Home, End, confirmation and the saved name.

S05 and S06 verify the revised hint, a 96-character input, ignored suffix, deletion and replacement. Confirm, check the file before Save, open Duplicate on the long name and cancel. Undo and redo the rename.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05 and S06 show confirmation below capacity and a visible 96-character notice at capacity. Enter applies the edit and Save writes the file. |
| Undo | Pass | In S01 and S02 Ctrl+Z during the draft leaves elms in the field. After confirmation, one Undo restores Default Tile Set. |
| Redo | Pass | Redo restores elms. Changing the name to cave after Undo replaces the branch. Cancelling a draft preserves Redo in the probe. |
| Save | Pass | S01 verifies denial and retry. S02 saves normally. Enter alone leaves the file untouched. |
| Discard changes | Pass | Cancelled Close and Open retain cave. Confirmed discard restores the saved name on reopening A. |
| Runtime calls | Pass | The workspace probe measured the revision boundary and compared project snapshots. The trace below distinguishes observed results from code inspection. |
| Package imports | Pass | Direct edges checked with go list for editor, editor/tiles and frontend/ui. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Both sizes show a focused field with the current or suggested name. Hover identifies Tile set name. Ctrl+A highlights the value. An invalid submission keeps the draft editable. |
| Repeated work | A burst of 97 Unicode code points and a pause in the probe produced no project revision until Enter. After a rejection, changed text triggers a read-only name check. No project save or artwork rebuild is needed during typing. |
| Undo unit | One confirmed rename produces one revision. TestSheetSearchAndPaintShareHistory covers both edit orders. TestPlainFieldConsumesHistoryChords and the probe check draft shortcut handling. |
| Repeated activation | TestRenameSecondTileSet and TestDuplicateTileSetHistory cover repeated button and Enter events. The header actions are hidden while the field is open. S01 and S02 correct the conflict without reopening. |
| Cancellation and focus | Escape abandons the blank duplicate. The probe cancels a draft after Undo without losing Redo. Deactivate blurs the field and Activate focuses it at the end by source inspection. |

## Scenarios

### S01 — Correct a conflicting name and retry Save at 1160 × 820

**Steps** Open Duplicate and hover the name field. Click inside the text, select all, delete, submit the blank and escape. Open Rename, replace the name with elm and submit. Press End, type s and try Ctrl+Z inside the draft. Confirm, undo and redo. Deny directory writes for one Save and restore access before retrying. Undo, rename to cave and try Redo. Cancel Close, check editor input, discard on Close and reopen A.

![Wide draft selection, conflict correction, history and Save retry](S01.gif)

**Result** Partial. Blank input and the existing name were rejected without adding a set. The field offered “Enter to save” while the footer asked for confirmation. Enter applied elms and showed Unsaved. Only the successful Save wrote elms to disk. Reopening restored elms.

### S02 — Correct the draft and replace the project at 848 × 620

**Steps** Repeat the draft sequence and history checks. Save normally, undo, branch to cave and try Redo. Open B, cancel discard and press M. Retry and confirm. Inspect B, reopen A and open Rename.

![Compact name editing, project replacement and reopening](S02.gif)

**Result** Partial. The same misleading hint appeared. The card stayed unchanged during typing. The accepted value was elms. The branch to cave stayed in memory and was discarded. The existing elm drawing was preserved.

### S03 — Reach the limit at 1160 × 820

**Steps** Rename the first drawing. Select all and type abcdefghijklmnoq six times in a burst. Pause, type xyz, press Home and End, then confirm and save.

![Wide field at 96 characters and attempted suffix](S03.gif)

**Result** Partial. The field retained the first 96 characters. It silently ignored xyz. The saved name matched the repeated sequence exactly.

### S04 — Scroll a full field at 848 × 620

**Steps** Repeat S03 in the compact window. Compare the visible ends of the name at Home and End and inspect the stored value.

![Compact text scrolling and ignored suffix](S04.gif)

**Result** Partial. The viewport follows the caret and the first 96 characters survive intact. No visible feedback explains why xyz was ignored.

### S05 — Edit at capacity at 1160 × 820

**Steps** Open Rename. Replace the name with the S03 sequence and try xyz. Delete one character and type z. Confirm, inspect the Duplicate proposal, cancel, undo and redo the rename, then save.

![Confirmation, limit feedback, deletion and history at 1160 × 820](S05.gif)

**Result** Pass. The normal hint reads “Enter to confirm · Escape to cancel”. At 96 characters the field shows “96-character limit reached”. Backspace restores the hint. The replacement z fills the field again. The suggested copy name keeps its suffix within the limit. Cancellation preserves the rename. The file stays unchanged through Redo. Only the first name changes on Save.

### S06 — Edit at capacity at 848 × 620

**Steps** Open Rename. Replace the name with the S03 sequence and try xyz. Delete one character and type z. Confirm, inspect the Duplicate proposal, cancel, undo and redo the rename, then save.

![Confirmation, limit feedback, deletion and history at 848 × 620](S06.gif)

**Result** Pass. The normal hint reads “Enter to confirm · Escape to cancel”. At 96 characters the field shows “96-character limit reached”. Backspace restores the hint. The replacement z fills the field again. The suggested copy name keeps its suffix within the limit. Cancellation preserves the rename. The file stays unchanged through Redo. Only the first name changes on Save.

## Code and packages

[setAction](../../../../internal/smsengine/gui/editor/tiles/browser.go) focuses a draft for Rename or Duplicate. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes it ahead of canvas actions. [updateSetName](../../../../internal/smsengine/gui/editor/tiles/sets.go) shares setNameLimit with the hint and generated copy name. It passes this limit to [EditTextInput](../../../../internal/frontend/ui/text_input.go). Pointer hit testing and rendering share glyph positions. [TextInput.Edit](../../../../internal/frontend/interaction/text_input.go) counts runes and stops accepting characters when full. This shared field consumes history chords while the [workspace](../../../../internal/smsengine/gui/editor/history.go) protects project history during naming.

[ValidateSetName](../../../../internal/romkit/tile/catalog.go) trims and rejects blanks and case-insensitive conflicts. Only valid changes reach markDirty. [Save](../../../../internal/smsengine/gui/editor/assets.go) snapshots confirmed project data. [Lifecycle](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) handles activation and blur. The sequence is a source trace. Captures and tests establish the visible outcomes and committed data.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles editor
    participant F as Text input
    participant P as Tile project
    W->>T: Rename or Duplicate
    T->>F: Focus current or proposed name
    loop Draft editing
        T->>F: Pointer and Edit with limit 96
        F-->>T: Draft and selection
        T->>T: Show confirmation hint or limit notice
        opt Changed after rejection
            T->>P: ValidateSetName
            P-->>T: Conflict or available
        end
    end
    alt Escape
        T->>T: Drop draft and report cancellation
    else Enter
        T->>P: RenameSet or DuplicateSet
        alt Invalid
            P-->>T: Error and retain draft
        else Unchanged rename
            T->>T: Close without revision
        else Changed
            T->>T: Close and report stored name
            T-->>W: Publish one edit
            opt Undo or Redo
                W->>T: Restore checkpoint
            end
            alt Project Save
                W->>T: Snapshot confirmed data
                W->>W: Write or report failure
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
    T --> P[romkit/tile]
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    U --> I
```

### Supporting checks

- [TestSetNameLimit](../../../../internal/smsengine/gui/editor/tiles/set_actions_test.go) verifies Unicode input, overflow, replacing a selection, deletion, Escape, one confirmation, the generated copy suffix and separate group and slice labels.

- A temporary workspace probe at both sizes double-clicked the text and entered 95 accented letters followed by a and b in one input. Only a fit. Home and Shift+Right allowed replacement at capacity. Ctrl+Z and Ctrl+Y left the uncommitted selection edit intact. Escape after Undo preserved Redo.
- [Draft selection and Save availability](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [Rename, Duplicate and shared history](../../../../internal/smsengine/gui/editor/sheet_test.go), [text editing](../../../../internal/frontend/interaction/input_test.go), [history shortcuts](../../../../internal/frontend/interaction/text_history_test.go), [Save retry and replacement](../../../../internal/smsengine/gui/editor/project_history_test.go) and [Close](../../../../internal/smsengine/gui/editor/import_discard_test.go) passed.
- Compared complete manifests with the original plus the accepted name. No other project fields changed. Captured bytes matched the initial file up to Save and the saved file afterward. The second project and private library were unchanged.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Use “Enter to confirm · Escape to cancel” for the tile set field. Keep group naming and slicing hints scoped separately. | editor/tiles | Implemented | [Field labels](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) verified in S05 and S06. |
| R02 | Code | Give the 96-character limit a single owner and surface a short limit notice when the field is full. Keep typing and replacement at capacity covered by a permanent regression. | editor/tiles | Implemented | [Limit](../../../../internal/smsengine/gui/editor/tiles/sets.go), [hint and copy name](../../../../internal/smsengine/gui/editor/tiles/browser.go) and TestSetNameLimit verified alongside S05 and S06. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement” approved R01 and R02. Both implemented and verified. For long source names only the suggested copy prefix is shortened to fit the suffix.
