# M118 · Groups · Group name

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Name a selected tile in Groups, correct invalid input, rename the same group, save it and discard a subsequent change.

## Starting point

Linux X11 EGL under Xvfb at feb2d48f plus the local sheet-only editor changes. Use private settings, library and temporary copies of gotiles (A) and nested gopickuproom (B). A starts clean in Tiles Editor with three cells sharing one pattern, a horizontally mirrored middle occurrence and an existing group named Left on the first cell. There is no initial selection or undo entry.

## Control

Tiles → Editor → Groups → Create group or Rename → Group name in the bottom browser. Select a whole tile for creation or a named region for renaming. Enter confirms and Escape cancels.

## Expected behavior

Reject blank and duplicate names without losing the draft. Escape preserves the previous group. Each confirmed change should be one undoable edit. Renaming should preserve the group ID, bounds, visibility, tile data and other groups. Save and reopen must retain the name. Discard should remove only unsaved work.

## Validation method

S01 and S02 probe held shortcuts. S03 at 1160 × 820 and S04 at 848 × 620 exercise creation, renaming, validation, keyboard focus, cancellation, Undo, Redo, branching and Save. Try a denied save and retry in S03. Cancel and confirm discard via Close or project replacement, reopen and compare saved project files. Record discrete X11 window states at 800 ms with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S07 and S08 show distinct messages for blank, duplicate and reserved names and clean replacement after holding Ctrl+A. S01–S06 preserve earlier results. |
| Undo | Pass | Undo removed gem after creation, restored gem after rename and restored ruby after amber. |
| Redo | Pass | Redo restored gem and ruby. Renaming to jade after Undo replaced the amber branch. |
| Save | Pass | S03 retained the dirty project on permission failure. Both successful saves added only group 2 to the parsed project. |
| Discard changes | Pass | Cancelling retained jade. Discard and reopen restored ruby in both layouts. |
| Runtime calls | Pass | Desktop recordings and injected events exercised the two naming paths below. |
| Package imports | Pass | Direct dependencies checked with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The preview shows the accepted name. Invalid input remains editable with an error in the status bar. |
| Repeated work | The same region retained its ID and bounds through successful renames. |
| Undo unit | Each accepted change took one Undo. Rejected names and an unchanged rename added no revision. |
| Repeated activation | Holding Ctrl+A inserted letters in S01, S02 and S06. S07 and S08 retained the selection until replacement. Once the field closes, Enter fills a selection. |
| Cancellation and focus | Escape in the invalid draft returned to the selected region. Escape after a successful confirmation cleared the canvas selection in S01 and S02. |

## Scenarios

### S01 — Held Select All at 1160 × 820

**Steps** Select the mirrored tile, try blank and left, cancel, create gem, undo and redo. Rename with Ctrl+A held for a second and type left. Press Enter, Escape and attempt another rename. Undo and redo the resulting fill, deny Save and retry in the disposable copy.

![Wide held shortcut and subsequent canvas input](S01.gif)

**Result** Fail. Repeated a characters replaced the selection, making the attempted duplicate unique. Enter accepted that name. Escape then deselected the tile. The next Rename was unavailable, so Ctrl+A and Enter selected and filled the sheet. The saved test copy includes this fill.

### S02 — Held Select All at 848 × 620

**Steps** Repeat S01 in the compact layout with a normal Save. Try Rename again after saving.

![Compact held shortcut and changed selection](S02.gif)

**Result** Fail. The same shortcut issue occurred. The subsequent canvas actions prevented a clean rename comparison. S03 and S04 start with fresh copies.

### S03 — Rename and close at 1160 × 820

**Steps** Fold Painting, zoom, select the middle tile and expand Groups. Try blank and left, cancel and create gem. Undo and redo. Use short Ctrl+A to try left, cancel and rename to ruby. Undo and redo. Deny writes, save, restore access and retry. Rename to amber, undo, rename to jade and try Redo. Cancel Close, check input, then close with discard and reopen A.

![Wide name validation, history, save retry and close](S03.gif)

**Result** Partial. Both invalid drafts stayed open. The blank error included unrelated frame geometry. Save failed safely, retry persisted ruby and reopening restored the saved name.

### S04 — Rename and replace at 848 × 620

**Steps** Repeat S03 with a normal Save. Open B, cancel discard, check input and open B again. Confirm discard, check B and reopen A.

![Compact naming and replacement with a second project](S04.gif)

**Result** Partial. The same wording issue remained. The compact field and confirmation hints fit. B stayed unchanged and A reopened with ruby.

### S05 — Validate both actions at 1160 × 820

**Steps** Reject blank, left and whole set during creation. Cancel, create gem and undo and redo. Hold Ctrl+A for a second each time the draft needs replacing. Reject left, whole set and blank during Rename. Cancel, rename to ruby, undo, redo and save. Rename to jade, cancel Close, then discard and reopen A.

![Wide validation messages and held selection before save and discard](S05.gif)

**Result** Pass. Both actions showed distinct errors and retained focus. Save added only ruby. The reopened group retained the saved name.

### S06 — Recheck held Select All at 848 × 620

**Steps** Repeat the naming steps from S05 in the compact editor. Compare the saved project against an expected single group addition before proceeding to discard.

![Compact first retry showing a repeated shortcut after selecting gem](S06.gif)

**Result** Fail. The first guard ignored typed text while Control was down. Extra letters still appeared during Rename. The saved test copy failed the expected group comparison, so this run stopped at Save.

### S07 — Translate held input into one selection at 1160 × 820

