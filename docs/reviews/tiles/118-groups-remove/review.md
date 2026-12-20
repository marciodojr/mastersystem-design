# M118 · Groups · Remove

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure) · [Confirm removal](../118-groups-confirm-removal/review.md) · [Cancel removal](../118-groups-cancel-removal/review.md)

**Review status** Follow-up verified

## Process

Retire the Northwest tree thumbnail while keeping its drawing inside the larger Room group. Check the neighboring tree after reopening.

## Starting point

Revision feb2d48f with local changes through Rename. Linux X11 under private Xvfb displays with isolated settings and libraries. Disposable copies of gopickuproom A and gotiles B. Begin in Tiles with a clean project, no selection and empty history. Northwest tree (ID 2) spans 8 × 8 tiles at (3, 1) within Room (ID 1).

## Control

Tiles → Groups → Remove (removeGroup), beside Rename. Click the button for a matching named region. The separate dialog owns confirmation by pointer or Enter and cancellation by Escape.

## Expected behavior

Without a named target the button should explain how to enable it. With one selected, open a proposal naming that group. Escape keeps the original selection and history. Only confirmation should remove the group, in one step. Preserve all artwork, palettes, cells, overlapping groups and other assets.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 hover and try the disabled button, select the tree, hover, open, cancel and retry. Confirm, test the button again, undo, redo, save and reopen. S01 denies the first write. After Save undo, remove Northeast tree instead, try Redo, cancel discard once, then discard via Close (S01) or opening B (S02). Compare A with a clean editor save and B with its source. Capture discrete desktop frames paced at 800 ms. Reuse the linked confirmation review for pointer acceptance and the modal-specific assertions.
S03 at 848 × 620 uses another disposable A. Set Northeast tree to the same bounds as Northwest tree and rename it Coin. Select Coin, remove it and inspect the next target without choosing another thumbnail. Cancel that proposal and undo. No save is expected.
S04 (848 × 620) and S05 (1160 × 820) repeat S03 on the revised build. Check both hover states, click the disabled action, undo, redo, then select Northwest tree explicitly and cancel its removal.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S04 and S05 show the disabled reason, named target and preserved rectangle after removal. |
| Undo | Pass | S01 and S02 restore Northwest tree in one step. The workspace test compares all pixels and the complete project. |
| Redo | Pass | Redo removes Northwest tree. Removing Northeast tree after Undo replaces that branch. |
| Save | Pass | The denied write in S01 kept the original file. Both saved projects differ from an ordinary editor save only by the missing group with ID 2. |
| Discard changes | Pass | Close and replacement preserve the saved A. The compact run shows the prompts. The linked confirmation review also covers Close. |
| Runtime calls | Pass | S04 and S05 and the extended regression verify identity matching after removal. |
| Package imports | Pass | Direct import edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The dialog names the target and says the artwork will be kept. The status repeats the removed name. |
| Repeated work | Hover and a pause leave the project unchanged. A valid click builds a pending copy. The dialog handles further input until closed. |
| Undo unit | One confirmation commits one edit. Opening or cancelling adds none. Shared search and paint history tests also passed. |
| Repeated activation | S01 and S02 leave Remove disabled after a unique match disappears. S03 opens a second confirmation for Northwest tree without a fresh selection. After the fix, S04 and S05 show no new proposal until the user reselects. |
| Cancellation and focus | Escape keeps the thumbnail selected. Retrying works. Cancelling the second proposal in S03 lets Undo restore the first group. |

## Scenarios

### S01 — Retire a tree and close at 1160 × 820

**Steps** Try Remove with no group, select Northwest tree and cancel the first attempt. Retry with Enter, click Remove again, undo, redo, deny Save and retry. Undo and remove Northeast tree instead. Try Redo, cancel Close, then close with discard and reopen.

![Wide removal with save failure, retry and reopen](S01.gif)

**Result** Pass. The original drawing and Room survived. The saved group list lost only Northwest tree. The Close prompts were not visible in the sampled frames. See the [earlier Close recording](../118-groups-confirm-removal/S01.gif) and the automated Close checks below.

### S02 — Retire a tree and open another project at 848 × 620

**Steps** Repeat S01 with a writable directory. Cancel opening B once, then discard the alternative removal by opening B. Reopen A and click the thumbnail that moved into the vacated position.

![Compact removal and replacement](S02.gif)

**Result** Pass. The neighboring tree is still available. A retains all four drawings and the saved deletion. B remains byte-identical to gotiles.

### S03 — Two groups with identical bounds at 848 × 620

**Steps** Select Coin, which occupies exactly the same tiles as Northwest tree. Remove Coin. Without choosing a new thumbnail, hover Remove and click it again. Read the new target, cancel, then undo.

