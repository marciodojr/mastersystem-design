# M118 · Set · Import artwork (`artwork`)

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure) · [Editor rail](../115-editor-rail/review.md)

**Review status** Follow-up verified

## Process

Start importing Study.png from one entry point and resume from the other. Correct a pixel, apply once, save and reopen the new tile set.

## Starting point

Revision feb2d48f with local changes through Saved set layout. Linux X11 under private Xvfb displays. Each run uses a disposable gotiles A, nested gopickuproom B, private settings and library. Start on the original 1 × 1 set with no selection, draft, changes or history. Study.png is the 16 × 16 grayscale PNG from the workspace test fixture. PATH excludes desktop pickers to exercise the built-in browser.

## Control

Tiles → Project tile sets → Import artwork (artwork), the first icon in the bottom action row. Compare the left Import button. Hover and click both with and without a hidden review. Escape cancels file selection. Editor hides the review. Apply commits.

## Expected behavior

Either route opens the same picker or resumes the same hidden draft. No project mutation until Apply. Draft Undo and Redo preserve the source. One project Undo removes the imported set and Redo restores it. Save should persist only the intended set and associated data. Discard must preserve the saved import.

## Validation method

S01 at 1160 × 820 starts with the bottom icon. S02 at 848 × 620 starts on the rail. Cancel the picker, switch routes, select Study.png, correct a pixel, hide and resume from each route. Undo and redo the correction, Apply, undo and redo the import, save and repeat Save. S01 denies the first write. Undo, branch by clearing the original drawing and try Redo. Cancel discard once, then discard via Close or opening B. Reopen A and inspect Study. Compare snapshots with the original and saved files. Capture discrete X11 frames paced at 800 ms.

S03 (1160 × 820) and S04 (848 × 620) verify the revised fresh hint on both controls. Correct a pixel, hide the draft and check both resume hints. Switch routes again, apply, undo and redo.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both controls open the built-in picker. Both show “Resume artwork import” with a hidden draft. S03 and S04 verify the same fresh hint on both controls. |
| Undo | Pass | Draft Undo reverses the correction. After Apply a single project Undo removes Study and returns to the original set. |
| Redo | Pass | Draft Redo restores the correction. Project Redo restores Study. Clearing the original after Undo replaces that branch. |
| Save | Pass | S01 preserves the original bytes on permission failure. Both saves and repeat saves produce the same project with one Study set. |
| Discard changes | Pass | Both routes drop the later clear and preserve the saved import. A reopens with the original drawing and Study intact. |
| Runtime calls | Pass | The two paths converge in openImport. A workspace probe verified the same draft instance, correction and history across both paths. |
| Package imports | Pass | Checked direct imports with go list. The workspace supplies a callback to Tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The picker replaces the editor for a fresh import. A hidden review opens directly with the correction. |
| Repeated work | Each resume calls previewImport to recheck the current project. The same draft survives both transitions. Hovering does not open a second picker. |
| Undo unit | No project change before Apply. The correction has its own draft step. The applied set is one project edit. Shared search and paint history tests passed. |
| Repeated activation | TestDockSetActions holds the click for three updates and checks one callback. Clicking Import within a visible review follows the separate Replace path. |
| Cancellation and focus | Escape returns from the initial picker to Tiles. Editor hides the review. Draft shortcuts still work after resuming and project shortcuts work after Apply. |

## Scenarios

### S01 — Start in Project tile sets at 1160 × 820

**Steps** Hover and click the bottom Import artwork icon, then press Escape. Use the left Import button to open Study.png. Correct the center pixel, return to Editor and resume from the bottom. Undo and redo the correction, hide and resume from the left. Apply, undo, redo, deny Save and retry. Repeat Save. Undo, clear the original, try Redo, cancel Close, then close with discard. Reopen A and select Study.

![Bottom entry, rail selection, draft recovery and Close](S01.gif)

**Result** Pass. The bottom button opens the same file list and resumes the corrected draft. The failed save retains the unsaved import. The successful retry persists Study once with the correction at (96, 96).

### S02 — Start on the left rail at 848 × 620

**Steps** Reverse the order of the entry points. Cancel the first picker, open Study.png from the bottom and resume through each route. Repeat the history checks and save in a writable folder. Branch after Undo, cancel opening B, then discard by opening B. Reopen A and inspect Study.

![Compact rail entry, bottom selection and project replacement](S02.gif)

**Result** Pass. The same 24 × 24 tile set was saved. The original sheet, palette assignments, Study.png, B and the private library were unchanged.

### S03 — Shared labels at 1160 × 820

