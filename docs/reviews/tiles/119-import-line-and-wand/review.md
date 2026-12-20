# M119 · Import line and wand

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Test both units for Import Line. Verify Wand always selects pixels in both workspaces. Check Ctrl toggling and selection reuse after draft Undo.

## Starting point

Base revision c505f467 with the M119 working tree. Open a clean disposable copy of gotiles in Tiles with no selection. Use a private library on Linux Xvfb. Open Import and select the [17 × 17 Study fixture](../119-up/review.md).

## Control

Artwork import → Import line and wand. Mouse targets and keys appear in the steps below.

## Expected behavior

Line yields nine pixels or two tiles. Wand switches to matching pixels and draft Undo retains the mask. Only Apply may mutate the project. Until Save, the on-disk manifest and the source must stay unchanged.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 exercise Import line and wand and compare the state after dispatch with the rendered result. Compare the output with TestImportSelectionShapes. Check project history separately from the draft and compare both saved results where applicable.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Line yields nine pixels or two tiles. Wand switches to matching pixels and draft Undo retains the mask. |
| Undo | Pass | One project Undo restored the initial tile snapshot and clean flag. |
| Redo | Pass | Redo reproduced the accepted snapshot. [Shared lifecycle, S03 and S04](../119-file-row/review.md) covers branching after Undo. |
| Save | Pass | Both launches reopened clean. Parsed manifests agreed across sizes. The shared lifecycle covers a denied write and retry. |
| Discard changes | Pass | The shared Close and Open recordings cover project discard after branching. The [replay checks](../../../milestones/119-artwork-import.md) cover draft cancellation separately. |
| Runtime calls | Pass | Compared the dispatcher result with [TestImportSelectionShapes](../../../../internal/smsengine/gui/editor/import_test.go). |
| Package imports | Pass | Verified direct edges with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Line yields nine pixels or two tiles. Wand switches to matching pixels and draft Undo retains the mask. |
| Repeated work | Compared the last rendered state with the input sequence below. No performance timing inferred from paced frames. |
| Undo unit | One project Undo restored the initial tile snapshot and clean flag. TestSheetSearchAndPaintShareHistory covers interleaving outside the draft. |
| Repeated activation | TestImportSelectionShapes and the paired runs check the expected outcome independently of window size. |
| Cancellation and focus | TestImportDiscardConfirmation checks Escape and preserving a correction. TestImportReplaceDraft checks replacement cancellation. |

## Scenarios

The [M119 method](../../../milestones/119-artwork-import.md) used a temporary Go overlay to feed the workspace dispatcher and capture the rendered Ebitengine frames. Each GIF is paced. Input pauses, project history shortcuts and inspector scrolling can occur between frames. Snapshot numbers are CRC32 checks of serialized Tiles state. The checks compare both source files and the saved project. Mouse coordinates refer to the grid unless marked source or scene.

### S01 — Import line and wand at 1160 × 820

**Steps** Study → hover wand → Original size → Select pixels → line → press pixel 1,1 → release pixel 9,9 → Select tiles → line → press pixel 1,1 → release pixel 9,9 → wand → pixel 1,1 → release and inspect → Fill → undo → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Import line and wand at 1160 × 820](S01.gif)

**Result** Pass. Line yields nine pixels or two tiles. Wand switches to matching pixels and draft Undo retains the mask. The tile snapshot changed from 2532900925 to 1548878766 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. tool wand, sel 1, edit 0

### S02 — Import line and wand at 848 × 620

**Steps** Study → hover wand → Original size → Select pixels → line → press pixel 1,1 → release pixel 9,9 → Select tiles → line → press pixel 1,1 → release pixel 9,9 → wand → pixel 1,1 → release and inspect → Fill → undo → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Import line and wand at 848 × 620](S02.gif)

**Result** Pass. Line yields nine pixels or two tiles. Wand switches to matching pixels and draft Undo retains the mask. The tile snapshot changed from 2532900925 to 1548878766 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. tool wand, sel 1, edit 0

**Control trace**

The same diagonal yielded nine pixel positions and two tile positions. Wand selected the connected ink in pixel units even after tile Line. Draft Undo restored the pixels while preserving the selected shape. TestWandAfterTileSelection exercises the Editor counterpart. TestImportCancelTileToggleDrag checks Ctrl toggling and retry.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes the action to [import input](../../../../internal/smsengine/gui/editor/import_input.go). Follow [selectionStep](../../../../internal/smsengine/gui/editor/import_draft.go#L45) and [Apply boundary](../../../../internal/smsengine/gui/editor/import.go). The sequence follows source. The recordings and state checks verify its visible effects.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant A as Artwork draft
    participant P as Project
    W->>A: Import line and wand
    A-->>W: Update tool sel edit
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
| R01 | Code | Keep the Line unit independent from the Wand flood selection. TestImportSelectionShapes verifies switching back. | gui/editor | Implemented | [selectionStep](../../../../internal/smsengine/gui/editor/import_draft.go#L45) · [TestImportSelectionShapes](../../../../internal/smsengine/gui/editor/import_test.go) |
| R02 | Workflow | Preserve the selected region across draft Undo so another ink can be tried. | gui/editor | Implemented | [Wide](S01.gif) and [compact](S02.gif) verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Checked under standing authorization. No individual reviewer verdict assumed.
