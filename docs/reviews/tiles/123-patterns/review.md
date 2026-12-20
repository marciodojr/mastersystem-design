# M123 · Build pattern usage

[Checklist](../../../milestones/tiles-control-checklist.md#m123) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified by scripted replay. No individual reviewer sign-off recorded.

## Process

Inspect a sheet with repeated, unused and transformed cells. Compare every displayed cell with the compiled room and the original sheet.

## Starting point

- Revision `702bf5e8` · Working tree with the Library and Generator redesigns and pose controls. Linux Xvfb with scripted workspace input.
- Start from clean disposable fixtures, an isolated library and no pending history. Check asset identities, room cells and palette slots on disk.

## Control

Tiles workspace · Build pattern usage. Inspect a sheet with repeated, unused and transformed cells. Compare every displayed cell with the compiled room and the original sheet.

## Expected behavior

Verify unused and duplicate removal, rendered transforms and unchanged saved layout.

Selection is transient. Local edits restore in the owning timeline. A confirmed publication survives discard. Rejection must keep the last good state.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Inspect paced desktop frames and dispatch logs. Exercise rapid input, pause, cancellation, Undo, Redo, a branch, failed Save, retry, reopen and both discard routes. Compare files independently.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Five source slots yielded two retained patterns and one generated rotation. All 768 room entries passed. The desktop recording shows the source and room. The automated test checks the binary. |
| Undo | Pass | Build left history alone. Undo reversed the pencil mark. |
| Redo | Pass | Redo restored the mark. Painting again after Undo cleared stale Redo. |
| Save | Pass | Denied write preserved bytes. Retry saved, Undo marked dirty, Redo clean. Reopened snapshots matched. |
| Discard changes | Pass | Escape retained each dirty edit. Confirmed folder replacement and close left saved files intact. |
| Runtime calls | Pass | Source trace below checked against replay state and tests. |
| Package imports | Pass | Direct edges below checked with go list and the dependency probe. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Five source slots yielded two retained patterns and one generated rotation. All 768 room entries passed. The desktop recording shows the source and room. The automated test checks the binary. |
| Repeated work | Repeated builds produced identical ROM bytes. A pause after painting preserved the mark. |
| Undo unit | Build left history alone. Undo reversed the pencil mark. |
| Repeated activation | Toolbar and keyboard traversed Tiles history. A new stroke after Undo removed the previous redo branch. |
| Cancellation and focus | Escape closed the active confirmation and kept the live edit. Confirmation on retry discarded it. |

## Scenarios

### S01 — Export source at 1160 × 820

**Steps** Build the saved six-cell fixture twice outside the UI. Inspect the unchanged sheet and room in Tiles and Map. Return and exercise history with a separate pencil edit. Check Undo, Redo and branching. Deny Save, retry and reopen. Paint again, cancel and confirm replacement. In B cancel and confirm close after a new edit.

![S01 · patterns and recovery at 1160 × 820](S01.gif)

**Result** Pass. Five source slots yielded two retained patterns and one generated rotation. All 768 room entries passed. The desktop recording shows the source and room. The automated test checks the binary. The last saved bytes survived both discard paths.

### S02 — Export source at 848 × 620

**Steps** Build the saved six-cell fixture twice outside the UI. Inspect the unchanged sheet and room in Tiles and Map. Return and exercise history with a separate pencil edit. Check Undo, Redo and branching. Deny Save, retry and reopen. Paint again, cancel and confirm replacement. In B cancel and confirm close after a new edit.

![S02 · patterns and recovery at 848 × 620](S02.gif)

**Result** Pass. Five source slots yielded two retained patterns and one generated rotation. All 768 room entries passed. The desktop recording shows the source and room. The automated test checks the binary. The last saved bytes survived both discard paths.

## Code and packages

Read with [save patterns](../118-save-pattern-summary/review.md) and the [M123 measurements](../../../milestones/123-end-to-end.md). The GIFs show workspace input. The diagrams summarize source inspection of [compaction](../../../../internal/romkit/rombuild/sheet_export.go), [room encoding](../../../../internal/romkit/rombuild/rooms.go) and [TestSheetPatternROM](../../../../internal/romkit/rombuild/orientation_integration_test.go), [history](../../../../internal/smsengine/gui/editor/history.go), [save and reopen](../../../../internal/smsengine/gui/editor/assets.go) and [folder confirmation](../../../../internal/smsengine/gui/editor/shell/dialog.go). Arrows in the second diagram are direct imports. Build and publication run outside the local undo transaction.

```mermaid
sequenceDiagram
    Build->>ROMKit: Load saved manifest and compact private copy
    ROMKit->>Tilemap: Remap IDs and encode transforms
    Tilemap-->>Build: Name words and generated pattern
    Tiles->>Tiles: Open unchanged source and paint separately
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
    project --> rombuild
    rombuild --> tilemap
    rombuild --> tile
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Compare native name words and independent frame colors with the editor layout. | ROMKit | Implemented | [Checks and source](#code-and-packages) and [measurements](../../../milestones/123-end-to-end.md). |
| R02 | Workflow | Report actual pattern bytes separately from sheet dimensions. | Tiles | Implemented | [Both sizes](#scenarios). |

## File review

**Reviewer notes**

Add the scenario ID, expected result and observation here.

**Feedback log**

The maintainer authorized continuing without per-control approvals. No separate feedback on these recordings was supplied.
