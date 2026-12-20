# M118 · Groups · Frame prefix

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Slice a three-tile strip into named animation frames, inspect the proposed numbering and save only the intended batch.

## Starting point

Linux X11 EGL under Xvfb at feb2d48f with the local sheet-only editor and group-name fixes. Each run has private settings, library and disposable copies of gotiles (A) and nested gopickuproom (B). A opens clean in Tiles with no selection or history. In S01–S05 its three cells share one pattern. The middle cell is mirrored. The first has an existing group named Run 2 with ID 1.

## Control

Tiles → Editor → Groups → Slice sheet (slice) opens Frame prefix (prefix) in the bottom browser. Select the middle whole tile to define the frame size. Type in the focused field, use Ctrl+A to replace text, Enter to preview or Escape to cancel.

## Expected behavior

Reject blank prefixes and collisions anywhere in the generated list. Keep invalid drafts editable. Preview walk 1 through walk 3 from left to right without committing. Only confirmation should add three groups as one undoable edit. Preserve Run 2, pixels, transforms, palettes and map. Save should persist just the approved batch. Discard should remove later changes.

## Validation method

S06 (compact) and S07 (wide) check Slice sheet before prefix entry on a 3 × 2 sheet with a mirrored middle column and one existing Gem group. Try no selection, a 2 × 1 frame, then a 1 × 1 frame. Only the last should open the prefix field.

S08 and S09 retry the compact and wide drags with a pause at each end to verify that the selection spans two tiles.

S01 at 1160 × 820 and S02 at 848 × 620 check errors, cancellation, preview, acceptance, Undo, Redo, Save and a new branch after Undo. Deny Save and retry in S01. Cancel then confirm discard via Close in S01 or opening B in S02. Reopen A and compare files and previews. GIFs sample discrete X11 window states at 800 ms.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S04 and S05 show the preview hint, both specific errors and the restored field. S01 and S02 record the original behavior. |
| Undo | Pass | One Undo removed the three generated groups. Cancelling either draft created no revision. |
| Redo | Pass | Redo restored walk 2 on the selected tile. Confirming jump after Undo replaced the walk branch. |
| Save | Pass | S01 denied writes and retried. Both saved projects added only walk 1, walk 2 and walk 3 with IDs 2–4. |
| Discard changes | Pass | Cancelling retained jump 2. Confirming discarded the jump batch and reopening restored walk 2. |
| Runtime calls | Pass | TestFramePrefixPreview verified draft, pending project and committed revision boundaries. |
| Package imports | Pass | Direct dependencies verified with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The field accepts text immediately. Hover identifies Frame prefix. The preview reports dimensions, reading order and endpoints. |
| Repeated work | Rapid typing and a pause created no pending project. The code builds the frame list on Enter and clones the project only for a valid batch. |
| Undo unit | One confirmation advanced the revision once. TestSheetSearchAndPaintShareHistory also passed for the shared editor history. |
| Repeated activation | The first Enter previews. A second Enter confirms the whole batch. There is no separate prefix shortcut. |
| Cancellation and focus | Escape in the field cancels typing. Escape in the dialog now returns to the populated field with its caret intact. |

## Scenarios

### S01 — Validate a strip and retry Save at 1160 × 820

**Steps** Fold Painting, zoom and select the middle tile. Open Groups, hover Slice sheet and inspect the prefix field. Submit blank and run, then cancel. Preview walk and cancel. Repeat and confirm, undo and redo. Deny writes to A, try Save, restore access and retry. Undo, slice with jump and attempt Redo. Cancel Close, check keyboard input, then close with discard. Reopen A and inspect the middle group.

![Wide prefix errors, preview, history, denied Save, retry and discard on Close](S01.gif)

**Result** Partial. The collision with Run 2 blocked the whole batch, but the error did not say which name collided. The preview showed walk 1 → walk 3. The denied Save retained unsaved work and retry persisted the correct three groups.

### S02 — Check compact preview and replace the project at 848 × 620

**Steps** Repeat the two invalid entries, cancellation, preview and history checks. Save normally. Undo, create jump and try Redo. Open B, cancel discard and check editor input. Open B again and confirm discard. Check input in B and reopen A.

![Compact frame prefix, confirmation, branch and discard on project replacement](S02.gif)

**Result** Partial. The preview fit and showed the same names. The misleading save hint and loss of the cancelled prefix also occurred here. Opening B left its manifest unchanged.

