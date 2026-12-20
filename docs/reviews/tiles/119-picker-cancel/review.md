# M119 · Picker Cancel

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing approval

## Process

Back out of an initial file search and a replacement search.

## Starting point

Use the clean [File row fixture](../119-file-row/review.md) without Broken.png at 1160 × 820 and 848 × 620. Start in Tiles. For replacement first choose Study.png.

## Control

Built-in picker Cancel and Escape after opening Import or confirming replacement.

## Expected behavior

Return to Tiles or resume the unchanged draft. No click should reach the project toolbar. No history or disk changes.

## Validation method

S01 and S02 hover and double-click Cancel at both sizes. Repeat after any correction. Compare clicking Cancel with Escape on replacement. Check draft edits through TestImportReplaceDraft and compare each manifest with the original. Use [File row](../119-file-row/review.md) for the shared Apply and persistence path after reopening.

S07 repeats the wide double-click in isolation after S03 still opened the folder chooser. S08 repeats with a shorter gap.

S09 and S10 repeat the double-click with a temporary trace at workspace dispatch. Compare the measured press interval with the 400 ms guard and inspect the final editor.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Cancel returns to Tiles initially and restores Study during replacement. |
| Undo | Pass | [Shared File row S03 and S04](../119-file-row/review.md) cover Undo through discard. A single Undo after Apply removed Study. Browsing added no edit. |
| Redo | Pass | Redo restored Study. Creating Tile set 01 after Undo superseded the import. |
| Save | Pass | The wide run kept Unsaved after a denied write and succeeded on retry. Both saved projects reopened with Study at 24 × 24. |
| Discard changes | Pass | Escape returned input to A. Discard through Close and Open preserved the saved import. |
| Runtime calls | Pass | Checked navigation, project state and history at input boundaries. Internal ordering below comes from source. |
| Package imports | Pass | Checked direct dependencies with go list on editor and editor/project. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Cancel returns to Tiles initially and restores Study during replacement. |
| Repeated work | The same target worked across sizes. |
| Undo unit | Apply created the sole project edit before branching. TestSheetSearchAndPaintShareHistory covers search in both orders. |
| Repeated activation | S01 and S02 reached Open folder. S03 still opened the project chooser. S04 and the isolated wide repeats consumed the extra press. The shared guard checks for less than 400 ms between processed presses. A subsequent deliberate click still opened the project browser in the regression. |
| Cancellation and focus | S05 and S06 returned to Study. The regression also checks one unapplied correction. |

## Scenarios

### S01 — Cancel twice at 1160 × 820

**Steps** Click Import, hover Cancel and press twice 300 ms apart.

![Cancel twice at 1160 × 820](S01.gif)

**Result** Fail. The second press opened the project browser.

### S02 — Cancel twice at 848 × 620

**Steps** Repeat in the compact window.

![Cancel twice at 848 × 620](S02.gif)

**Result** Fail. Open folder appeared beneath the picker.

### S03 — Dismiss once at 1160 × 820

**Steps** Repeat the two presses on Cancel.

![Dismiss once at 1160 × 820](S03.gif)

**Result** Fail. The wide run still opened the folder chooser while running alongside S04. The input delivery interval was not measured.

### S04 — Dismiss once at 848 × 620

**Steps** Repeat at compact size.

![Dismiss once at 848 × 620](S04.gif)

**Result** Pass. The project chooser remained closed.

### S05 — Resume Study by click at 1160 × 820

**Steps** Open Study, click Import, confirm replacement with Enter and click Cancel.

![Resume Study by click at 1160 × 820](S05.gif)

**Result** Pass. The same Study preview returned.

### S06 — Resume Study by Escape at 848 × 620

**Steps** Open Study, confirm replacement and press Escape in the picker.

![Resume Study by Escape at 848 × 620](S06.gif)

**Result** Pass. The same compact Study preview returned.

### S07 — Wide isolated repeat at 1160 × 820

**Steps** Repeat S03 in isolation with presses scheduled 300 ms apart.

![Wide isolated repeat at 1160 × 820](S07.gif)

**Result** Pass. Tiles remained open.

### S08 — Faster isolated repeat at 1160 × 820

**Steps** Repeat with presses scheduled 220 ms apart.

![Faster isolated repeat at 1160 × 820](S08.gif)

**Result** Pass. Tiles remained open.

### S09 — Timed cancellation at 1160 × 820

**Steps** Open Import and double-click Cancel with a scheduled 300 ms interval. Trace dispatch before and after the click guard.

![Timed wide cancellation](S09.gif)

**Result** Pass. The editor received the presses 386 ms apart. Only the first reached the picker. The Tiles editor remained visible and the saved manifest stayed unchanged.

### S10 — Timed cancellation at 848 × 620

**Steps** Repeat the same sequence at compact size. Inspect the final view and compare all captured manifests.

![Timed compact cancellation](S10.gif)

**Result** Pass. Dispatch measured 341 ms. The guard consumed the second click. The project browser stayed closed and every snapshot matched the original.

These traces measure processed input, which can differ from the interval scheduled by the desktop driver. [TestDismissClick](../../../../internal/frontend/interaction/click_test.go) checks that 399 ms is guarded and 400 ms is a deliberate new click. S03 did not include this trace, so the exact reason for that failure remains unknown.

## Code and packages

[updateImport](../../../../internal/smsengine/gui/editor/import_input.go) routes picker events to [fileBrowser.update](../../../../internal/smsengine/gui/editor/file_browser.go). The workspace guards a Cancel click through [DismissClick](../../../../internal/frontend/interaction/click.go). Escape needs no pointer guard. [Cancellation](../../../../internal/smsengine/gui/editor/import_picker.go) returns to the editor on a fresh import. [selectArtwork and applyImport](../../../../internal/smsengine/gui/editor/import.go) prepare and recheck the [project review](../../../../internal/smsengine/gui/editor/project/import.go). The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as File browser
    participant P as Project
    W->>B: Cancel click or Escape
    B-->>W: browserCancel
    opt Mouse on Cancel
        W->>W: Guard follow-up click
    end
    alt No previous image
        W->>W: Close import and return to Tiles
    else Existing draft
        W->>W: Clear picker and resume review
    end
    Note over W,P: No project edit or save
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> I[frontend/interaction]
    W --> T[editor/tiles]
    W --> H[smsengine/history]
    W --> P[editor/project]
    P --> A[romkit/artwork]
    P --> S[romkit/tileset]
```

### Supporting checks

TestArtworkPickerCancelStopsDoubleClick failed before the guard. TestImportReplaceDraft checks the review object, corrected pixel, ink, view and clean project. All recorded manifest snapshots matched the initial or saved bytes at the appropriate step. In the shared File row runs the saved objects matched across sizes, including all 576 imported cells. The original sheet, its palette assignments, the source PNG, project B and private libraries stayed intact. Recordings use paced X11 frames and pointer rings.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Test rapid cancellation and deliberate reuse of Open folder. Check that mouse cancellation retains an edited draft. | gui/editor | Implemented | [Browser tests](../../../../internal/smsengine/gui/editor/file_browser_test.go) passed. |
| R02 | Workflow | Consume the second press so Cancel closes only the artwork picker. | gui/editor | Implemented | [Cancel handler](../../../../internal/smsengine/gui/editor/import_input.go) verified in the recordings above. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. Further comments can be recorded here.
