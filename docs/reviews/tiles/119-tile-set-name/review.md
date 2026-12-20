# M119 · Tile Set name

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Rename the result and try a rejected name.

## Starting point

Base revision c505f467 with the M119 working tree. Open a clean disposable copy of gotiles in Tiles with no selection. Use a private library on Linux Xvfb. Open Import and select the [17 × 17 Study fixture](../119-up/review.md).

## Control

Artwork import → Tile Set name. Mouse targets and keys appear in the steps below.

## Expected behavior

The existing set name conflicts. A distinct name enables Apply and saves as StudyCopy. Only Apply may mutate the project. Until Save, the on-disk manifest and the source must stay unchanged.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 exercise Tile Set name and compare the state after dispatch with the rendered result. Compare the output with TestImportFilenameAsEditableName. Check project history separately from the draft and compare both saved results where applicable.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The existing set name conflicts. A distinct name enables Apply and saves as StudyCopy. |
| Undo | Pass | One project Undo restored the initial tile snapshot and clean flag. |
| Redo | Pass | Redo reproduced the accepted snapshot. [Shared lifecycle, S03 and S04](../119-file-row/review.md) covers branching after Undo. |
| Save | Pass | Both launches reopened clean. Parsed manifests agreed across sizes. The shared lifecycle covers a denied write and retry. |
| Discard changes | Pass | The shared Close and Open recordings cover project discard after branching. The [replay checks](../../../milestones/119-artwork-import.md) cover draft cancellation separately. |
| Runtime calls | Pass | Compared the dispatcher result with [TestImportFilenameAsEditableName](../../../../internal/smsengine/gui/editor/import_test.go). |
| Package imports | Pass | Verified direct edges with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The existing set name conflicts. A distinct name enables Apply and saves as StudyCopy. |
| Repeated work | Compared the last rendered state with the input sequence below. No performance timing inferred from paced frames. |
| Undo unit | One project Undo restored the initial tile snapshot and clean flag. TestSheetSearchAndPaintShareHistory covers interleaving outside the draft. |
| Repeated activation | TestImportFilenameAsEditableName and the paired runs check the expected outcome independently of window size. |
| Cancellation and focus | TestImportDiscardConfirmation checks Escape and preserving a correction. TestImportReplaceDraft checks replacement cancellation. |

## Scenarios

The [M119 method](../../../milestones/119-artwork-import.md) used a temporary Go overlay to feed the workspace dispatcher and capture the rendered Ebitengine frames. Each GIF is paced. Input pauses, project history shortcuts and inspector scrolling can occur between frames. Snapshot numbers are CRC32 checks of serialized Tiles state. The checks compare both source files and the saved project. Mouse coordinates refer to the grid unless marked source or scene.

### S01 — Tile Set name at 1160 × 820

**Steps** Study → hover name → name → Ctrl+A → type Default_Tile_Set → Enter → name → Ctrl+A → type StudyCopy → Enter → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Tile Set name at 1160 × 820](S01.gif)

**Result** Pass. The existing set name conflicts. A distinct name enables Apply and saves as StudyCopy. The tile snapshot changed from 2532900925 to 2909059880 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. name StudyCopy, sid 2

### S02 — Tile Set name at 848 × 620

**Steps** Study → hover name → name → Ctrl+A → type Default_Tile_Set → Enter → name → Ctrl+A → type StudyCopy → Enter → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Tile Set name at 848 × 620](S02.gif)

**Result** Pass. The existing set name conflicts. A distinct name enables Apply and saves as StudyCopy. The tile snapshot changed from 2532900925 to 2909059880 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. name StudyCopy, sid 2

**Control trace**

Default Tile Set names existing artwork. The conflict blocks Apply while leaving the name editable. StudyCopy produces a valid independent set. The saved name must follow the last accepted preview.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes the action to [import input](../../../../internal/smsengine/gui/editor/import_input.go). Follow [previewImport](../../../../internal/smsengine/gui/editor/import.go#L164) and [Apply boundary](../../../../internal/smsengine/gui/editor/import.go). The sequence follows source. The recordings and state checks verify its visible effects.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant A as Artwork draft
    participant P as Project
    W->>A: Tile Set name
    A-->>W: Update name sid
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
| R01 | Code | Continue checking identity in the planner, including collisions with differing artwork. | gui/editor | Implemented | [previewImport](../../../../internal/smsengine/gui/editor/import.go#L164) · [TestImportFilenameAsEditableName](../../../../internal/smsengine/gui/editor/import_test.go) |
| R02 | Workflow | Allow correction in place and keep the attempted name visible. | gui/editor | Implemented | [Wide](S01.gif) and [compact](S02.gif) verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Checked under standing authorization. No individual reviewer verdict assumed.
