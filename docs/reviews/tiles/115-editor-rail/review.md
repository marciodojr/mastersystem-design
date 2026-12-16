# M115 · Editor rail

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed. Both suggestions implemented.

## Process

Start a two-pixel highlight on Gem 2. Visit another Tiles mode, return through Editor and finish the highlight. Verify that the correct tileset, zoom, ink and first mark survive. Keep the highlight and discard a later experiment.

## Starting point

Revision `02880b2` with local M115 documentation and browser regression test only. Build the normal SMS Engine desktop app on Linux. Use a private Xvfb display, X11 EGL, temporary configuration and empty library per run. Copy gotiles to A and gopickuproom to A/B. Append an independent copy of the original 1 × 1 sheet named Gem 2 with set, slot and tile ID 2, palette 0, nextTileId 3 and index 2 at pixel 0. Start clean on Default Tile Set with no history. Open Gem 2 and zoom in. Use the default Pencil and ink 1.

## Control

**Tiles → Editor** is the first left rail button. The persistent mode ID is `editor`. Test pointer activation, the active button, Generator Escape outside text input, Library text focus, and the route from Import while the underlying Tiles mode is already Editor. Check a modal that must intercept the click. There is no dedicated Editor keyboard binding.

## Expected behavior

Returning changes the visible controls without creating a project edit. The two Pencil releases change only pattern 2 at indices 58 and 59, from 0 to 1. Undo must step through the two marks individually. The project must remain dirty until a successful save. An unapplied import must stay separate from project history and disk.

## Validation method

Paced X11 captures use the skill helper. The ring marks the pointer. Compare A with the original at every frame until Save and with the new saved bytes thereafter. Check B, source files and private library independently.

- S01 at 1160 × 820. Return from Generator by click, repeat rapidly and after a pause. Compare Escape. Use keyboard history, deny a write and retry, branch, cancel close, then discard and restart.
- S02 at 848 × 620. Return from Library with search focused. Use toolbar history. Cancel project replacement, retry and discard. Reopen A to inspect the saved pixels.
- S03 at 848 × 620. Correct a draft using the mark.png fixture from the backdrop pilot. Check that Editor hides it, Import resumes it and a discard warning blocks rail input. Cancel then discard the draft. Check that project history remains intact.

S04 at 848 × 620 and S05 at 1160 × 820 repeat the draft round trip on the revised build. Hover Import before opening, after hiding a correction via Editor and after discarding it. Expect the resume hint only during the hidden state, an intact correction on return and unchanged project bytes.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01–S03 preserved Gem 2, zoom and the first mark. F01 confirms the behavior in all three cases. |
| Undo | Pass | S01 frames 13–15 and S02 frames 11–13 remove one mark per step. S03 frames 20–21 reach the clean project after dropping only the draft. |
| Redo | Pass | S01 frames 16–17 and S02 frames 14–15 restore each mark. After replacing the third mark with a different one, Redo was unavailable in S01 frame 25 and S02 frame 22. |
| Save | Pass | S01 frames 18–19 cover failure and retry. S02 frame 16 covers toolbar Save. Both crossed the save point and reopened with only two changed indices. |
| Discard changes | Pass | S01 frames 26–31 cover close, S02 frames 23–34 cover replacement and S03 frames 14–19 cover draft cancellation and discard. |
| Runtime calls | Pass | The recorded transitions agree with the input and lifecycle paths below. The sequence is a source trace without runtime instrumentation. |
| Package imports | Pass | Checked all pictured direct imports with go list. TestNoDesktopDependencies passed. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 frame 7, S02 frame 8 and S03 frame 9 restore the selected Editor button, Pencil tools, Gem 2 and its zoomed canvas. |
| Repeated work | No debounce applies to mode changes. The active-mode guard returns before closing a mode or releasing input. S01 frames 7–9 show the same view during and after the burst. |
| Undo unit | Each Pencil release adds one edit. No Undo step was needed for rail navigation, repeated activation or the discarded import. |
| Repeated activation | Two extra clicks 135 ms apart and a later click left the same selection. Escape also returned from Generator outside text entry. Editor has no separate shortcut. |
| Cancellation and focus | Library search focus did not capture the next edit. A modal intercepted Editor in S03 frame 15. Escape returned to the corrected draft. |

## Scenarios

### S01 — Return from Generator at 1160 × 820

