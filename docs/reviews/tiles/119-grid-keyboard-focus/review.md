# M119 · Grid keyboard focus

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Tab to the Indexed grid, move with arrows and activate a pixel tool with Space. Check edge limits and Original.

## Starting point

Base revision c505f467 with the M119 working tree. Open a clean disposable copy of gotiles in Tiles with no selection. Use a private library on Linux Xvfb. Open Import and select the [17 × 17 Study fixture](../119-up/review.md).

## Control

Artwork import → Grid keyboard focus. Mouse targets and keys appear in the steps below.

## Expected behavior

Activate Indexed before tabbing to the grid. Left stops at zero, Right moves one pixel and Space edits there. Only Apply may mutate the project. Until Save, the on-disk manifest and the source must stay unchanged.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 exercise Grid keyboard focus and compare the state after dispatch with the rendered result. Compare the output with TestImportKeyboardCanvas. Check project history separately from the draft and compare both saved results where applicable.

S03 and S04 explicitly activate Indexed. The first two runs stayed in Original because Tab alone only moved focus.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Activate Indexed before tabbing to the grid. Left stops at zero, Right moves one pixel and Space edits there. |
| Undo | Pass | One project Undo restored the initial tile snapshot and clean flag. |
| Redo | Pass | Redo reproduced the accepted snapshot. [Shared lifecycle, S03 and S04](../119-file-row/review.md) covers branching after Undo. |
| Save | Pass | Both launches reopened clean. Parsed manifests agreed across sizes. The shared lifecycle covers a denied write and retry. |
| Discard changes | Pass | The shared Close and Open recordings cover project discard after branching. The [replay checks](../../../milestones/119-artwork-import.md) cover draft cancellation separately. |
| Runtime calls | Pass | Compared the dispatcher result with [TestImportKeyboardCanvas](../../../../internal/smsengine/gui/editor/import_test.go). |
| Package imports | Pass | Verified direct edges with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Activate Indexed before tabbing to the grid. Left stops at zero, Right moves one pixel and Space edits there. |
| Repeated work | Compared the last rendered state with the input sequence below. No performance timing inferred from paced frames. |
| Undo unit | One project Undo restored the initial tile snapshot and clean flag. TestSheetSearchAndPaintShareHistory covers interleaving outside the draft. |
| Repeated activation | TestImportKeyboardCanvas and the paired runs check the expected outcome independently of window size. |
| Cancellation and focus | TestImportDiscardConfirmation checks Escape and preserving a correction. TestImportReplaceDraft checks replacement cancellation. |

## Scenarios

The [M119 method](../../../milestones/119-artwork-import.md) used a temporary Go overlay to feed the workspace dispatcher and capture the rendered Ebitengine frames. Each GIF is paced. Input pauses, project history shortcuts and inspector scrolling can occur between frames. Snapshot numbers are CRC32 checks of serialized Tiles state. The checks compare both source files and the saved project. Mouse coordinates refer to the grid unless marked source or scene.

### S01 — Grid keyboard focus at 1160 × 820

**Steps** Study → hover grid → Original size → Original → Tab → Tab → ArrowLeft → ArrowRight → Space → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Grid keyboard focus at 1160 × 820](S01.gif)

**Result** Partial. Tab focused Indexed but did not select it. While Original was active the next Tab correctly skipped the read-only canvas and reached Preview. Space did not paint.
 focus preview, pixel (0,0), edit 0

### S02 — Grid keyboard focus at 848 × 620

**Steps** Study → hover grid → Original size → Original → Tab → Tab → ArrowLeft → ArrowRight → Space → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Grid keyboard focus at 848 × 620](S02.gif)

**Result** Partial. Tab focused Indexed but did not select it. While Original was active the next Tab correctly skipped the read-only canvas and reached Preview. Space did not paint.
 focus preview, pixel (0,0), edit 0

### S03 — Grid keyboard focus at 1160 × 820

**Steps** Study → hover grid → Original size → Original → Tab → Space → Tab → ArrowLeft → ArrowRight → Space → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Grid keyboard focus at 1160 × 820](S03.gif)

**Result** Pass. Activate Indexed before tabbing to the grid. Left stops at zero, Right moves one pixel and Space edits there. The tile snapshot changed from 2532900925 to 3093016605 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. focus grid, pixel (1,0), edit 1

### S04 — Grid keyboard focus at 848 × 620

**Steps** Study → hover grid → Original size → Original → Tab → Space → Tab → ArrowLeft → ArrowRight → Space → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Grid keyboard focus at 848 × 620](S04.gif)

**Result** Pass. Activate Indexed before tabbing to the grid. Left stops at zero, Right moves one pixel and Space edits there. The tile snapshot changed from 2532900925 to 3093016605 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. focus grid, pixel (1,0), edit 1

**Control trace**

From Original, Tab focuses Indexed. Space activates it and the next Tab enters the grid. Moving left at the origin clamped to zero. Moving right and pressing Space edited pixel 1,0. TestImportTabNavigation checks both the read-only skip and keyboard activation. See the [keyboard procedure](../../../user-manual.md#import-artwork-into-tiles).

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes the action to [import input](../../../../internal/smsengine/gui/editor/import_input.go). Follow [moveCursor](../../../../internal/smsengine/gui/editor/import_focus.go#L123) and [Apply boundary](../../../../internal/smsengine/gui/editor/import.go). The sequence follows source. The recordings and state checks verify its visible effects.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant A as Artwork draft
    participant P as Project
    W->>A: Grid keyboard focus
    A-->>W: Update focus pixel edit
    alt Cancel or invalid preview
        W-->>W: Preserve project
    else Apply accepted draft
        W->>P: ReviewArtwork and check inputs
        P-->>W: Validated plan
        W->>W: Record one project edit
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> I[frontend/interaction]
    W --> P[editor/project]
    W --> T[editor/tiles]
    P --> A[romkit/artwork]
    P --> S[romkit/tileset]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep keyboard addressing in grid coordinates and scroll the complete cursor into view. | gui/editor | Implemented | [moveCursor](../../../../internal/smsengine/gui/editor/import_focus.go#L123) · [TestImportKeyboardCanvas](../../../../internal/smsengine/gui/editor/import_test.go) |
| R02 | Workflow | Allow Space to apply the chosen tool without leaving the canvas. | gui/editor | Implemented | [Wide](S03.gif) and [compact](S04.gif) verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Checked under standing authorization. No individual reviewer verdict assumed.
