# M123 · Save and project switch

[Checklist](../../../milestones/tiles-control-checklist.md#m123) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified by scripted replay. No individual reviewer sign-off recorded.

## Process

Compare the save point, discard prompts and reopened data across both import and generator journeys.

## Starting point

- Revision `702bf5e8` · Working tree with the Library and Generator redesigns and pose controls. Linux Xvfb with scripted workspace input.
- Start from clean disposable fixtures, an isolated library and no pending history. Check asset identities, room cells and palette slots on disk.

## Control

Tiles workspace · Save and project switch. Compare the save point, discard prompts and reopened data across both import and generator journeys.

## Expected behavior

Repeat both journeys across a saved position and a discarded follow-up change.

Selection is transient. Local edits restore in the owning timeline. A confirmed publication survives discard. Rejection must keep the last good state.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Inspect paced desktop frames and dispatch logs. Exercise rapid input, pause, cancellation, Undo, Redo, a branch, failed Save, retry, reopen and both discard routes. Compare files independently.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | A failed write kept A dirty and the last save intact. Retry, undo, redo and reopening returned to identical snapshots. |
| Undo | Pass | Undo after saving restored the pre-import room or the pre-paint generated set. |
| Redo | Pass | Redo returned each project to the saved position. Painting again after Undo cleared stale Redo. |
| Save | Pass | Denied write preserved bytes. Retry saved, Undo marked dirty, Redo clean. Reopened snapshots matched. |
| Discard changes | Pass | Escape retained each dirty edit. Confirmed folder replacement and close left saved files intact. |
| Runtime calls | Pass | Source trace below checked against replay state and tests. |
| Package imports | Pass | Direct edges below checked with go list and the dependency probe. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | A failed write kept A dirty and the last save intact. Retry, undo, redo and reopening returned to identical snapshots. |
| Repeated work | Repeated Save after restoring permissions succeeded without recreating the edit. |
| Undo unit | Undo after saving restored the pre-import room or the pre-paint generated set. |
| Repeated activation | Toolbar and keyboard traversed Tiles history. A new stroke after Undo removed the previous redo branch. |
| Cancellation and focus | Escape closed the active confirmation and kept the live edit. Confirmation on retry discarded it. |

## Scenarios

### S01 — Artwork and Map at 1160 × 820

**Steps** Open Study.png in Import, use native dimensions, choose ink 4, click the top left pixel, select Base, scroll to the room and place at column 5, row 10. Apply, inspect Map and return to Tiles. Check Undo, Redo and branching. Deny Save, retry and reopen. Paint again, cancel and confirm replacement. In B cancel and confirm close after a new edit.

![S01 · save and recovery at 1160 × 820](S01.gif)

**Result** Pass. A failed write kept A dirty and the last save intact. Retry, undo, redo and reopening returned to identical snapshots. The last saved bytes survived both discard paths.

### S02 — Artwork and Map at 848 × 620

**Steps** Open Study.png in Import, use native dimensions, choose ink 4, click the top left pixel, select Base, scroll to the room and place at column 5, row 10. Apply, inspect Map and return to Tiles. Check Undo, Redo and branching. Deny Save, retry and reopen. Paint again, cancel and confirm replacement. In B cancel and confirm close after a new edit.

![S02 · save and recovery at 848 × 620](S02.gif)

**Result** Pass. A failed write kept A dirty and the last save intact. Retry, undo, redo and reopening returned to identical snapshots. The last saved bytes survived both discard paths.

### S03 — Generator and Library at 1160 × 820

**Steps** Stamp the initial and third Generator candidates side by side. Create, undo and redo. Paint the first pixel. Publish as Atlas, cancel once, then confirm. Switch to B and import Atlas. Check Undo, Redo and branching. Deny Save, retry and reopen. Paint again, cancel and confirm replacement. In B cancel and confirm close after a new edit.

![S03 · save and recovery at 1160 × 820](S03.gif)

**Result** Pass. A failed write kept A dirty and the last save intact. Retry, undo, redo and reopening returned to identical snapshots. The last saved bytes survived both discard paths.

### S04 — Generator and Library at 848 × 620

**Steps** Stamp the initial and third Generator candidates side by side. Create, undo and redo. Paint the first pixel. Publish as Atlas, cancel once, then confirm. Switch to B and import Atlas. Check Undo, Redo and branching. Deny Save, retry and reopen. Paint again, cancel and confirm replacement. In B cancel and confirm close after a new edit.

![S04 · save and recovery at 848 × 620](S04.gif)

**Result** Pass. A failed write kept A dirty and the last save intact. Retry, undo, redo and reopening returned to identical snapshots. The last saved bytes survived both discard paths.

## Code and packages

Read with [Save](../114-save/review.md), [Apply](../123-apply/review.md) and [B](../123-copy/review.md) and the [M123 measurements](../../../milestones/123-end-to-end.md). The GIFs show workspace input. The diagrams summarize source inspection of [SaveConfig](../../../../internal/smsengine/gui/editor/project/project.go) and [dialogs](../../../../internal/smsengine/gui/editor/shell/dialog.go), [history](../../../../internal/smsengine/gui/editor/history.go), [save and reopen](../../../../internal/smsengine/gui/editor/assets.go) and [folder confirmation](../../../../internal/smsengine/gui/editor/shell/dialog.go). Arrows in the second diagram are direct imports. Build and publication run outside the local undo transaction.

```mermaid
sequenceDiagram
    Editor->>Tiles: CommitGesture and snapshot
    Editor->>Map: SaveRooms with matching references
    Editor->>Project: SaveConfig
    Project-->>Editor: Error retains dirty state or success sets save point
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
    editor --> maps
    editor --> shell
    project --> rombuild
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Compare file bytes across a denied save and both discard routes. | Workspace | Implemented | [Checks and source](#code-and-packages) and [measurements](../../../milestones/123-end-to-end.md). |
| R02 | Workflow | Cancel each prompt once before discarding. | Tiles | Implemented | [Both sizes](#scenarios). |

## File review

**Reviewer notes**

Add the scenario ID, expected result and observation here.

**Feedback log**

The maintainer authorized continuing without per-control approvals. No separate feedback on these recordings was supplied.