**Steps** Zoom to Gem 2, paint (2, 7), open Generator and hover Editor. Click Editor, repeat twice, pause and click again. Revisit Generator and press Escape. Paint (3, 7). Undo twice and redo twice by keyboard. Deny folder writes, try Save, restore permission and retry with Ctrl+S. Undo and redo across the saved position. Paint (4, 7), undo it, paint (5, 7) and try Redo. Cancel window close, then confirm it on retry. Restart and inspect Gem 2.

![Generator returns to Gem 2, separate history steps, failed Save, retry and closing without the later mark](S01.gif)

**Result** Pass. The first mark remained at 13× on both returns. Frame 15 showed a clean canvas after exactly two undos. The rejected save retained the original bytes and Unsaved. Frame 19 saved the two highlights. Cancelling close kept the experiment. The reopened tileset contained only the saved marks.

### S02 — Return from Library at 848 × 620

**Steps** Mark Gem 2 and open the empty Library. Focus Search tile sets, hover Editor, click it and repeat twice. Finish the highlight. Use the toolbar for Undo, Redo and Save. Repeat the save-point and branch checks from S01. Choose B in the built-in picker, cancel replacement, then repeat and discard. Restart A and inspect Gem 2.

![Library search yields focus to Editor, the second mark is added and only saved edits survive replacement](S02.gif)

**Result** Pass. Editor returned at 14× with Gem 2 highlighted. The toolbar reversed and restored both marks individually. Frame 26 retained the unsaved experiment. Frame 31 showed Pickup Room. Frame 34 showed both saved marks after restarting A. No library entry was created.

### S03 — Leave and resume a corrected import at 848 × 620

