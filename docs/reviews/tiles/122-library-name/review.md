# M122 · Set name

[Checklist](../../../milestones/tiles-control-checklist.md#m122) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Inspect Furniture, make a local copy, then publish it independently and open it in a second project.

## Starting point

- Revision `702bf5e8` · Linux Xvfb, redesigned Library, scripted input and captures via temporary Go overlay.
- Two fresh Pickup Room copies, private bundled library. No selected card, clean project and empty history.

## Control

**Set name** in Tiles → Library. Copy name in both destination panels. Clear the name, try the disabled action, enter Default Tile Set and attempt import. Retry as Interior. Name the publication Parlor.

## Expected behavior

Choose a destination name and try a conflict.

Navigation stays in session. Import adds one undoable project edit. Publication writes only on confirmation and survives project discard.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Compare paced workspace frames and dispatch logs. Repeat, pause and cancel. Exercise undo, redo, branching, denied save, retry, reopen, replacement and close. Check maps, files and shared assets separately.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Blank input did not commit. A duplicate was rejected. The corrected name opened the new local set. Publication used its own destination name. |
| Undo | Pass | Undo removed Interior and restored the previous one-set project. |
| Redo | Pass | Redo restored the import. A new import after Undo cleared Redo. |
| Save | Pass | Denied Save kept Interior dirty and the file intact. Retry and reopen restored two sets. The second project saved Parlor. |
| Discard changes | Pass | Escape retained Next and Later. Confirming replacement and close discarded them. Both saved projects and the publications survived. |
| Runtime calls | Pass | Scripted dispatch and TestLibraryCopyNameAndPublicationReview. The trace below distinguishes the view and write paths. |
| Package imports | Pass | Direct edges checked with go list for editor, tiles, tileset and assetlibrary. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Blank input did not commit. A duplicate was rejected. The corrected name opened the new local set. Publication used its own destination name. |
| Repeated work | The run includes repeated navigation, a pause and a second Game 1 click. The comparison cache reuses the same mode and bank. |
| Undo unit | Only Import adds a project step here. Search edits share history. TestSheetSearchAndPaintShareHistory checks both orders. |
| Repeated activation | Each click is a separate action. The publication button changes from review to confirmation. Only two named entries were added. |
| Cancellation and focus | Escape cancelled resizing and review. Leaving the search field restored navigation. No pending preview work modified disk. |

## Scenarios

The clips are paced excerpts from the same two Xvfb runs. [Complete recordings and file checks](../122-library-confirm/review.md) include the lifecycle steps outside each excerpt. Rapid input used scripted workspace events. Physical device timing was not measured.

### S01 — Set name at 1160 × 820

**Steps** Clear the name, try the disabled action, enter Default Tile Set and attempt import. Retry as Interior. Name the publication Parlor. Check the shared import, Save and discard sequence.

![Set name at 1160 pixels](S01.gif)

**Result** Pass. Blank input did not commit. A duplicate was rejected. The corrected name opened the new local set. Publication used its own destination name.

### S02 — Set name at 848 × 620

**Steps** Clear the name, try the disabled action, enter Default Tile Set and attempt import. Retry as Interior. Name the publication Parlor. Check the shared import, Save and discard sequence.

![Set name at 848 pixels](S02.gif)

**Result** Pass. Blank input did not commit. A duplicate was rejected. The corrected name opened the new local set. Publication used its own destination name.

## Code and packages

Static trace from [libraryPanel](../../../../internal/smsengine/gui/editor/tiles/library_inspector.go) through [Library operations](../../../../internal/smsengine/gui/editor/tiles/tile_set_library.go). The overlay measured changes at dispatch boundaries. [ImportLibrarySet](../../../../internal/romkit/tileset/library.go) stages palettes and cells. [Publishing](../../../../internal/romkit/assetlibrary/tile_sets.go) writes separately. Workspace [history](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go) own the local lifecycle.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant L as Library
    W->>T: UpdateAt
    T->>T: libraryPanel
    alt Unavailable or cancelled
        T-->>W: No new project step
    else Valid input
        T->>T: Update selection or preview
    end
    opt Import a selected shared sheet
        T->>L: Resolve preview layout
        alt Conflicting local name
            T-->>W: Keep draft for retry
        else Valid copy
            T->>T: ImportLibrarySet and markDirty
            W->>W: Undo or redo the local change
            W->>W: Save and retry or confirm discard
        end
    end
```

```mermaid
flowchart LR
    editor --> tiles
    editor --> history
    tiles --> interaction
    tiles --> ui
    tiles --> tileset
    tiles --> assetlibrary
    tileset --> projectassets
    tileset --> assetlibrary
    assetlibrary --> tile
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Gate review and import with the same trimmed-name check. | Tiles | Implemented | [TestLibraryCopyNameAndPublicationReview](../../../../internal/smsengine/gui/editor/tiles/library_workspace_test.go) and S01–S02 passed. |
| R02 | Workflow | Use separate local and shared name hints and explain blank input. | Tiles | Implemented | [Library guide](../../../guides/use-asset-library.md) and S01–S02. |

## File review

**Reviewer notes**

**Feedback log**

No individual reviewer feedback recorded. The user authorized implementation without per-control approval.