### S03 — Correct the prefix at 1160 × 820

**Steps** Select the mirrored tile, open Slice sheet and hover the field. Submit blank and run. Replace run with jump, preview, then press Escape twice. Start again with move, preview and cancel. Replace the restored text with walk, preview and confirm. Undo, redo and save.

![Wide prefix errors, return to editing, cancellation and corrected batch](S03.gif)

**Result** Partial. The field named Run 2 as the conflict. The first automated Ctrl+A did not select run. The recorded draft became runajump. Escape restored that exact draft and the second Escape abandoned it. The later replacement of move with walk worked. Only the walk batch reached disk. This recording did not establish why the shortcut was missed.

### S04 — Correct the prefix at 848 × 620

**Steps** Repeat S03 in the compact editor. Check that the preview hint and both errors fit. Compare the saved manifest to the original plus three walk groups.

![Compact prefix help, conflict, edited draft and saved result](S04.gif)

**Result** Pass. The help and both errors fit. Escape restored jump and a second Escape closed the field. Cancelling the next preview preserved move for editing. A single Undo removed the batch and Redo restored it before Save.

### S05 — Repeat the wide shortcut at 1160 × 820

**Steps** Reopen the same disposable project after a recording interruption at the empty field. Retry blank and run. Give Control more time before pressing A and after releasing A. Type jump, preview, cancel and press Escape again.

![Wide retry showing selected run, restored jump and second cancellation](S05.gif)

**Result** Pass. Ctrl+A selected run, jump replaced it, and Escape restored jump with the caret at the end. The second Escape closed the field. A remained byte-identical. The slower retry does not establish the cause of the missed shortcut in S03.

### S06 — Check selection before entry at 848 × 620

**Steps** Try Slice sheet without a selection. Drag over the bottom pair and try again. Escape, select Gem, enter w, preview and cancel twice.

![Disabled empty selection and valid single-tile preview at 848 × 620](S06.gif)

**Result** Partial. The empty selection showed the rectangle hint. The automated drag selected only one tile, so it opened a valid draft. The later preview offered six groups. S08 repeats the uneven fit check.

### S07 — Check selection before entry at 1160 × 820

**Steps** Try Slice sheet without a selection. Drag over the bottom pair and try again. Escape, select Gem, enter w, preview and cancel twice.

![Disabled empty selection and valid single-tile preview at 1160 × 820](S07.gif)

**Result** Partial. The empty selection showed the rectangle hint. The automated drag selected only one tile, so it opened a valid draft. The later preview offered six groups. S09 repeats the uneven fit check.

### S08 — Check uneven frames at 848 × 620

**Steps** Repeat with a deliberate drag, pausing at both ends. Click Slice sheet on the 2 × 1 selection, then select a single tile and retry.

![Uneven frame tooltip and valid retry at 848 × 620](S08.gif)

**Result** Pass. The disabled button explained “2 × 1 frames do not fit evenly on a 3 × 2 sheet”. No draft opened until a whole tile was selected. The valid frame previewed six groups. Cancellation left the file unchanged.

### S09 — Check uneven frames at 1160 × 820

**Steps** Repeat with a deliberate drag, pausing at both ends. Click Slice sheet on the 2 × 1 selection, then select a single tile and retry.

![Uneven frame tooltip and valid retry at 1160 × 820](S09.gif)

**Result** Pass. The disabled button explained “2 × 1 frames do not fit evenly on a 3 × 2 sheet”. No draft opened until a whole tile was selected. The valid frame previewed six groups. Cancellation left the file unchanged.

## Code and packages