![The second Remove targets Northwest tree after Coin disappears](S03.gif)

**Result** Partial. The preview switches to Northwest tree while the status reports that Coin was removed. The next click proposes removing Northwest tree. Confirmation protects the remaining group, but the target changed without a new selection. No disk changes occurred.

### S04 — Keep the selection at 848 × 620

**Steps** With S03’s overlapping groups, hover Remove before selection and after choosing Coin. Confirm removal, hover and click again, undo, redo, select Northwest tree and cancel its removal.

![Compact selection retained after removing Coin](S04.gif)

**Result** Pass. The preview reads Selection. The disabled hint explains how to enable Remove. Clicking again does nothing. Undo restores Coin and Redo returns to Selection. Only the new selection enables the Northwest tree proposal.

### S05 — Check the named target at 1160 × 820

**Steps** Repeat S04 and read the hover label before each proposal. Inspect the selection after each history step.

![Wide named hints and deliberate reselection](S05.gif)

**Result** Pass. The hints name Coin and Northwest tree respectively and explain that artwork stays. The rectangle and drawing remain intact throughout. Both follow-up runs left the manifests unchanged.

## Code and packages

[Thumbnail input](../../../../internal/smsengine/gui/editor/tiles/group_browser.go) records a group ID and selects its rectangle. [activeGroup](../../../../internal/smsengine/gui/editor/tiles/groups.go) requires the selected ID when one is present. A [fresh drawing selection](../../../../internal/smsengine/gui/editor/tiles/pixels.go) matches by bounds. Before replacing a shorter group list, [reloadSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go) remembers the ID of a hand-drawn match so the same protection applies. The sequence follows the handlers in source, with visible outcomes checked in the recordings.

```mermaid
sequenceDiagram
    participant G as groupPanel
    participant A as groupAction
    participant P as tile.Project
    participant E as editor.UpdateAt
    G->>G: activeGroup checks ID then bounds
    alt No matching group or Whole set
        G->>G: Disabled hint only
    else Remove clicked
        G->>A: removeGroup with active index
        A->>P: WithGroups on a copy excluding that index
        alt Validation error
            P-->>A: Report error and stop
        else Valid
            A->>E: confirmGroup stages project and named status
            alt Cancel
                E->>E: cancelSheetPreview reloads unchanged sheet
            else Confirm
                E->>E: commitSheetWithStatus reloads and marks dirty
                G->>G: Keep rectangle with no active group until reselection or Undo
            end
        end
    end
```

[WithGroups](../../../../internal/romkit/tile/group.go) validates the candidate. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) handles the dialog and [cancelSheetPreview](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) drops cancelled work. The graph shows direct imports.

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    T --> B[editor/groupgrid]
    T --> P[romkit/tile]
```

### Supporting checks

- [TestCancelRemovalKeepsOverlappingGroup, TestWholeSetAndNamedGroupWithIdenticalBounds and TestGroupBrowserControls](../../../../internal/smsengine/gui/editor/tiles/group_browser_test.go) passed. Before the fix a temporary extension clicked Remove again after deleting Coin. At both sizes, the focused ID was still 17 while the active index resolved to Gem. The second proposal added no revision. The permanent test now verifies disabled repeat clicks, Undo, Redo, thumbnail reselection and redrawing. The Tiles, editor, groupgrid, Map and uigen suites passed.
- [TestConfirmGroupRemovalHistory and TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go), TestSharedSearchHistoryAcrossModes, TestTilesSaveFailureRetryAndCleanRepeat, TestCloseCancelKeepsUndoAndRedo, TestCloseDiscardChangesExitsWithoutSaving and TestSheetGroupValidation passed.
- Compared parsed A with a clean editor save to account for ordinary actor library normalization. Removing just ID 2 from the baseline produced an exact match at both sizes. Manifest snapshots matched the original bytes until successful Save and the saved bytes thereafter.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Preserve the selected rectangle after removal but require a fresh selection before another group with identical bounds becomes active. Add a regression for repeat Remove, explicit reselection and Undo. | editor/tiles | Implemented | [Selection tests](../../../../internal/smsengine/gui/editor/tiles/group_browser_test.go) and S04–S05 verify the fix for S03. |
| R02 | Workflow | Show “Select a named group to remove it” when disabled. When enabled, include the target name and say the artwork stays. | editor/tiles | Implemented | [Group hints](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) verified at both widths in S04–S05. |

## File review

Compare the original second click in S03 with the retained selection in S04 and S05.

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement” · Approved R01 and R02. Preserved the selection, prevented automatic retargeting and updated both hints. Verified in S04 and S05.
