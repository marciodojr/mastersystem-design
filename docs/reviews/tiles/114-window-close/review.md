# M114 · Window close

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed

## Process

Close the editor with an unapplied artwork correction, with an unsaved drawing underneath that draft, and with only a project edit. Compare what survives cancelling and reopening.

## Starting point

Revision `3adb58a` plus the reviewed text input and folder dialog changes. Build with `go build -o /tmp/smsengine ./cmd/smsengine`. For each Linux Xvfb run, copy the gotiles manifest and cmd tree to A, use a fresh home and empty library and launch `/tmp/smsengine project open --library-dir LIB A`. Start with Tiles, Pencil, ink 1 and clean history. Generate the [backdrop pilot](../114-set-backdrop/review.md#starting-point) mark.png. A Zenity stand-in returns only that file.

## Control

The operating system window close request. Send WM_DELETE_WINDOW directly to the application on a private X11 display. The title bar itself is outside Xvfb coverage. The close prompt buttons are separate controls.

## Expected behavior

Check whether corrected drafts receive a warning and whether cancelling keeps them. Proposed usability criterion for review is to protect unsaved corrections until the user confirms losing them. Committed edits should prompt. Cancellation should preserve the stroke and its history. Explicit discard must leave the last save untouched.

## Validation method

- S01 at 1160 × 820. Correct an import without applying, undo and redo the correction, then close. Check for a warning and reopen A.
- S02 at 848 × 620. Paint a stroke, correct an import and close. Repeat the request and cancel. Check the draft and drawing, undo, redo and save. Restart to check the saved pixel.
- S03 at 1160 × 820. Save one stroke, add another, close and cancel. Undo and redo the second edit, close again and discard. Expect only the first stroke on disk.
- Use paced screenshots and compare manifest copies, source and library. Record process exit separately from reopening.
- S04 separately reopens the S02 project after its capture session ended at exit. Test fresh history and clean close.
- Run `EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run 'ImportBackdropIndependentOfInk|ImportSelectionHistory|ImportCancelFailureAndSourceChange|ImportReviewAndPlacement|TilesSaveFailureRetry|SheetSearchAndPaintShareHistory|WorkspaceTileSessionLifetime'`. These supporting checks passed. The close requests themselves were exercised in the desktop runs.
- Use the default Indexed preview and set green 03 as the backdrop. Frames are sampled states. A jump from an edit to a fresh project represents process exit and relaunch. No synthetic exit frames were added.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05–S07 resolve S01 and S02. S09 verifies untouched preview close. |
| Undo | Pass | S01 frame 8 undoes the backdrop before close. S02 and S03 undo the stroke after cancellation. |
| Redo | Pass | S01 frame 9 restores green. S02 and S03 restore the project stroke. |
| Save | Pass | S02 frame 15 and S03 frame 4 persist only index 2. S04 verifies reopening. [Failure and retry regression](../../../../internal/smsengine/gui/editor/project_history_test.go#L339) passed. |
| Discard changes | Pass | S03, S06 and S07 distinguish project, import and window discard. |
| Runtime calls | Pass | Observed prompts, exits and disk states agree with the source trace below. |
| Package imports | Pass | Direct imports verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S05 shows artwork only, S06 both kinds of changes and S03 project only. |
| Repeated work | S02 frames 10–11 show one stable prompt after two close requests. No save occurs until requested. |
| Undo unit | A backdrop change is one local step. A stroke is one project step. [Search and drawing history](../../../../internal/smsengine/gui/editor/sheet_test.go#L249) also covers branching. |
| Repeated activation | S02 repeats close while the prompt is open. S03 repeats it after cancelling. The application receives a window event, so the native close button and platform shortcut were not tested separately. |
| Cancellation and focus | Escape returns keyboard shortcuts to Tiles. S05 and S06 restore the import and its local history after cancelling close. S03 preserves project history. |

## Scenarios

### S01 — Corrected draft only at 1160 × 820

**Steps** Open mark.png, set backdrop 03, undo and redo. Request close without Apply. Check for a prompt and restart A.

![Green backdrop undone and restored before a silent exit and restart](S01.gif)

**Result** Fail. The process exited with status 0 without a prompt. A reopened with the original manifest. The green correction was lost.

### S02 — Corrected draft over a pending stroke at 848 × 620

**Steps** Paint (2,0), import mark.png, collapse Tile set and set backdrop 03. Request close twice and press Escape. Undo and redo the stroke, save and request close.

![Two close requests, one project prompt and Escape returning to the gem without the import](S02.gif)

**Result** Fail. Frame 9 shows the green correction. Frames 10–11 show only the project warning. Escape in frame 12 returns to the gem. The importer has already been cleared. The stroke survived and saved correctly. The clean exit returned status 0. The capture session ended before recording restart, covered in S04.

### S03 — Committed edits only at 1160 × 820

**Steps** Paint (2,0) and save. Add (7,7). Close and press Escape. Undo and redo the corner pixel. Close again, confirm discard with Enter and restart A.

![Project close cancellation, undo, redo and explicit discard before restart](S03.gif)

**Result** Pass. Cancelling kept both edits. The confirmed exit returned status 0. Only index 2 changed from ink 4 to 1 on disk. The saved file remained byte-identical after discard.

### S04 — Reopen the S02 project at 848 × 620

**Steps** Launch the same saved A in a new session. Zoom in, try Undo and Redo and request close.

![Saved gem reopened with fresh history](S04.gif)

**Result** Pass. The saved stroke remained and neither shortcut changed the drawing. Clean close returned status 0 without prompting. Across the runs the cmd trees and isolated libraries stayed unchanged.

### S05 — Keep a corrected draft at 1160 × 820

**Steps** Repeat S01, cancel window close and undo and redo the backdrop. Click the import footer Cancel and back out of that warning too. Undo the correction and close the restored preview.

![Draft warning, preserved green backdrop and local history, then import cancellation warning](S05.gif)

**Result** Pass. Frames 8 and 12 distinguish closing the window from dropping the import. Both cancellations retained the green preview. Undo restored the original preview and clean close succeeded without another warning.

### S06 — Keep both kinds of edits at 848 × 620

**Steps** Repeat S02. Request close twice, cancel, then use Escape to leave the import and Enter to confirm Discard import. Undo, redo and save the project stroke. Close and reopen A.

![Combined warning followed by draft-only discard and a saved drawing](S06.gif)

**Result** Pass. Frames 10–11 show one warning naming both changes. Frame 12 restores the draft. Frame 13 asks before dropping only the import. Only index 2 changed on disk, from ink 4 to 1 at frame 17.

### S07 — Confirm window close at 1160 × 820

**Steps** Correct the backdrop, request close and confirm with Enter. Restart the project.

![Explicit draft discard on exit and clean project after restart](S07.gif)

**Result** Pass. Exit occurred only after confirmation. The manifest remained byte-identical.

### S08 — Compact setup attempt at 848 × 620

**Steps** Zoom before opening an untouched preview.

![Setup stopped before the import opened](S08.gif)

**Result** Partial. The automation could not locate the zoomed tile boundary. No import or close was exercised. S09 omits the unnecessary zoom.

### S09 — Untouched preview at 848 × 620

**Steps** Import mark.png without changing it. Close the window and restart A.

![Unchanged import exits without a prompt and A reopens](S09.gif)

**Result** Pass. The process exited with status 0 and A was unchanged. All revised runs used the original isolated Xvfb setup and preserved the source trees and library.

## Code and packages

S01 and S02 show the former behavior. Now [requestClose](../../../../internal/smsengine/gui/editor/workspace.go#L120) checks [draft changes](../../../../internal/smsengine/gui/editor/import_draft.go#L95) separately from [unsaved project edits](../../../../internal/smsengine/gui/editor/workspace_dialog.go#L10). It compares the initial settings and current corrections, including hidden drafts. Viewing, zooming or choosing an ink alone does not count as an edit.

[Import Cancel and Escape](../../../../internal/smsengine/gui/editor/import_input.go#L256) use the same change check. [Dialog handling](../../../../internal/smsengine/gui/editor/shell/dialog.go#L44) calls [closeImport](../../../../internal/smsengine/gui/editor/import.go#L121) only for confirmed import discard. Window exit disposes the importer during [final cleanup](../../../../internal/smsengine/gui/editor/workspace.go#L290). The [regression tests](../../../../internal/smsengine/gui/editor/import_discard_test.go) check selection, local redo, Apply, project history, hidden drafts and unedited previews. Run `EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/... ./internal/frontend/ui ./internal/frontend/interaction ./internal/uigen`.

```mermaid
sequenceDiagram
    participant W as Window
    participant E as Editor
    participant D as Import draft
    participant S as Shell
    W->>E: Close window or cancel import
    E->>D: Check settings and corrections
    alt Window close
        E->>E: Check project edits too
        E->>S: Warn about draft, project or both if changed
    else Import cancellation
        E->>S: Warn only for changed draft
    end
    alt Warning cancelled
        S-->>E: Resume same session and history
    else Confirmed or no warning needed
        alt Import only
            E->>D: Drop draft and keep project
        else Window
            E-->>W: Terminate
            E->>D: Dispose on exit
        end
    end
```

Direct imports checked with `go list -json ./internal/smsengine/gui/editor{,/shell,/tiles} ./internal/frontend/ui`. The draft belongs to the editor package. Its local history uses edit, independently of the project history session.

```mermaid
flowchart LR
    E[gui/editor] --> S[editor/shell]
    E --> T[editor/tiles]
    E --> H[smsengine/history]
    E --> D[edit]
    E --> B[Ebitengine]
    S --> U[frontend/ui]
    S --> B
    T --> H
    T --> U
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Check for a changed import separately from project dirty state before dropping the importer. Defer disposal to confirmed exit. | editor | Implemented | [Change detection](../../../../internal/smsengine/gui/editor/import_draft.go#L95) checked in S05–S07 and S09. |
| R02 | Workflow | Show one warning naming what will be lost. Distinguish unapplied artwork, project edits and both together. Leave a clean unchanged preview free to close. | editor/shell | Implemented | [Dialog captions](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) shown in S03, S05 and S06. |
| R03 | Workflow | Cancel should return to the same import with its correction, selection and local history. Only explicit discard should lose it. | editor | Implemented | [Regression tests](../../../../internal/smsengine/gui/editor/import_discard_test.go) and S05–S06 verify cancellation and history. |

## File review

Review the artwork-only and combined warnings in S05 and S06 and the unchanged preview in S09.

**Reviewer notes**

1. Confirmation should be requested when canceling.

**Feedback log**

**F01 · Reviewer note 1 · S01 and S02 · R01–R03**

> Confirmation should be requested when canceling.

Implemented after F02. See [window close](S05.gif) and [Import cancellation](S06.gif).

**F02 · Chat clarification · S05–S09 · R01–R03**

> yes

Confirmed both actions should ask before discarding a changed draft. The [window handler](../../../../internal/smsengine/gui/editor/workspace.go#L120) and [Import handler](../../../../internal/smsengine/gui/editor/import_input.go#L256) now share the check. [S09](S09.gif) verifies silent close when unchanged.

**F03 · Chat approval · S05–S09 · R01–R03**

> approved, continue

Approved confirmation on window close and Import Cancel or Escape. All suggestions are implemented.