[Groups](../../../../internal/smsengine/gui/editor/tiles/groups.go) checks whole-tile alignment, the final row and exact frame fit before enabling the prefix draft. [TestSliceSheetAvailability](../../../../internal/smsengine/gui/editor/tiles/groups_test.go) covers empty, masked, misaligned, partial, uneven, padded and valid cases. The [browser](../../../../internal/smsengine/gui/editor/tiles/browser.go) uses a dedicated [prefix hint](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml). The [editor](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes [draft input](../../../../internal/smsengine/gui/editor/tiles/sets.go) separately from the confirmation dialog.

```mermaid
sequenceDiagram
    participant A as Artist
    participant E as Tiles editor
    participant F as Text input
    participant T as ROMKit tile
    participant D as Confirmation
    A->>E: Select a frame
    break Missing rectangle, padded row or uneven fit
        E-->>A: Disable Slice sheet and explain on hover
    end
    A->>E: Slice sheet
    E->>F: Focus empty prefix
    A->>F: Type prefix
    alt Escape in field
        E->>E: Drop draft
    else Enter in field
        E->>E: Reject blank prefix before slicing
        E->>T: GroupFrames for nonblank prefix
        T->>T: ValidateGroups including existing names
        alt Invalid prefix or geometry
            T-->>E: Error
            E->>F: Keep draft editable
        else Valid batch
            E->>T: WithGroups on project copy
            E->>E: Retain draft alongside pending project
            E->>D: Show dimensions and first and last names
            alt Cancel
                D-->>E: Restore draft and clear pending project
                E->>F: Resume editing with original caret
            else Confirm
                D-->>E: commitSheet and markDirty once
            end
        end
    end
```

[GroupFrames](../../../../internal/romkit/tile/group.go) numbers left to right by row, starting at 1. IDs follow the largest existing ID. [Validation](../../../../internal/romkit/tile/sheet.go) checks the entire batch. [Sheet commit](../../../../internal/smsengine/gui/editor/tiles/sheet.go), [history](../../../../internal/smsengine/gui/editor/tiles/history.go) and [asset persistence](../../../../internal/smsengine/gui/editor/assets.go) handle the accepted project. Direct imports checked with go list follow.

```mermaid
flowchart LR
    E[gui/editor] --> T[editor/tiles]
    E --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    U --> I[frontend/interaction]
    T --> I
    T --> R[romkit/tile]
    T --> P[romkit/projectassets]
    E --> P
```

### Supporting checks

Before the changes, a temporary TestFramePrefixReview exercised both widths. No selection and a seven-pixel selection could not open the field. Two-tile frames did not divide three columns, so Enter retained the draft. Rapid text chunks followed by a 350 ms pause kept the draft unchanged. Preview trimmed surrounding spaces. Cancelling preserved the selected rectangle and history. Confirming advanced one revision. Selecting the entire strip produced “1 × 1 frames, left to right by row. strip → strip”. TestGroupNameCreateAndRename, TestSheetGroupValidation and TestFrameSheetAndGroups passed.


All 44 snapshots in S01 and 50 in S02 matched the original file until successful Save and the saved bytes thereafter. The parsed manifests differed only by the expected three 1 × 1 groups at columns 0, 1 and 2. B matched its source example byte for byte.

The permanent TestFramePrefixPreview checks caret restoration, unchanged history and selection on cancellation, a collision at the second name and the exact committed batch after editing a restored prefix. ROMKit, ROMKit tile, the UI generator, Tiles and the integrated editor test packages passed. The generated labels matched their YAML source.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Use “Enter to preview” in the prefix field. Ask for a frame prefix on blank input and identify the conflicting generated name on duplicates. | gui/editor/tiles and romkit/tile | Implemented | [Prefix labels](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) and [duplicate detection](../../../../internal/romkit/tile/sheet.go) preserve the original spelling in S03 and S04. |
| R02 | Workflow | Return to the populated prefix field when cancelling the preview. Keep Escape in the field as the way to abandon the draft. | gui/editor/tiles | Implemented | [Dialog handling](../../../../internal/smsengine/gui/editor/tiles/editor.go) restores the draft retained by [Groups](../../../../internal/smsengine/gui/editor/tiles/groups.go). See S03 and S04. |
| R03 | Code | Make the draft and pending-project regression permanent. Check a middle-name collision, trimmed input, cancellation and one revision per accepted batch. | gui/editor/tiles | Implemented | [TestFramePrefixPreview](../../../../internal/smsengine/gui/editor/tiles/groups_test.go) passed at both widths. [TestFrameSheetAndGroups](../../../../internal/romkit/tile/group_test.go) checks the spelling of the existing name. |
| R04 | Workflow | Check that a whole-tile rectangle divides the sheet evenly before enabling Slice sheet. Explain the reason on hover. | gui/editor/tiles | Implemented | S08 and S09 verify the [disabled hints](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) and valid retry. |

## File review

S04 and S05 show the updated behavior. S03 also records a missed automated shortcut. S01 and S02 retain the original findings.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01–R03 · “implement them” · Updated prefix guidance and errors, restored the draft on preview cancellation and added permanent tests. Verified in S03–S05.

F02 · Chat · R04 · “please do that” · Added the upfront fit check and disabled hints. See S06–S09.
