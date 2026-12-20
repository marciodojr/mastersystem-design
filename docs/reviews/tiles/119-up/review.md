# M119 · Up

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing approval

## Process

Find artwork one level above the current picker folder, review it and save the imported sheet.

## Starting point

Revision c505f467 plus the Import rail fixes. Use private Linux Xvfb displays, libraries and home directories. Copy gotiles into A and gopickuproom into A/B. Start clean on the original sheet without a selection or draft. Put Study.png in A, with a transparent 17 × 17 canvas containing four repeated blue squares with white diagonals and a partial final row and column. Exclude native pickers from PATH.

## Control

Tiles → Import → B → Up. Click the parent button or activate its initial keyboard focus with Enter. Inspect the floating hint and pause after navigation.

## Expected behavior

Up returns to A exactly once. It must leave the project and source unchanged. The next file choice opens Study for review. Apply creates one set. Undo, Redo and saving must preserve the existing drawing and references.

## Validation method

S01 at 1160 × 820 uses the mouse and S02 at 848 × 620 uses Enter. Open B, return, cancel and retry. Select Study, Apply, undo and redo. Deny the first Save in S01 and retry. Undo and branch, then try Redo. Cancel discard and verify input before closing or replacing A. Reopen and inspect Study. Check rapid input separately.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The hint identifies the parent folder and the header changes from A/B to A. |
| Undo | Pass | A single Undo after Apply removed Study. Browsing added no edit. |
| Redo | Pass | Redo restored Study. Creating Tile set 01 after Undo superseded the import. |
| Save | Pass | The wide run kept Unsaved after a denied write and succeeded on retry. Both saved projects reopened with Study at 24 × 24. |
| Discard changes | Pass | Escape returned input to A. Discard through Close and Open preserved the saved import. |
| Runtime calls | Pass | Checked navigation, project state and history at input boundaries. Internal ordering below comes from source. |
| Package imports | Pass | Checked direct dependencies with go list on editor and editor/project. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The hint identifies the parent folder and the header changes from A/B to A. |
| Repeated work | Pausing over the target left the current directory and project intact. Only activation changes the listing. |
| Undo unit | Apply created the sole project edit before branching. TestSheetSearchAndPaintShareHistory covers search in both orders. |
| Repeated activation | TestArtworkUpResetsNavigation activates Up by click, Enter and Space from a scrolled child. Each activation resets the list and focus. |
| Cancellation and focus | Escape dismissed the picker. Reopening accepted input. After cancelling discard, M switched tools in A. |

## Scenarios

### S01 — Return from B by mouse at 1160 × 820

**Steps** Hover and click Up. Cancel and retry. Choose Study, apply, undo, redo, deny Save and retry. Branch after Undo, cancel Close, then discard and reopen.

![Return from B by mouse at 1160 × 820](S01.gif)

**Result** Pass. Frames 4–5 show B and then A. Only the accepted Study sheet persisted after Close.

### S02 — Return with Enter at 848 × 620

**Steps** Enter B, press Enter to activate Up and repeat after Escape. Apply Study and check history. Save, branch, decline discard and reopen B with discard. Return to A.

![Return with Enter at 848 × 620](S02.gif)

**Result** Pass. The parent listing began with B and Study. Reopening A showed the saved sheet.

## Code and packages

[updateImport](../../../../internal/smsengine/gui/editor/import_input.go) routes picker events to [fileBrowser.update](../../../../internal/smsengine/gui/editor/file_browser.go). Up resolves the parent with filepath.Dir. A successful browse resets the scroll offset and focuses Up. A failed read preserves the old folder. [Cancellation](../../../../internal/smsengine/gui/editor/import_picker.go) returns to the editor on a fresh import. [selectArtwork and applyImport](../../../../internal/smsengine/gui/editor/import.go) prepare and recheck the [project review](../../../../internal/smsengine/gui/editor/project/import.go). The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as File browser
    participant P as Project
    W->>B: Up by button or focused key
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

TestArtworkUpResetsNavigation passed at both sizes. TestBrowserFilteringAndScrolling covers a missing folder. TestImportCancelFailureAndSourceChange checks rejection after preview. All recorded manifest snapshots matched the initial or saved bytes at the appropriate step. The saved objects matched across sizes, including all 576 imported cells. The original sheet, its palette assignments, the source PNG, project B and private libraries stayed intact. Recordings use paced X11 frames and pointer rings.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Cover parent navigation from a scrolled child and immediate file selection. | gui/editor | Implemented | [Browser tests](../../../../internal/smsengine/gui/editor/file_browser_test.go) passed. |
| R02 | Workflow | Keep the existing parent hint and the return to the first row. Both routes made Study immediately visible. | gui/editor | Implemented | [Browser behavior](../../../../internal/smsengine/gui/editor/file_browser.go) verified in the recordings above. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “without approval for each control suggestion or recomendation” · Verified under standing authorization. Further comments can be recorded here.
