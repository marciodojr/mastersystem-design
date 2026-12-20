# M118 · Groups · Confirm slice

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Confirm six animation frames in a two-row sheet. Check their names and count before committing, then undo and redo the batch, save and discard a replacement.

## Starting point

Linux X11 EGL under Xvfb at feb2d48f with the local sheet-only editor, group-name and frame-prefix changes. Each size uses private settings, a private library and disposable copies of gotiles (A) and nested gopickuproom (B). A opens clean in Tiles with no selection or history. Its 3 × 2 sheet repeats the same pattern, mirrored in the middle column. Run 2 already covers the first cell.

## Control

Tiles → Editor → Groups → Slice sheet → Frame prefix → Enter → Create frame groups? → Slice sheet. The confirmation (confirmSlice) accepts a valid pending batch by click or Enter. Escape returns to the draft.

## Expected behavior

Show the proposed dimensions and names. Only confirmation should add walk 1 through walk 6, left to right by row, as one undoable edit. Preserve the existing group, artwork, transforms, palettes and map. Save must persist just the approved batch. Discard must restore the saved batch.

## Validation method

S01 and S04 at 1160 × 820 target mouse confirmation, a denied Save before retry and discard via Close. S02 at 848 × 620 confirms by keyboard and discards by opening B. S02 and S04 target the dialog, cancel and retry, check Undo and Redo, branch after Undo, cancel discard, then confirm it and reopen A. Compare saved files with the expected six additions. GIFs sample discrete X11 states at 800 ms.

S03 at 848 × 620 checks whether both endpoints remain readable with a descriptive prefix. Cancel without committing and compare the original file.

S04 repeats the wide mouse route with the pointer centered in the button after S01 landed just above it.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S07 and S08 show the total, grid dimensions, separate name range and full names on hover. S03 preserves the original overflow. |
| Undo | Pass | One Undo removed the batch and returned the preview to Selection. |
| Redo | Pass | Redo restored the six groups saved in A. Creating jump after Undo replaced the old branch. |
| Save | Pass | S04 retained unsaved changes on permission failure. The parsed files in S02 and S04 added only walk 1–6 with IDs 2–7 and the expected coordinates. |
| Discard changes | Pass | Cancelling kept jump 2. Discarding and reopening restored walk 2. B stayed unchanged. |
| Runtime calls | Pass | TestConfirmSliceBatchHistory verifies one revision, the full group list and project restoration through workspace Undo and Redo. |
| Package imports | Pass | Direct imports verified with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The dialog shows the total, grid and reading order with the name range on its own line. The button tooltip reads “Confirm · Slice sheet”. The selected frame appears after confirmation. |
| Repeated work | Building the proposed project happens before the modal opens. Hover and outside clicks do not regenerate groups. |
| Undo unit | One confirmation produced one revision. Undo and Redo cover all six frames. |
| Repeated activation | Simultaneous Enter and click followed by hold and release committed once. A duplicate prefix could not reopen the confirmation. |
| Cancellation and focus | Escape returned to the editable prefix. Enter reopened the dialog. Escape at discard retained the unsaved batch and editor input resumed. |

## Scenarios

### S01 — Outside click at 1160 × 820

**Steps** Fold Painting, zoom, select the top middle tile and open Groups. Choose Slice sheet, enter walk and press Enter. Cancel and reopen the preview. Attempt to click the confirmation, then try Undo, Redo and Save.

![Click above the button leaves confirmation pending](S01.gif)

**Result** Partial. The automation clicked five pixels above the button. The dialog stayed open and A stayed unchanged. The expected saved-batch comparison stopped the run. S04 repeats this route at the button center.

### S02 — Keyboard confirmation at 848 × 620

**Steps** Repeat the selection and walk preview. Press Escape, Enter to reopen and Enter to confirm. Undo, redo and save. Undo again, slice with jump and try Redo. Open B, cancel discard and check input. Open B again, discard and check B. Reopen A and inspect its top middle frame.

![Compact keyboard confirmation through project replacement and reopen](S02.gif)

**Result** Pass. A contained exactly the six additions in row order. Discard restored the saved walk batch.

### S03 — Long names at 848 × 620

**Steps** Select the same frame size and preview traveller walking south. Inspect both endpoints. Press Escape twice and compare A with its original file.

![Descriptive name range overflows the right side of the dialog](S03.gif)

**Result** Fail. The last name extends beyond the right edge over the inspector. The project remained unchanged.

### S04 — Mouse confirmation at 1160 × 820

**Steps** Repeat S01 with the pointer centered on Slice sheet. Hover, cancel, reopen and click. Undo, redo, deny writes and try Save. Restore access and retry. Undo, confirm jump and try Redo. Cancel Close, check input, then close with discard and reopen A.

![Wide mouse confirmation, failed Save, retry and discard on Close](S04.gif)

**Result** Pass. Clicking committed the batch. The denied Save preserved the original file and dirty state. Retry saved the expected additions. Reopening restored walk 2 on the middle tile.

### S05 — Wide preview at 1160 × 820

**Steps** Revisit the descriptive prefix from S03, cancel and enter a 96-character draft ending in a space. Hover over the shortened names, click Slice sheet, undo, redo and save. Select the whole sheet and preview strip.

