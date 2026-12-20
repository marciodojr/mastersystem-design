# M123 · Import into project B

[Checklist](../../../milestones/tiles-control-checklist.md#m123) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified by scripted replay. No individual reviewer sign-off recorded.

## Process

Generate adjacent variations, create a set and paint one pixel. Publish, copy into a separate project and check both snapshots.

## Starting point

- Revision `702bf5e8` · Working tree with the Library and Generator redesigns and pose controls. Linux Xvfb with scripted workspace input.
- Start from clean disposable fixtures, an isolated library and no pending history. Check asset identities, room cells and palette slots on disk.

## Control

Tiles workspace · Import into project B. Generate adjacent variations, create a set and paint one pixel. Publish, copy into a separate project and check both snapshots.

## Expected behavior

Copy the published set and verify project A stays unchanged.

Selection is transient. Local edits restore in the owning timeline. A confirmed publication survives discard. Rejection must keep the last good state.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Inspect paced desktop frames and dispatch logs. Exercise rapid input, pause, cancellation, Undo, Redo, a branch, failed Save, retry, reopen and both discard routes. Compare files independently.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | B received all 128 indices and both banks. Painting Atlas in B changed only B in memory. Discard retained both saved projects and the publication. |
| Undo | Pass | Undo removed the local Atlas set and its added palette references. |
| Redo | Pass | Redo restored Atlas without another library write. Painting again after Undo cleared stale Redo. |
| Save | Pass | Denied write preserved bytes. Retry saved, Undo marked dirty, Redo clean. Reopened snapshots matched. |
| Discard changes | Pass | Escape retained each dirty edit. Confirmed folder replacement and close left saved files intact. |
| Runtime calls | Pass | Source trace below checked against replay state and tests. |
| Package imports | Pass | Direct edges below checked with go list and the dependency probe. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | B received all 128 indices and both banks. Painting Atlas in B changed only B in memory. Discard retained both saved projects and the publication. |
| Repeated work | Two adjacent stamps became one sheet. A pause in review did not publish it. |
| Undo unit | Undo removed the local Atlas set and its added palette references. |
| Repeated activation | Toolbar and keyboard traversed Tiles history. A new stroke after Undo removed the previous redo branch. |
| Cancellation and focus | Escape closed the active confirmation and kept the live edit. Confirmation on retry discarded it. |

## Scenarios

### S01 — Generator and Library at 1160 × 820

**Steps** Stamp the initial and third Generator candidates side by side. Create, undo and redo. Paint the first pixel. Publish as Atlas, cancel once, then confirm. Switch to B and import Atlas. Check Undo, Redo and branching. Deny Save, retry and reopen. Paint again, cancel and confirm replacement. In B cancel and confirm close after a new edit.

![S01 · copy and recovery at 1160 × 820](S01.gif)

**Result** Pass. B received all 128 indices and both banks. Painting Atlas in B changed only B in memory. Discard retained both saved projects and the publication. The last saved bytes survived both discard paths.

### S02 — Generator and Library at 848 × 620

**Steps** Stamp the initial and third Generator candidates side by side. Create, undo and redo. Paint the first pixel. Publish as Atlas, cancel once, then confirm. Switch to B and import Atlas. Check Undo, Redo and branching. Deny Save, retry and reopen. Paint again, cancel and confirm replacement. In B cancel and confirm close after a new edit.

![S02 · copy and recovery at 848 × 620](S02.gif)

**Result** Pass. B received all 128 indices and both banks. Painting Atlas in B changed only B in memory. Discard retained both saved projects and the publication. The last saved bytes survived both discard paths.

## Code and packages

Read with [Create](../121-generator-create/review.md), [Confirm](../122-library-confirm/review.md) and [Import](../122-library-import/review.md) and the [M123 measurements](../../../milestones/123-end-to-end.md). The GIFs show workspace input. The diagrams summarize source inspection of [createGenerated](../../../../internal/smsengine/gui/editor/tiles/generation.go) and [applyLibraryAction](../../../../internal/smsengine/gui/editor/tiles/tile_set_library.go), [history](../../../../internal/smsengine/gui/editor/history.go), [save and reopen](../../../../internal/smsengine/gui/editor/assets.go) and [folder confirmation](../../../../internal/smsengine/gui/editor/shell/dialog.go). Arrows in the second diagram are direct imports. Build and publication run outside the local undo transaction.

```mermaid
sequenceDiagram
    Tiles->>Tiles: Create generated set and edit one pixel
    Tiles->>Library: PublishTileSetWithPalettes after confirmation
    Library-->>Tiles: Atlas available in project B
    Tiles->>Tiles: importLibraryTileSet into local catalog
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
    tiles --> assetgen
    tiles --> assetlibrary
    tiles --> projectassets
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Resolve both palette IDs before comparing copies. | Library | Implemented | [Checks and source](#code-and-packages) and [measurements](../../../milestones/123-end-to-end.md). |
| R02 | Workflow | Open Atlas explicitly after restoring it and paint in B. | Tiles | Implemented | [Both sizes](#scenarios). |

## File review

**Reviewer notes**

Add the scenario ID, expected result and observation here.

**Feedback log**

The maintainer authorized continuing without per-control approvals. No separate feedback on these recordings was supplied.
