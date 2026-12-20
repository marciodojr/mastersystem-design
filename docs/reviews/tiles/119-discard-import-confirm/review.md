# M119 · Discard import · Confirm

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Drop only the draft and retain unsaved project work. Reopen and compare the saved sheet.

## Starting point

Base revision c505f467 with the M119 working tree. Open a clean disposable copy of gotiles in Tiles with no selection. Use a private library on Linux Xvfb. Open Import and select the [17 × 17 Study fixture](../119-up/review.md). Trial is a second filename for the same image.

## Control

Artwork import → Discard import · Confirm. Mouse targets and keys appear in the steps below.

## Expected behavior

Discarding Trial leaves the unsaved Study import. Undo removes Study and Redo restores it. Reopening without Save returns to disk state. Only Apply may mutate the project. Until Save, the on-disk manifest and the source must stay unchanged.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 exercise Discard import · Confirm and compare the state after dispatch with the rendered result. Compare the output with TestCloseWithProjectAndImport. Check project history separately from the draft and compare both saved results where applicable.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Discarding Trial leaves the unsaved Study import. Undo removes Study and Redo restores it. Reopening without Save returns to disk state. |
| Undo | Pass | Cancellation added no project edit. |
| Redo | Pass | Discarded draft edits did not become project history. [Shared lifecycle, S03 and S04](../119-file-row/review.md) covers branching after Undo. |
| Save | Pass | The reopened manifest remained byte-identical. The shared lifecycle covers a denied write and retry. |
| Discard changes | Pass | The shared Close and Open recordings cover project discard after branching. The [replay checks](../../../milestones/119-artwork-import.md) cover draft cancellation separately. |
| Runtime calls | Pass | Compared the dispatcher result with [TestCloseWithProjectAndImport](../../../../internal/smsengine/gui/editor/import_discard_test.go). |
| Package imports | Pass | Verified direct edges with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Discarding Trial leaves the unsaved Study import. Undo removes Study and Redo restores it. Reopening without Save returns to disk state. |
| Repeated work | Compared the last rendered state with the input sequence below. No performance timing inferred from paced frames. |
| Undo unit | Cancellation added no project edit. TestSheetSearchAndPaintShareHistory covers interleaving outside the draft. |
| Repeated activation | TestCloseWithProjectAndImport and the paired runs check the expected outcome independently of window size. |
| Cancellation and focus | TestImportDiscardConfirmation checks Escape and preserving a correction. TestImportReplaceDraft checks replacement cancellation. |

## Scenarios

The [M119 method](../../../milestones/119-artwork-import.md) used a temporary Go overlay to feed the workspace dispatcher and capture the rendered Ebitengine frames. Each GIF is paced. Input pauses, project history shortcuts and inspector scrolling can occur between frames. Snapshot numbers are CRC32 checks of serialized Tiles state. The checks compare both source files and the saved project. Mouse coordinates refer to the grid unless marked source or scene.

### S01 — Discard import · Confirm at 1160 × 820

**Steps** Study → hover cancel → Original size → apply → Import → Trial.png → pixel 1,1 → cancel → Confirm discard → Ctrl+Z → Ctrl+Y → reopen.

![Discard import · Confirm at 1160 × 820](S01.gif)

**Result** Pass. Discarding Trial leaves the unsaved Study import. Undo removes Study and Redo restores it. Reopening without Save returns to disk state. Reopening matched the saved project. dirty True, undo True

### S02 — Discard import · Confirm at 848 × 620

**Steps** Study → hover cancel → Original size → apply → Import → Trial.png → pixel 1,1 → cancel → Confirm discard → Ctrl+Z → Ctrl+Y → reopen.

![Discard import · Confirm at 848 × 620](S02.gif)

**Result** Pass. Discarding Trial leaves the unsaved Study import. Undo removes Study and Redo restores it. Reopening without Save returns to disk state. Reopening matched the saved project. dirty True, undo True

**Control trace**

Study was applied but unsaved before opening Trial. Discarding the corrected Trial draft preserved the unsaved Study edit and its project Undo and Redo. The saved project remained at the original state.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes the action to [import input](../../../../internal/smsengine/gui/editor/import_input.go). Follow [UpdateDialog](../../../../internal/smsengine/gui/editor/shell/dialog.go#L44) and [Apply boundary](../../../../internal/smsengine/gui/editor/import.go). The sequence follows source. The recordings and state checks verify its visible effects.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant A as Artwork draft
    participant P as Project
    W->>A: Discard import · Confirm
    A-->>W: Update dirty undo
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
| R01 | Code | Dispose only the current import object on confirmation. Keep project checkpoints intact. | gui/editor | Implemented | [UpdateDialog](../../../../internal/smsengine/gui/editor/shell/dialog.go#L44) · [TestCloseWithProjectAndImport](../../../../internal/smsengine/gui/editor/import_discard_test.go) |
| R02 | Workflow | Keep the warning specific to the import so users can distinguish this action from discarding project edits. | gui/editor | Implemented | [Wide](S01.gif) and [compact](S02.gif) verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Checked under standing authorization. No individual reviewer verdict assumed.
