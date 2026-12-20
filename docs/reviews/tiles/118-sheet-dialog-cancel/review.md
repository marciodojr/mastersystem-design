# M118 · Sheet dialog Cancel

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Try a resize that clips a named group. Abandon it, apply a valid resize, then cancel another draft between Undo and Redo. Save only the valid drawing.

## Starting point

Revision feb2d48f with local work through Resize confirmation. Linux Xvfb with EGL_PLATFORM=x11, isolated settings and library. Copy gotiles into A and gopickuproom into A/B. Start clean in Tiles with no selection and empty history. A has a 3 × 2 sheet with an asymmetric pattern, blank and horizontal flip above a rotation, blank Step and repeated Idle. Keep a byte copy before launch.

## Control

Tiles → Project tile sets → Resize tile set (resize_sheet) → Cancel. The lower left button and Escape are available while the proposal is open, including after a failed confirmation.

## Expected behavior

Return with dimensions and links unchanged. Cancel should release the preview and leave history, the dirty flag and disk untouched. A one-row attempt should name Step. Confirming four rows should add six blank cells as one edit. After Undo, cancelling a wider proposal must preserve Redo. Only Save writes the four-row drawing.

## Validation method

S01 at 1160 × 820 uses the button, denies Save before retry and tests Close. S02 at 848 × 620 uses Escape after rejection and tests Open. Both hover Cancel, test both routes, compare full manifests, branch after Undo, cancel discard and reopen. Paced X11 frames include pointer rings. Check overlapping inputs, repeated work and deactivation separately.

S03 isolates the denied Save and retry at 1160 × 820 because S01 did not capture an error message. Cancel a trim while four rows are unsaved and compare disk before and after retry.

S04 and S05 check quiet dismissal, rejection and valid cancellation between Undo and Redo at 848 × 620 and 1160 × 820.

S06 repeats the compact run after waiting for the window to finish resizing. S04 opened at the wrong size.

S07 repeats S06 after the capture process stopped during Undo.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05 and S07 correct the stale status recorded in S01 and S02. |
| Undo | Pass | One Undo returned the four-row edit to the clean original. Cancelling the draft added no edit. |
| Redo | Pass | Redo restored four rows after cancelling a width change. Confirming a different height after Undo replaced the redo branch. |
| Save | Pass | S01 and S02 reopened at four rows. S03 isolated a failed write and successful retry. |
| Discard changes | Pass | Both prompts returned to the three-row edit on Escape. Discarding it restored the saved four rows on reopening A. |
| Runtime calls | Pass | The input probe checked revision, focus, cached image, active sheet, project and dirty state. The call sequence follows the source. |
| Package imports | Pass | Direct edges checked with go list for editor, editor/tiles and frontend/tilepreview. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Both sizes showed “Close without applying changes”. Cancelling after the Step rejection showed “Resize cancelled.” S05 and S07 show the same cancellation message for valid changes. Untouched proposals preserve the prior status. |
| Repeated work | Four consecutive height increases produced five rows in the temporary probe. Twenty idle updates and draws reused one preview image. Cancel released it. |
| Undo unit | Only the confirmed resize changed history in S01 and S02. TestSheetSearchAndPaintShareHistory covers the shared history in both focus orders. |
| Repeated activation | The probe combined a Cancel click, Escape and Enter. Cancellation won. Reopening and cancelling again kept the same revision. S01 and S02 confirmed a valid proposal after rejection and cancellation. |
| Cancellation and focus | Button, Escape and deactivation cleared the draft and returned keyboard control. The probe checked both clean and dirty sheets at both sizes. |

## Scenarios

### S01 — Cancel after rejection and close at 1160 × 820

**Steps** Set one row, press Enter, hover Cancel and click it. Reopen, confirm four rows and undo. Reopen, press Right and Escape, then Redo. Attempt Save with a read-only folder, restore access and save. Undo, apply three rows and try Redo. Close, cancel the prompt, press M, close again and discard. Reopen A and inspect Resize.

![Cancel with the mouse after rejection and Escape before Redo](S01.gif)

**Result** Partial. The first cancellation cleared the Step error and kept 3 × 2. The second restored the editor at 3 × 2 with “Undid tile edit” still visible. Redo restored 3 × 4. The first Save attempt left the file intact but the capture showed no failure message. S03 checks that separately. After discard A reopened at 3 × 4.

### S02 — Cancel before Redo and switch projects at 848 × 620

**Steps** Repeat the rejected trim, hover Cancel and press Escape. Confirm four rows, undo, propose one more column and click Cancel. Redo, save and branch to three rows as in S01. Open B, cancel the prompt and press M. Repeat Open, discard and check M in B. Reopen A.

![Escape after rejection and mouse cancellation before Redo](S02.gif)

**Result** Partial. Both routes preserved the original drawing and named groups. The status again showed the earlier Undo after cancelling the width change. The new branch prevented Redo. B stayed intact and the saved A reopened at 3 × 4.

### S03 — Cancel on an unsaved drawing and retry Save at 1160 × 820

**Steps** Confirm four rows, propose one row and click Cancel. Deny folder writes, press Ctrl+S, restore permission and retry.

