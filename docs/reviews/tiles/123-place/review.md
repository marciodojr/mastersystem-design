# M123 · Apply placement

[Checklist](../../../milestones/tiles-control-checklist.md#m123) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified by scripted replay. No individual reviewer sign-off recorded.

## Process

Import orientations, correct one occurrence and apply a base placement. Inspect Map, restore in Tiles and reopen.

## Starting point

- Revision `702bf5e8` · Working tree with the Library and Generator redesigns and pose controls. Linux Xvfb with scripted workspace input.
- Start from clean disposable fixtures, an isolated library and no pending history. Check asset identities, room cells and palette slots on disk.

## Control

Tiles workspace · Apply placement. Import orientations, correct one occurrence and apply a base placement. Inspect Map, restore in Tiles and reopen.

## Expected behavior

Place the selection, inspect Map and restore through the owning history.

Selection is transient. Local edits restore in the owning timeline. A confirmed publication survives discard. Rejection must keep the last good state.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Inspect paced desktop frames and dispatch logs. Exercise rapid input, pause, cancellation, Undo, Redo, a branch, failed Save, retry, reopen and both discard routes. Compare files independently.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | All 12 Base cells resolved to the reviewed IDs, transforms and palette at the expected position. Map showed the new rectangle. |
| Undo | Pass | One Tiles checkpoint removed Study and restored the room. |
| Redo | Pass | Redo restored both Study and the placement. Painting again after Undo cleared stale Redo. |
| Save | Pass | Denied write preserved bytes. Retry saved, Undo marked dirty, Redo clean. Reopened snapshots matched. |
| Discard changes | Pass | Escape retained each dirty edit. Confirmed folder replacement and close left saved files intact. |
| Runtime calls | Pass | Source trace below checked against replay state and tests. |
| Package imports | Pass | Direct edges below checked with go list and the dependency probe. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | All 12 Base cells resolved to the reviewed IDs, transforms and palette at the expected position. Map showed the new rectangle. |
| Repeated work | One Apply added one set. Two paint and undo cycles left the correction intact. |
| Undo unit | One Tiles checkpoint removed Study and restored the room. |
| Repeated activation | Toolbar and keyboard traversed Tiles history. A new stroke after Undo removed the previous redo branch. |
| Cancellation and focus | Escape closed the active confirmation and kept the live edit. Confirmation on retry discarded it. |

## Scenarios

### S01 — Artwork and Map at 1160 × 820

**Steps** Open Study.png in Import, use native dimensions, choose ink 4, click the top left pixel, select Base, scroll to the room and place at column 5, row 10. Apply, inspect Map and return to Tiles. Check Undo, Redo and branching. Deny Save, retry and reopen. Paint again, cancel and confirm replacement. In B cancel and confirm close after a new edit.

![S01 · place and recovery at 1160 × 820](S01.gif)

**Result** Pass. All 12 Base cells resolved to the reviewed IDs, transforms and palette at the expected position. Map showed the new rectangle. The last saved bytes survived both discard paths.

### S02 — Artwork and Map at 848 × 620

**Steps** Open Study.png in Import, use native dimensions, choose ink 4, click the top left pixel, select Base, scroll to the room and place at column 5, row 10. Apply, inspect Map and return to Tiles. Check Undo, Redo and branching. Deny Save, retry and reopen. Paint again, cancel and confirm replacement. In B cancel and confirm close after a new edit.

![S02 · place and recovery at 848 × 620](S02.gif)

**Result** Pass. All 12 Base cells resolved to the reviewed IDs, transforms and palette at the expected position. Map showed the new rectangle. The last saved bytes survived both discard paths.

## Code and packages

Read with [Base](../119-base/review.md) and [Apply](../119-apply/review.md) and the [M123 measurements](../../../milestones/123-end-to-end.md). The GIFs show workspace input. The diagrams summarize source inspection of [applyImport](../../../../internal/smsengine/gui/editor/import.go), [ReviewArtwork](../../../../internal/smsengine/gui/editor/project/import.go) and [integration tests](../../../../internal/smsengine/gui/editor/import_test.go), [history](../../../../internal/smsengine/gui/editor/history.go), [save and reopen](../../../../internal/smsengine/gui/editor/assets.go) and [folder confirmation](../../../../internal/smsengine/gui/editor/shell/dialog.go). Arrows in the second diagram are direct imports. Build and publication run outside the local undo transaction.

```mermaid
sequenceDiagram
    Editor->>Project: ReviewArtwork with Base destination
    Project-->>Editor: Converted pixels and placement plan
    Editor->>Tiles: PrepareRestore after matching fresh inputs
    Editor->>Map: Install reviewed layers
    Editor->>Tiles: Commit and reveal Study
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
    project --> artwork
    project --> tileset
    editor --> maps
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Revalidate the placement together with graphics before committing. | Import | Implemented | [Checks and source](#code-and-packages) and [measurements](../../../milestones/123-end-to-end.md). |
| R02 | Workflow | Inspect Map, then return to Tiles for the combined Undo. | Tiles | Implemented | [Both sizes](#scenarios). |

## File review

**Reviewer notes**

Add the scenario ID, expected result and observation here.

**Feedback log**

The maintainer authorized continuing without per-control approvals. No separate feedback on these recordings was supplied.
