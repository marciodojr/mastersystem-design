# M114 · Project folder field

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed

## Process

Type the destination of a project switch. Correct a path, cancel once to keep editing, save a stroke and reopen after discarding a later change.

## Starting point

Build `3adb58a` with `go build -o /tmp/smsengine ./cmd/smsengine`. For each run use a private Linux Xvfb display, home and library. Copy the manifest and cmd directory of gotiles into A and gopickuproom into A/B. Hide Zenity from the application PATH. Launch `/tmp/smsengine project open --library-dir LIB A`. Start in Tiles with the gem, Pencil, ink 1 and no edits. Zoom in.

## Control

**Open folder → Enter path → Project folder**. The built-in browser passes its current directory to the focused single-line field. Test pointer positioning, navigation, selection, replacement, Enter and Escape.

## Expected behavior

Ctrl+A selects the entire path without deleting it. A click positions the caret under the pointer. Typing changes only the proposed directory. Project shortcuts cannot mutate the drawing from this modal. Cancel preserves the edit and its history. Opening B requires confirmation while dirty. Only saved pixels survive discard.

## Validation method

- S01 at 1160 × 820. Paint (2,0), open the field, try Ctrl+A, type B, try history shortcuts and cancel replacement. Exit the field, undo and redo the mark, save it and add (7,7). Enter B again, discard and reopen A. Only pixel 2 should change on disk.
- S02 at 848 × 620. Click near the start of A, type a marker and inspect its position. Correct the path, try a file, then cancel. Paint, undo, redo and save. Add another mark, cancel close and then discard on close. Check A after reopening.
- S03 and S04 repeat selection at both sizes after the fix. Select the full path, click within it, drag across a substring and replace it. Enter B and cancel twice. Check the original mark with Undo and Redo.

