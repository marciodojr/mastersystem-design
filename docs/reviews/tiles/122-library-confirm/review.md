# M122 · Confirm publication

[Checklist](../../../milestones/tiles-control-checklist.md#m122) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Inspect Furniture, make a local copy, then publish it independently and open it in a second project.

## Starting point

- Revision `702bf5e8` · Linux Xvfb, redesigned Library, scripted input and captures via temporary Go overlay.
- Two fresh Pickup Room copies, private bundled library. No selected card, clean project and empty history.

## Control

**Confirm publication** in Tiles → Library. Publish, Confirm publication. Confirm Allocated and Parlor. Import Parlor in a second project, save, edit and discard. Check the private library again.

## Expected behavior

Publish an independent copy, then discard a later project edit.

Navigation stays in session. Import adds one undoable project edit. Publication writes only on confirmation and survives project discard.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Compare paced workspace frames and dispatch logs. Repeat, pause and cancel. Exercise undo, redo, branching, denied save, retry, reopen, replacement and close. Check maps, files and shared assets separately.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Two new entries survived both discard paths. Parlor matched the original layout except for its name. All original library files remained byte-identical. |
| Undo | Pass | Undo removed the local import. A shared publication remained available. |
| Redo | Pass | Redo restored the import. A new import after Undo cleared Redo. |
| Save | Pass | Denied Save kept Interior dirty and the file intact. Retry and reopen restored two sets. The second project saved Parlor. |
| Discard changes | Pass | Escape retained Next and Later. Confirming replacement and close discarded them. Both saved projects and the publications survived. |
| Runtime calls | Pass | Scripted dispatch and TestFurnitureLibraryRoundTrip. The trace below distinguishes the view and write paths. |
| Package imports | Pass | Direct edges checked with go list for editor, tiles, tileset and assetlibrary. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Two new entries survived both discard paths. Parlor matched the original layout except for its name. All original library files remained byte-identical. |
| Repeated work | The run includes repeated navigation, a pause and a second Game 1 click. The comparison cache reuses the same mode and bank. |
| Undo unit | Only Import adds a project step here. Search edits share history. TestSheetSearchAndPaintShareHistory checks both orders. |
| Repeated activation | Each click is a separate action. The publication button changes from review to confirmation. Only two named entries were added. |
| Cancellation and focus | Escape cancelled resizing and review. Leaving the search field restored navigation. No pending preview work modified disk. |

## Scenarios

The full paced workspace recordings below include the shared lifecycle for all 19 final controls. See the [milestone evidence](../../../milestones/122-library.md) for the file comparisons.

### S01 — Confirm publication at 1160 × 820

**Steps** Confirm Allocated and Parlor. Import Parlor in a second project, save, edit and discard. Check the private library again. Check the shared import, Save and discard sequence.

![Confirm publication at 1160 pixels](S01.gif)

**Result** Pass. Two new entries survived both discard paths. Parlor matched the original layout except for its name. All original library files remained byte-identical.

### S02 — Confirm publication at 848 × 620

**Steps** Confirm Allocated and Parlor. Import Parlor in a second project, save, edit and discard. Check the private library again. Check the shared import, Save and discard sequence.

![Confirm publication at 848 pixels](S02.gif)

**Result** Pass. Two new entries survived both discard paths. Parlor matched the original layout except for its name. All original library files remained byte-identical.

See the [earlier direction-key attempts](../122-library-arrows/review.md) and the [unallocated fixture](../122-library-review/review.md).

## Code and packages

Static trace from [applyLibraryAction](../../../../internal/smsengine/gui/editor/tiles/tile_set_library.go) through [Library operations](../../../../internal/smsengine/gui/editor/tiles/tile_set_library.go). The overlay measured changes at dispatch boundaries. [ImportLibrarySet](../../../../internal/romkit/tileset/library.go) stages palettes and cells. [Publishing](../../../../internal/romkit/assetlibrary/tile_sets.go) writes separately. Workspace [history](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go) own the local lifecycle.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant L as Library
    W->>T: UpdateAt
    T->>T: applyLibraryAction
    alt Review cancelled or name empty
        T-->>W: No external write
    else Explicit confirmation
        T->>L: PublishTileSetWithPalettes
        L-->>T: Independent snapshot or write error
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
| R01 | Code | Protect publication independence after editing the source pixels. | Tiles | Implemented | [TestFurnitureLibraryRoundTrip](../../../../internal/smsengine/gui/editor/tiles/import_palettes_test.go) and S01–S02 passed. |
| R02 | Workflow | Warn that project Undo cannot remove a publication. | Tiles | Implemented | [Library guide](../../../guides/use-asset-library.md) and S01–S02. |

## File review

**Reviewer notes**

**Feedback log**

No individual reviewer feedback recorded. The user authorized implementation without per-control approval.
