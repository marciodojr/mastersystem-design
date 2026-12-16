# M114 · Save

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed

## Process

Paint the bottom edge of a gem. Save the stroke, undo and redo it, then discard a later change and reopen the project.

## Starting point

Build `ef6adf5` with `go build -o /tmp/smsengine ./cmd/smsengine`. On Linux use private Xvfb displays, temporary homes and empty libraries. Copy the manifest and cmd folder of gotiles to A and gopickuproom to A/B. Hide Zenity to use the built-in picker. Run `/tmp/smsengine project open --library-dir LIB A`. Start in Tiles Editor with the single gem, Pencil, ink 1, clean history and no unsaved changes. Zoom in over the gem.

## Control

Top right **Save** beside Open folder. Both click and Ctrl+S invoke `project.save` when dirty. Test keyboard input outside text fields.

## Expected behavior

Only a successful write moves the saved position. A failed write keeps Save available and leaves the previous file intact. Undo and Redo cross that position without writing. Cancel preserves the draft. Discard preserves the saved stroke.

## Validation method

- S01 at 1160 × 820. Hover and try clean Save. Draw from (1,7) to (4,7). Deny writes on A, click Save, restore permission and retry. Repeat Ctrl+S while clean. Undo and redo. Add (2,0), cancel replacement, then discard into B and reopen A.
- S02 at 848 × 620. Try clean Ctrl+S. Draw the same stroke and save with Ctrl+S. Undo, redo and branch after another edit. Cancel close and then discard on close. Reopen A.
- Compare captured manifests with the original plus ink 1 only at indices 57–60. Check the untouched sources, B and library. Observe the footer and Save state at each boundary.

