# M119 · Redo draft edit

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Restore the fill with Ctrl+Y, then undo and branch to invalidate Redo.

## Starting point

Base revision c505f467 with the M119 working tree. Open a clean disposable copy of gotiles in Tiles with no selection. Use a private library on Linux Xvfb. Open Import and select the [17 × 17 Study fixture](../119-up/review.md).

## Control

Artwork import → Redo draft edit. Mouse targets and keys appear in the steps below.

## Expected behavior

Ctrl+Y restores 64 corrections. A pencil edit after Undo leaves no draft Redo. Only Apply may mutate the project. Until Save, the on-disk manifest and the source must stay unchanged.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 exercise Redo draft edit and compare the state after dispatch with the rendered result. Compare the output with TestImportSelectionHistory. Check project history separately from the draft and compare both saved results where applicable.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Ctrl+Y restores 64 corrections. A pencil edit after Undo leaves no draft Redo. |
| Undo | Pass | One project Undo restored the initial tile snapshot and clean flag. |
| Redo | Pass | Redo reproduced the accepted snapshot. [Shared lifecycle, S03 and S04](../119-file-row/review.md) covers branching after Undo. |
| Save | Pass | Both launches reopened clean. Parsed manifests agreed across sizes. The shared lifecycle covers a denied write and retry. |
| Discard changes | Pass | The shared Close and Open recordings cover project discard after branching. The [replay checks](../../../milestones/119-artwork-import.md) cover draft cancellation separately. |
| Runtime calls | Pass | Compared the dispatcher result with [TestImportSelectionHistory](../../../../internal/smsengine/gui/editor/import_test.go). |
| Package imports | Pass | Verified direct edges with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Ctrl+Y restores 64 corrections. A pencil edit after Undo leaves no draft Redo. |
| Repeated work | Compared the last rendered state with the input sequence below. No performance timing inferred from paced frames. |
| Undo unit | One project Undo restored the initial tile snapshot and clean flag. TestSheetSearchAndPaintShareHistory covers interleaving outside the draft. |
| Repeated activation | TestImportSelectionHistory and the paired runs check the expected outcome independently of window size. |
| Cancellation and focus | TestImportDiscardConfirmation checks Escape and preserving a correction. TestImportReplaceDraft checks replacement cancellation. |

## Scenarios

The [M119 method](../../../milestones/119-artwork-import.md) used a temporary Go overlay to feed the workspace dispatcher and capture the rendered Ebitengine frames. Each GIF is paced. Input pauses, project history shortcuts and inspector scrolling can occur between frames. Snapshot numbers are CRC32 checks of serialized Tiles state. The checks compare both source files and the saved project. Mouse coordinates refer to the grid unless marked source or scene.

### S01 — Redo draft edit at 1160 × 820

**Steps** Study → hover redo → Original size → Select tiles → pixel 1,1 → release and inspect → Fill → undo → Ctrl+Y → undo → pencil → pixel 2,2 → redo → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Redo draft edit at 1160 × 820](S01.gif)

**Result** Pass. Ctrl+Y restores 64 corrections. A pencil edit after Undo leaves no draft Redo. The tile snapshot changed from 2532900925 to 1548878766 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. past 1, future 0, edit 1

### S02 — Redo draft edit at 848 × 620

**Steps** Study → hover redo → Original size → Select tiles → pixel 1,1 → release and inspect → Fill → undo → Ctrl+Y → undo → pencil → pixel 2,2 → redo → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Redo draft edit at 848 × 620](S02.gif)

**Result** Pass. Ctrl+Y restores 64 corrections. A pencil edit after Undo leaves no draft Redo. The tile snapshot changed from 2532900925 to 1548878766 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. past 1, future 0, edit 1

**Control trace**

Ctrl+Y restored 64 corrections. Undo followed by a Pencil correction discarded the old future. Clicking Redo then preserved that single correction.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes the action to [import input](../../../../internal/smsengine/gui/editor/import_input.go). Follow [restoreDraft](../../../../internal/smsengine/gui/editor/import_draft.go#L35) and [Apply boundary](../../../../internal/smsengine/gui/editor/import.go). The sequence follows source. The recordings and state checks verify its visible effects.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant A as Artwork draft
    participant P as Project
    W->>A: Redo draft edit
    A-->>W: Update past future edit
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
| R01 | Code | Use the same history object for toolbar and keyboard operations. Clear the future on a new edit. | gui/editor | Implemented | [restoreDraft](../../../../internal/smsengine/gui/editor/import_draft.go#L35) · [TestImportSelectionHistory](../../../../internal/smsengine/gui/editor/import_test.go) |
| R02 | Workflow | Expose Redo only while a draft future exists. | gui/editor | Implemented | [Wide](S01.gif) and [compact](S02.gif) verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Checked under standing authorization. No individual reviewer verdict assumed.