**Steps** Hover the bottom icon, open and cancel the picker. Hover the rail button and open Study.png. Correct a pixel, hide the review, then hover and resume from the bottom. Undo and redo the correction. Hide and resume from the rail, then apply, undo and redo.

![Wide fresh and resume labels on both routes](S03.gif)

**Result** Pass. Both fresh hints say “Choose an image to convert to tiles”. Both hidden-draft hints say “Resume artwork import”. Study returns after Redo without saving to disk.

### S04 — Shared labels at 848 × 620

**Steps** Repeat S03 starting on the rail. Select the image from the bottom action row and inspect each label while switching between routes.

![Compact fresh and resume labels on both routes](S04.gif)

**Result** Pass. Both labels fit at the compact width. The corrected draft survives both switches and the import is a single project edit.

## Code and packages

The [bottom action row](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) dispatches [setAction](../../../../internal/smsengine/gui/editor/tiles/browser.go). The [rail and bottom button](../../../../internal/smsengine/gui/editor/tiles/modes.go) use openImport. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) registers startImport and the hidden-state callback. The following trace is based on the handlers, with the outcomes verified by the recordings and tests.

```mermaid
sequenceDiagram
    participant T as Tiles
    participant W as Workspace
    participant P as Picker
    participant R as Artwork review
    participant H as Project history
    alt Bottom icon
        T->>T: sheetList then setAction
    else Left rail in Editor
        T->>T: clickMode
    end
    T->>W: openImport invokes startImport callback
    W->>H: Finish any prior Tiles edit
    alt Hidden review
        W->>R: Unhide and preview existing draft
    else Fresh import
        W->>P: chooseArtwork
        alt Escape
            P-->>W: cancelArtworkPicker and closeImport
        else Select file
            P-->>W: selectArtwork
            W->>R: previewImport
        end
    end
    opt Apply a visible review
        W->>R: Recompute plan and check Matches
        alt Changed or invalid
            R-->>W: Leave project unchanged
        else Valid
            W->>T: PrepareRestore, commit and reveal set
            W->>H: RecordImport
            W->>W: closeImport
        end
    end
```

[Picker cancellation](../../../../internal/smsengine/gui/editor/import_picker.go), [input](../../../../internal/smsengine/gui/editor/import_input.go), [draft history](../../../../internal/smsengine/gui/editor/import_draft.go), [Apply](../../../../internal/smsengine/gui/editor/import.go) and [review comparison](../../../../internal/smsengine/gui/editor/project/import.go) are separate from the entry buttons. Arrows below show direct imports only.

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> P[editor/project]
    W --> H[smsengine/history]
    W --> A[romkit/artwork]
    P --> A
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
```

### Supporting checks

- [Dock actions and hint tests](../../../../internal/smsengine/gui/editor/tiles/set_actions_test.go) and [workspace import tests](../../../../internal/smsengine/gui/editor/import_test.go) passed. The latter cover rail navigation, draft correction, picker cancellation, changed inputs, replacement and project Redo. Desktop runs exercised the built-in picker. TestNativePickerKeepsCurrentTilesView supplied a simulated desktop picker.
- A temporary workspace test at both sizes dispatched clicks to both routes. It checked draft identity, one correction, one draft history entry, no project Undo before Apply and exactly one after Apply. The first probe called cancellation directly and skipped the pointer release. Repeating with Escape and an idle input frame passed.
- Parsed saved manifests matched the probe and each other. Only tiles changed. All original slots, sets, sheet data and patterns matched. The new sheet contains 576 positions. Cell 300 points to pattern 6 whose first pixel is index 1. Frame snapshots were compared with the original and saved bytes. Save retry, discard, Close and shared history tests passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a workspace regression that starts through one route and resumes a corrected draft through the other in both directions. | editor | Implemented | [TestImportArtworkAcrossEntryPoints](../../../../internal/smsengine/gui/editor/import_test.go) verifies both routes, correction history, Apply, Undo and Redo at both sizes. |
| R02 | Workflow | Give both fresh entry points the same hint, “Choose an image to convert to tiles”. Keep “Resume artwork import” for hidden drafts and describe both routes in the manual. | editor/tiles | Implemented | [Shared hint](../../../../internal/smsengine/gui/editor/tiles/modes.go) verified in S03 and S04. The [manual](../../../user-manual.md) describes both entry points. |

## File review

S03 and S04 show the shared labels. S01 and S02 retain the original behavior for comparison.

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement” · Approved R01 and R02. Added the cross-route test, shared the existing Import hint and updated the manual. Verified both states in S03 and S04.