- S03 and S04 repeat a denied write and retry with the revised footer. Check a short destination at 1160 × 820 and a long one at 848 × 620. Compare the saved pixels and the full path in Log.
- S05 repeats the compact write failure after shortening the permission message. Check that the complete advice fits beside Unsaved.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | F02 confirms availability. S03 shows the full destination. S05 verifies the permission notice and the shortened path accepted in F03. |
| Undo | Pass | S01 frame 11 and S02 frame 9 remove the saved stroke and restore Unsaved. |
| Redo | Pass | S01 frame 12 and S02 frame 10 return to the saved position. S02 also rejects stale Redo. |
| Save | Pass | S01 covers failure and retry. S02 uses Ctrl+S. Both saved exactly four pixels and preserved history. |
| Discard changes | Pass | S01 replaces A with B and S02 closes A. Each cancels once before discarding and reopening A. |
| Runtime calls | Pass | The trace below matches the recorded disk transitions and the failure test. |
| Package imports | Pass | Direct imports checked with go list. Project storage has no desktop dependency. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 and S02 show the Save hint with Ctrl+S, the disabled state while clean and the Unsaved indicator after editing. The failure remains visible in S01. |
| Repeated work | A clean activation leaves the manifest modification time unchanged. The [regression test](../../../../internal/smsengine/gui/editor/project_history_test.go#L340) forces every extra write attempt to fail visibly. |
| Undo unit | Saving moves the saved position without recording an edit. One Undo removes the entire stroke. |
| Repeated activation | Save runs synchronously. Both input routes check dirty state. The test clicks Save and dispatches Ctrl+S immediately after retry without producing a new log entry. |
| Cancellation and focus | S01 and S02 cancel discard with Escape and return to the edited gem. The [shortcut path](../../../../internal/smsengine/gui/editor/workspace.go#L196) checks text focus before running shell commands. |

## Scenarios

### S01 — Fail, retry and replace at 1160 × 820

**Steps** Hover and click Save before editing. Draw the four pixels and hover again. Make A read-only for the application user, click Save, restore write access and retry. Press Ctrl+S, Ctrl+Z and Ctrl+Y. Paint the upper mark. Open B twice, cancelling the first discard and accepting the second. Relaunch A.

![Failed write, successful retry, Undo and Redo, then cancel and confirm project replacement](S01.gif)

**Result** Partial. The original manifest survived through frame 7. Save stayed enabled and the program logged “permission denied”. The footer stopped within the temporary filename. The retry in frame 8 saved only indices 57–60. Undo and Redo toggled Unsaved without rewriting A. Frame 18 retained the upper mark after cancellation. Frame 23 shows B and frame 24 reopens A with the saved bytes intact.

### S02 — Save by keyboard and discard on close at 848 × 620

**Steps** Hover Save and press Ctrl+S while clean. Draw the same stroke. Press Ctrl+S twice, then undo and redo. Paint the upper mark, undo it and paint the bottom-right corner. Try Redo. Close, cancel with Escape and close again. Accept discard and relaunch A.

![Keyboard save and history branching in the compact editor followed by close and reopen](S02.gif)

**Result** Pass. The first write in frame 7 saved the four pixels. A repeated shortcut left the saved state intact. Redo after branching did not restore the upper mark. Cancelling close preserved the replacement mark. Reopening after discard retained the saved file.

### S03 — Save to a short path at 1160 × 820

**Steps** With the footer changes on top of ef6adf5, paint (2,0), deny directory writes, click Save, restore write access and press Ctrl+S.

![Permission error followed by the complete saved manifest path](S03.gif)

**Result** Pass. Frame 4 shows the reason and Unsaved. Frame 5 shows the absolute path through A/smsengine.json. Only pixel 2 changed. S05 uses shorter error wording.

### S04 — Check a long path at 848 × 620

**Steps** Repeat S03 in a deep project directory containing spaces. Check the error, Unsaved and the final destination.

![The long destination fits but the first error wording clips](S04.gif)

**Result** Partial. The path retained its beginning and Gems/smsengine.json with three dots between them. The permission advice was truncated beside Unsaved. S05 repeats this case.

### S05 — Verify the compact correction at 848 × 620

**Steps** Repeat S04 with the shorter permission notice. Check the entire message before retrying.

![Compact permission notice and abbreviated project destination](S05.gif)

**Result** Pass. The complete notice and Unsaved fit. Ctrl+S saved only pixel 2. Both ends of the path remain visible. The [workspace test](../../../../internal/smsengine/gui/editor/project_history_test.go#L340) checks the full log destination. The [width test](../../../../internal/frontend/ui/status_test.go) covers Unicode and narrow bounds.

## Code and packages

[reportSave](../../../../internal/smsengine/gui/editor/workspace.go#L309) records the full destination and supplies a separate footer summary. [statusBar](../../../../internal/smsengine/gui/editor/shell.go#L20) requests middle truncation on success. [DrawStatusBar](../../../../internal/frontend/ui/status.go) measures the available width after allocating indicators.


The sequence follows the source. The recordings show the UI and file transitions. The [action](../../../../internal/smsengine/gui/editor/shell/ui/actions.yaml) and [binding](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml) share a command. [Shell drawing and clicks](../../../../internal/smsengine/gui/editor/shell/shell.go#L49) use the [workspace action handler](../../../../internal/smsengine/gui/editor/shell.go#L36). [reportSave](../../../../internal/smsengine/gui/editor/workspace.go#L309) logs the result.

```mermaid
sequenceDiagram
    actor U as User
    participant W as Workspace
    participant T as Tiles
    participant H as History
    participant P as Project
    U->>W: Click Save or press Ctrl+S
    alt Clean
        W-->>U: Disabled, no write
    else Dirty
        W->>T: Commit active gesture
        W->>H: Finish pending edit
        W->>P: Read current config
        W->>T: Snapshot graphics and layout
        W->>P: Save validated project config
        alt Write fails
            P-->>W: Error
            W-->>U: Keep Unsaved and allow retry
        else Rename succeeds
            W->>T: MarkSaved
            W->>H: MarkSaved
            W-->>U: Project saved
        end
    end
    U->>W: Undo or Redo
    W->>H: Move to adjacent edit
    H->>T: Restore via workspace adapter
    U->>W: Close or replace with edits
    W-->>U: Cancel keeps edits, discard keeps disk
```

[Workspace save](../../../../internal/smsengine/gui/editor/assets.go#L151) collects the project state. [SaveConfig](../../../../internal/smsengine/gui/editor/project/project.go#L135) writes a temporary file and renames it over the manifest. [History](../../../../internal/smsengine/history/history.go) records the saved position only after success. [Dialog handling](../../../../internal/smsengine/gui/editor/shell/dialog.go#L44) handles discard separately.

```mermaid
flowchart LR
    W[gui/editor] --> S[editor/shell]
    S --> I[frontend/interaction]
    W --> I
    W --> L[editor/logs]
    W --> F[frontend/ui]
    S --> F
    W --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    H --> E[edit]
    W --> P[editor/project]
    P --> R[romkit/rombuild]
    P --> O[os]
```

The [new test](../../../../internal/smsengine/gui/editor/project_history_test.go#L340) points the temporary directory at a regular file so failure is reproducible even for privileged processes. The recordings use actual directory permissions and the [capture helper](../../../../.agents/skills/validate-tiles-control/scripts/capture.py) with X11 events and a window close request. Captures are paced snapshots. Each run compared the manifest at every frame, checked its modification time after repeated saves and verified B, source files and the library.

```sh
e=internal/smsengine/gui/editor
go list -json ./$e ./$e/shell ./$e/tiles ./$e/project ./internal/smsengine/history
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./$e ./$e/project ./$e/shell ./$e/tiles ./internal/smsengine/history ./internal/frontend/ui -run 'Save|Discard|Search|History|FolderDialog|FitStatusMessage'
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Test failed Save, keyboard retry and duplicate activation without relying on filesystem permissions. | gui/editor | Implemented | [Regression test](../../../../internal/smsengine/gui/editor/project_history_test.go#L340) passed. S01 and S02 cover desktop routes. |
| R02 | Workflow | Lead with the cause in the footer, for example “Save failed — permission denied. Check folder access and retry.” Keep the full path in Log. | gui/editor | Implemented | [S05](S05.gif) fits the cause and folder advice beside Unsaved. The [log](../../../../internal/smsengine/gui/editor/workspace.go#L309) retains the underlying error. |
| R03 | Workflow | Show the saved project path, abbreviating long destinations. | gui/editor | Implemented | [S03](S03.gif) and [S05](S05.gif) show the [width-aware footer](../../../../internal/frontend/ui/status.go). |

## File review

The final frames of [S03](S03.gif) and [S05](S05.gif) show the full and shortened paths.

**Reviewer notes**

1. Save should indicate the also the full path for the project saved, we can crop the message if it passes a certain amount of characters with a "...".
2. About save availability it is clear after Undo and Redo.
3. The shortened path is ok.

**Feedback log**

**F01 · Reviewer note 1 · S03–S05 · R03**

> Save should indicate the also the full path for the project saved, we can crop the message if it passes a certain amount of characters with a "...".

Implemented. The footer uses the absolute manifest path and shortens the middle to the available pixel width. The Log retains the complete destination.

**F02 · Reviewer note 2 · S01 and S02**

> About save availability it is clear after Undo and Redo.

Confirmed. Save availability after Undo and Redo stays unchanged.

**F03 · Reviewer note 3 · S03 and S05 · R03**

> The shortened path is ok.

Accepted the compact footer. The full destination remains available in Log. No further change requested.
