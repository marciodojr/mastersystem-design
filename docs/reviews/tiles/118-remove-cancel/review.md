# M118 · Remove Cancel

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Back out of deleting elm, edit it immediately and keep the original drawing that supplies the Map. Verify that declining another deletion after Undo leaves Redo available.

## Starting point

Revision feb2d48f with local work through Remove confirmation. Use Linux Xvfb with EGL_PLATFORM=x11, private settings, separate libraries and disposable copies of gotiles (A) and gopickuproom (A/B). Start clean in Tiles with empty history, no region selected and the white Pencil. Use the [two-set fixture](../118-remove-confirmation/review.md) with Default Tile Set and elm, each 3 × 2 with Step and Idle groups and transformed copies. All 768 Map cells use tile ID 1 in Default Tile Set. In S01 elm has a slot for ID 3. In S02 elm is stored without a slot. Select elm in the bottom browser.

## Control

Tiles → Project tile sets → Remove tile set → Cancel. Check the left dialog button and Escape. Leaving Tiles should dismiss a pending removal without affecting the drawing.

## Expected behavior

Cancel must clear the request and return input to elm with no mutation, extra history step or loss of pending edits. Only the deliberate Pencil mark should persist. Keep both sets, slots, IDs, palettes, groups and all Map references.

## Validation method

Use paced X11 frames with pointer rings. S01 at 1160 × 820 and S02 at 848 × 620 pause over Cancel, click it, paint the previously edited blank in elm, cancel with Escape while dirty, undo, cancel again and redo. Deny the first Save in S01 and retry. Save S02 normally. Undo and create a new branch. Attempt Redo. Cancel the discard prompt, test input and discard through Close in S01 or Open in S02. Reopen A and inspect elm. Compare full manifests and verify repeated input, search history and lifecycle cleanup separately.

S03 at 1160 × 820 and S04 at 848 × 620 check the additional click observed in the input probe. Double-click Cancel at the same coordinates and inspect the canvas, sheet dimensions, dirty flag and Undo. Leave the file untouched.

S05 at 1160 × 820 and S06 at 848 × 620 repeat the double-click after the fix. Verify 3 × 2 dimensions, a clean project, a deliberate Pencil mark after Escape and one Undo back to the original drawing.

S07 repeats S06 alone at 848 × 620 with longer capture pauses to see the reopened dialog before drawing.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05 and S07 confirm that double-clicking Cancel leaves elm clean at 3 × 2 and the next deliberate edit works. |
| Undo | Pass | One Undo removed the deliberate mark in S01 and S02. It also reversed the unintended growth and paint together in S03 and S04. |
| Redo | Pass | Cancelling after Undo preserved Redo. Creating Tile set 01 after another Undo replaced the branch. |
| Save | Pass | S01 retained the unsaved edit after permission denial. Retry and S02 saved only the intended pixel. |
| Discard changes | Pass | Close and Open both accepted Escape and returned input to A. Discard preserved the saved edit on reopen. |
| Runtime calls | Pass | The regression test confirms zero revisions for the double-click and one for the next deliberate press. |
| Package imports | Pass | Checked direct dependencies with go list for editor, editor/tiles and frontend/ui. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The dialog closed and the status read “Set removal canceled.” Both sets remained visible. |
| Repeated work | The probe paused for 20 dispatches. Snapshot, revision and history were unchanged after cancellation. |
| Undo unit | Only the deliberate Pencil edit entered history in S01 and S02. TestSheetSearchAndPaintShareHistory covers both search orders. |
| Repeated activation | In the probe, simultaneous Escape and Enter favoured cancellation. Two pointer presses 210 ms apart produced the unwanted mark in S03 and S04. The same sequence preserved the drawing in S05 and S07. |
| Cancellation and focus | Deactivate followed by Activate and Enter left the pending removal cleared in the probe. The next deliberate click in S01 and S02 painted elm. |

## Scenarios

### S01 — Keep an allocated drawing at 1160 × 820

**Steps** Select elm, hover and click Cancel. Paint (13, 2), reopen Remove and press Escape. Undo, cancel another removal and redo. Deny Save, restore write access and retry. Undo and create another set. Try Redo, cancel Close, press M, then close and discard. Reopen elm.

![Cancel and edit elm, retry Save and discard the later branch](S01.gif)

**Result** Pass. Only pixel 21 of stored ID 5 changed to index 1. The denied write kept the original manifest and the mark stayed unsaved. The saved set reopened at 3 × 2.

### S02 — Keep a stored drawing at 848 × 620

**Steps** Repeat the cancellation sequence with elm stored entirely outside the slots. Paint (13, 3). Save, undo, create a set and try Redo. Start opening B, cancel discard, press M and retry Open. Discard into B, test M and reopen A.

![Cancel on a stored sheet and check history and replacement](S02.gif)

**Result** Pass. Only pixel 29 of ID 5 changed to index 1. The hardware slot and all Map references stayed intact. Reopening showed the same two sets.

### S03 — Double-click Cancel at 1160 × 820

**Steps** Select elm and double-click the left button in Remove. Inspect the dimensions by reopening Remove. Escape, undo and inspect again. Expect the original 3 × 2 and no edit.