**Steps** Repeat S05 on the final build, including a one-second hold for each Ctrl+A, validation in both actions, the two history cycles, Save and Close with discard. After a recording interruption during the jade draft, reopen the saved copy and repeat the unsaved rename before testing Close. Restart the final reopen check after the second interruption.

![Wide final group-name workflow with repeated shortcuts](S07.gif)

**Result** Pass. The replacement text contained no extra shortcut letters. The three invalid names kept the field open. Reopening A restored ruby.

### S08 — Repeat and switch projects at 848 × 620

**Steps** Repeat S07 on the compact layout. After a recording interruption in the folder picker, reopen the saved copy, rename to jade again, open B, cancel the prompt and open B again. Confirm discard and reopen A.

![Compact final validation through project replacement](S08.gif)

**Result** Pass. The compact editor rejected all three invalid names on both paths. The saved manifest contained ruby. Cancelling kept jade and confirming discard left B unchanged.

## Code and packages

The [Groups panel](../../../../internal/smsengine/gui/editor/tiles/groups.go) identifies a rename target by ID. The [browser](../../../../internal/smsengine/gui/editor/tiles/browser.go) draws the field. The [editor](../../../../internal/smsengine/gui/editor/tiles/editor.go) gives [name input](../../../../internal/smsengine/gui/editor/tiles/sets.go) priority over the canvas until it closes. The [text field](../../../../internal/frontend/interaction/text_input.go) handles Select All on the shortcut event, ignores shortcut repeats and preserves the selection for replacement text.

```mermaid
sequenceDiagram
    participant B as Groups panel
    participant E as Tiles editor
    participant F as Name field
    participant T as ROMKit tile
    participant H as Editor history
    B->>E: groupAction with selection or group ID
    E->>F: Focus draft
    alt Escape
        E->>E: Clear draft
    else Enter
        E->>E: acceptGroupName trims text
        alt Create
            E->>T: GroupFrames with selection as frame
        else Rename
            E->>E: Clone groups and change name by ID
        end
        opt Candidate available
            E->>T: WithGroups validates candidate
        end
        alt Invalid name
            E->>F: Keep draft and report error
        else Unchanged rename
            E->>E: Close without commit
        else Changed
            E->>E: reviewSheet then commitSheet and markDirty
            H->>E: CaptureHistory after revision change
            H->>E: PrepareRestore on Undo or Redo
        end
    end
```

[Frame creation](../../../../internal/romkit/tile/group.go) now rejects blank names before checking frame geometry. [Group validation](../../../../internal/romkit/tile/sheet.go) checks reserved and duplicate names. [Sheet commit](../../../../internal/smsengine/gui/editor/tiles/sheet.go), [history restore](../../../../internal/smsengine/gui/editor/tiles/history.go) and [project assets](../../../../internal/smsengine/gui/editor/assets.go) carry the accepted metadata through editing and saving. Direct imports verified with go list follow.

```mermaid
flowchart LR
    E[gui/editor] --> T[editor/tiles]
    E --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    U --> I
    T --> R[romkit/tile]
    E --> P[romkit/projectassets]
    T --> P
```

### Supporting checks

Across 56 snapshots in S03 and 62 in S04, A stayed byte-identical to its initial file until successful Save and to its saved file afterward. Comparing parsed JSON showed only the new group ruby with ID 2 at (1, 0), size 1 × 1. Both copies of B matched the original example byte for byte.

A temporary TestGroupNameReview injected input at both widths. Blank, duplicate and reserved names retained focus and the draft without changing the history snapshot or revision. Escape cancelled. Confirming trimmed gem and Café advanced one revision each. Confirming the existing name added none. A separate second Enter after confirmation advanced the revision again because the selection was back on the canvas, where Enter fills.

TestGroupBrowserControls, TestSetNameSelectAll, TestSheetInspectorActions, TestSheetGroupValidation, TestSheetGroupsSurviveEditingDuplicationAndResize and TestFrameSheetAndGroups passed.

The final builds passed the interaction, ROMKit tile, frontend UI, Tiles and integrated editor packages. S07 and S08 compared the full parsed project with the original plus the single new group. The desktop trace showed keyless repeat batches while holding Ctrl+A. The release case, fresh A keypress, AltGr and clipboard payload were tested with injected events. The exact modifier timing in S06 was not recorded.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Make the temporary creation and rename checks permanent. Verify draft retention, group ID, bounds and revision counts. | gui/editor/tiles | Implemented | [TestGroupNameCreateAndRename](../../../../internal/smsengine/gui/editor/tiles/groups_test.go) checks both sizes, invalid drafts, cancellation, exact group metadata, accepted revisions and unchanged rename. |
| R02 | Workflow | Show specific messages for empty, duplicate and reserved names. Keep the field focused. | gui/editor/tiles | Implemented | [Frame creation](../../../../internal/romkit/tile/group.go) and [group validation](../../../../internal/romkit/tile/sheet.go) now distinguish the three errors. See S07 and S08. |
| R03 | Code | Guard against repeated shortcut letters replacing selected text while Ctrl+A is held. Test a held shortcut followed by ordinary typing and preserve international keyboard input. | frontend/interaction | Implemented | [TextInput.Edit](../../../../internal/frontend/interaction/text_input.go) and [TestTextInputHeldShortcut](../../../../internal/frontend/interaction/input_test.go) cover held input and release. S07 and S08 repeat the desktop workflow after S06. |

## File review

See S07 and S08 for the current behavior. S06 records the intermittent issue during the first fix.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01–R03 · “implement that.” · Added permanent coverage, separated name errors and corrected repeated shortcut input. Verified in S07 and S08.
