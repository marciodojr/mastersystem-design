# M119 · File row

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing approval

## Process

Try a corrupt PNG, recover to the original folder and choose the intended image without changing the project prematurely.

## Starting point

Revision c505f467 with the local picker fixes. Use the [Up fixture](../119-up/review.md), starting clean in gotiles A with no selection or import. Add Broken.png containing only the text invalid, alongside Study.png. Force the built-in picker on Linux Xvfb with private settings and library.

## Control

Tiles → Import → image row. Hover and click an invalid file. Compare a deliberate valid choice and focused keyboard activation.

## Expected behavior

Report the failed choice, preserve the project and allow another choice. Opening the valid image must only start a review. Apply, Undo, Redo, Save and discard should match the verified Study workflow.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 check hover and rejection of Broken.png. Inspect the resulting screen before testing recovery. Use a valid file for the commit lifecycle and check that no stale invalid path or error remains.
S03 and S04 repeat the rejection, select Study.png in place and run the full lifecycle with Close and Open respectively.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The picker names the unreadable file and offers another PNG or WebP. Study opens with its own preview. |
| Undo | Pass | A single Undo after Apply removed Study. Browsing added no edit. |
| Redo | Pass | Redo restored Study. Creating Tile set 01 after Undo superseded the import. |
| Save | Pass | The wide run kept Unsaved after a denied write and succeeded on retry. Both saved projects reopened with Study at 24 × 24. |
| Discard changes | Pass | Escape returned input to A. Discard through Close and Open preserved the saved import. |
| Runtime calls | Pass | Checked navigation, project state and history at input boundaries. Internal ordering below comes from source. |
| Package imports | Pass | Checked direct dependencies with go list on editor and editor/project. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The picker names the unreadable file and offers another PNG or WebP. Study opens with its own preview. |
| Repeated work | Pausing over the target left the current directory and project intact. A failed header read preserves the listing. |
| Undo unit | Apply created the sole project edit before branching. TestSheetSearchAndPaintShareHistory covers search in both orders. |
| Repeated activation | S01 and S02 lost the listing. S03 and S04 allowed immediate retry. Keyboard retry kept the same focused row until Tab. |
| Cancellation and focus | TestImportKeyboardFileBrowser verifies keyboard cancellation and reopening. After cancelling discard, M switched tools in A. |

## Scenarios

### S01 — Unreadable PNG at 1160 × 820

**Steps** Open Import, hover Broken.png, click and move away.

![Unreadable PNG at 1160 × 820](S01.gif)

**Result** Fail. An unavailable preview replaced the listing. No project change occurred.

### S02 — Unreadable PNG at 848 × 620

**Steps** Repeat the same invalid choice.

![Unreadable PNG at 848 × 620](S02.gif)

**Result** Fail. The compact preview also required reopening the picker.

### S03 — Retry at 1160 × 820

**Steps** Choose Broken.png and then Study.png. Apply, undo, redo, deny Save and retry. Branch after Undo, cancel Close and discard on the second attempt. Reopen A.

![Retry at 1160 × 820](S03.gif)

**Result** Pass. The picker named Broken.png. Study opened directly from the same list and survived reopening.

### S04 — Retry at 848 × 620

**Steps** Choose Broken.png and Study.png. Apply, undo, redo and save. Branch, cancel Open, discard through Open and reopen A.

![Retry at 848 × 620](S04.gif)

**Result** Pass. The footer explained the failure. Only Study was applied and saved.

## Code and packages

[updateImport](../../../../internal/smsengine/gui/editor/import_input.go) routes picker events to [fileBrowser.update](../../../../internal/smsengine/gui/editor/file_browser.go). The workspace restores the initial picker when the file header cannot be read. A replacement failure still restores the previous draft. [Cancellation](../../../../internal/smsengine/gui/editor/import_picker.go) returns to the editor on a fresh import. [selectArtwork and applyImport](../../../../internal/smsengine/gui/editor/import.go) prepare and recheck the [project review](../../../../internal/smsengine/gui/editor/project/import.go). The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as File browser
    participant P as Project
    W->>B: Choose file by click or Enter
    B-->>W: Selected path
    alt Cannot read image header
        W->>W: Restore listing and explain
    else Header valid
        opt File selected
            W->>P: ReviewArtwork
            alt Invalid source
                P-->>W: Reject without project edit
            else Valid review
                W->>P: Revalidate on Apply
                W->>W: Commit once, undo and redo
                W->>W: Save or retry, discard later branch
            end
        end
    end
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

TestArtworkUnreadableFileRetry covers keyboard recovery. TestImportKeyboardFileBrowser covers cancellation and selection. All recorded manifest snapshots matched the initial or saved bytes at the appropriate step. The saved objects matched across sizes, including all 576 imported cells. The original sheet, its palette assignments, the source PNG, project B and private libraries stayed intact. Recordings use paced X11 frames and pointer rings.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Exercise focus, clean history and keyboard retry after an invalid PNG. | gui/editor | Implemented | [Browser tests](../../../../internal/smsengine/gui/editor/file_browser_test.go) passed. |
| R02 | Workflow | Keep the listing available on a failed first read and explain the next choice. | gui/editor | Implemented | [Retry behavior](../../../../internal/smsengine/gui/editor/import.go) verified in the recordings above. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. Further comments can be recorded here.
