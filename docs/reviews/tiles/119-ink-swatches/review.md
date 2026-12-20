# M119 · Ink swatches

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Exercise indices 00–15 and check transparent source pixels and padding stay at 0.

## Starting point

Base revision c505f467 with the M119 working tree. Open a clean disposable copy of gopickuproom in Tiles with no selection. Use a private library on Linux Xvfb. Open Import and select the [17 × 17 Study fixture](../119-up/review.md).

## Control

Artwork import → Ink swatches. Mouse targets and keys appear in the steps below.

## Expected behavior

Arrow Down reveals ink 8 and Space selects it. Both swatch rows select their own indices. Only the subsequent pencil click creates a correction. Only Apply may mutate the project. Until Save, the on-disk manifest and the source must stay unchanged.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 exercise Ink swatches and compare the state after dispatch with the rendered result. Compare the output with TestImportSwatchArrowsRevealFocus. Check project history separately from the draft and compare both saved results where applicable.


S03 and S04 repeat the swatch sequence after limiting the scroll adjustment to arrow-key focus changes. Tab should reveal ink 0 once and Arrow Down should reveal ink 8 immediately.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Arrow Down reveals ink 8 and Space selects it. Both swatch rows select their own indices. Only the subsequent pencil click creates a correction. |
| Undo | Pass | One project Undo restored the initial tile snapshot and clean flag. |
| Redo | Pass | Redo reproduced the accepted snapshot. [Shared lifecycle, S03 and S04](../119-file-row/review.md) covers branching after Undo. |
| Save | Pass | Both launches reopened clean. Parsed manifests agreed across sizes. The shared lifecycle covers a denied write and retry. |
| Discard changes | Pass | The shared Close and Open recordings cover project discard after branching. The [replay checks](../../../milestones/119-artwork-import.md) cover draft cancellation separately. |
| Runtime calls | Pass | Compared the dispatcher result with [TestImportSwatchArrowsRevealFocus](../../../../internal/smsengine/gui/editor/import_tools_test.go). |
| Package imports | Pass | Verified direct edges with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Arrow Down reveals ink 8 and Space selects it. Both swatch rows select their own indices. Only the subsequent pencil click creates a correction. |
| Repeated work | Compared the last rendered state with the input sequence below. No performance timing inferred from paced frames. |
| Undo unit | One project Undo restored the initial tile snapshot and clean flag. TestSheetSearchAndPaintShareHistory covers interleaving outside the draft. |
| Repeated activation | TestImportSwatchArrowsRevealFocus and the paired runs check the expected outcome independently of window size. |
| Cancellation and focus | TestImportDiscardConfirmation checks Escape and preserving a correction. TestImportReplaceDraft checks replacement cancellation. |

## Scenarios

The [M119 method](../../../milestones/119-artwork-import.md) used a temporary Go overlay to feed the workspace dispatcher and capture the rendered Ebitengine frames. Each GIF is paced. Input pauses, project history shortcuts and inspector scrolling can occur between frames. Snapshot numbers are CRC32 checks of serialized Tiles state. The checks compare both source files and the saved project. Mouse coordinates refer to the grid unless marked source or scene.

### S01 — Ink swatches at 1160 × 820

**Steps** Study → hover ink 00 → Original size → Import info → Palette 1 → Tab → ArrowDown → Space → ink 00 → ink 01 → ink 02 → ink 03 → ink 04 → ink 05 → ink 06 → ink 07 → ink 08 → ink 09 → ink 10 → ink 11 → ink 12 → ink 13 → ink 14 → ink 15 → pixel 1,1 → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Ink swatches at 1160 × 820](S01.gif)

**Result** Pass. Arrow Down reveals ink 8 and Space selects it. Both swatch rows select their own indices. Only the subsequent pencil click creates a correction. The tile snapshot changed from 413140603 to 1786842141 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. ink 15, edit 1

### S02 — Ink swatches at 848 × 620

**Steps** Study → hover ink 00 → Original size → Import info → Palette 1 → Tab → ArrowDown → Space → ink 00 → ink 01 → ink 02 → ink 03 → ink 04 → ink 05 → ink 06 → ink 07 → ink 08 → ink 09 → ink 10 → ink 11 → ink 12 → ink 13 → ink 14 → ink 15 → pixel 1,1 → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Ink swatches at 848 × 620](S02.gif)

**Result** Pass. Arrow Down reveals ink 8 and Space selects it. Both swatch rows select their own indices. Only the subsequent pencil click creates a correction. The tile snapshot changed from 413140603 to 1786842141 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. ink 15, edit 1

### S03 — Ink swatches at 1160 × 820

**Steps** Study → hover ink 00 → Original size → Import info → Palette 1 → Tab → ArrowDown → Space → ink 00 → ink 01 → ink 02 → ink 03 → ink 04 → ink 05 → ink 06 → ink 07 → ink 08 → ink 09 → ink 10 → ink 11 → ink 12 → ink 13 → ink 14 → ink 15 → pixel 1,1 → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Ink swatches at 1160 × 820](S03.gif)

**Result** Pass. Arrow Down reveals ink 8 and Space selects it. Both swatch rows select their own indices. Only the subsequent pencil click creates a correction. The tile snapshot changed from 413140603 to 1786842141 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. ink 15, edit 1

### S04 — Ink swatches at 848 × 620

**Steps** Study → hover ink 00 → Original size → Import info → Palette 1 → Tab → ArrowDown → Space → ink 00 → ink 01 → ink 02 → ink 03 → ink 04 → ink 05 → ink 06 → ink 07 → ink 08 → ink 09 → ink 10 → ink 11 → ink 12 → ink 13 → ink 14 → ink 15 → pixel 1,1 → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Ink swatches at 848 × 620](S04.gif)

**Result** Pass. Arrow Down reveals ink 8 and Space selects it. Both swatch rows select their own indices. Only the subsequent pencil click creates a correction. The tile snapshot changed from 413140603 to 1786842141 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. ink 15, edit 1

**Control trace**

The original compact regression placed ink 8 at vertical coordinates 529–559 below a viewport ending at 528. Arrow navigation now reveals the destination swatch in the same update. The final runs distinguish Tab scrolling from the following arrow movement. [Arrow handling](../../../../internal/smsengine/gui/editor/import_input.go) now reveals the new focus only after the arrow changes the active swatch.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes the action to [import input](../../../../internal/smsengine/gui/editor/import_input.go). Follow [moveCursor](../../../../internal/smsengine/gui/editor/import_focus.go#L123) and [Apply boundary](../../../../internal/smsengine/gui/editor/import.go). The sequence follows source. The recordings and state checks verify its visible effects.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant A as Artwork draft
    participant P as Project
    W->>A: Ink swatches
    A-->>W: Update ink edit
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
| R01 | Code | Reveal only the newly focused swatch after an arrow move and check its entire hit area at both sizes. | gui/editor | Implemented | [moveCursor](../../../../internal/smsengine/gui/editor/import_focus.go#L123) · [TestImportSwatchArrowsRevealFocus](../../../../internal/smsengine/gui/editor/import_tools_test.go) |
| R02 | Workflow | Keep both rows keyboard-accessible. Space selects ink without painting. | gui/editor | Implemented | [Wide](S03.gif) and [compact](S04.gif) verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Checked under standing authorization. No individual reviewer verdict assumed.
