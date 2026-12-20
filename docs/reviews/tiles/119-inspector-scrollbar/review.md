# M119 · Inspector scrollbar

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Reach the bottom destination controls at compact width.

## Starting point

Base revision c505f467 with the M119 working tree. Open a clean disposable copy of gotiles in Tiles with no selection. Use a private library on Linux Xvfb. Open Import and select the [17 × 17 Study fixture](../119-up/review.md).

## Control

Artwork import → Inspector scrollbar. Mouse targets and keys appear in the steps below.

## Expected behavior

Scrolling reaches the destination below the expanded summary. After testing Base, Set only restores a valid preview and upward scrolling returns to the top. Only Apply may mutate the project. Until Save, the on-disk manifest and the source must stay unchanged.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 exercise Inspector scrollbar and compare the state after dispatch with the rendered result. Compare the output with TestImportToolbarAndSectionGeometry. Check project history separately from the draft and compare both saved results where applicable.

S03 and S04 use forty wheel units to cover the full travel at both sizes. The compact inspector has a longer scroll range.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Scrolling reaches the destination below the expanded summary. After testing Base, Set only restores a valid preview and upward scrolling returns to the top. |
| Undo | Pass | One project Undo restored the initial tile snapshot and clean flag. |
| Redo | Pass | Redo reproduced the accepted snapshot. [Shared lifecycle, S03 and S04](../119-file-row/review.md) covers branching after Undo. |
| Save | Pass | Both launches reopened clean. Parsed manifests agreed across sizes. The shared lifecycle covers a denied write and retry. |
| Discard changes | Pass | The shared Close and Open recordings cover project discard after branching. The [replay checks](../../../milestones/119-artwork-import.md) cover draft cancellation separately. |
| Runtime calls | Pass | Compared the dispatcher result with [TestImportToolbarAndSectionGeometry](../../../../internal/smsengine/gui/editor/import_tools_test.go). |
| Package imports | Pass | Verified direct edges with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Scrolling reaches the destination below the expanded summary. After testing Base, Set only restores a valid preview and upward scrolling returns to the top. |
| Repeated work | Compared the last rendered state with the input sequence below. No performance timing inferred from paced frames. |
| Undo unit | One project Undo restored the initial tile snapshot and clean flag. TestSheetSearchAndPaintShareHistory covers interleaving outside the draft. |
| Repeated activation | TestImportToolbarAndSectionGeometry and the paired runs check the expected outcome independently of window size. |
| Cancellation and focus | TestImportDiscardConfirmation checks Escape and preserving a correction. TestImportReplaceDraft checks replacement cancellation. |

## Scenarios

The [M119 method](../../../milestones/119-artwork-import.md) used a temporary Go overlay to feed the workspace dispatcher and capture the rendered Ebitengine frames. Each GIF is paced. Input pauses, project history shortcuts and inspector scrolling can occur between frames. Snapshot numbers are CRC32 checks of serialized Tiles state. The checks compare both source files and the saved project. Mouse coordinates refer to the grid unless marked source or scene.

### S01 — Inspector scrollbar at 1160 × 820

**Steps** Study → hover panel → Import info → press scrollbar thumb → drag to bottom of track → release bottom of track → Base → Set only → wheel up over panel → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Inspector scrollbar at 1160 × 820](S01.gif)

**Result** Pass. Scrolling reaches the destination below the expanded summary. After testing Base, Set only restores a valid preview and upward scrolling returns to the top. The tile snapshot changed from 2532900925 to 788391726 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. scroll 0, layer

### S02 — Inspector scrollbar at 848 × 620

**Steps** Study → hover panel → Import info → press scrollbar thumb → drag to bottom of track → release bottom of track → Base → Set only → wheel up over panel → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Inspector scrollbar at 848 × 620](S02.gif)

**Result** Partial. The thumb reached all destination controls. Thirty wheel units moved up 720 pixels from 822 and left 102 pixels above the viewport. The wide panel needed only 596 pixels. Repeat with enough movement for the compact panel.
 scroll 102, layer

### S03 — Inspector scrollbar at 1160 × 820

**Steps** Study → hover panel → Import info → press scrollbar thumb → drag to bottom of track → release bottom of track → Base → Set only → wheel up over panel → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Inspector scrollbar at 1160 × 820](S03.gif)

**Result** Pass. Scrolling reaches the destination below the expanded summary. After testing Base, Set only restores a valid preview and upward scrolling returns to the top. The tile snapshot changed from 2532900925 to 788391726 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. scroll 0, layer

### S04 — Inspector scrollbar at 848 × 620

**Steps** Study → hover panel → Import info → press scrollbar thumb → drag to bottom of track → release bottom of track → Base → Set only → wheel up over panel → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Inspector scrollbar at 848 × 620](S04.gif)

**Result** Pass. Scrolling reaches the destination below the expanded summary. After testing Base, Set only restores a valid preview and upward scrolling returns to the top. The tile snapshot changed from 2532900925 to 788391726 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. scroll 0, layer

**Control trace**

Dragging the thumb to the bottom exposed the destination controls. Base reported the missing map. Set only recovered the preview. Scrolling to the top returned to the expanded summary.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes the action to [import input](../../../../internal/smsengine/gui/editor/import_input.go). Follow [layout](../../../../internal/smsengine/gui/editor/import_layout.go#L44) and [Apply boundary](../../../../internal/smsengine/gui/editor/import.go). The sequence follows source. The recordings and state checks verify its visible effects.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant A as Artwork draft
    participant P as Project
    W->>A: Inspector scrollbar
    A-->>W: Update scroll layer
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
| R01 | Code | Keep content extent tied to the actual expanded sections and reserve space for the footer. | gui/editor | Implemented | [layout](../../../../internal/smsengine/gui/editor/import_layout.go#L44) · [TestImportToolbarAndSectionGeometry](../../../../internal/smsengine/gui/editor/import_tools_test.go) |
| R02 | Workflow | Keep Apply reachable while scrolling a long inspector. | gui/editor | Implemented | [Wide](S03.gif) and [compact](S04.gif) verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Checked under standing authorization. No individual reviewer verdict assumed.
