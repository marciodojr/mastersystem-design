# M119 · Picker navigation

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing approval

## Process

Find a file in a long list by alternating the keyboard and wheel.

## Starting point

Use the [File row fixture](../119-file-row/review.md) without Broken.png. Add 32 empty directories named D00 through D31 in A. Begin in clean Tiles with the built-in picker available.

## Control

Import picker list, wheel, Tab, Shift+Tab, Up, Down and Enter.

## Expected behavior

Keep keyboard focus visible. Enter must activate the highlighted row. Navigation creates no document history or project writes.

## Validation method

S01 and S02 at 1160 × 820 and 848 × 620 focus B, scroll three rows, then press Enter. Check the path against the visible row. Compare forward and reverse keyboard navigation across both edges after correction in S03 and S04. Use the [File row lifecycle](../119-file-row/review.md) for the shared commit path once navigation has delivered a valid file.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The focus border stays on screen after scrolling an entry out of view. |
| Undo | Pass | [Shared File row S03 and S04](../119-file-row/review.md) cover Undo through discard. A single Undo after Apply removed Study. Browsing added no edit. |
| Redo | Pass | Redo restored Study. Creating Tile set 01 after Undo superseded the import. |
| Save | Pass | The wide run kept Unsaved after a denied write and succeeded on retry. Both saved projects reopened with Study at 24 × 24. |
| Discard changes | Pass | Escape returned input to A. Discard through Close and Open preserved the saved import. |
| Runtime calls | Pass | Checked navigation, project state and history at input boundaries. Internal ordering below comes from source. |
| Package imports | Pass | Checked direct dependencies with go list on editor and editor/project. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The focus border stays on screen after scrolling an entry out of view. |
| Repeated work | Moving focus back and forth did not enter a folder. |
| Undo unit | Apply created the sole project edit before branching. TestSheetSearchAndPaintShareHistory covers search in both orders. |
| Repeated activation | S01 and S02 activated hidden B. S03 and S04 activated visible D02. The regression checks Enter directly after the wheel in both directions. |
| Cancellation and focus | Only Enter opened the focused folder. File row covers cancellation after branching. |

## Scenarios

### S01 — Hidden target at 1160 × 820

**Steps** Open Import, press Tab twice, scroll one notch down and press Enter.

![Hidden target at 1160 × 820](S01.gif)

**Result** Fail. D02 appeared at the top with no focus border. Enter opened the hidden B.

### S02 — Hidden target at 848 × 620

**Steps** Repeat the wheel and Enter sequence.

![Hidden target at 848 × 620](S02.gif)

**Result** Fail. The compact browser also opened B.

### S03 — Visible target at 1160 × 820

**Steps** Focus B, scroll down, press Up, Down, Shift+Tab, Tab and Enter.

![Visible target at 1160 × 820](S03.gif)

**Result** Pass. D02 received focus, Up revealed D01, and Enter opened D02 after returning to it.

### S04 — Visible target at 848 × 620

**Steps** Repeat with fewer visible rows and inspect the resulting path.

![Visible target at 848 × 620](S04.gif)

**Result** Pass. Focus followed D02, D01, D02, D01 and D02. The header confirmed D02.

## Code and packages

[updateImport](../../../../internal/smsengine/gui/editor/import_input.go) routes picker events to [fileBrowser.update](../../../../internal/smsengine/gui/editor/file_browser.go). Wheel motion brings an offscreen row focus to the nearest visible boundary. Header and footer focus stay independent. Tab and arrow navigation scroll the newly focused row into view. [Cancellation](../../../../internal/smsengine/gui/editor/import_picker.go) returns to the editor on a fresh import. [selectArtwork and applyImport](../../../../internal/smsengine/gui/editor/import.go) prepare and recheck the [project review](../../../../internal/smsengine/gui/editor/project/import.go). The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as File browser
    participant P as Project
    W->>B: Wheel then move keyboard focus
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

TestPickerWheelKeepsActivationVisible failed before the change and passed afterwards. TestBrowserFilteringAndScrolling verifies filtering and bounds. All recorded manifest snapshots matched the initial or saved bytes at the appropriate step. In the shared File row runs the saved objects matched across sizes, including all 576 imported cells. The original sheet, its palette assignments, the source PNG, project B and private libraries stayed intact. Recordings use paced X11 frames and pointer rings.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Exercise both list edges, focus and the exact file returned by Enter at both sizes. | gui/editor | Implemented | [Browser tests](../../../../internal/smsengine/gui/editor/file_browser_test.go) passed. |
| R02 | Workflow | Keep the active entry visible while alternating wheel and keyboard navigation. | gui/editor | Implemented | [Browser behavior](../../../../internal/smsengine/gui/editor/file_browser.go) verified in the recordings above. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. Further comments can be recorded here.