**Steps** Paint the first mark. Open Import with a picker double returning [mark.png from the backdrop fixture](../114-set-backdrop/review.md#starting-point). Click the navy area near the lower right with white ink. Return via Editor, finish the gem, then reopen Import. Press Escape, click Editor during the warning and cancel the warning. Request discard again and confirm. Undo and redo both project marks.

![Editor hides a corrected import, Import restores it and the warning prevents accidental navigation](S03.gif)

**Result** Pass. Frames 8 and 13 show the same white correction. Frames 9–11 show the two project marks being completed independently. Frame 15 kept the warning open. Frames 18–23 show only the import being dropped and both ordinary project edits still reversible. No manifest write occurred.

Across the 88 snapshots in S01–S03, the only saved changes in S01 and S02 were indices 58 and 59 of pattern 2. The catalog, original tile and other project fields matched the starting data. Both example source trees, B and the private library were unchanged.

### S04 — Identify a hidden draft at 848 × 620

**Steps** Start on Default Tile Set without painting it. Hover Import, open mark.png and correct a dark pixel with white. Click Editor, hover Import, resume the image and discard the draft. Hover Import again.

![Compact Import hint before opening, while a corrected draft is hidden and after discarding it](S04.gif)

**Result** Pass. Frames 2 and 14 show “Choose an image to convert to tiles”. Frame 8 shows “Resume artwork import”. Frame 10 retained the correction from frame 6. All 14 manifest snapshots matched the clean project.

### S05 — Identify a hidden draft at 1160 × 820

**Steps** Repeat S04 at standard width. Compare the white correction, button hint and discard warning before and after returning to Editor.

![Standard Editor rail shows Resume artwork import only while a draft is hidden](S05.gif)

**Result** Pass. The same hints appeared in frames 2, 8 and 14. The corrected white pixel survived the round trip. Discard returned to the clean Editor and all 14 manifest snapshots were unchanged. Both runs left B and the private library untouched.

## Code and packages

The [workspace binding](../../../../internal/smsengine/gui/editor/assets.go#L78) supplies a read-only callback for hidden draft state. [Rail drawing](../../../../internal/smsengine/gui/editor/tiles/draw.go#L99) selects the [configured label](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) without duplicating the draft state. No new package dependency is needed.

[Mode metadata](../../../../internal/smsengine/gui/editor/tiles/ui/modes.yaml) supplies the label and hint. [drawRail](../../../../internal/smsengine/gui/editor/tiles/draw.go#L82) and [SelectRailMode](../../../../internal/smsengine/gui/editor/tiles/modes.go#L96) share the button bounds. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go#L94) routes ordinary clicks through clickMode. [selectMode](../../../../internal/smsengine/gui/editor/tiles/modes.go#L55) closes Library, cancels a live stroke and releases focus before returning from Generator. An already active mode returns immediately.

[Workspace input](../../../../internal/smsengine/gui/editor/workspace.go) routes a visible draft to [updateImport](../../../../internal/smsengine/gui/editor/import_input.go#L194). The rail hit still hides Import when the underlying mode was already Editor. [startImport](../../../../internal/smsengine/gui/editor/import.go#L84) reuses that draft. [Dialog input](../../../../internal/smsengine/gui/editor/shell/dialog.go#L44) intercepts clicks during confirmation.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant T as Tiles
    participant H as History
    participant P as Project
    User->>W: Click Editor
    alt Warning open
        W-->>User: Keep warning until resolved
    else Import visible
        W->>T: SelectRailMode
        W->>W: Hide draft and release pan or slider
    else Generator or Library
        W->>T: UpdateAt then clickMode
        T->>T: Select Editor and release input
    else Already editing
        T-->>User: Keep current view
    end
    opt Editor active
        User->>T: Finish Pencil stroke
        T->>T: Validate and commit sheet
        W->>H: Finish changed revision
        User->>W: Undo or Redo
        W->>H: Restore checkpoint
        H->>W: Prepare through source callback
        W->>T: Restore tileset
        User->>W: Save
        W->>P: SaveConfig
        alt Failure
            W-->>User: Keep dirty and permit retry
        else Success
            W->>H: MarkSaved
        end
        User->>W: Edit again and close or switch
        W-->>User: Cancel retains edits or discard keeps saved file
    end
```

[Sheet commit](../../../../internal/smsengine/gui/editor/tiles/sheet.go#L195) changes the revision. [History.Finish](../../../../internal/smsengine/history/history.go#L92) ignores unchanged revisions. The [restore adapter](../../../../internal/smsengine/gui/editor/history.go) implements the source callback. [Workspace Save](../../../../internal/smsengine/gui/editor/assets.go#L151) advances the saved position after [SaveConfig](../../../../internal/smsengine/gui/editor/project/project.go#L135) succeeds.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> S[editor/shell]
    W --> H[smsengine/history]
    W --> P[editor/project]
    T --> H
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> G[romkit/assetgen]
    T --> L[romkit/assetlibrary]
    T --> R[romkit/tile]
    H --> R
    H --> E[edit]
    P --> R
    P --> O[os]
```

The [mode test](../../../../internal/smsengine/gui/editor/tiles/modes_test.go#L12) verifies selection, ink, zoom, dirty state and focus. The [draft tests](../../../../internal/smsengine/gui/editor/import_discard_test.go) cover dialog cancellation and hidden imports. The following focused checks passed.

```sh
e=internal/smsengine/gui/editor
go list -json ./$e ./$e/tiles ./$e/project ./internal/smsengine/history
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./$e ./$e/tiles ./internal/smsengine/history -run 'EditorRailResumesCorrectedImport|ModesKeepSelectionAndPreviewState|ModeCommandsAndFocus|TileSessionRetainsDraftAndMode|ImportDiscardConfirmation|CloseWithProjectAndImport|SharedSearchHistoryAcrossModes|GestureAndSavePoint|NoDesktopDependencies|TilesSaveFailureRetryAndCleanRepeat|ReplacementDiscardCommitsOnlyAfterOpen'
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a workspace regression test that clicks Editor while Import covers an already active Editor, then reopens Import. Assert draft identity, corrections, active tileset and history at both sizes. | gui/editor | Implemented | F02. [TestEditorRailResumesCorrectedImport](../../../../internal/smsengine/gui/editor/import_test.go#L626) passed at both sizes and covers the S03 round trip. |
| R02 | Workflow | Show “Resume artwork import” on hover when a draft is hidden. Keep the existing hint when no draft exists. | gui/editor and tiles | Implemented | F02. The [hint](../../../../internal/smsengine/gui/editor/tiles/draw.go#L102) passed [S04](S04.gif) and [S05](S05.gif) before opening, while hidden and after discard. |

## File review

The reviewer accepted all three return paths. Compare frames 2, 8 and 14 of [S04](S04.gif) and [S05](S05.gif) for the updated hover text.

**Reviewer notes**

1. The behavior is correct in all situations.

**Feedback log**

**F01 · Reviewer note 1 · S01–S03 · Accepted**

> The behavior is correct in all situations.

The reviewer confirmed the return paths from Generator, Library and Import. The usability check passes.

**F02 · Chat · R01 and R02 · Implemented**

> Add the test and show “Resume artwork import” for hidden drafts

The regression test clicks both rail buttons with a second tileset active and verifies draft identity, correction history, project history and the active tileset. The revised hover text appears only while the import is hidden. S04 and S05 verify the result.
