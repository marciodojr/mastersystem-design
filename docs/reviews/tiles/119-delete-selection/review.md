# M119 · Delete selection

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Verify no action without selection. Clear to ink 0 in each selection mode and after Ctrl+A. Undo and redo as one draft edit. Check unselected cells sharing a pattern.

## Starting point

Base revision c505f467 with the M119 working tree. Open a clean disposable copy of gotiles in Tiles with no selection. Use a private library on Linux Xvfb. Open Import and select the [17 × 17 Study fixture](../119-up/review.md).

## Control

Artwork import → Delete selection. Mouse targets and keys appear in the steps below.

## Expected behavior

Delete does nothing without a selection. Pixel, tile and full-sheet clears cover 9, 64 and 576 pixels. Redo restores one edit. Only Apply may mutate the project. Until Save, the on-disk manifest and the source must stay unchanged.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 exercise Delete selection and compare the state after dispatch with the rendered result. Compare the output with TestImportSelectionHistory. Check project history separately from the draft and compare both saved results where applicable.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Delete does nothing without a selection. Pixel, tile and full-sheet clears cover 9, 64 and 576 pixels. Redo restores one edit. |
| Undo | Pass | One project Undo restored the initial tile snapshot and clean flag. |
| Redo | Pass | Redo reproduced the accepted snapshot. [Shared lifecycle, S03 and S04](../119-file-row/review.md) covers branching after Undo. |
| Save | Pass | Both launches reopened clean. Parsed manifests agreed across sizes. The shared lifecycle covers a denied write and retry. |
| Discard changes | Pass | The shared Close and Open recordings cover project discard after branching. The [replay checks](../../../milestones/119-artwork-import.md) cover draft cancellation separately. |
| Runtime calls | Pass | Compared the dispatcher result with [TestImportSelectionHistory](../../../../internal/smsengine/gui/editor/import_test.go). |
| Package imports | Pass | Verified direct edges with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Delete does nothing without a selection. Pixel, tile and full-sheet clears cover 9, 64 and 576 pixels. Redo restores one edit. |
| Repeated work | Compared the last rendered state with the input sequence below. No performance timing inferred from paced frames. |
| Undo unit | One project Undo restored the initial tile snapshot and clean flag. TestSheetSearchAndPaintShareHistory covers interleaving outside the draft. |
| Repeated activation | TestImportSelectionHistory and the paired runs check the expected outcome independently of window size. |
| Cancellation and focus | TestImportDiscardConfirmation checks Escape and preserving a correction. TestImportReplaceDraft checks replacement cancellation. |

## Scenarios

The [M119 method](../../../milestones/119-artwork-import.md) used a temporary Go overlay to feed the workspace dispatcher and capture the rendered Ebitengine frames. Each GIF is paced. Input pauses, project history shortcuts and inspector scrolling can occur between frames. Snapshot numbers are CRC32 checks of serialized Tiles state. The checks compare both source files and the saved project. Mouse coordinates refer to the grid unless marked source or scene.

### S01 — Delete selection at 1160 × 820

**Steps** Study → hover Select pixels → Original size → Select pixels → Delete → press pixel 1,1 → release pixel 3,3 → Delete → undo → Select tiles → pixel 1,1 → release and inspect → Delete → undo → Ctrl+A → Delete → undo → redo → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Delete selection at 1160 × 820](S01.gif)

**Result** Pass. Delete does nothing without a selection. Pixel, tile and full-sheet clears cover 9, 64 and 576 pixels. Redo restores one edit. The tile snapshot changed from 2532900925 to 3364821806 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. sel 9, edit 576, past 1

### S02 — Delete selection at 848 × 620

**Steps** Study → hover Select pixels → Original size → Select pixels → Delete → press pixel 1,1 → release pixel 3,3 → Delete → undo → Select tiles → pixel 1,1 → release and inspect → Delete → undo → Ctrl+A → Delete → undo → redo → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Delete selection at 848 × 620](S02.gif)

**Result** Pass. Delete does nothing without a selection. Pixel, tile and full-sheet clears cover 9, 64 and 576 pixels. Redo restores one edit. The tile snapshot changed from 2532900925 to 3364821806 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. sel 9, edit 576, past 1

**Control trace**

Delete with no selection produced zero edits. The same key then cleared 9 pixels, 64 pixels and 576 pixels for the three masks. Undo and Redo treated the full sheet as one operation.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes the action to [import input](../../../../internal/smsengine/gui/editor/import_input.go). Follow [fillCells](../../../../internal/smsengine/gui/editor/import_draft.go#L88) and [Apply boundary](../../../../internal/smsengine/gui/editor/import.go). The sequence follows source. The recordings and state checks verify its visible effects.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant A as Artwork draft
    participant P as Project
    W->>A: Delete selection
    A-->>W: Update sel edit past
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
| R01 | Code | Keep the empty-selection guard and the single draft checkpoint per clear. | gui/editor | Implemented | [fillCells](../../../../internal/smsengine/gui/editor/import_draft.go#L88) · [TestImportSelectionHistory](../../../../internal/smsengine/gui/editor/import_test.go) |
| R02 | Workflow | Retain the mask after clearing so the user can inspect or undo the exact region. | gui/editor | Implemented | [Wide](S01.gif) and [compact](S02.gif) verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Checked under standing authorization. No individual reviewer verdict assumed.
