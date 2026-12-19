# M114 · Redo

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed

## Process

Restore the last Pencil stroke on a gem after undoing it. Check that the earlier stroke survives, that a replacement edit retires the old branch and that the saved artwork survives cancellation and discard.

## Starting point

- Linux desktop build at `c43264a` plus the pending [history messages](../../../../internal/smsengine/gui/editor/history.go#L40) and [release fix](../../../../internal/smsengine/gui/editor/tiles/editor.go#L147). Build with `go build -o /tmp/smsengine ./cmd/smsengine`.
- For each run copy the manifest and cmd directory from [gotiles](../../../../romkit/examples/gotiles) into A and from [gopickuproom](../../../../romkit/examples/gopickuproom) into A/B. Use a new home, private empty library and separate Xvfb session. Open with `smsengine project open --library-dir LIB A`. Hide Zenity from the app to exercise the built-in picker.
- Tiles → Editor, Pencil, ink 1. The single sheet cell references ID 1 in slot 0 with palette 0. No map, no changes and empty history. Zoom over the gem. Coordinates are zero-based.

## Control

The clockwise **Redo** arrow beside Undo in the top toolbar. Ctrl+Shift+Z, Ctrl+Y and the arrow all use the next Tiles entry, regardless of search focus. The tooltip identifies a search step.

## Expected behavior

A successful Redo restores one step. A drawing step reports **Redid tile edit**. A search step restores text and matches without changing the saved asset position. The Unsaved indicator follows the saved position. Empty Redo, hover, focus changes and cancellation must leave existing work intact. A new committed edit after Undo removes the old forward path. Only a successful Save writes A. Keep the palette, sheet links, other project, library and source files unchanged.

## Validation method

Record paced window frames with the capture helper and X11 input. Pointer rings mark targets. Compare copies of the manifest at each frame and compare decoded JSON after Save. Use the bottom row from (1,7) to (4,7) as the first stroke. The second mark is (2,0), the replacement is (7,7).

- S01 at 1160 × 820. Hover and try empty Redo. Undo the second mark, cancel a replacement stroke and use the arrow. Fail Save with a read-only directory, restore permission and retry. Undo and redo to the saved position via Ctrl+Shift+Z and reopen. Expect indices 57–60 and 2 only.
- S02 at 848 × 620. Save the first stroke. Test Ctrl+Y, branch after Undo and try stale Redo. Save only the replacement and first stroke. Make a fresh edit, undo and redo it, cancel close and check history again. Discard on close and reopen. Expect indices 57–60 and 63 only.
- S03 at 1160 × 820. Save the first stroke. Redo the second, cancel replacement by B, verify history and repeat with discard. Verify B opens clean and A keeps only indices 57–60.
- S04 at 848 × 620. With Redo available, focus Search tile sets and type "gem". Try Ctrl+Y, then leave search with Escape. Expect the project to stay unchanged until Redo is invoked outside the field.
- S05 repeats the search focus check at 848 × 620 after the S04 pointer landed on a preview. Confirm the filter text appears before invoking Ctrl+Y.
- S06 at 848 × 620. Filter with "Def" and test short Ctrl+Y and Ctrl+Shift+Z presses in separate focused searches. Neither should change the query or project. Leave focus, redo and save.
- S07 and S08 repeat the search check after F01 at 1160 × 820 and 848 × 620. Keep a project Redo pending. Verify no printable shortcut leaks, undo and redo a selection replacement using keys and arrows, then leave search and redo the project stroke.
- S09 and S10 test typing groups. Type “Def” continuously, pause over 500 ms and add “xy”. Two Undo steps must restore “Def” then the empty search. Redo twice and compare the saved project with the initial bytes.
- S11 and S12 record live input at both sizes. Type “Def”, pause, add “xy” and watch the matching card while the field changes. Expect the card to remain through typing and disappear after 250 ms of inactivity. Undo and Redo should refresh results immediately.
- S13 and S14 replace the split-history expectation. Combine a mark and a query in opposite orders. Move focus, undo twice and redo twice. Verify chronological order, the saved indicator and the exact saved pixel.

For S01–S10 and S13–S14 the [capture helper](../../../../.agents/skills/validate-tiles-control/scripts/capture.py) sampled settled states, with rings on pointer targets. The GIFs show discrete steps and do not measure latency. The driver sent real X11 events and the close protocol, without mocking the editor. Pixel indices below run left to right, top to bottom. The two existing white highlights at 11 and 18 are part of the gem. The driver checked entire decoded manifests against the original plus the expected pixels. It also compared saved bytes across discard, source files and B with the fixtures, and checked that the library stayed empty.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S13 and S14 verify one timeline at both sizes. The reviewer approved the result in [F03](#file-review). |
| Undo | Pass | S01 keeps the lower stroke when removing the upper mark. S02 still allows Undo after cancelling close. |
| Redo | Pass | S01 restores the upper mark after cancelling another gesture. S02 proves a committed replacement invalidates it. |
| Save | Pass | S01 covers failure, retry and the saved position. S02 saves the new branch and reopens it. |
| Discard changes | Pass | S02 close and S03 replacement preserve only the saved version after discard. |
| Runtime calls | Pass | The input, restoration and rejection paths below agree with the observed states and focused tests. |
| Package imports | Pass | Verified direct edges with go list. History reaches the workspace through a callback. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S11 and S12 show the query before the cards change. The [mode test](../../../../internal/smsengine/gui/editor/tiles/search_test.go) checks both lists before and after an idle update. |
| Repeated work | The [deadline test](../../../../internal/smsengine/gui/editor/tiles/search_test.go) verifies one refresh 250 ms after the last edit. Editor caches filtered sets by applied query and project revision. Library retains matches between updates. |
| Undo unit | S09 and S10 show two runs and two steps. [TestTypingWindow](../../../../internal/frontend/interaction/text_history_test.go) checks the sliding 499 ms and 500 ms boundaries. S07 and S08 cover selection replacement. |
| Repeated activation | S07 and S08 exercise empty and available Redo through shortcuts and arrows. S09 and S10 apply two distinct steps in sequence. The command completes synchronously. |
| Cancellation and focus | S13 and S14 follow edit order across focus changes. Editor Escape clears the query as an undoable step. [Mode tests](../../../../internal/smsengine/gui/editor/tiles/search_test.go) verify cancellation of pending filtering and restoration across modes. |

## Scenarios

**Current behavior** is in [S13](S13.gif) and [S14](S14.gif). S04–S12 document earlier builds. F02 supersedes their separate search history and focus rules. The 250 ms filter delay and 500 ms typing groups still apply.

### S01 — Cancel a stroke and recover from a failed save at 1160 × 820

**Steps** Try empty Redo. Paint the lower line and upper mark. Undo once, start painting the bottom right corner and press Escape before release. Click Redo. Remove write permission on A, try Save, restore permission and retry. Undo, press Ctrl+Shift+Z and reopen A.

![The cancelled corner disappears, the upper mark returns, and retry saves both intended strokes](S01.gif)

**Result** Pass. Frame 8 shows the temporary corner. Frame 9 clears it. Redo restored just the upper mark while the lower line stayed intact. The failed save left the file byte-identical to the original. Retry saved only indices 2 and 57–60 as ink 1. Undo made the editor dirty and Ctrl+Shift+Z returned it to clean without another write. Reopening started with empty history.

### S02 — Replace a stroke and discard a later edit at 848 × 620

**Steps** Try empty Redo, paint and save the lower line. Paint the upper mark, undo it and restore it with Ctrl+Y. Undo again, paint the bottom right corner instead and try Ctrl+Y. Save that branch. Make a fresh upper mark, undo and redo it. Cancel close, undo and redo once more, then close with Discard changes and reopen.

![The replacement corner survives a stale Redo attempt and the later unsaved stroke is discarded](S02.gif)

**Result** Pass. Ctrl+Y restored the upper mark in frame 11. After the new edit, the hint in frame 14 read “Redo [Ctrl+Shift+Z or Ctrl+Y] · Unavailable”. Ctrl+Y left the corner in place and the upper mark absent. Save changed only indices 57–60 and 63 from the initial gem. Cancelling close preserved the later upper mark and its history. Discard and reopen kept the saved branch.

### S03 — Replace the project after Redo at 1160 × 820

**Steps** Save the lower line. Paint the upper mark, undo it and click Redo. Choose B in Open folder and cancel at the discard prompt. Undo and redo again in A, repeat replacement and confirm discard. Check Redo in B and relaunch A.

![Replacement cancellation preserves the redoable stroke and confirmed discard keeps only the saved line](S03.gif)

**Result** Pass. The first cancellation returned to the dirty gem. Undo removed just the upper mark and Redo put it back. Confirming replacement opened Pickup Room with Redo unavailable. A reopened clean with only indices 57–60 changed. B and both projects’ source files matched their originals.

### S04 — First attempt to focus search at 848 × 620

**Steps** Save the lower line, paint and undo the upper mark. Attempt to focus Search tile sets, type “gem” and try Ctrl+Y. Check whether the mark stays absent.

![The pointer lands on the active preview and the shortcut reaches the canvas](S04.gif)

**Result** Partial. Frame 9 shows the pointer over the set card. The search field never received the text. Ctrl+Y restored the upper mark in frame 11 and Save wrote indices 2 and 57–60. This run checks the active card route only. S05 repeats the intended focus test.

### S05 — Redo while editing search text at 848 × 620

**Steps** Repeat S04 with the pointer inside the input. Confirm “gem” filters the results. Press Ctrl+Y, inspect the arrow, press Escape to leave search and try Ctrl+Y again. Save.

![The active search field keeps the shortcut until Escape returns control to the editor](S05.gif)

**Result** Fail for text input. “gem” became “gemy” in frame 11. The upper mark remained absent until Escape and a second Ctrl+Y. The saved file contained only changes at 2 and 57–60. No history entry was consumed by the focused search.

### S06 — Check both shortcuts against a matching search at 848 × 620

**Steps** Undo the upper mark. Enter “Def” and verify the Default Tile Set card appears. Press Ctrl+Y. Leave search and repeat with Ctrl+Shift+Z. After Escape, redo in the editor and save.

![Both shortcuts add a letter while search has focus and the matching card disappears](S06.gif)

**Result** Fail for both shortcuts. Frames 9–10 show “Def” becoming “Defy” and frames 13–14 show “Def” becoming “DefZ”. Both produce “No matching tile sets”. The project stayed clean until the shortcut outside the field in frame 17. The final save contained exactly the expected upper mark and lower line. No other assets changed in any scenario.

### S07 — Restore a selection in search at 1160 × 820

**Steps** Save the lower stroke, add the upper mark and undo it. Search for “Def”. Try both Redo shortcuts with no search step available. Press Shift+Left, replace “f” with “x” and undo. Redo with Ctrl+Shift+Z. Repeat with toolbar arrows and Ctrl+Z then Ctrl+Y. Press Escape and redo the project mark. Save.

![Keyboard and toolbar restore the selected letter and search results without touching the gem](S07.gif)

**Result** Pass. Neither shortcut appended text. Undo restored “Def” with “f” selected. Redo restored “Dex” and its end caret. The matching set returned and disappeared with the query. Escape returned the arrows to project history. The saved version retained only indices 57–60 until the final project save added index 2.

### S08 — Switch between search and project Redo at 848 × 620

**Steps** Repeat S07 at compact size. Check the disabled hint before replacing the letter, the active hint after Undo and the return to project Redo after Escape.

![Compact toolbar follows the focused search and returns to the pending project edit after Escape](S08.gif)

**Result** Pass. Frame 10 says “No search edit to redo”. Frame 17 says “Redo search edit”. Each tooltip lists Ctrl+Y and Ctrl+Shift+Z. The arrow pair restored “Def” and “Dex” in frames 19 and 20. The pending project edit stayed available. Final save changed precisely the same five indices as S07. Source files, B and the library stayed unchanged in both runs.

### S09 — Restore typing groups at 1160 × 820

**Steps** Open a fresh copy of A with the [typing change](../../../../internal/frontend/interaction/text_history.go). Leave the initial zoom unchanged. Click Search tile sets. Type “Def” with 160 ms key delays, wait over half a second and type “xy” at the same pace. Press Ctrl+Z twice, then Ctrl+Y twice. Expect two steps in each direction.

![Two typing groups reversed and reapplied at 1160 × 820](S09.gif)

**Result** Pass. Frames 3–4 show “Def” and “Defxy”. Undo restored “Def” and then an empty field. Redo restored “Def” and then “Defxy”. The single matching card disappeared only for “Defxy”. All eight project snapshots matched the initial file byte for byte.

### S10 — Restore typing groups at 848 × 620

**Steps** Open a fresh copy of A with the [typing change](../../../../internal/frontend/interaction/text_history.go). Leave the initial zoom unchanged. Click Search tile sets. Type “Def” with 160 ms key delays, wait over half a second and type “xy” at the same pace. Press Ctrl+Z twice, then Ctrl+Y twice. Expect two steps in each direction.

![Two typing groups reversed and reapplied at 848 × 620](S10.gif)

**Result** Pass. Frames 3–4 show “Def” and “Defxy”. Undo restored “Def” and then an empty field. Redo restored “Def” and then “Defxy”. The single matching card disappeared only for “Defxy”. All eight project snapshots matched the initial file byte for byte.

### S11 — Wait for typing to pause at 1160 × 820

**Steps** Open the initial Editor view at default zoom. Focus Search tile sets, type “Def”, pause, then type “xy”. Press Ctrl+Z and Ctrl+Y. Expect the current card to stay visible while typing and to follow history immediately.

![Query changes before the card disappears, then Undo and Redo restore both together](S11.gif)

**Result** Pass. “Defxy” appeared while Default Tile Set was visible. The empty state followed the pause. Undo restored “Def” and the matching card together. Redo restored “Defxy” and the empty state. All 48 samples matched the saved project bytes.

### S12 — Wait for typing to pause at 848 × 620

**Steps** Repeat S11 at compact size. Watch the card as the suffix appears, then undo and redo the suffix. Verify the project file at each sample.

![Compact search keeps the previous match while typing and filters after the pause](S12.gif)

**Result** Pass. The card remained during typing, disappeared after the pause and came back with “Def” on Undo. Redo removed the card with the restored suffix. All 48 samples matched the saved project bytes.

S11 and S12 use consecutive X11 window captures with GIF delays derived from the sample timestamps. The [timing test](../../../../internal/smsengine/gui/editor/tiles/search_test.go) checks the exact boundary independently of capture rate.

### S13 — Paint before searching at 1160 × 820

**Steps** Paint (2,0), type “Def” and press Enter. Undo outside search, refocus the field and undo again. Hover Redo before each shortcut. Use Ctrl+Y and Ctrl+Shift+Z, then save.

![Undo search after leaving it, undo the drawing while focused, then redo both](S13.gif)

**Result** Pass. Enter reopened the sheet at its initial zoom. Undo cleared the query first and then removed the mark. The first Redo restored the mark and Unsaved. The second restored “Def”. The original file stayed unchanged until Save, which changed only pixel index 2.

### S14 — Search before painting at 848 × 620

**Steps** Type “Def”, paint (2,0) and save. Undo twice. Hover Redo, click the arrow, hover again and press Ctrl+Y. Expect the mark to undo first and the query to redo first.

![Undo drawing and search, then redo search and drawing across the save point](S14.gif)

**Result** Pass. Frame 8 removed the mark and showed Unsaved. Frame 9 removed the query. The Redo hint described the search edit. Frame 11 restored “Def” and kept Unsaved. Frame 13 restored the mark and cleared Unsaved. The saved file retained only the change at index 2.

## Code and packages

The recordings show the changing pixels, footer and files. This sequence follows the source and tests. It is not an instrumented call log.

[drawWorkspaceHistory](../../../../internal/smsengine/gui/editor/editor_toolbar.go#L81) gets the arrow position from [HistoryButton](../../../../internal/smsengine/gui/editor/tiles/run.go#L81). [dispatch](../../../../internal/smsengine/gui/editor/workspace.go#L141) handles dialogs first, then checks [HistoryShortcut](../../../../internal/frontend/interaction/shortcuts.go#L46) and toolbar clicks. [canRestore and restore](../../../../internal/smsengine/gui/editor/history.go#L36) use [text focus](../../../../internal/smsengine/gui/editor/shell.go#L12) and the active history stack. Hover ends at the hint.

```mermaid
sequenceDiagram
    actor U as User
    participant W as Workspace
    participant H as Session
    participant E as edit.History
    participant T as Tiles
    U->>W: Undo second stroke
    W->>H: Restore backwards
    H->>E: Move entry to redo
    alt Cancel replacement stroke
        W->>H: Finish without committing
        H->>E: Keep forward entry
    else Commit different stroke
        W->>H: Finish changed gesture
        H->>E: Record and clear redo
    end
    U->>W: Redo arrow or shortcut
    alt Next Tiles step is search
        W->>H: Restore Tiles forward
        H->>E: Move without changing asset version
        E->>T: Run recorded search callback
        T-->>U: Restore query, caret, selection and results
    else Empty stack or unrelated text focus
        W-->>U: No project change
    else Available
        W->>H: Restore Tiles forward
        H->>E: Move with preparation callback
        E->>H: Check target and references
        H->>W: Source.PrepareRestore
        W->>T: Prepare owned snapshot
        alt Rejected
            W-->>U: Warning and unchanged cursor
        else Prepared
            E->>E: Advance cursor to recorded position
            E->>H: Invoke commit
            H->>T: Restore via workspace callback
            W-->>U: Redid tile edit and current dirty state
        end
    end
    opt Save
        U->>W: Write project
        W->>H: MarkSaved on success only
    end
```

[Session.Finish and Restore](../../../../internal/smsengine/history/history.go#L92) coordinate the transaction. [Record](../../../../internal/edit/history.go#L77) clears the forward stack only when a new edit commits. [Move](../../../../internal/edit/history.go#L96) prepares before changing either stack. [checkRestore](../../../../internal/smsengine/history/conflict.go#L28) checks dependencies. The [workspace adapter](../../../../internal/smsengine/gui/editor/history.go#L127) calls [Tiles.PrepareRestore](../../../../internal/smsengine/gui/editor/tiles/history.go#L22). History reaches the workspace through its Source interface. The package imports go in the opposite direction.

[save](../../../../internal/smsengine/gui/editor/assets.go#L149) updates the saved position only after [SaveConfig](../../../../internal/smsengine/gui/editor/project/project.go#L135) succeeds. [UpdateDialog](../../../../internal/smsengine/gui/editor/shell/dialog.go#L26) handles cancel, replacement and termination. Opening a different project [resets history](../../../../internal/smsengine/gui/editor/assets.go#L125).

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> I[frontend/interaction]
    W --> H[smsengine/history]
    W --> P[editor/project]
    W --> S[editor/shell]
    W --> L[editor/logs]
    T --> H
    T --> I
    T --> M[romkit/tile]
    H --> M
    H --> E[edit]
```

Direct imports were checked with `go list`. Focused tests passed in all five packages. They cover [both shortcuts](../../../../internal/frontend/interaction/input_test.go#L22), [rejection and branching](../../../../internal/edit/history_test.go), [dependent edits](../../../../internal/smsengine/history/history_test.go), [save points and footer messages](../../../../internal/smsengine/gui/editor/project_history_test.go) and [one-step stroke recovery](../../../../internal/smsengine/gui/editor/sheet_test.go#L208).

```sh
e=internal/smsengine/gui/editor
go list -json ./$e ./$e/tiles ./internal/smsengine/history
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/edit ./internal/frontend/interaction ./internal/smsengine/history ./$e ./$e/tiles -run 'History|SavePoint|Restore|Undo|Redo|TextFocus|Discard|ShortcutAlternatives'
```

### Focused search investigation

[ReadInput](../../../../internal/frontend/ui/input.go#L11) samples typed characters alongside keys and modifiers. The [sheet search](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go#L133) passes this input to [TextInput.Edit](../../../../internal/frontend/interaction/text_input.go#L91). The workspace correctly blocks project history during text focus, but the field appends printable input after handling navigation.

A temporary display-free test supplied a focused field containing “Def” with Primary+Y and text “y”, then repeated from “Def” with Primary+Shift+Z and text “Z”. Both events matched HistoryShortcut. Both failed the unchanged-query assertion with the same values as S06. This probe was separate from the passing existing tests. That probe now passes with the shared printable-key guard.

### F02 implementation

[TextRun](../../../../internal/frontend/interaction/text_history.go) emits an edit at the start of a typing group. [Tiles](../../../../internal/smsengine/gui/editor/tiles/search.go) supplies a callback to [Session.RecordSearch](../../../../internal/smsengine/history/history.go). [RecordView](../../../../internal/edit/history.go) pushes the same bounded stack as drawing, clears Redo and preserves the asset version. Restoring a query cancels pending filtering and leaves focus unchanged. Undoing import restores the filter cleared when revealing the imported sheet.

[Text tests](../../../../internal/frontend/interaction/text_history_test.go) check Unicode selection and typing boundaries. [Mode tests](../../../../internal/smsengine/gui/editor/tiles/search_test.go) check independent query values on one timeline. [Workspace tests](../../../../internal/smsengine/gui/editor/sheet_test.go#L250) exercise both edit orders, focus and branching. [Session tests](../../../../internal/smsengine/history/history_test.go) cover saved positions and project reset.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Consume recognized history shortcuts in focused text fields before appending their printable characters. Test both shortcuts with simultaneous key and character input. Preserve ordinary typing and text selection. | frontend/interaction | Implemented | F01 added [field history](../../../../internal/frontend/interaction/text_history.go) and [shared shortcut protection](../../../../internal/frontend/interaction/text_input.go#L91). [S07](S07.gif), [S08](S08.gif) and the Editor and Library tests pass. |
| R02 | Workflow | Explain what Redo will do and when it is unavailable. | Workspace toolbar | Implemented | [Labels](../../../../internal/smsengine/gui/editor/tiles/run.go#L100) follow the next step. An empty stack shows “Nothing to redo”. See S13 and S14. |
| R03 | Workflow | Group continuous typing in focused search. R04 revises the original filtering behavior. | frontend/interaction | Implemented | [TextRun](../../../../internal/frontend/interaction/text_history.go) groups single-character insertions less than 500 ms apart. [S09](S09.gif) and [S10](S10.gif) verify both directions. |
| R04 | Workflow | Wait for a pause before filtering Editor and Library results. | Tiles | Implemented | [Shared search timing](../../../../internal/smsengine/gui/editor/tiles/search.go#L15) applies a 250 ms delay to typing. [S11](S11.gif), [S12](S12.gif) and [mode tests](../../../../internal/smsengine/gui/editor/tiles/search_test.go) cover delayed filtering and immediate history. |
| R05 | Workflow | Use one history for searches and drawing. | Workspace | Implemented | [S13](S13.gif), [S14](S14.gif) and the session tests verify chronological order and saved positions. |

## File review

[S13](S13.gif) and [S14](S14.gif) show the approved Undo and Redo order across focus changes. Earlier recordings are retained for reference.

**Reviewer notes**

1. Undo and redo on search should undo and redo the text query or cursor position/focus/unfocus.

**Feedback log**

**F01 · Reviewer notes 1 · S05 and S06 · R01 and R02**

> Undo and redo on search should undo and redo the text query or cursor position/focus/unfocus.

The reviewer clarified the expected behavior in chat.

> Undo query edits and restore their cursor and selection. Leaving search returns shortcuts to the project.

Originally implemented [search history](../../../../internal/smsengine/gui/editor/tiles/search.go) for query edits including cursor and selection restoration. Focus chooses the history owner. Focus changes are not separate steps. Verified in [S07](S07.gif) and [S08](S08.gif).

**F02 · Chat follow-up · S13 and S14 · R05**

> it should be only one history

This replaces the focus rule in F01. Search and drawing share the Tiles stack. Focus alone adds no step and never chooses which entry comes next.

**F03 · Chat approval · S13 and S14 · R05**

> everything looks good now.

Approved the shared Tiles timeline shown in [S13](S13.gif) and [S14](S14.gif). Redo is closed with all five suggestions implemented. No follow-up requested.