![Wide summary and single group preview](S05.gif)

**Result** Pass. The full descriptive range fit. The longer draft kept both numbers and saved six names after trimming the final space. The whole sheet showed one unnumbered name.

### S06 — Compact preview at 848 × 620

**Steps** Repeat S05 with Enter to confirm. Inspect the full hover text and the single-frame case.

![Compact first version of wrapped names](S06.gif)

**Result** Partial. All text was present but the tooltip split a word and covered the buttons. S08 shows the refined placement and wrapping.

### S07 — Final wide confirmation at 1160 × 820

**Steps** Repeat S05 with a 96-character prefix ending in a letter. Check the pointer target, both endpoint numbers and the saved names. Select all and preview strip, then cancel twice.

![Wide final dialog, full names above it and single-frame preview](S07.gif)

**Result** Pass. The tooltip fit above the dialog on one line. Mouse confirmation and one Undo and Redo cycle preserved all six expected names, IDs and coordinates. The single group appeared as strip.

### S08 — Final compact confirmation at 848 × 620

**Steps** Repeat S07 with keyboard confirmation. Hover over the second line before committing. Compare the original and saved manifests.

![Compact final dialog with word wrapping above the preview](S08.gif)

**Result** Pass. The full range wrapped above the modal with both buttons unobstructed. The original S03 prefix now fits without shortening. The single-frame summary reads “1 group (1 × 1)”.

## Code and packages

[Groups](../../../../internal/smsengine/gui/editor/tiles/groups.go) uses [GroupFrames and WithGroups](../../../../internal/romkit/tile/group.go) to build a pending project. The [editor](../../../../internal/smsengine/gui/editor/tiles/editor.go) handles the [shared confirmation](../../../../internal/frontend/ui/dialog.go) before the prefix field or canvas. The [sheet commit](../../../../internal/smsengine/gui/editor/tiles/sheet.go) clears pending state. [Tiles history](../../../../internal/smsengine/gui/editor/tiles/history.go) participates in [workspace history](../../../../internal/smsengine/gui/editor/history.go) and [project saves](../../../../internal/smsengine/gui/editor/assets.go).

```mermaid
sequenceDiagram
    participant A as Artist
    participant E as Tiles editor
    participant T as ROMKit tile
    participant D as ConfirmDialog
    participant W as Workspace
    A->>E: Enter in Frame prefix
    E->>T: GroupFrames and WithGroups
    alt Invalid batch
        T-->>E: Report error and retain draft
    else Valid batch
        T-->>E: Project copy
        E->>D: Show total and grid above fitted name range
        A->>D: Click or key
        alt Outside click
            D-->>E: Stay pending
        else Cancel
            D-->>E: Restore prefix and clear pending project
        else Confirm
            D-->>E: DialogConfirm
            E->>E: commitSheet then reloadSheet and markDirty
            W->>E: CaptureHistory for one revision
            W->>E: PrepareRestore on Undo and Redo
        end
    end
```

Direct imports checked with go list follow.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    U --> I[frontend/interaction]
    T --> I
    T --> R[romkit/tile]
    W --> P[romkit/projectassets]
    T --> P
```

### Supporting checks

All 111 captured project snapshots matched the expected files. S01 and S03 never changed A. S02 and S04 matched the initial bytes until Save and the saved bytes thereafter. Both saved projects differed from their initial data only by the six expected names, IDs and rectangles. Each copy of B matched the original example.

Before the fix, temporary TestConfirmSliceReview at both widths measured the shared dialog on a three-cell strip. The walk message measured 397 pixels and traveller walking south measured 686 pixels against 536 available. The original modal drew an [unwrapped label](../../../../internal/frontend/ui/draw.go). S03 reproduced the overflow with a 3 × 2 sheet. A simultaneous click and Enter followed by hold and release produced one revision. Retrying with WALK rejected the duplicate before opening another dialog. TestFramePrefixPreview, TestFrameSheetAndGroups and TestSheetSearchAndPaintShareHistory passed.

The final [range test](../../../../internal/smsengine/gui/editor/tiles/groups_test.go) covers single and multiple frames with short and wide names. The [hint test](../../../../internal/frontend/ui/hint_test.go) checks complete text, measured widths and window placement. The workspace regression compares the entire project including the pre-existing group and mirrored cells after confirmation, Undo and Redo.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Show the total and grid together, for example “6 groups (3 × 2)”. Give the name range its own line, keep both numbers visible and make full names available on hover when shortened. | gui/editor/tiles and frontend/ui | Implemented | [Summary and range](../../../../internal/smsengine/gui/editor/tiles/groups.go) and [hover wrapping](../../../../internal/frontend/ui/hint.go) verified in S07 and S08. |
| R02 | Code | Add a permanent two-row regression for simultaneous click and Enter, hold and release, one revision, all six names and positions, and restoring the original batch on Undo. | gui/editor/tiles | Implemented | [TestConfirmSliceBatchHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) passed combined input, release, one revision, all six positions, one Undo and one Redo. |

## File review

S07 and S08 show the final presentation. S03 preserves the original overflow.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement these” · Updated the slice preview, made full names available on hover and added a workspace history regression. Verified in S07 and S08.