![A second click paints outside the wide drawing and grows the sheet](S03.gif)

**Result** Fail. Frame 6 reports a mark at (34, 76). Frame 7 shows 5 × 10. One Undo restored 3 × 2 in frame 10. Disk stayed unchanged.

### S04 — Double-click Cancel at 848 × 620

**Steps** Repeat S03 on the stored drawing. Check for the same 3 × 2 dimensions and clean state.

![A second click grows the stored sheet at compact size](S04.gif)

**Result** Fail. The second press painted (7, 76). The prompt showed 5 × 10 before Undo and 3 × 2 afterward. No save occurred.

### S05 — Verify cancellation at 1160 × 820

**Steps** Double-click Cancel, inspect the dimensions in Remove, press Escape, paint one pixel and undo. Reopen Remove to verify the original size.

![Cancel twice, inspect elm and undo a deliberate mark](S05.gif)

**Result** Pass. Frame 7 shows 3 × 2. The deliberate mark at (13, 2) was the only edit. One Undo returned to the clean drawing.

### S06 — Verify cancellation at 848 × 620

**Steps** Double-click Cancel, inspect the dimensions in Remove, press Escape, paint one pixel and undo. Reopen Remove to verify the original size.

![Cancel twice, inspect elm and undo a deliberate mark](S06.gif)

**Result** Partial. The double-click left the drawing clean. The first reopened prompt was missing from frame 7. After a deliberate mark and Undo, frame 11 showed 3 × 2. S07 repeats this check.

### S07 — Verify cancellation at 848 × 620

**Steps** Double-click Cancel, inspect the dimensions in Remove, press Escape, paint one pixel and undo. Reopen Remove to verify the original size.

![Cancel twice, inspect elm and undo a deliberate mark](S07.gif)

**Result** Pass. The reopened prompt showed 3 × 2 before painting. The deliberate mark at (13, 3) enabled Save and one Undo returned to the clean drawing.

## Code and packages

[UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) handles the [dialog action](../../../../internal/frontend/ui/dialog.go) before canvas input. [CancelRemoval](../../../../internal/smsengine/gui/editor/tiles/removal.go) clears the pending request and reports cancellation. [Deactivate](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) also clears it. The [workspace](../../../../internal/smsengine/gui/editor/workspace.go) starts [DismissClick](../../../../internal/frontend/interaction/click.go) for shell dialogs. Tiles now starts the same filter locally on a mouse click inside Remove’s Cancel button. It consumes the nearby second press through release, including movement. Escape leaves the filter unarmed. [Releasing input](../../../../internal/smsengine/gui/editor/tiles/modes.go) resets it. A deliberate click reaches [canvas input](../../../../internal/smsengine/gui/editor/tiles/canvas.go) and [Pencil growth](../../../../internal/smsengine/gui/editor/tiles/pixels.go). [History](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go) treat this as a normal edit.

The sequence is a static trace. The recordings and probe measured the resulting changes.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant D as ConfirmDialog
    W->>T: Remove active set
    T->>D: Show confirmation
    alt Cancel or Escape
        D-->>T: DialogCancel
        T->>T: Clear pending removal and report
        Note over T: No project or history change
        alt Nearby second click after Cancel
            T->>T: Consume second press through release
        else Deliberate stroke
            W->>T: Pencil press and release
            T->>T: Paint sheet
            T-->>W: Publish one revision
            W->>W: Undo or redo, save or retry, discard later branch
        end
    else Confirm
        D-->>T: DialogConfirm
        T->>T: Validate removal or reject and retain original
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> I[frontend/interaction]
    T --> I
    T --> U[frontend/ui]
    U --> I
    T --> H[smsengine/history]
    W --> H
    T --> P[romkit/tile]
```

### Supporting checks

All 78 original manifest snapshots matched the expected bytes at each step. Full saved objects matched the one-pixel changes. The other project and private libraries were unchanged. Focused [dialog](../../../../internal/smsengine/gui/editor/tiles/dialog_test.go), [removal history](../../../../internal/smsengine/gui/editor/tile_removal_test.go) and [search history](../../../../internal/smsengine/gui/editor/sheet_test.go) tests passed. The temporary probe reproduced one extra revision after a second click at both sizes.

All 36 follow-up manifest snapshots matched the original bytes. [TestDismissClick](../../../../internal/frontend/interaction/click_test.go) covers the filter boundaries, movement and release.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Use DismissClick for the Cancel button so a quick second click cannot paint or grow the drawing. Keep Escape and immediate clicks elsewhere responsive. | editor/tiles | Implemented | [S05](S05.gif) and [S07](S07.gif) verify the [local filter](../../../../internal/smsengine/gui/editor/tiles/editor.go) at both sizes. |
| R02 | Code | Add a permanent workspace test for two presses on Cancel, including movement while held and release. Assert unchanged sheet, history and selection, then verify a deliberate click still paints. | gui/editor | Implemented | [TestRemoveCancelDoubleClickKeepsSheet](../../../../internal/smsengine/gui/editor/tile_removal_test.go) passed at both sizes, including movement, release, the next stroke and Undo. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Applied the shared double-click filter to Remove Cancel and added a workspace regression test.
