# M114 · Open folder

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Feedback received. F01 implemented and recorded in S04–S07. Unprompted usability observations remain pending.

## Process

Switch projects after editing a tile. Keep the current edit on cancellation and discard only after explicit confirmation.

## Starting point

Revision `f021ea8` plus the shared desktop picker change. Linux on MARCIO-DIAS, EGL X11 in isolated Xvfb. Project A is a temporary Pickup gem tiles copy. Project B is a fresh Pickup Room copy. Both have independent manifests and use a disposable library. Start on tile 1 with no history and no pending edits.

## Control

**Open folder** in the top right runs `project.open_folder`. The shell has no keyboard shortcut for this action. A desktop picker owns input until it exits.

## Expected behavior

Cancel a directory selection and keep A. Choosing B after a stroke must prompt for discard. Cancelling that prompt preserves the stroke and its undo history. Confirming opens B without writing A. Invalid paths should allow correction. A folder switch creates no undo record.

## Validation method

Use the normal workspace entry point and real Zenity with xdotool at 1160 × 820 and 848 × 620. Record paced frames on a private Xvfb display so a separate chooser is visible. Compare manifest bytes. Test invalid paths, process failure and cancellation separately using a Linux chooser test double.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Partial | S01–S02 cover the native chooser. S04–S05 cover the built-in picker at both sizes. S06 checks path entry. Unprompted use awaits review. |
| Undo | Pass | After both cancellations Ctrl+Z removed one corner stroke and cleared Unsaved. |
| Redo | Pass | Ctrl+Y restored the corner and Unsaved before switching. |
| Save | Partial | Neither project was written. Explicit Save and failure recovery have separate [Tiles tab evidence](../114-tiles-tab/review.md#s02--fail-a-save-and-retry-at-1160--820). |
| Discard changes | Pass | S01, S02, S04 and S05 cancel once, then confirm. Both manifests stayed identical. Window close is a separate route. |
| Runtime calls | Pass | S01–S07 and the chooser tests exercise picker completion, cancellation, failure and replacement. |
| Package imports | Pass | Checked direct imports with Go list and the frontend dependency probe. |

## Scenarios

### S01 — Switch after a stroke at 1160 × 820

**Steps** Paint the upper left pixel white. Hover over Open folder, launch it and press Escape. Choose B and cancel the discard prompt. Undo and redo the stroke. Choose B again and confirm. Expect Pickup Room without saving A.

![The picker, the discard guard, undo and redo and the newly opened project](S01.gif)

**Result** Pass. The first chooser frame caught startup before GTK painted its contents. The later two launches show the directory list. A stayed dirty through both cancellations. Undo cleared Unsaved and Redo restored it. B opened on Tiles. Both files matched the clean copies.

### S02 — Repeat the switch at 848 × 620

**Steps** Repeat S01 with a new A and B at minimum width. Verify the action remains visible and the native chooser returns control to the correct window.

![Compact workspace retaining its edit through cancellation before switching](S02.gif)

**Result** Pass. The same dirty transitions and file checks passed. A preliminary input probe had typed past GTK autocomplete in a temporary directory. The recorded run used a single-letter child directory and checked the destination project name and files.

### S03 — Correct an invalid path at 848 × 620

**Steps** Start with a clean copy and no Zenity on PATH. Enter the path to A’s manifest instead of a directory. Check for an error, clear the field and enter B’s directory.

![The path field rejects a file and accepts the corrected project folder](S03.gif)

**Result** Pass. A remained open during correction. B opened without a discard prompt. Neither manifest changed. This recording predates F01. S06 shows how to reach the same path field now.

### S04 — Browse a project with Zenity unavailable at 1160 × 820

**Steps** With Zenity absent from PATH, paint one pixel in A. Open the browser, enter B, go Up and press Escape. Pick B again and choose Open folder. Cancel the discard prompt, undo and redo the pixel, then repeat and confirm.

![Browse, go Up, cancel, recover the pixel and switch projects](S04.gif)

**Result** Pass. Browsing listed directories only. The stroke survived both cancellations. Undo cleared Unsaved and Redo restored it. Confirming opened Pickup Room. Both manifests matched the original bytes.

### S05 — Browse and discard at 848 × 620

**Steps** Repeat S04 in a new copy at minimum size. Check that the current path, parent navigation, Cancel, Enter path and Open folder are all reachable.

![Compact folder picker and the discard guard](S05.gif)

**Result** Pass. The same controls remained visible. The destination opened only after confirmation and the two manifests stayed identical.

### S06 — Correct a manual path at 848 × 620

**Steps** In the built-in picker select Enter path. Try the manifest file, then correct it to B’s directory.

![Enter path, see the file error and open the correct directory](S06.gif)

**Result** Pass. The field started in A. The file was rejected and the corrected directory opened B. Neither project was written.

### S07 — Import artwork through the same picker at 848 × 620

**Steps** Add Artwork.PNG and notes.txt to a copy of A. Choose Import with Zenity unavailable. Select Artwork.PNG and cancel the preview.

![The shared picker filters files and opens the image review](S07.gif)

**Result** Pass. The browser included the PNG and directories, excluded notes.txt and the manifest, and opened the image preview. Escape returned to the original gem without a disk change.

## Code and packages

The [shared browser](../../../../internal/smsengine/gui/editor/file_browser.go) owns navigation, scrolling, focus, file filtering and hit targets. [Open folder](../../../../internal/smsengine/gui/editor/workspace_dialog.go) and [Import](../../../../internal/smsengine/gui/editor/import_input.go) decide what to do with a selection. [Browser tests](../../../../internal/smsengine/gui/editor/file_browser_test.go) cover keyboard input, stale paths, scrolling, filtering and the dirty-project guard. S04–S07 used the same revision with the fallback changes and isolated window captures.

[Shell actions](../../../../internal/smsengine/gui/editor/shell/ui/actions.yaml) route through [runShellAction](../../../../internal/smsengine/gui/editor/shell.go). The [workspace](../../../../internal/smsengine/gui/editor/workspace.go) polls the [desktop picker](../../../../internal/smsengine/gui/editor/desktop_picker.go) before normal input. The [folder controller](../../../../internal/smsengine/gui/editor/workspace_dialog.go) supplies the result to [ConfirmFolder](../../../../internal/smsengine/gui/editor/shell/dialog.go). Only the [workspace open operation](../../../../internal/smsengine/gui/editor/assets.go) replaces the current views. [History](../../../../internal/smsengine/gui/editor/history.go) remains available after cancellation.

The diagrams trace source code. The [Linux test](../../../../internal/smsengine/gui/editor/folder_picker_linux_test.go) verifies directory flags, exit statuses, the dirty guard and rejection before replacement. Run it with `go test -count=1 ./internal/smsengine/gui/editor -run 'Folder|DesktopChooser'` under Xvfb. The recordings used real Zenity with GTK portals disabled on an isolated display. Other operating systems were not exercised.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant Z as Zenity
    participant S as Shell
    participant P as Project
    participant B as Built-in browser
    W->>Z: Try directory chooser
    opt Unavailable or process failure
        W->>B: List directories in A
        B->>B: Browse folders without opening a project
        opt Enter path
            B->>S: Prefill current directory
        end
    end
    alt Cancelled
        W->>W: Resume A with history intact
    else Directory selected or path confirmed
        W->>S: ConfirmFolder
        opt A has edits
            S->>S: Ask to discard or cancel
        end
        opt Clean or explicitly confirmed
            S->>W: Open callback
            W->>P: Open B and prepare views
            P-->>W: Ready or error
            W->>W: Install B or retain A and report error
        end
    end
```

```mermaid
flowchart LR
    editor --> shell
    editor --> project
    editor --> history
    editor --> exec["os/exec"]
    shell --> ui["frontend/ui"]
    shell --> interaction["frontend/interaction"]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Share chooser startup and exit handling with Import. | Workspace | Implemented | [Desktop picker](../../../../internal/smsengine/gui/editor/desktop_picker.go) and both Linux chooser tests. |
| R02 | Workflow | Return directly to the current editor on cancellation of a picked replacement. | Shell | Implemented | [Dialog guard](../../../../internal/smsengine/gui/editor/shell/dialog.go) and S01–S02. |
| R03 | Workflow | Offer directory browsing when the desktop chooser cannot start. | Shell | Implemented | F01 · [Shared browser](../../../../internal/smsengine/gui/editor/file_browser.go) · S04–S07. |

## File review

Does cancelling a switch return you to the expected place? How should the fallback handle navigation when Zenity is unavailable?

**Reviewer notes**

1. Can we build a similar file picker component to use when Zenity is unavailable?

**Feedback log**

**F01 · Reviewer notes 1 · S03 · R03 · Implemented**

> Can we build a similar file picker component to use when Zenity is unavailable?

Requested a built-in picker when Zenity is unavailable. The [shared browser](../../../../internal/smsengine/gui/editor/file_browser.go) now supports folder navigation and artwork selection. S04–S07 cover the change. Follow-up for file review is to assess discoverability of Open folder versus Enter path.
