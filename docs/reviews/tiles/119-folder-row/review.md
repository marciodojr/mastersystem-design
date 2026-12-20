# M119 · Folder row

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing approval

## Process

Locate Study.png inside a child folder and import it into the original project.

## Starting point

Revision c505f467 with local Import rail and Up changes. Use the [Up setup](../119-up/review.md) with Study.png in A/B. Open A clean with the original drawing selected, empty history and no draft. B is a separate project. The built-in image picker must browse B without opening that project.

## Control

Tiles → Import → B/. Hover and click the row or select it with Tab twice and press Enter.

## Expected behavior

Open exactly one folder, list Study.png and wait for a deliberate file choice. Escape should leave A unchanged. Only Apply adds a set. Preserve the source PNG, B, hardware references on the original and its palette assignments.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 double-click B over the row occupied by Study inside it. Check for accidental file activation. Then verify ordinary navigation, keyboard focus, Escape and retry, Apply, history, denied Save and retry, branching, both discard routes and reopening.

S03 and S04 repeat the same double-click, then select Study with another click and complete the lifecycle at wide and compact sizes. S05 at 848 × 620 exercises keyboard folder entry with Tab, Tab and Enter, then Escape.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The folder hint names B and the updated path ends in A/B. The first child awaits a deliberate choice. |
| Undo | Pass | A single Undo after Apply removed Study. Browsing added no edit. |
| Redo | Pass | Redo restored Study. Creating Tile set 01 after Undo superseded the import. |
| Save | Pass | The wide run kept Unsaved after a denied write and succeeded on retry. Both saved projects reopened with Study at 24 × 24. |
| Discard changes | Pass | Escape returned input to A. Discard through Close and Open preserved the saved import. |
| Runtime calls | Pass | Checked navigation, project state and history at input boundaries. Internal ordering below comes from source. |
| Package imports | Pass | Checked direct dependencies with go list on editor and editor/project. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The folder hint names B and the updated path ends in A/B. The first child awaits a deliberate choice. |
| Repeated work | Pausing over the target left the current directory and project intact. Only activation changes the listing. |
| Undo unit | Apply created the sole project edit before branching. TestSheetSearchAndPaintShareHistory covers search in both orders. |
| Repeated activation | S01 and S02 reproduced unintended selection. S03 and S04 kept the browser in B. A third press at the same position selected Study in the regression test. |
| Cancellation and focus | Escape dismissed the picker. Reopening accepted input. After cancelling discard, M switched tools in A. |

## Scenarios

### S01 — Double-click B at 1160 × 820

**Steps** Open Import and double-click B with 300 ms between presses. Wait without choosing a file.

![Double-click B at 1160 × 820](S01.gif)

**Result** Fail. The first press entered B and the second opened Study without a separate choice. No project change occurred.

### S02 — Double-click B at 848 × 620

**Steps** Repeat the same two presses in the compact picker.

![Double-click B at 848 × 620](S02.gif)

**Result** Fail. The review opened Study instead of staying in B. The file remained unchanged.

### S03 — Select the image deliberately at 1160 × 820

**Steps** Double-click B, cancel and repeat. Choose Study, apply, undo, redo, deny Save and retry. Branch after Undo. Cancel Close, then discard and reopen.

![Select the image deliberately at 1160 × 820](S03.gif)

**Result** Pass. The picker waited in B both times. Only a separate click on Study opened the review. The imported sheet survived reopening.

### S04 — Keep the stored import at 848 × 620

**Steps** Repeat the double-click, cancel, retry and select Study. Apply and check history. Save, branch, cancel Open and repeat with discard. Inspect B and reopen A.

![Keep the stored import at 848 × 620](S04.gif)

**Result** Pass. B remained a separate unchanged project. Only A gained Study.

### S05 — Enter the folder by keyboard at 848 × 620

**Steps** Press Tab twice from Up, then Enter and Escape.

![Enter the folder by keyboard at 848 × 620](S05.gif)

**Result** Pass. The first row received focus. Enter opened B and Escape closed the picker without selecting a file.

## Code and packages

[updateImport](../../../../internal/smsengine/gui/editor/import_input.go) routes picker events to [fileBrowser.update](../../../../internal/smsengine/gui/editor/file_browser.go). On successful folder entry by mouse the workspace starts [DismissClick](../../../../internal/frontend/interaction/click.go). The next press within four pixels and 400 ms is consumed through release. The parent button and keyboard route stay independent. [Cancellation](../../../../internal/smsengine/gui/editor/import_picker.go) returns to the editor on a fresh import. [selectArtwork and applyImport](../../../../internal/smsengine/gui/editor/import.go) prepare and recheck the [project review](../../../../internal/smsengine/gui/editor/project/import.go). The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as File browser
    participant P as Project
    W->>B: Activate folder row by mouse or Enter
    alt Cannot open folder
        B-->>W: Keep previous listing and explain
    else Navigation succeeds
        B-->>W: Refresh folder and reset focus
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

TestArtworkFolderDoubleClickStopsAtChild failed before the fix and passed afterwards at both sizes. TestBrowserFilteringAndScrolling covers navigation failure. All recorded manifest snapshots matched the initial or saved bytes at the appropriate step. The saved objects matched across sizes, including all 576 imported cells. The original sheet, its palette assignments, the source PNG, project B and private libraries stayed intact. Recordings use paced X11 frames and pointer rings.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Cover same-row folder and file double-clicks, then verify deliberate selection and clean history. | gui/editor | Implemented | [Browser tests](../../../../internal/smsengine/gui/editor/file_browser_test.go) passed. |
| R02 | Workflow | Keep a double-click on B inside the child picker. [S03](S03.gif) and [S04](S04.gif) show the [input change](../../../../internal/smsengine/gui/editor/import_input.go). | gui/editor | Implemented | [Browser behavior](../../../../internal/smsengine/gui/editor/file_browser.go) verified in the recordings above. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. Further comments can be recorded here.
