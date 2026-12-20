# M118 · Groups · Cancel removal

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Keep Gem when its deletion is proposed, remove Coin instead, then verify Gem remains selectable after saving and reopening.

## Starting point

Revision feb2d48f with local sheet editor, Groups and named removal messages. Linux X11 with EGL under Xvfb, private settings and library, disposable gotiles A and gopickuproom B. A opens clean with no selection or history. Its 3 × 2 sheet repeats one asymmetric tile with a mirrored middle column. Gem (pose only, ID 1) occupies (1, 1) and Coin (ID 2) occupies (2, 1).

## Control

Tiles → Editor → Groups → Remove (removeGroup) → Remove group? (confirmRemove) → Cancel. Click Cancel or press Escape while a matching group has a pending removal.

## Expected behavior

Dismiss the dialog without deleting Gem, changing the selection, adding history or reporting a removal. Only confirming Coin should remove it. Undo should restore Coin. Cancelling another proposal must preserve Redo. Save and discard must preserve the saved group identities, pixels and other project data.

## Validation method

S01 (1160 × 820) starts with Cancel and exercises denied Save, retry and Close. S02 (848 × 620) starts with Escape and replaces A with B. Hover before selecting, cancel Gem, switch to Coin, remove it and undo. Cancel Gem again using the alternate route before Redo. Save, undo, remove Gem instead and try Redo. Cancel discard once, then accept and reopen A. Compare captured manifests with original bytes or the expected saved JSON. Record discrete X11 states at 800 ms with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01–S02 leave Gem · Pose selected with the same mirrored preview and both thumbnails. |
| Undo | Pass | Cancelling the first proposal leaves a clean project. One Undo restores Coin after its confirmed removal. |
| Redo | Pass | Cancelling Gem after Undo preserves Redo for Coin. A new confirmed removal clears the old branch. |
| Save | Pass | The denied write in S01 leaves A unchanged. Both successful saves remove only Coin. |
| Discard changes | Pass | S01 closes and S02 changes project after first cancelling discard. Both reopen with Gem. |
| Runtime calls | Pass | Desktop outcomes and a temporary focused-ID test cover both Cancel and Escape. |
| Package imports | Pass | Direct dependencies verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The dialog closes. Gem stays highlighted. Its pose label, preview and rectangle remain. No removal message appears. |
| Repeated work | Hover leaves the proposal intact. Cancellation reloads the live sheet once and clears the pending message. |
| Undo unit | No cancellation revision in the temporary test. The next Undo in both recordings restores Coin. |
| Repeated activation | Click and Escape together, then hold and release, leave no pending action. A fresh request can commit once. |
| Cancellation and focus | The same group can be selected again. Keyboard Redo works after the second cancellation at both widths. |

## Scenarios

### S01 — Keep Gem with Cancel at 1160 × 820

**Steps** Hover Remove without a selection. Select Gem, open Remove and click Cancel. Select Coin, confirm removal, undo and select Gem again. Open Remove, press Escape and redo. Deny Save and retry. Undo, remove Gem and try Redo. Cancel Close, then discard, reopen and inspect both positions.

![Pointer cancellation, preserved Redo, denied Save and Close](S01.gif)

**Result** Pass. Gem stayed selected. Redo removed Coin alone. The failed Save kept the original bytes and retry preserved Gem with ID 1. Discard restored the saved pose.

### S02 — Keep Gem with Escape at 848 × 620

**Steps** Repeat with Escape first and Cancel after Undo. Save, undo and remove Gem. Try Redo and open B. Cancel discard, repeat and accept. Inspect B, reopen A and select the original Gem and Coin positions.

![Compact keyboard cancellation, pointer retry and project replacement](S02.gif)

**Result** Pass. The saved project retained Gem, its pose flag, all six cells, palettes and artwork. Coin’s position remained selectable as artwork. B remained unchanged. All 78 snapshots across S01 and S02 matched the expected file state.

## Code and packages

[Groups](../../../../internal/smsengine/gui/editor/tiles/groups.go) requires a matching selection. When two groups share a rectangle it prefers the ID focused in the [thumbnail grid](../../../../internal/smsengine/gui/editor/tiles/group_browser.go). [WithGroups](../../../../internal/romkit/tile/group.go) validates a copy with one group removed. The [dialog](../../../../internal/frontend/ui/dialog.go) maps Escape and Cancel to the same action. The [editor](../../../../internal/smsengine/gui/editor/tiles/editor.go) calls [cancelSheetPreview](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go), which [reloads the live sheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go) and clears the pending project and its status. Only a committed change reaches [workspace history](../../../../internal/smsengine/gui/editor/history.go). [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go) remain separate.

The sequence follows the handlers. The recordings show the visible results. The temporary test checks the internal state. Direct imports were verified with go list.

```mermaid
sequenceDiagram
    participant A as Artist
    participant T as Tiles
    participant R as ROMKit tile
    participant D as ConfirmDialog
    participant W as Workspace
    A->>T: Remove
    alt No group matches
        T-->>A: Disabled
    else Gem selected
        T->>R: WithGroups on copy without Gem
        alt Validation fails
            R-->>T: Error without pending removal
        else Valid
            R-->>T: Candidate without Gem
            T->>D: Request confirmation
            A->>D: Click Cancel or press Escape
            D-->>T: DialogCancel
            T->>T: Drop candidate and pending status
            T-->>A: Keep Gem selected with history unchanged
        end
    end
    opt Confirm Coin removal separately
        A->>T: Select Coin and confirm removal
        T-->>W: Publish one change
        W->>T: Restore checkpoints on Undo and Redo
        A->>W: Save or discard later edits
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> R[romkit/tile]
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    U --> I
    T --> P[romkit/projectassets]
    W --> P
```

### Supporting checks

The permanent [overlapping group test](../../../../internal/smsengine/gui/editor/tiles/group_browser_test.go) clicks the second named thumbnail at both sizes. Gem and Coin share the mirrored cell. Cancel and Escape preserve Coin’s ID, rectangle, current status, project and revision. Retrying removes only Coin. Restoring the before and after snapshots leaves no pending removal message. The [workspace test](../../../../internal/smsengine/gui/editor/sheet_test.go) also opens and cancels a second removal after Undo and verifies that Redo still works.

A temporary TestCancelRemovalReview used UpdateAt at both widths. It placed Gem and Coin on the same rectangle and explicitly focused Coin by ID. After a 350 ms pause, overlapping Cancel and Escape followed by hold and release preserved focus, selection, all pixels, revision and snapshot. The pending project and status cleared. Confirming Coin on retry produced one edit. Undo, Redo and a ROMKit round trip retained the expected data. [TestConfirmGroupRemovalHistory and TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) also passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend the removal regression to cover two groups sharing a rectangle. Choose the second thumbnail, cancel, retry and verify its ID and pending status through Redo. | gui/editor/tiles | Implemented | [TestCancelRemovalKeepsOverlappingGroup](../../../../internal/smsengine/gui/editor/tiles/group_browser_test.go) passed at both widths. |
| R02 | Workflow | Keep the selection and current status unchanged on Cancel. | gui/editor/tiles | Implemented | Kept the existing behavior shown in S01–S02. [TestConfirmGroupRemovalHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) now checks the previous Undo status and Redo branch. |

## File review

The selection and status remain unchanged on cancellation.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement the recommendations.” · Added permanent regression coverage and retained the existing workflow. S01–S02 still apply because the UI is unchanged.