![Cancel a trim while retaining the unsaved resize and retry Save](S03.gif)

**Result** Pass. The four-row edit remained unsaved through cancellation and the permission error. Retry wrote the expected 3 × 4 project.

### S04 — Compact setup missed the dialog at 1160 × 820

**Steps** Attempt to open Resize using compact-window coordinates, dismiss with Escape and repeat the planned inputs.

![Window size mismatch during the compact check](S04.gif)

**Result** Partial. The window remained at 1160 × 820. The pointer hit the canvas and changed only the disposable in-memory drawing. No file was saved. S07 repeats the check at the intended size.

### S05 — Cancel between Undo and Redo at 1160 × 820

**Steps** Use Cancel to dismiss an untouched dialog, then to abandon a rejected one-row resize. Confirm four rows and undo. Propose one extra column, use Cancel and redo.

![Cancel on untouched, rejected and valid drafts](S05.gif)

**Result** Pass. The untouched dialog kept the project-open message. Both changed proposals showed “Resize cancelled.” The Step error cleared, Undo returned to 3 × 2 and Redo restored 3 × 4. The file stayed byte-identical.

### S06 — Escape after rejection at 848 × 620

**Steps** Dismiss the untouched proposal, try one row, press Escape after rejection and apply four rows.

![Compact Escape through the valid resize](S06.gif)

**Result** Partial. The status stayed unchanged on the first dismissal and cleared the rejection on the second. Capture stopped before the Undo check. S07 completes the sequence.

### S07 — Escape between Undo and Redo at 848 × 620

**Steps** Use Escape to dismiss an untouched dialog, then to abandon a rejected one-row resize. Confirm four rows and undo. Propose one extra column, use Escape and redo.

![Escape on untouched, rejected and valid drafts](S07.gif)

**Result** Pass. The untouched dialog kept the project-open message. Both changed proposals showed “Resize cancelled.” The Step error cleared, Undo returned to 3 × 2 and Redo restored 3 × 4. The file stayed byte-identical.

## Code and packages

[setAction](../../../../internal/smsengine/gui/editor/tiles/browser.go) opens a draft for the active sheet. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes input exclusively to [arrangeInput](../../../../internal/smsengine/gui/editor/tiles/arrange.go). [Dialog.Action](../../../../internal/frontend/ui/dialog.go) gives cancellation priority. A changed size or a previous rejection triggers the cancellation message. An untouched proposal closes quietly. The same cleanup runs on [deactivation](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go). Clearing the draft releases its [keyboard focus](../../../../internal/smsengine/gui/editor/tiles/sets.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant D as Dialog
    participant P as Project clone
    W->>T: Open Resize
    T->>D: Resolve input
    alt Cancel click or Escape
        D-->>T: DialogCancel
        opt Changed dimensions or previous group rejection
            T-->>W: Report Resize cancelled
        end
        T->>T: Release draft, drag, warnings and preview
        Note over T: No project or history mutation
    else Confirm changed size
        D-->>T: DialogConfirm
        T->>P: Clone and SizeSheet
        alt Group clipped
            P-->>T: Reject and keep draft open
        else Valid
            P-->>T: Validated sheet
            T-->>W: Publish one edit through callback
            W->>T: Undo and restore snapshot
            T->>T: Open and cancel another proposal
            W->>T: Redo saved history entry
            W->>W: Save or retain dirty state on failure
            W->>W: Discard later branch on Close or Open
        end
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    T --> P[romkit/tile]
    T --> R[frontend/tilepreview]
    R --> U
    R --> P
```

### Supporting checks

- [SizeSheet](../../../../internal/romkit/tile/sheet_storage.go) runs on changed confirmation only. [Tile snapshots](../../../../internal/smsengine/gui/editor/tiles/history.go), [workspace history](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go) operate on committed state.
- The temporary input probe and focused [resize tests](../../../../internal/smsengine/gui/editor/tiles/arrange_test.go), [second-sheet and shared history tests](../../../../internal/smsengine/gui/editor/sheet_test.go) and [group preservation tests](../../../../internal/romkit/tile/group_test.go) passed.
- Compared each captured manifest to the initial or saved bytes. The full saved object matched the original with two additional rows, six zero-filled sheet-only entries with IDs 3–8 and next ID 9. All original references, transformations, palettes, named groups and hardware slots matched. B and the private libraries stayed untouched.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Show “Resize cancelled.” when abandoning a changed proposal, including valid changes. Keep an untouched dialog quiet. | editor/tiles | Implemented | [arrangeInput](../../../../internal/smsengine/gui/editor/tiles/arrange.go) checks the original size and prior rejection. [S05](S05.gif) and [S07](S07.gif) verify both routes. |
| R02 | Code | Add a permanent workspace regression for Cancel and Escape between Undo and Redo. | editor | Implemented | [TestResizeSecondTileSet](../../../../internal/smsengine/gui/editor/sheet_test.go) passes at both sizes for both routes. It checks focus, history, revision, dirty state and the restored sheet. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01–R02 · “implement” · Changed drafts now report cancellation. Added workspace regression coverage for both routes between Undo and Redo. Verified with S05 and S07.
