# M123 · Next pose

[Checklist](../../../milestones/tiles-control-checklist.md#m123) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified by scripted replay. No individual reviewer sign-off recorded.

## Process

Import Review · Player. Step through four 3 × 4 groups and back. Check the wrap, fixed bottom center and sprite references.

## Starting point

- Revision `702bf5e8` · Working tree with the Library and Generator redesigns and pose controls. Linux Xvfb with scripted workspace input.
- Start from clean disposable fixtures, an isolated library and no pending history. Check asset identities, room cells and palette slots on disk.

## Control

Tiles workspace · Next pose. Import Review · Player. Step through four 3 × 4 groups and back. Check the wrap, fixed bottom center and sprite references.

## Expected behavior

Step through four player groups. Check alignment and identify their corresponding sprite references.

Selection is transient. Local edits restore in the owning timeline. A confirmed publication survives discard. Rejection must keep the last good state.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Inspect paced desktop frames and dispatch logs. Exercise rapid input, pause, cancellation, Undo, Redo, a branch, failed Save, retry, reopen and both discard routes. Compare files independently.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Idle → Step L → Stride → Step R → Idle wraps forward. Sprite references are tabulated in the evidence. |
| Undo | Pass | Pose navigation left the Tiles timeline alone. Undo removed the local Player import. |
| Redo | Pass | Redo restored the four groups. Painting again after Undo cleared stale Redo. |
| Save | Pass | Denied write preserved bytes. Retry saved, Undo marked dirty, Redo clean. Reopened snapshots matched. |
| Discard changes | Pass | Escape retained each dirty edit. Confirmed folder replacement and close left saved files intact. |
| Runtime calls | Pass | Source trace below checked against replay state and tests. |
| Package imports | Pass | Direct edges below checked with go list and the dependency probe. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Idle → Step L → Stride → Step R → Idle wraps forward. Sprite references are tabulated in the evidence. |
| Repeated work | Rapid reverse and forward steps settled on Idle after 340 ms. |
| Undo unit | Pose navigation left the Tiles timeline alone. Undo removed the local Player import. |
| Repeated activation | Toolbar and keyboard traversed Tiles history. A new stroke after Undo removed the previous redo branch. |
| Cancellation and focus | Escape closed the active confirmation and kept the live edit. Confirmation on retry discarded it. |

## Scenarios

### S01 — Player comparison at 1160 × 820

**Steps** Import Review · Player into Pickup Room. Fold Painting, expand Groups and click Idle. Hover both arrows, step backward, cycle forward, then reverse and advance twice quickly. Check Undo, Redo and branching. Deny Save, retry and reopen. Paint again, cancel and confirm replacement. In B cancel and confirm close after a new edit.

![S01 · next and recovery at 1160 × 820](S01.gif)

**Result** Pass. Idle → Step L → Stride → Step R → Idle wraps forward. Sprite references are tabulated in the evidence. The last saved bytes survived both discard paths.

### S02 — Player comparison at 848 × 620

**Steps** Import Review · Player into Pickup Room. Fold Painting, expand Groups and click Idle. Hover both arrows, step backward, cycle forward, then reverse and advance twice quickly. Check Undo, Redo and branching. Deny Save, retry and reopen. Paint again, cancel and confirm replacement. In B cancel and confirm close after a new edit.

![S02 · next and recovery at 848 × 620](S02.gif)

**Result** Pass. Idle → Step L → Stride → Step R → Idle wraps forward. Sprite references are tabulated in the evidence. The last saved bytes survived both discard paths.

### S03 — Draw in the selected pose at 1160 × 820

**Steps** Start from the saved Player copy. Step back from Idle and paint Step R. Undo, redo and undo. Navigate to Step L, paint again, use keyboard history, cancel close, repeat history and discard.

![Edit two poses and restore at 1160 × 820](S03.gif)

**Result** Pass. Step R selected the region starting at pixel (72, 0). Step L selected (24, 0). Each stroke dirtied the project and Undo returned to clean with the current pose selected. Cancelling kept the edit and the final discard kept the saved file byte-identical.

### S04 — Draw in the selected pose at 848 × 620

**Steps** Start from the saved Player copy. Step back from Idle and paint Step R. Undo, redo and undo. Navigate to Step L, paint again, use keyboard history, cancel close, repeat history and discard.

![Edit two poses and restore at 848 × 620](S04.gif)

**Result** Pass. Step R selected the region starting at pixel (72, 0). Step L selected (24, 0). Each stroke dirtied the project and Undo returned to clean with the current pose selected. Cancelling kept the edit and the final discard kept the saved file byte-identical.

## Code and packages

Read with [groups](../118-groups-named-group/review.md) and [Player](../114-tiles-tab/review.md) and the [M123 measurements](../../../milestones/123-end-to-end.md). The GIFs show workspace input. The diagrams summarize source inspection of [groupInput, poseNeighbors and selectGroupCard](../../../../internal/smsengine/gui/editor/tiles/group_browser.go), [preview](../../../../internal/smsengine/gui/editor/groupgrid/controls.go) and [navigation test](../../../../internal/smsengine/gui/editor/tiles/group_browser_test.go), [history](../../../../internal/smsengine/gui/editor/history.go), [save and reopen](../../../../internal/smsengine/gui/editor/assets.go) and [folder confirmation](../../../../internal/smsengine/gui/editor/shell/dialog.go). Arrows in the second diagram are direct imports. Build and publication run outside the local undo transaction.

```mermaid
sequenceDiagram
    Tiles->>Groups: Filter visible cards and resolve next neighbor
    Groups-->>Tiles: Select matching region and reveal row
    Tiles->>Tiles: Draw preview without recording an edit
    Editor->>History: Restore the local Tiles checkpoint
    History-->>Editor: Updated state and dirty marker
    Editor->>Project: Save the live snapshot and reopen
    Editor->>Editor: Cancel or discard a later edit
```

```mermaid
flowchart LR
    editor --> tiles
    editor --> history
    editor --> project
    tiles --> groupgrid
    tiles --> tile
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Skip the whole set, hidden matches and differently sized groups. | Tiles | Implemented | [Checks and source](#code-and-packages) and [measurements](../../../milestones/123-end-to-end.md). |
| R02 | Workflow | Use the same bottom center for all four poses. | Tiles | Implemented | [Both sizes](#scenarios). |

## File review

**Reviewer notes**

Add the scenario ID, expected result and observation here.

**Feedback log**

The maintainer authorized continuing without per-control approvals. No separate feedback on these recordings was supplied.
