# M119 · Columns slider

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Match a typed width by dragging.

## Starting point

Base revision c505f467 with the M119 working tree. Open a clean disposable copy of gotiles in Tiles with no selection. Use a private library on Linux Xvfb. Open Import and select the [17 × 17 Study fixture](../119-up/review.md).

## Control

Artwork import → Columns slider. Mouse targets and keys appear in the steps below.

## Expected behavior

Dragging width defers conversion until release and keeps the two dimensions linked. Only Apply may mutate the project. Until Save, the on-disk manifest and the source must stay unchanged.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 exercise Columns slider and compare the state after dispatch with the rendered result. Compare the output with TestImportSizeSliders. Check project history separately from the draft and compare both saved results where applicable.

S03 and S04 target step 6 at 25 percent of each control width and compare with typed width 6.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Dragging width defers conversion until release and keeps the two dimensions linked. |
| Undo | Pass | One project Undo restored the initial tile snapshot and clean flag. |
| Redo | Pass | Redo reproduced the accepted snapshot. [Shared lifecycle, S03 and S04](../119-file-row/review.md) covers branching after Undo. |
| Save | Pass | Both launches reopened clean. Parsed manifests agreed across sizes. The shared lifecycle covers a denied write and retry. |
| Discard changes | Pass | The shared Close and Open recordings cover project discard after branching. The [replay checks](../../../milestones/119-artwork-import.md) cover draft cancellation separately. |
| Runtime calls | Pass | Compared the dispatcher result with [TestImportSizeSliders](../../../../internal/smsengine/gui/editor/import_test.go). |
| Package imports | Pass | Verified direct edges with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Dragging width defers conversion until release and keeps the two dimensions linked. |
| Repeated work | Compared the last rendered state with the input sequence below. No performance timing inferred from paced frames. |
| Undo unit | One project Undo restored the initial tile snapshot and clean flag. TestSheetSearchAndPaintShareHistory covers interleaving outside the draft. |
| Repeated activation | TestImportSizeSliders and the paired runs check the expected outcome independently of window size. |
| Cancellation and focus | TestImportDiscardConfirmation checks Escape and preserving a correction. TestImportReplaceDraft checks replacement cancellation. |

## Scenarios

The [M119 method](../../../milestones/119-artwork-import.md) used a temporary Go overlay to feed the workspace dispatcher and capture the rendered Ebitengine frames. Each GIF is paced. Input pauses, project history shortcuts and inspector scrolling can occur between frames. Snapshot numbers are CRC32 checks of serialized Tiles state. The checks compare both source files and the saved project. Mouse coordinates refer to the grid unless marked source or scene.

### S01 — Columns slider at 1160 × 820

**Steps** Study → hover columnsSlider → press slidecolumns,70 → drag to slidecolumns,27 → release slidecolumns,27 → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Columns slider at 1160 × 820](S01.gif)

**Result** Partial. A 27 percent pointer position mapped to different steps at the two widths. Repeat with a target that resolves to step 6 in both layouts.
 columns 7, rows 7, grid (0,0)-(56,56)

### S02 — Columns slider at 848 × 620

**Steps** Study → hover columnsSlider → press slidecolumns,70 → drag to slidecolumns,27 → release slidecolumns,27 → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Columns slider at 848 × 620](S02.gif)

**Result** Partial. A 27 percent pointer position mapped to different steps at the two widths. Repeat with a target that resolves to step 6 in both layouts.
 columns 6, rows 6, grid (0,0)-(48,48)

### S03 — Columns slider at 1160 × 820

**Steps** Study → hover columnsSlider → press slidecolumns,70 → drag to slidecolumns,25 → release slidecolumns,25 → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Columns slider at 1160 × 820](S03.gif)

**Result** Pass. Dragging width defers conversion until release and keeps the two dimensions linked. The tile snapshot changed from 2532900925 to 2551972368 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. columns 6, rows 6, grid (0,0)-(48,48)

### S04 — Columns slider at 848 × 620

**Steps** Study → hover columnsSlider → press slidecolumns,70 → drag to slidecolumns,25 → release slidecolumns,25 → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Columns slider at 848 × 620](S04.gif)

**Result** Pass. Dragging width defers conversion until release and keeps the two dimensions linked. The tile snapshot changed from 2532900925 to 2551972368 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. columns 6, rows 6, grid (0,0)-(48,48)

**Control trace**

The slider invalidates the plan while held. Release is the conversion boundary. The initial relative position resolved to 7 on the wide track and 6 on the compact one. Repeating at numeric step 6 matched both typed-width manifests. [Typed width](../119-columns-field/review.md) and [typed height](../119-rows-field/review.md) provide the comparison manifests.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes the action to [import input](../../../../internal/smsengine/gui/editor/import_input.go). Follow [slide](../../../../internal/smsengine/gui/editor/import_size.go#L60) and [Apply boundary](../../../../internal/smsengine/gui/editor/import.go). The sequence follows source. The recordings and state checks verify its visible effects.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant A as Artwork draft
    participant P as Project
    W->>A: Columns slider
    A-->>W: Update columns rows grid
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
| R01 | Code | Keep preview conversion on release and compare numeric steps across layouts. | gui/editor | Implemented | [slide](../../../../internal/smsengine/gui/editor/import_size.go#L60) · [TestImportSizeSliders](../../../../internal/smsengine/gui/editor/import_test.go) |
| R02 | Workflow | Use the displayed dimension for precise sizing. Track padding affects the step under a given percentage. | gui/editor | Implemented | [Wide](S03.gif) and [compact](S04.gif) verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Checked under standing authorization. No individual reviewer verdict assumed.
