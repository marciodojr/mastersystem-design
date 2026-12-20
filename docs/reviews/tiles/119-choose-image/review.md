# M119 · Choose image

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Confirm draft replacement and inspect the new preview.

## Starting point

Base revision c505f467 with the M119 working tree. Open a clean disposable copy of gotiles in Tiles with no selection. Use a private library on Linux Xvfb. Open Import and select the [17 × 17 Study fixture](../119-up/review.md). Trial is a second filename for the same image.

## Control

Artwork import → Choose image. Mouse targets and keys appear in the steps below.

## Expected behavior

The old correction stays until confirmation. Trial opens without Study edits or history. Only Apply may mutate the project. Until Save, the on-disk manifest and the source must stay unchanged.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 exercise Choose image and compare the state after dispatch with the rendered result. Compare the output with TestImportReplaceDraft. Check project history separately from the draft and compare both saved results where applicable.

S03 and S04 repeat replacement through Apply, project Undo, Redo, Save and a second launch. During setup the native dialog prevented scripted selection. The recorded runs use the built-in picker.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The old correction stays until confirmation. Trial opens without Study edits or history. |
| Undo | Pass | One project Undo restored the initial tile snapshot and clean flag. |
| Redo | Pass | Redo reproduced the accepted snapshot. [Shared lifecycle, S03 and S04](../119-file-row/review.md) covers branching after Undo. |
| Save | Pass | Both launches reopened clean. Parsed manifests agreed across sizes. The shared lifecycle covers a denied write and retry. |
| Discard changes | Pass | The shared Close and Open recordings cover project discard after branching. The [replay checks](../../../milestones/119-artwork-import.md) cover draft cancellation separately. |
| Runtime calls | Pass | Compared the dispatcher result with [TestImportReplaceDraft](../../../../internal/smsengine/gui/editor/import_test.go). |
| Package imports | Pass | Verified direct edges with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The old correction stays until confirmation. Trial opens without Study edits or history. |
| Repeated work | Compared the last rendered state with the input sequence below. No performance timing inferred from paced frames. |
| Undo unit | One project Undo restored the initial tile snapshot and clean flag. TestSheetSearchAndPaintShareHistory covers interleaving outside the draft. |
| Repeated activation | TestImportReplaceDraft and the paired runs check the expected outcome independently of window size. |
| Cancellation and focus | TestImportDiscardConfirmation checks Escape and preserving a correction. TestImportReplaceDraft checks replacement cancellation. |

## Scenarios

The [M119 method](../../../milestones/119-artwork-import.md) used a temporary Go overlay to feed the workspace dispatcher and capture the rendered Ebitengine frames. Each GIF is paced. Input pauses, project history shortcuts and inspector scrolling can occur between frames. Snapshot numbers are CRC32 checks of serialized Tiles state. The checks compare both source files and the saved project. Mouse coordinates refer to the grid unless marked source or scene.

### S01 — Choose image at 1160 × 820

**Steps** Study → hover Import → pixel 1,1 → Import → Choose image → Trial.png.

![Choose image at 1160 × 820](S01.gif)

**Result** Pass. The old correction stays until confirmation. Trial opens without Study edits or history. replace False

### S02 — Choose image at 848 × 620

**Steps** Study → hover Import → pixel 1,1 → Import → Choose image → Trial.png.

![Choose image at 848 × 620](S02.gif)

**Result** Pass. The old correction stays until confirmation. Trial opens without Study edits or history. replace False

### S03 — Choose image at 1160 × 820

**Steps** Study → hover Import → pixel 1,1 → Import → Choose image → Trial.png → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Choose image at 1160 × 820](S03.gif)

**Result** Pass. The old correction stays until confirmation. Trial opens without Study edits or history. The tile snapshot changed from 2532900925 to 114542363 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. replace False

### S04 — Choose image at 848 × 620

**Steps** Study → hover Import → pixel 1,1 → Import → Choose image → Trial.png → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Choose image at 848 × 620](S04.gif)

**Result** Pass. The old correction stays until confirmation. Trial opens without Study edits or history. The tile snapshot changed from 2532900925 to 114542363 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. replace False

**Control trace**

The chooser receives a proposed replacement while the previous review stays alive. A rejected file returns to the earlier draft. Once Trial loads, its empty edit list and fresh name distinguish it from Study.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes the action to [import input](../../../../internal/smsengine/gui/editor/import_input.go). Follow [selectArtwork](../../../../internal/smsengine/gui/editor/import.go#L103) and [Apply boundary](../../../../internal/smsengine/gui/editor/import.go). The sequence follows source. The recordings and state checks verify its visible effects.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant A as Artwork draft
    participant P as Project
    W->>A: Choose image
    A-->>W: Update replace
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
| R01 | Code | Retain the old review until decoding and planning succeed. | gui/editor | Implemented | [selectArtwork](../../../../internal/smsengine/gui/editor/import.go#L103) · [TestImportReplaceDraft](../../../../internal/smsengine/gui/editor/import_test.go) |
| R02 | Workflow | Show the replacement warning before opening a picker and use the file stem for the new name. | gui/editor | Implemented | [Wide](S03.gif) and [compact](S04.gif) verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Checked under standing authorization. No individual reviewer verdict assumed.
