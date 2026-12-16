# M114 · Undo

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed

## Process

Correct a mistaken Pencil stroke on the pickup gem while keeping earlier work. Check the saved version after recovery or discard.

## Starting point

- Revision `c43264a` on Linux, private Xvfb display, unchanged executable sources. Build with `go build -o /tmp/smsengine ./cmd/smsengine`. Copy the manifest and cmd directory of `romkit/examples/gotiles` into A and those of `gopickuproom` into A/B. Use a disposable home and empty library.
- Open A in Tiles → Editor with Pencil and ink 1. Default Tile Set is a 1 × 1 sheet with ID 1 at slot 0, palette 0. No room. Start clean with empty history.

## Control

The left hooked Undo arrow in the top editing toolbar, immediately before Redo. Use a click or Ctrl+Z on the canvas or in Search tile sets. Focus changes preserve the order of query edits and strokes. Expect no action with empty history or while a modal owns input.

## Expected behavior

One release commits one stroke. Undo restores all its pixels and the prior dirty state. Redo restores them until a new edit branches. Only a successful Save moves the saved position. Failed writes and cancelled dialogs must preserve history. Sheet links, palette, source and the other project must stay unchanged.

## Validation method

Paced window captures with a yellow pointer ring for pointer actions. Compare the manifest at each frame against the initial bytes and compare decoded values after saving. Check the toolbar, artwork and status at each step.

- S01 at 1160 × 820. Try empty Undo, draw two strokes, undo just the last, redo, force a failed save by making A read-only, retry, undo and redo across Save and reopen.
- S02 at 848 × 620. Repeat unavailable and keyboard Undo, undo a second stroke, branch and try Redo. Verify that the old stroke stays absent.
- S03 at 1160 × 820. Exercise Cancel and Discard on replacement after Undo and Redo. Verify B and reopen A.
- S04 at 848 × 620. Cancel close, check Undo and Redo, discard and reopen A.
- S05 repeats replacement at 1160 × 820 with the built-in chooser after the desktop picker timeout.
- S06 repeats branching at 848 × 620 with settled pointer input and checks exact pixel indices.
- S07 and S08 repeat Save → Undo → Redo at 1160 × 820 and 848 × 620 on c43264a with the F01 workspace change. Use toolbar buttons and shortcuts respectively. Verify the new footer text, dirty marker and unchanged saved bytes.
- S09 repeats S07 after Ctrl+S left the fixture unsaved. Click Save and wait for the file before testing Undo.
- S10 and S11 test R03 with the release fix at 848 × 620 and 1160 × 820. Press (1,7), jump directly to (4,7) and release. Check four pixels, one Undo, one Redo and the saved file.

S12–S13 resume at `46dff0b` with the new shared history and icon artwork. The only local change at startup is this review plan. Use the same clean fixture, Pencil and ink. Start with an empty query and no history. Hover and try the unavailable button before editing. Type Def rapidly and pause. The matching set should stay visible.

- S12 at 848 × 620. Search first and paint four pixels. Undo the stroke from focused search, then undo the query via the toolbar. Redo twice, save and reopen.
- S13 at 1160 × 820. Paint first and search second. Undo the query from the toolbar and the stroke from focused search. Redo both, save and reopen.
- S14 repeats S13 alone at 1160 × 820. Use a 240 ms xdotool typing delay instead of 85 ms after S13 split Def into two steps. Check that one toolbar activation removes the entire query and Ctrl+Z then removes the stroke.
- S15 repeats S14 with the standard-size zoom center. S14 used the compact pointer coordinates and stopped before any edit.

S16 (848 × 620) and S17 (1160 × 820) use the local R04/R05 change on `46dff0b`. Repeat S12 and S13 with 85 ms driver delays on separate Xvfb displays. Expect one step for Def in either order, with exactly one more step for the stroke. Check the empty stack, focus, save point, Redo and reopen. Use deterministic tests to distinguish batched input, paste chords and replacements.

Both runs must keep original bytes until Save. Expect a single grouped query step, one stroke step, and only indices 57–60 changed to 1 on disk. The query must never dirty artwork. Compare the saved manifest and the reopened canvas. Earlier scenarios retain coverage of failure, branch and discard.