Use X11 keyboard and mouse events with the [capture helper](../../../../.agents/skills/validate-tiles-control/scripts/capture.py). Frames show settled states with a ring over pointer targets. Compare the entire manifest before and after Save and after each later action. For the separate write failure and retry check, see [Save S05](../114-save/S05.gif). This field must leave that write path untouched.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03 and S04 verify both fixes. See [F03](#file-review) for approval. |
| Undo | Pass | S01 frame 14 removed the mark in one step after both cancellations. |
| Redo | Pass | S01 frame 15 restored the mark and Unsaved. |
| Save | Pass | S01 frame 16 saved only index 2. No directory text entered the manifest. |
| Discard changes | Pass | S01 switches to B after cancelling once. S02 cancels and confirms close. Only the saved mark survives. |
| Runtime calls | Pass | The two visible editing problems follow the field handler below. The new test covers shortcut isolation and cancellation. |
| Package imports | Pass | Verified the direct edges with go list. The shell has no dependency on the project storage package. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 frames 5–8 show the prefilled path, “Edit field · Project folder” hint, empty field and replacement. |
| Repeated work | The handler edits the proposed string only. No filesystem check runs while typing. |
| Undo unit | S01 frames 9–10 leave the proposed path and the stroke intact. A project undo step belongs to the drawing. |
| Repeated activation | Two visits in S01 start with A. Only accepting the discard prompt switches to B. The [dialog dispatch test](../../../../internal/smsengine/gui/editor/ui_config_test.go#L216) checks single delivery of text. |
| Cancellation and focus | S01 frame 12 returns to the typed B path. A second Escape returns to the edited gem. |

## Scenarios

### S01 — Type a destination without disturbing a stroke at 1160 × 820

**Steps** Paint the upper mark and hover the prefilled path. Press Ctrl+A, type B, press Ctrl+Z and Ctrl+Y, then Enter. Press Escape twice. Undo and redo the stroke, save, add a second mark, enter B again and accept discard. Reopen A.

![Select All clears the path, cancellation returns to the proposed directory and the original stroke remains undoable](S01.gif)

**Result** Fail. Frame 7 shows an empty field immediately after Ctrl+A. Typing B still worked. Both history shortcuts stayed inside the dialog. Only the saved upper mark remained on disk after switching to B and reopening A.

### S02 — Correct a path in the middle at 848 × 620

**Steps** Open Enter path and click within the directory name. Type x, then Ctrl+A and the path to A’s manifest file. Submit the file and dismiss the error. Paint the upper mark, undo, redo and save it. Paint the lower mark and close twice, cancelling first and discarding second. Reopen A.

![A click inside the path followed by x appends the character at the end](S02.gif)

**Result** Fail. Frame 6 shows the click inside the path with the caret still at the end. Frame 7 appends x after A. Frame 8 repeats the Select All problem. Submitting a file kept the field open for correction. Cancelling returned to A.

### S03 — Select and replace part of a path at 1160 × 820

**Steps** With the selection changes applied, paint the upper mark and open Enter path. Press Ctrl+A, click inside the path and drag across part of it. Type x. Select all again and type the destination. Press Enter, cancel twice, then undo and redo the mark.

![The full path stays selected, a drag selects a substring and typing replaces that selection](S03.gif)

**Result** Pass for selection and cancellation. Frame 7 highlights the intact path. Frame 8 positions the caret at the click. Frames 9–11 show the drag, release and replacement. Frame 13 captured only through the final slash. The destination was cancelled before opening. Frames 17 and 18 undo and redo the mark. No manifest change.

### S04 — Repeat at 848 × 620

**Steps** Repeat S03 at compact width. Check the selection, replacement and the path retained after cancelling the discard prompt.

![Compact field preserves Select All, drag and replacement, then returns to the original drawing](S04.gif)

**Result** Pass. Only the selected characters changed. The next Ctrl+A highlighted the edited value. The typed destination ended in A/B. Cancellation retained the stroke and its history. The project file stayed unchanged.

## Code and packages

The [dialog definition](../../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) binds the field to `workspace.folder`. [updateFolderBrowser](../../../../internal/smsengine/gui/editor/workspace_dialog.go#L74) transfers the browsed folder into the dialog. [dispatch](../../../../internal/smsengine/gui/editor/workspace.go#L141) returns after handling the dialog, before project commands. [editFolderPath](../../../../internal/smsengine/gui/editor/shell/dialog.go#L71) uses [EditTextInput](../../../../internal/frontend/ui/text_input.go#L86) to map pointer positions to rune indices before [TextInput.Edit](../../../../internal/frontend/interaction/text_input.go) handles keyboard input. The field owns validation and the proposed value.

The sequence is a source trace. The recordings establish visible behavior and file changes. The [regression test](../../../../internal/smsengine/gui/editor/file_browser_test.go#L156) verifies Unicode replacement, shortcut isolation, refocus and the absence of a new directory or history step after cancellation.

```mermaid
sequenceDiagram
    actor U as User
    participant W as Workspace
    participant S as Shell
    participant F as TextInput
    participant P as Project
    U->>W: Enter path
    W->>S: Open FolderDialog with current path
    S->>F: Focus at end
    U->>W: Edit path
    W->>S: UpdateDialog
    alt Ctrl+A
        S->>F: Select all without changing the path
    else Other editing
        S->>F: Resolve pointer selection and edit
        F-->>S: Proposed path
    end
    alt Escape
        S-->>U: Return to unchanged editor
    else Enter
        S->>S: ConfirmFolder
        alt Empty
            S-->>U: Show validation error
        else Dirty and cancelled
            S->>F: Refocus proposed path
        else Clean or discard confirmed
            S->>W: Open callback
            W->>P: Open directory
            P-->>W: Project or error
            W-->>U: Switch or return to field for correction
        end
    end
```

The shell calls the workspace through its [Open callback](../../../../internal/smsengine/gui/editor/shell/state.go). The [workspace](../../../../internal/smsengine/gui/editor/assets.go#L24) installs a new project and resets history only after successful preparation. The [save path](../../../../internal/smsengine/gui/editor/assets.go#L149) runs separately after leaving the modal. The graph shows direct imports checked with Go tooling.

```mermaid
flowchart LR
    W[gui/editor] --> S[editor/shell]
    W --> P[editor/project]
    W --> H[smsengine/history]
    W --> I[frontend/interaction]
    S --> I
    S --> UI[frontend/ui]
    UI --> I
```

```sh
e=internal/smsengine/gui/editor
go list -json ./$e ./$e/shell ./internal/frontend/ui
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./$e -run 'Folder|DispatchDialogInput|TilesSaveFailureRetry|TilesHistoryStatus'
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Use the shared text pointer and edit handlers. Remove the folder-specific clearing shortcut. | editor/shell | Implemented | [Field handler](../../../../internal/smsengine/gui/editor/shell/dialog.go#L71). [Unicode selection test](../../../../internal/smsengine/gui/editor/file_browser_test.go) and S03–S04 passed. |
| R02 | Workflow | Ctrl+A should highlight the path and preserve it until the user types or deletes. Clicking within a path should allow a correction there. | editor/shell | Implemented | [S01](S01.gif) frame 7 and [S02](S02.gif) frames 6–8. Verified with [S03](S03.gif) and [S04](S04.gif). |

## File review

Frames 7–11 in [S03](S03.gif) and [S04](S04.gif) show the approved selection and replacement behavior.

**Reviewer notes**

1. Ctrl+A should select the existing path this is valid for all text fields.
2. Clicks and drags should be like they are in Tiles search.

**Feedback log**

**F01 · Reviewer note 1 · S01 and S03 · R01**

> Ctrl+A should select the existing path this is valid for all text fields.

Implemented. Removed the destructive shortcuts from the folder and sheet name fields. Shared text editing also handles actor and sound drafts. Regression tests cover [tile names](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [actors](../../../../internal/smsengine/gui/editor/actor_controls_test.go), [sound](../../../../internal/smsengine/gui/editor/sound/text_input_test.go) and the folder field.

**F02 · Reviewer note 2 · S02 and S04 · R02**

> Clicks and drags should be like they are in Tiles search.

Implemented using the same pointer handling as [Tiles search](../../../../internal/smsengine/gui/editor/tiles/search.go). The field uses its drawn glyph positions for clicks and drag ranges. S03 and S04 verify this in the folder dialog.

**F03 · Chat approval · S03 and S04 · R01 and R02**

> it is good.

Approved the revised Select All, caret placement and drag selection behavior. Both suggestions are implemented. No follow-up requested.
