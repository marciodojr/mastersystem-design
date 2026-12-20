# M119 · Import rail

[Checklist](../../../milestones/tiles-control-checklist.md#m119) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Start in Tiles, choose an image from the Import rail, make one indexed correction, apply the review as a new set and check the saved result after reopening.

## Starting point

Revision c505f467, Linux X11 with EGL_PLATFORM=x11 on separate Xvfb displays. Each run has a private library, settings directory and a disposable gotiles project A with gopickuproom nested at A/B. Start clean on the original 1 × 1 set with no selection, import draft or history. Exclude native file pickers from PATH to exercise the built-in picker. Study.png is a 17 × 17 RGBA test pattern. Repeat an 8 × 8 motif with a transparent border, white diagonal and blue interior to the right and bottom edges.

## Control

Tiles → left rail → Import, the fourth button. Check the fresh entry and retry after Escape. The [bottom action](../118-set-import-artwork/review.md) and replacement of an existing draft have separate reviews.

## Expected behavior

Hover should identify the action. Clicking should open one picker at A. Escape should return to Tiles. Choosing Study.png should identify the source, open an editable review and leave the project unchanged. Only Apply adds a set. Undo and Redo should operate on the correction before Apply and on the whole import afterwards. Preserve the source, original sheet, palette assignments, B and the library.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 use paced X11 captures with pointer rings. Hover, open, cancel, retry and choose Study.png. Correct pixel (96, 96), undo and redo. Apply, undo and redo. Deny the first write in S01 and retry. Save, save again, undo, branch on the original and try Redo. Cancel discard, verify input and discard through Close in S01 or Open in S02. Reopen A and inspect Study. Compare the saved manifests with an independent workspace run, including the accepted preview. Probe repeated input, focus changes and rejected Apply separately.

S03 at 1160 × 820 and S04 at 848 × 620 add twelve image copies named Frame01.png through Frame12.png. Double-click the rail at (54, 350). The picker should wait for a deliberate selection even with a file in row eight under the pointer. Verify no change on disk.

S05 at 1160 × 820 and S06 at 848 × 620 repeat the populated-folder double-click after the fix. Verify that the picker waits, deliberately choose Frame01.png and confirm that the draft opens without writing the project.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05 and S06 kept the picker open on double-click and accepted Frame01.png when chosen. |
| Undo | Pass | The first Undo reversed the draft correction. One Undo after Apply removed the entire set. |
| Redo | Pass | Redo restored the correction and later restored Study. A new edit after Undo replaced the import branch. |
| Save | Pass | S01 retained Unsaved after permission denial. Retry and S02 persisted the accepted 24 × 24 sheet. A second Save left identical bytes. |
| Discard changes | Pass | Both discard prompts returned input on Escape. Close and Open preserved the saved import on disk. |
| Runtime calls | Pass | Workspace dispatch probes measured picker state, selected file, history, dirty state and all reopened cells. |
| Package imports | Pass | Verified the direct edges below with go list for editor, editor/tiles and editor/project. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Hover reads “Choose an image to convert to tiles”. The picker opens at A. The review shows Study, Indexed and 192 × 192 px. |
| Repeated work | Twenty idle dispatches retained one picker and no project edit. With a short list, a second click over empty space kept that picker. |
| Undo unit | TestRail119 checked draft history and one project import. TestSheetSearchAndPaintShareHistory checks both orders of search and painting. |
| Repeated activation | Clicks 315 ms apart opened a file in S03 and S04. Repeating the gesture in S05 and S06 left the choice pending. The probe identified row eight at y = 326–358. |
| Cancellation and focus | Escape returned to Tiles. TestImportRailAndWorkspaceNavigation checks mode and workspace switches. TestNativePickerKeepsCurrentTilesView checks a simulated native picker. A real OS picker was outside these Xvfb runs. |

## Scenarios

### S01 — Import, correct and reopen at 1160 × 820

**Steps** Open from the rail, cancel and reopen. Select Study.png and correct (96, 96). Undo and redo before and after Apply. Deny the first write, restore access and retry. Save again, undo, select all, delete and try Redo. Cancel Close, press M, close again and discard. Reopen Study.

![Rail entry, correction, history, denied Save and reopening](S01.gif)

**Result** Pass. The first failed write retained the original bytes and Unsaved. Retry persisted exactly two sets. All 576 Study cells matched the accepted preview after reopening.

### S02 — Import and replace the project at 848 × 620

**Steps** Repeat the rail and correction sequence. Save twice, branch after Undo and try Redo. Open B, decline discard and press M. Repeat Open and accept discard. Test M in B and reopen Study in A.

![Compact import and recovery through project replacement](S02.gif)

**Result** Pass. The saved project matched the independent workspace result. Reopening showed the full 24 × 24 drawing. B, both source images and the libraries stayed unchanged.

### S03 — Double-click over a populated file row at 1160 × 820

**Steps** Add the twelve copies described above. Double-click Import without moving. Wait for the picker to settle. Expect the file list to await a choice.

![The second press opens Frame07 on the wide desktop](S03.gif)

**Result** Fail. Frame07.png opened as a draft. No Apply or write occurred.

### S04 — Repeat the double-click at 848 × 620

**Steps** Use the same populated folder and click timing on the compact desktop. Check that no file has opened.

![The second press opens Frame07 on the compact desktop](S04.gif)

**Result** Fail. Frame07.png also opened at compact size. No project history or dirty state appeared in the matching probe.

### S05 — Wait for a deliberate file choice at 1160 × 820

**Steps** Double-click Import with Frame07.png beneath the pointer. Move away, inspect the picker and click Frame01.png.

![Double-click leaves the list open until Frame01 is selected](S05.gif)

**Result** Pass. The picker remained open through frame 4. The deliberate choice opened the Frame01 review. All six project snapshots and all PNGs were unchanged.

### S06 — Wait for a deliberate file choice at 848 × 620

**Steps** Double-click Import with Frame07.png beneath the pointer. Move away, inspect the picker and click Frame01.png.

![Double-click leaves the list open until Frame01 is selected](S06.gif)

**Result** Pass. The picker remained open through frame 4. The deliberate choice opened the Frame01 review. All six project snapshots and all PNGs were unchanged.

## Code and packages

The [rail hit test](../../../../internal/smsengine/gui/editor/tiles/modes.go) invokes the [registered callback](../../../../internal/smsengine/gui/editor/assets.go). [startImport](../../../../internal/smsengine/gui/editor/import.go) finishes pending Tiles history and opens the [picker](../../../../internal/smsengine/gui/editor/import_picker.go). When a mouse click opens the built-in picker, startImport arms the shared [DismissClick filter](../../../../internal/frontend/interaction/click.go). The workspace [dispatch method](../../../../internal/smsengine/gui/editor/workspace.go) filters the second press and its release before routing input to [updateImport](../../../../internal/smsengine/gui/editor/import_input.go). A click elsewhere or keyboard input reaches the [file browser](../../../../internal/smsengine/gui/editor/file_browser.go) immediately. Resuming a draft and opening a native picker bypass this step.

[ReviewArtwork](../../../../internal/smsengine/gui/editor/project/import.go) creates the proposed graphics. [Draft history](../../../../internal/smsengine/gui/editor/import_draft.go) owns corrections. Apply rechecks the file and plan before recording a project edit. The sequence follows source inspection. The probe measured state at input boundaries.

```mermaid
sequenceDiagram
    participant T as Tiles rail
    participant W as Workspace
    participant B as Built-in picker
    participant P as Project
    T-->>W: Import callback
    W->>B: Browse project folder
    alt Escape
        B-->>W: Close fresh draft
    else Nearby second press
        W->>W: Filter through release and keep picker open
    else Deliberate file choice
        B-->>W: Select path
        W->>P: ReviewArtwork
        P-->>W: Indexed result or error
        opt Valid preview
            W->>W: Correct, undo and redo in draft
            W->>P: Revalidate on Apply
            alt Inputs changed
                W->>W: Reject without project changes
            else Plan matches
                W->>T: Install and reveal set
                W->>W: Record one import, undo or redo
                W->>W: Save or retry, discard later branch
            end
        end
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> P[editor/project]
    W --> H[smsengine/history]
    T --> H
    T --> I[frontend/interaction]
    W --> I
    P --> A[romkit/artwork]
    P --> S[romkit/tileset]
```

### Supporting checks

All 66 original manifest snapshots matched the expected bytes. The two saved objects matched separately dispatched imports at the corresponding sizes. The temporary probe compared every reopened tile with its planned pixels. All PNG copies, the nested project and private libraries were unchanged. Focused [rail, navigation, source rejection and history tests](../../../../internal/smsengine/gui/editor/import_test.go), [browser tests](../../../../internal/smsengine/gui/editor/file_browser_test.go) and [hint tests](../../../../internal/smsengine/gui/editor/tiles/set_actions_test.go) passed.

The [workspace regression](../../../../internal/smsengine/gui/editor/import_test.go) failed before the fix and passed afterwards at both sizes. It checks the populated row, cancellation, immediate selection elsewhere and unchanged history. The test also exposed a lost click immediately after Escape. Closing Import now retains pointer capture only while the left button is held. The retry passed without an idle frame. Keyboard and simulated native-picker tests also passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Reuse [DismissClick](../../../../internal/frontend/interaction/click.go) when a mouse press on the rail opens the built-in picker. Keep immediate clicks elsewhere and keyboard selection available. | gui/editor | Implemented | [S05](S05.gif) and [S06](S06.gif) verified the [picker opening change](../../../../internal/smsengine/gui/editor/import.go). |
| R02 | Code | Add a workspace regression with a file under Import at both sizes. Check the second press and release, then deliberate selection, cancellation and clean history. | gui/editor | Implemented | [TestImportRailDoubleClickWaitsForFile](../../../../internal/smsengine/gui/editor/import_test.go) passed at both sizes. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Reused the workspace filter when opening the built-in picker and added regression coverage.