Each run starts in a fresh copy. Launch with `smsengine project open --library-dir LIB A`. Zoom over the gem with the wheel for pixel work. Coordinates below start at zero in the upper left. The driver sent X11 pointer and keyboard events to the desktop build. It sent the window manager close request directly in S04. No editor or filesystem mocks were used. Frames are sampled states, so use them to judge outcomes and labels, not input latency.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | F01 resolved the conflicting status in S01. S08 and S09 verify both sizes. S10 and S11 verify the quick drag from S02. S12 and S15 passed. S13 split the rapid query at D. S16 and S17 verify the fix. F04 confirms the corrected behavior. |
| Undo | Pass | S01 removes four pixels at once. S04 returns to clean. S06 retains the earlier mark. |
| Redo | Pass | S01 and S06 restore the last edit. S06 rejects the abandoned branch. |
| Save | Pass | S01 checks write failure, retry, saved position and reopen. S06 confirms the new branch on disk. |
| Discard changes | Pass | S04 covers close. S05 covers replacement through the built-in picker. S03 did not reach the native prompt. |
| Runtime calls | Pass | Pointer, shortcut and modal outcomes agree with the source trace and focused tests. No runtime instrumentation. |
| Package imports | Pass | Direct production edges below checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S12 and S13 frame 3 show the unavailable Undo hint. Frame 4 leaves the clean gem unchanged. The query and changed pixels are visible before saving. |
| Repeated work | [TestSearchDebounce](../../../../internal/smsengine/gui/editor/tiles/search_test.go#L120) checks one ready signal after 250 ms idle and none on the next update. The recordings show settled results, not per-frame call counts. |
| Undo unit | A four-pixel drag is one edit. S12 groups Def. S13 splits the same characters after D. [Typing boundaries](../../../../internal/frontend/interaction/text_history_test.go) now group contiguous text across input frames. S16 and S17 verify both edit orders after the change. |
| Repeated activation | The [dispatch path](../../../../internal/smsengine/gui/editor/workspace.go#L205) checks keyboard history only with the pointer released and consumes a toolbar press. S12 shows two intentional Undo actions and two Redo actions. Simultaneous physical inputs were not recorded. |
| Cancellation and focus | S04 and S05 establish cancellation. [Shared history tests](../../../../internal/smsengine/gui/editor/sheet_test.go#L249) exercise focus changes, both edit orders and new branches. S12 uses Ctrl+Z inside Search to undo drawing. |

## Scenarios

### S01 — Undo one stroke and cross the save point at 1160 × 820

**Steps** Hover and click Undo before editing. Zoom in, paint (1,7) through (4,7), then (2,0) through (5,0). Use the arrows to undo just the upper stroke and redo it. Remove directory write permission from disposable A only, click Save, restore permission and retry with Ctrl+S. Undo, redo and reopen A. Expect the file to change only on retry.

![The lower line survives Undo and the upper line returns before a failed save and retry](S01.gif)

**Result** Pass for data and history. Empty Undo showed Ctrl+Z and Unavailable. The failed save left A byte-identical and dirty. Retry changed only pixel indices 2–5 and 57–60 to 1. Undo made the project dirty without rewriting disk. Redo returned to clean and the file reopened with both strokes. **Frame 17 shows “Project saved” beside “Unsaved”** after Undo. The green message describes a past action while the yellow label describes current state.

### S02 — Branch after dragging at 848 × 620

**Steps** Hover Undo, press Ctrl+Z while clean, then attempt the same two drags. Undo, redo, undo and click (7,7). Try Redo and save. Expect the first four pixels plus the new corner.

![Compact drag run with a shorter first mark and a new corner after branching](S02.gif)

**Result** Partial. Only indices 60 and 63 changed to 1. The first drag produced one visible pixel before Undo. The recording cannot distinguish missed input from a gesture defect. S06 isolates Undo using discrete clicks. The initial window resize settled before the first compact interaction.

### S03 — Attempt native folder replacement at 1160 × 820

**Steps** Click near the middle of the gem. Undo and redo with the keyboard. Click Open folder and wait for the desktop picker before choosing B.

![History changes followed by the last captured workspace state before the picker timeout](S03.gif)

**Result** Partial. The dirty indicator cleared and returned. The driver could not locate the expected chooser window within 15 seconds. The recording ends before any replacement. A and B stayed byte-identical. See S05 and the separate [desktop picker review](../114-open-folder/review.md).

### S04 — Cancel close and then discard at 848 × 620

**Steps** Paint a central pixel, undo and redo. Request close. Try Ctrl+Z in the confirmation, press Escape and check Undo and Redo in the editor. Request close again, confirm Discard changes and relaunch A.

![The close prompt keeps focus and cancellation preserves the stroke for Undo](S04.gif)

**Result** Pass. The prompt stayed open and the project stayed dirty. Cancel restored editing. Undo cleared Unsaved and Redo restored it. Discard exited and the original file reopened clean.

### S05 — Cancel replacement and then discard at 1160 × 820

**Steps** Launch with no Zenity on the application PATH. Paint, undo, redo and navigate into B with the built-in picker. Cancel replacement with Escape. Check Undo and Redo in A, repeat replacement, confirm Discard changes and hover Undo in B. Relaunch A.

![Cancelling returns to the edited gem and discarding opens Pickup Room with separate history](S05.gif)

**Result** Pass. Cancel retained the stroke and its history. B opened on its own artwork with Undo unavailable. Relaunching A recovered the original gem. Neither manifest changed.

### S06 — Branch with individual clicks at 848 × 620

**Steps** Check empty Undo, zoom to 20× and click (1,7) then (2,0). Use Ctrl+Z, Ctrl+Y and Ctrl+Z. Click (7,7), hover Redo, try Ctrl+Y and save. Expect only the two lower marks.

![Two separate clicks followed by Undo, Redo and a new branch that disables Redo](S06.gif)

**Result** Pass. The upper mark disappeared, returned and disappeared again. The new corner disabled Redo. Only indices 57 and 63 changed to 1. Across the first six runs, the decoded comparisons found no unrelated changes in A. Source files and B matched their originals and the private libraries stayed empty.

### S07 — First save attempt at 1160 × 820

**Steps** Paint one pixel and send Ctrl+S. Require the manifest to change before checking the Undo message.

![The first shortcut attempt leaves the workspace dirty](S07.gif)

**Result** Partial. The manifest remained byte-identical and Unsaved stayed visible. The driver stopped before Undo. This run does not establish why Save did not fire. S09 repeats the check with the Save button.

### S08 — Keyboard feedback at 848 × 620

**Steps** Paint one pixel, click Save and press Ctrl+Z, then Ctrl+Y. Look for the operation name and the saved position separately.

![The compact footer changes from Project saved to Undid tile edit and Redid tile edit](S08.gif)

**Result** Pass. Frame 7 shows **Undid tile edit** and **Unsaved**. Frame 9 shows **Redid tile edit** with the dirty marker cleared. Only pixel 36 changed to 1 in the saved file. Neither shortcut rewrote it.

### S09 — Toolbar feedback at 1160 × 820

**Steps** Paint one pixel and click Save. Hover Undo, click it and then click Redo. Compare the footer with S01 frame 17.

![The toolbar arrows now replace the previous save message while retaining the saved position](S09.gif)

**Result** Pass. Frame 8 shows **Undid tile edit** and **Unsaved** together. Frame 10 shows **Redid tile edit** with no dirty marker. The saved file retained exactly one changed pixel at index 35. Source files, B and the isolated libraries stayed unchanged in S07–S09.

### S10 — Quick Pencil drag at 848 × 620

**Steps** Zoom in, press on (1,7) and jump to (4,7) with mouse-up in the same input command. Undo, redo and save. Expect four connected pixels and one history entry.

![A four-pixel line disappears with one keyboard Undo and returns with Redo](S10.gif)

**Result** Pass. Undo restored the empty bottom row and cleared Unsaved. Redo restored the line. Only indices 57–60 changed to 1 in the saved manifest.

### S11 — Quick Pencil drag at 1160 × 820

**Steps** Repeat the endpoint jump at the larger size. Compare the row, dirty marker and saved manifest with S10.

![The desktop editor restores the entire short line after Undo and Redo](S11.gif)

**Result** Pass. Both window sizes saved the same four changed pixels. The source files, B and the private library were unchanged. The recordings show the states around release. The automated test below guarantees there was no intermediate motion sample.

### S12 — Search before painting at 848 × 620

**Steps** Hover and click empty Undo. Type Def, pause, draw from (1,7) to (4,7), refocus Search, press Ctrl+Z, click Undo, press Ctrl+Y twice, save and reopen.

![Focused search undoes the stroke before the query](S12.gif)

**Result** Pass. Frame 9 cleared all four pixels and Unsaved while keeping Def. Frame 10 cleared the query. Frame 11 restored just Def and frame 12 restored the stroke. Frames 1–12 matched the original bytes. Save changed only indices 57–60 to 1. Reopening preserved the saved file and cleared Search.

### S13 — Paint before searching at 1160 × 820

**Steps** Draw the same stroke first. Type Def with an 85 ms driver delay. Click Undo, refocus search and press Ctrl+Z. Redo twice, save and reopen. Expect one query step then one drawing step.

![Undo changes Def to D and then clears the query](S13.gif)

**Result** Partial. Frame 8 left D and frame 10 cleared D. Both steps affected Search. The stroke stayed visible and dirty. The two Redo actions restored D and Def. The save changed only the expected four pixels. No input event trace was collected, so these frames cannot distinguish batched character delivery from a timing boundary.

### S14 — Check the standard zoom setup at 1160 × 820

**Steps** Repeat S13 independently with a 240 ms typing delay. First zoom to the gem and locate the sheet border.

![The gem moved outside the visible canvas during setup](S14.gif)

**Result** Partial. The driver used the compact zoom center. It could not locate the gem and stopped before any edit. S15 corrects the coordinates.

### S15 — Repeat the standard workflow with separate keystrokes at 1160 × 820

**Steps** Run the standard fixture alone. Zoom at the center of the gem. Try unavailable Undo, paint the bottom row, type Def with the 240 ms driver delay and pause. Undo with the toolbar, refocus Search and press Ctrl+Z. Redo twice, save and reopen.

![One click clears Def, then one keyboard Undo removes the stroke](S15.gif)

**Result** Pass. Frame 8 cleared Def while the drawing stayed dirty. Frame 10 removed the stroke and cleared Unsaved. Frame 11 restored the drawing. Frame 12 restored Def. Only indices 57–60 changed to 1 on Save. Frames 13–15 contained identical manifest bytes. Across S12–S15 the nested Pickup Room manifest stayed unchanged. S15 used a different delay and ran without the second window, so it does not isolate the cause of S13.

### S16 — Undo a drawing from Search at 848 × 620

**Steps** Repeat S12. Type Def, paint four pixels, focus Search and undo twice. Redo twice, save and reopen.

![The stroke disappears before the earlier search edit](S16.gif)

**Result** Pass. Frame 9 restored a clean canvas with Def intact. Frame 10 removed the entire query. Redo restored Def in frame 11 and the four pixels in frame 12. The file was byte-identical to the original until Save.

### S17 — Undo rapid typing before a drawing at 1160 × 820

**Steps** Repeat S13 with the same 85 ms driver delay. Paint, type Def, click Undo, refocus Search, press Ctrl+Z, redo twice, save and reopen.

![One Undo clears Def and the next removes the four-pixel stroke](S17.gif)

**Result** Pass. Frame 8 cleared the complete query with the stroke still dirty. Frame 10 removed the drawing and cleared Unsaved. Redo restored the drawing first and Def second. Both S16 and S17 changed only pixel indices 57–60 to ink 1 on Save. The saved bytes survived reopening. Neither run changed the nested project.

## Code and packages

S13 showed the split without identifying the actual input batches. Before the fix, sending D and then ef in two updates reproduced the extra Undo in [the workspace regression](../../../../internal/smsengine/gui/editor/sheet_test.go#L249). [TextRun.Edit](../../../../internal/frontend/interaction/text_history.go) now groups uninterrupted insertions by caret continuity and time. [Tests](../../../../internal/frontend/interaction/text_history_test.go#L113) compare four frame layouts, including Unicode. [Library coverage](../../../../internal/smsengine/gui/editor/tiles/search_test.go#L13) checks the caret, matches and save point around a pasted suffix.

[Input collection](../../../../internal/frontend/ui/input.go#L23) supplies characters and keys without clipboard provenance. The [paste binding](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml) recognizes Ctrl/Command+V and Shift+Insert. The recordings cover typing. Paste tests inject text and a shortcut together. Unmarked text follows the typing rule. No system clipboard reader was added.


After F01, [workspace.restore](../../../../internal/smsengine/gui/editor/history.go#L44) reports a successful Tiles asset move through [Logs.Event](../../../../internal/smsengine/gui/editor/logs/events.go). Unavailable actions return silently and rejected moves keep their warning. No new package edge was needed between the UI and history.

For R03, [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go#L153) sends a changed, valid release cell to [dragStroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go#L237) before the [gesture commits](../../../../internal/edit/gesture.go). The existing drag capability covers Pencil, Eraser, shapes and selections. Pencil uses the same line interpolation as a held movement. [TestQuickPencilReleaseHistory](../../../../internal/smsengine/gui/editor/sheet_test.go#L208) dispatches only press and release at both sizes. Before the fix only (1,7) changed. The test now compares the entire sheet after drawing, one Undo and one Redo.

The GIFs show the outcomes. The sequence below follows the implementation. The workspace [dispatches events](../../../../internal/smsengine/gui/editor/workspace.go#L156) before the editor can paint. [HistoryButton](../../../../internal/smsengine/gui/editor/tiles/run.go#L81) and [historyBounds](../../../../internal/smsengine/gui/editor/editor_toolbar.go) locate the arrow. [HistoryShortcut](../../../../internal/frontend/interaction/shortcuts.go#L46) handles keys. [startStroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go#L190) stages the gesture. [Session.Finish and Restore](../../../../internal/smsengine/history/history.go) own the transaction.

```mermaid
sequenceDiagram
    actor U as User
    participant W as Workspace
    participant H as Session
    participant E as edit.History
    participant T as Tiles
    U->>W: Pencil drag and release
    W->>H: Begin Tiles before editing
    W->>T: Apply stroke on release
    W->>H: Finish when revision changes
    opt Search edit before or after painting
        T->>H: RecordSearch with restore callback
        H->>E: RecordView at current document version
    end
    U->>W: Undo arrow or Ctrl+Z
    alt Modal, other text field or empty stack
        W-->>U: No project restore
    else Available
        W->>H: Restore Tiles backwards
        H->>E: Move with preparation callback
        alt Query entry
            E->>T: Invoke search restore callback
            T-->>U: Restore text and selection, refresh matches
        else Artwork entry
            H->>H: Check target and dependencies
            H->>W: PrepareRestore for valid target
            W->>T: Prepare cloned state
            alt Rejected
                W-->>U: Warn and retain both stacks
            else Prepared
                E->>E: Move document cursor
                E->>H: Invoke prepared commit
                H->>T: Restore via workspace callback
                T-->>U: Reload sheet and dirty indicator
                W-->>U: Report Undo or Redo in footer
            end
        end
    end
    alt Save
        U->>W: SaveConfig through project
        W->>H: MarkSaved only after success
    else Discard
        U->>W: Confirm replacement or close
        W-->>U: New workspace state or exit without saving
    end
```

[History.Move](../../../../internal/edit/history.go#L96) prepares before advancing the cursor. The [workspace adapter](../../../../internal/smsengine/gui/editor/history.go#L127) restores dependent references when necessary and calls [View.PrepareRestore](../../../../internal/smsengine/gui/editor/tiles/history.go#L22). The session calls the adapter through its Source interface. That callback does not create a reverse package import. [Save](../../../../internal/smsengine/gui/editor/assets.go) delegates to [SaveConfig](../../../../internal/smsengine/gui/editor/project/project.go#L135). [Window and folder handling](../../../../internal/smsengine/gui/editor/workspace_dialog.go) and [UpdateDialog](../../../../internal/smsengine/gui/editor/shell/dialog.go) route cancellation and discard.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    W --> P[editor/project]
    W --> S[editor/shell]
    W --> I[frontend/interaction]
    T --> H
    T --> I
    T --> M[romkit/tile]
    H --> E[edit]
    H --> M
```

[Search edits](../../../../internal/smsengine/gui/editor/tiles/search.go#L30) use [TextRun](../../../../internal/frontend/interaction/text_history.go) and pass a closure to [RecordSearch](../../../../internal/smsengine/history/history.go#L46). [RecordView](../../../../internal/edit/history.go#L84) preserves the document version and drops any redo branch. [Session.Restore](../../../../internal/smsengine/history/history.go#L124) returns this callback without preparing assets. The query path leaves the asset footer alone.

Verified direct imports and reran the [workspace history tests](../../../../internal/smsengine/gui/editor/project_history_test.go) and [session tests](../../../../internal/smsengine/history/history_test.go), including save points, invalid restoration, text focus and later actor edits. All three packages passed.

```sh
e=internal/smsengine/gui/editor
go list -json ./$e ./$e/tiles ./internal/smsengine/history
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./$e ./$e/tiles ./internal/smsengine/history -run 'History|Restore|Undo|SavePoint|Discard|SaveFail|TextFocus|CleanWorkspace|Search|QuickPencil'
go test -count=1 ./internal/edit ./internal/frontend/interaction -run 'History|Typing|Debounce'
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a workspace regression test that checks the visible status together with the saved position. | gui/editor | Implemented | [Save-point regression](../../../../internal/smsengine/gui/editor/project_history_test.go#L301) failed with stale text before the change and now passes. It checks empty Undo, both messages, dirty state, log retention and disk bytes. |
| R02 | Workflow | Show “Undid pencil stroke” or “Redid pencil stroke” after a successful move. Keep the earlier save event in Log. | Workspace footer | Implemented | F01. [Workspace feedback](../../../../internal/smsengine/gui/editor/history.go#L44) uses “tile edit” because the history entry does not identify the tool. [Keyboard](S08.gif) and [toolbar](S09.gif) passed. Rejected restores keep their warning. |
| R03 | Code | Test a drag where press and release land in different cells with no intermediate motion event. | editor/tiles | Implemented | [Release handling](../../../../internal/smsengine/gui/editor/tiles/editor.go#L153) and the [two-frame regression test](../../../../internal/smsengine/gui/editor/sheet_test.go#L208) cover S02. [Compact](S10.gif) and [desktop](S11.gif) runs passed. |
| R04 | Code | Compare D followed by ef in one input frame with three separate characters. Assert the query, caret, next Undo target and save point after each step. | frontend/interaction and editor/tiles | Implemented | [Frame grouping and caret tests](../../../../internal/frontend/interaction/text_history_test.go#L113), [shared timeline](../../../../internal/smsengine/gui/editor/sheet_test.go#L249) and [S17](S17.gif) cover the S13 regression. |
| R05 | Workflow | Group rapid contiguous typing even when a frame carries several characters. Preserve separate steps for a deliberate paste or replacement where the input source can be distinguished. | Tiles search | Implemented | [TextRun](../../../../internal/frontend/interaction/text_history.go), [paste tests](../../../../internal/frontend/interaction/text_history_test.go#L142), [S16](S16.gif) and [S17](S17.gif) verify the revised [typing rule](../../../frontend-guide.md#interaction-standard). |

## File review

[S17](S17.gif) shows the correction to [S13](S13.gif). The first Undo removes the entire query. [S16](S16.gif) verifies the reverse edit order.

**Reviewer notes**

1. add the explicit undo message.
2. Undo works properly now.
3. The reverse edit order is ok.

**Feedback log**

**F01 · Reviewer notes 1 · S01 frame 17 · R01 and R02**

> add the explicit undo message.

Implemented in [workspace.restore](../../../../internal/smsengine/gui/editor/history.go#L44). Successful Undo now replaces the prior save message. Redo follows the same convention. The original save remains in Log. Verified by [S08](S08.gif), [S09](S09.gif) and the [regression test](../../../../internal/smsengine/gui/editor/project_history_test.go#L301).


**F02 · Chat follow-up · S02 · R03**

> please fix it.

Corrected the skipped final Pencil segment in [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go#L153). Verified the four-pixel stroke and single-step Undo and Redo in [S10](S10.gif) and [S11](S11.gif).

**F03 · Chat · S13 and S15 · R04 and R05**

> let's do that

Approved grouping continuous typing and separating identifiable paste and replacement edits. The implementation and regression tests are linked above. [S16](S16.gif) and [S17](S17.gif) verify keyboard and toolbar Undo after the change.

**F04 · Reviewer notes 2 · S16 and S17 · R04 and R05**

> Undo works properly now.

Accepted the corrected Undo behavior in both edit orders. The usability check passes. No further changes requested.
