# M121 · All five tiles

[Checklist](../../../milestones/tiles-control-checklist.md#m121) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Stack two nonadjacent variations into one stamp, then arrange two stacks side by side.

## Starting point

- Revision `702bf5e8` · Linux Xvfb, local Generator redesign and temporary scripted Ebitengine input and capture overlay.
- Open a disposable gotiles copy with a private library. Begin with clean history and Grass 1 at seed 42. Create a one-cell sheet and leave it unsaved.

## Control

Generator right inspector, Tile → Piece → All five tiles (all_five). With Terrain active, Ctrl-click a second variation to stack strips. A modal captures input.

## Expected behavior

Stamp the five pieces together and stack multiple strips.

Expect a 5 × 2 stamp, ordered by card number. A second stamp creates a 10 × 2 layout. Branch downward after Undo to save a 5 × 4 sheet. Repeated clicks keep the same seed, selection and draft. A stamp that changes the draft adds one undo step. Repeating the same stamp in place adds none. Only Create transfers the rectangle to the project. Failed Save keeps edits pending. Discard drops only unsaved work.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Compare repeated activation and a pause, draft count, Undo, Redo, branching, denied write, retry, reopen, cancel and confirm replacement and close. Compare saved JSON and room hashes. GIFs use paced desktop frames.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 show the same selected artwork across the round trip. |
| Undo | Pass | One undo removes only the second stack of ten cells. The first sheet remains dirty. |
| Redo | Pass | Redo restores the exact footprint. A replacement stamp clears Redo. |
| Save | Pass | Both sizes retained edits on write failure and reopened both sheets after retry. |
| Discard changes | Pass | Escape retained the draft. Confirming replacement or close preserved saved files. |
| Runtime calls | Pass | Desktop events and TestGeneratorStripsAndGestures exercise the handlers below. |
| Package imports | Pass | Direct edges checked with go list. History callbacks are separate. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The cards each show five pieces. Selecting cards 1 and 3 produces a 5 × 2 stamp. |
| Repeated work | The repeated stamp left ten cells. TestGeneratorStripsAndGestures verifies no duplicate history step and checks reverse selection order. |
| Undo unit | Only a changed stamp creates a step on release. TestSheetSearchAndPaintShareHistory covers interleaved search and paint. |
| Repeated activation | Reselecting All five tiles produced no edit. Ctrl-click stacked the rows. Save retry wrote once. |
| Cancellation and focus | Escape dismisses the modal. TestGeneratorStripsAndGestures checks cancellation during a stroke. |

## Scenarios

### S01 — Preserve work at 1160 × 820

**Steps** Select All five tiles twice. Ctrl-click variation 3 to join variation 1, pause and stamp twice in the same location. Place a second stack immediately to its right. Return through Editor and Generator. Expect two identical 5 × 2 stamps side by side. Undo, redo, undo and stamp below the first pair of rows for a 5 × 4 arrangement. Create again. Deny directory writes, save, restore permissions and retry. Reopen, place another stamp, hide it and cancel folder replacement. Return, confirm replacement, place a stamp in the fresh project, cancel close and then confirm.

![Navigation, draft history, save retry and discard at 1160](S01.gif)

**Result** Pass. Draft counts went from 20 to ten and back to 20. Both room layer hashes stayed fixed. The pending project snapshot held until Create. Save remained dirty on failure and cleared on retry. The saved manifest held the original and two numbered sheets. Tile set 01 measured 1 × 1 and Tile set 02 measured 5 × 4. In the saved artwork the first ten patterns matched the last ten, with distinct first and second rows. Reopening reset history. Both prompts preserved work on Escape. Confirmation left both files byte-identical to their respective saved baselines. The recording ends at the final prompt before process exit.

### S02 — Preserve work at 848 × 620

**Steps** Select All five tiles twice. Ctrl-click variation 3 to join variation 1, pause and stamp twice in the same location. Place a second stack immediately to its right. Return through Editor and Generator. Expect two identical 5 × 2 stamps side by side. Undo, redo, undo and stamp below the first pair of rows for a 5 × 4 arrangement. Create again. Deny directory writes, save, restore permissions and retry. Reopen, place another stamp, hide it and cancel folder replacement. Return, confirm replacement, place a stamp in the fresh project, cancel close and then confirm.

![Navigation, draft history, save retry and discard at 848](S02.gif)

**Result** Pass. Draft counts went from 20 to ten and back to 20. Both room layer hashes stayed fixed. The pending project snapshot held until Create. Save remained dirty on failure and cleared on retry. The saved manifest held the original and two numbered sheets. Tile set 01 measured 1 × 1 and Tile set 02 measured 5 × 4. In the saved artwork the first ten patterns matched the last ten, with distinct first and second rows. Reopening reset history. Both prompts preserved work on Escape. Confirmation left both files byte-identical to their respective saved baselines. The recording ends at the final prompt before process exit.

## Code and packages

The desktop log records inputs, dirty state, history availability and data fingerprints. The piece branch selects the first card. Ctrl-click toggles another card. The stamp builder iterates in dock order. Each row reorders [Pieces](../../../../internal/romkit/assetgen/sheet.go) to Left edge, Wall, Right edge, Ground A and Ground B. Out-of-bounds stamps are rejected before a gesture starts. The static trace follows [generatorMenu](../../../../internal/smsengine/gui/editor/tiles/generation_inspector.go), [draft state](../../../../internal/smsengine/gui/editor/tiles/generation.go), [workspace history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go). [Control tests](../../../../internal/smsengine/gui/editor/tiles/generation_test.go) and [workspace tests](../../../../internal/smsengine/gui/editor/generator_test.go) check the boundaries.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant H as History
    W->>T: UpdateAt and generatorMenu
    participant A as assetgen
    alt Piece changed
        T->>A: Read Pieces from cached variation
        A-->>T: Two grounds, left edge, wall and right edge
        T->>T: Stack selected rows in dock order
    else Cancelled or same piece
        Note over T: Keep selection and batch
    end
    Note over T: No draft mutation until placement
    T->>H: RecordDraft on changed stamp release
    H-->>T: Restore draft on Undo or Redo
    T->>T: Create tile set
    T-->>W: Mark project dirty on success
    alt Save denied
        W->>W: Keep pending sheets
    else Retry
        W->>W: Save and reopen
    end
    W->>W: Confirm before discarding a later draft
```

```mermaid
flowchart LR
    editor --> tiles
    editor --> history
    tiles --> ui
    tiles --> history
    editor --> ui
    tiles --> assetgen
    history --> assetgen
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Assert all ten positions in reverse selection order and skip unchanged history entries. | Tiles | Implemented | [Test coverage](../../../../internal/smsengine/gui/editor/tiles/generation_test.go) · TestGeneratorStripsAndGestures |
| R02 | Workflow | Keep the stacking hint visible and allow an entire stack to undo together. | Workspace | Implemented | S01 and S02 created a 5 × 4 sheet with [stacked strips](../../../../internal/smsengine/gui/editor/tiles/generation_browser.go). |

## File review

**Reviewer notes**

**Feedback log**

No individual approval required. No control-specific feedback recorded.
