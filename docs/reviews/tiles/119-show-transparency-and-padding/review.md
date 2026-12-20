# M119 · Show transparency and padding

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Compare transparent, padded, partially covered and opaque pixels. Toggle around a correction. Check [both sizes](../114-set-backdrop/review.md#scenarios).

## Starting point

Base revision c505f467 with the M119 working tree. Open a clean disposable copy of gotiles in Tiles with no selection. Use a private library on Linux Xvfb. Open Import and select the [17 × 17 Study fixture](../119-up/review.md).

## Control

Artwork import → Show transparency and padding. Mouse targets and keys appear in the steps below.

## Expected behavior

The overlay separates source transparency from padding. Toggling around a correction preserves its index and history. Only Apply may mutate the project. Until Save, the on-disk manifest and the source must stay unchanged.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 exercise Show transparency and padding and compare the state after dispatch with the rendered result. Compare the output with TestImportTransparentAndPaddedPixels. Check project history separately from the draft and compare both saved results where applicable.

S03 and S04 use the separate 9 × 1 source from TestImportTransparentAndPaddedPixels. Check opaque black at 0, transparency at 1, partial alpha at 8 and padding at 9 in Sprite artwork. Correct the transparent pixel, toggle the overlay and apply.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The overlay separates source transparency from padding. Toggling around a correction preserves its index and history. |
| Undo | Pass | One project Undo restored the initial tile snapshot and clean flag. |
| Redo | Pass | Redo reproduced the accepted snapshot. [Shared lifecycle, S03 and S04](../119-file-row/review.md) covers branching after Undo. |
| Save | Pass | Both launches reopened clean. Parsed manifests agreed across sizes. The shared lifecycle covers a denied write and retry. |
| Discard changes | Pass | The shared Close and Open recordings cover project discard after branching. The [replay checks](../../../milestones/119-artwork-import.md) cover draft cancellation separately. |
| Runtime calls | Pass | Compared the dispatcher result with [TestImportTransparentAndPaddedPixels](../../../../internal/smsengine/gui/editor/import_test.go). |
| Package imports | Pass | Verified direct edges with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The overlay separates source transparency from padding. Toggling around a correction preserves its index and history. |
| Repeated work | Compared the last rendered state with the input sequence below. No performance timing inferred from paced frames. |
| Undo unit | One project Undo restored the initial tile snapshot and clean flag. TestSheetSearchAndPaintShareHistory covers interleaving outside the draft. |
| Repeated activation | TestImportTransparentAndPaddedPixels and the paired runs check the expected outcome independently of window size. |
| Cancellation and focus | TestImportDiscardConfirmation checks Escape and preserving a correction. TestImportReplaceDraft checks replacement cancellation. |

## Scenarios

The [M119 method](../../../milestones/119-artwork-import.md) used a temporary Go overlay to feed the workspace dispatcher and capture the rendered Ebitengine frames. Each GIF is paced. Input pauses, project history shortcuts and inspector scrolling can occur between frames. Snapshot numbers are CRC32 checks of serialized Tiles state. The checks compare both source files and the saved project. Mouse coordinates refer to the grid unless marked source or scene.

### S01 — Show transparency and padding at 1160 × 820

**Steps** Study → hover Show transparency and padding → Original size → Show transparency and padding → hover pixel 0,0 → hover pixel 17,17 → hover pixel 1,1 → ink 05 → pixel 0,0 → Show transparency and padding → Show transparency and padding → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Show transparency and padding at 1160 × 820](S01.gif)

**Result** Pass. The overlay separates source transparency from padding. Toggling around a correction preserves its index and history. The tile snapshot changed from 2532900925 to 3693659387 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. origins True, edit 1

### S02 — Show transparency and padding at 848 × 620

**Steps** Study → hover Show transparency and padding → Original size → Show transparency and padding → hover pixel 0,0 → hover pixel 17,17 → hover pixel 1,1 → ink 05 → pixel 0,0 → Show transparency and padding → Show transparency and padding → Apply → Ctrl+Z → Ctrl+Y → Ctrl+S → reopen.

![Show transparency and padding at 848 × 620](S02.gif)

**Result** Pass. The overlay separates source transparency from padding. Toggling around a correction preserves its index and history. The tile snapshot changed from 2532900925 to 3693659387 on Apply. Undo restored the former and Redo, Save and reopening matched the latter. origins True, edit 1

### S03 — Four origins in Sprite artwork at 1160 × 820

**Steps** Choose the 9 × 1 test image, Original size and Sprite artwork. Turn on the overlay. Hover over pixels 0, 1, 8 and 9 in the top row. Paint pixel 1 with ink 12. Toggle the overlay twice, apply, undo, redo, save and reopen.

![Four origins at 1160 × 820](S03.gif)

**Result** Pass. Opaque, transparent, partial and padded pixels were distinguishable in the 16 × 8 grid. Toggling preserved the correction. Project Undo recovered the original graphics and the reopened snapshot matched Redo.

### S04 — Four origins in Sprite artwork at 848 × 620

**Steps** Choose the 9 × 1 test image, Original size and Sprite artwork. Turn on the overlay. Hover over pixels 0, 1, 8 and 9 in the top row. Paint pixel 1 with ink 12. Toggle the overlay twice, apply, undo, redo, save and reopen.

![Four origins at 848 × 620](S04.gif)

**Result** Pass. Opaque, transparent, partial and padded pixels were distinguishable in the 16 × 8 grid. Toggling preserved the correction. Project Undo recovered the original graphics and the reopened snapshot matched Redo.

**Control trace**

The overlay identifies a transparent source pixel, an opaque source pixel and padding in the native sheet. The partial-alpha fixture in TestImportTransparentAndPaddedPixels adds the fourth origin. Turning the overlay off and on preserved a correction. TestImportTransparentAndPaddedPixels uses a second 9 × 1 fixture with opacity 255, 0 and 128 before tile padding.

## Code and packages

[Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go) routes the action to [import input](../../../../internal/smsengine/gui/editor/import_input.go). Follow [pixelStatus](../../../../internal/smsengine/gui/editor/import_origins.go#L16) and [Apply boundary](../../../../internal/smsengine/gui/editor/import.go). The sequence follows source. The recordings and state checks verify its visible effects.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant A as Artwork draft
    participant P as Project
    W->>A: Show transparency and padding
    A-->>W: Update origins edit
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
| R01 | Code | Keep origin metadata separate from the edited index so a correction cannot hide the source classification. | gui/editor | Implemented | [pixelStatus](../../../../internal/smsengine/gui/editor/import_origins.go#L16) · [TestImportTransparentAndPaddedPixels](../../../../internal/smsengine/gui/editor/import_test.go) |
| R02 | Workflow | Preserve distinct checker, stripe and dot feedback alongside the hover label. | gui/editor | Implemented | [Wide](S03.gif) and [compact](S04.gif) verified. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Checked under standing authorization. No individual reviewer verdict assumed.
