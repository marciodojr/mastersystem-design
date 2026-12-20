# M115 · Search tile sets

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Feedback implemented · S05–S08 verify the changes. S01 and S02 document the previous shortcut failure.

## Process

Find Gem 2, edit one pixel, save it and discard a later edit. Clear a filter that hides every card without losing the active sheet.

## Starting point

Linux Xvfb, revision `b33e83b` with local Swap tests and notes. Copy gotiles into A, with a private empty library and a Pickup Room copy in A/B. Append Gem 2 as a three-column sheet in slot 0 using three copies of the original tile with the first ink set to 2, 3 and 4 respectively. Start clean on Default Tile Set with empty history and search.

## Control

Tiles → Editor → Project tile sets → Search tile sets. Click the field, type, select text and clear with Backspace. Enter is a separate review.

## Expected behavior

Typing filters names after 250 ms. A rapid burst forms one history step. A pause separates edits. Clearing shows both cards. An empty result leaves the active sheet intact. Only committed edits change project data. Undo and Redo follow chronological order across focus changes.

## Validation method

Use a private X11 display and the desktop build. Record paced window states with xdotool and the capture helper. Compare every manifest snapshot to the original bytes or saved file. Only pixel 26 of pattern 2 should change from 7 to 1 on disk.

- S01 at 1160 × 820. Filter first, paint, undo and redo both, deny directory writes, retry Save, branch, cancel close and discard on close. Reopen A.
- S02 at 848 × 620. Paint first, search, undo and redo both, save, branch, cancel replacement and discard by opening B. Reopen A.
- S03 and S04 repeat S01 and S02 with longer pauses and the Save button. Verify the same disk delta and both discard routes after the keyboard attempt failed.

- S05 and S06 at both sizes. Type and clear gem, draft a rename to Forest, confirm and undo. Only confirmation should enable Save.

- S07 and S08 repeat both edit orders with gemx hiding the active sheet. Save with Ctrl+S and verify a clean search is empty on reopen.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both sizes show the field, one match, no matches and both cards after clearing. |
| Undo | Pass | S01 undoes the stroke first. S02 undoes the query first. |
| Redo | Pass | S01 and S02 restore the earlier action before the later one. |
| Save | Pass | S03 and S04 verify the button. S07 and S08 verify Ctrl+S after the fix. |
| Discard changes | Pass | See the replacement and close retests below. |
| Runtime calls | Pass | The input and history paths below account for both orders and the shortcut failure. |
| Package imports | Pass | Checked direct imports with go list for editor, tiles and history. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The query appears before the cards change. S01 and S02 show the previous cards briefly. |
| Repeated work | TestSearchDebounce checks three edits, one due event after 250 ms idle and no second event. TestSheetFilterRevision checks invalidation. |
| Undo unit | One Undo removes the rapid gem burst. Refocusing search does not jump over painting. |
| Repeated activation | Clearing applies immediately and cancels the queued filter. A failed save must remain retryable. |
| Cancellation and focus | X extends the focused query. Ctrl+Z and Ctrl+Y reach Tiles history. S07 and S08 preserve the query on Ctrl+S. |

## Scenarios

### S01 — Search, paint and retry a failed save at 1160 × 820

**Steps** Hover, type gem, open Gem 2 and paint. Refocus Search. Undo twice and redo twice. Add x to hide both cards, select all and clear. Deny writes, click Save, restore permissions and press Ctrl+S. Expect a retry with an empty query.

![Searching before painting and retrying with search focused](S01.gif)

**Result** Fail. Undo removed the pixel before the query. Redo restored both. The denied write left the original file intact. Ctrl+S changed the query to s and left the project dirty.

### S02 — Paint, search and save at 848 × 620

**Steps** Open Gem 2, paint, then type gem. Undo twice and redo twice. Add x, clear the query and press Ctrl+S. Expect the painted pixel to persist.

![Painting before searching and attempting keyboard Save](S02.gif)

**Result** Fail. The query disappeared first and the pixel second. Redo restored the pixel first. Ctrl+S filtered the browser to Default Tile Set and left the manifest unchanged.

### S03 — Retry by button and discard on close at 1160 × 820

**Steps** Repeat S01 with the Save button for retry. Paint, undo, paint a different pixel and attempt Redo. Cancel close, close again, discard and reopen.

![Saving by button and cancelling then accepting close](S03.gif)

**Result** Pass. Save persisted only the expected pixel. Branching kept the new stroke. Cancel returned to dirty Gem 2. Reopening showed both cards and only the saved edit.

### S04 — Save by button and discard by replacement at 848 × 620

**Steps** Repeat S02 with the Save button. Branch as in S03. Open B, cancel discard, then repeat and confirm. Reopen A.

![Replacing a dirty project after search and restoring the saved sheet](S04.gif)

**Result** Pass. Cancel retained the edit. Confirm opened Pickup Room. Reopening A preserved only the saved change. Across S01–S04 all 90 manifest snapshots matched the expected disk state. B and the private libraries remained unchanged.

### S05 — Save eligibility at 1160 × 820

**Steps** From a clean project, filter by gem and clear. Choose Rename tile set, type Forest, confirm with Enter and undo. Expect Save to stay disabled until confirmation.

![Save stays disabled during search and rename typing at 1160 × 820](S05.gif)

**Result** Pass. Only frame 11, after Enter, showed the enabled Save background. Undo disabled it again. All 12 manifest snapshots matched the original bytes.

### S06 — Save eligibility at 848 × 620

**Steps** From a clean project, filter by gem and clear. Choose Rename tile set, type Forest, confirm with Enter and undo. Expect Save to stay disabled until confirmation.

![Save stays disabled during search and rename typing at 848 × 620](S06.gif)

**Result** Pass. Only frame 11, after Enter, showed the enabled Save background. Undo disabled it again. All 12 manifest snapshots matched the original bytes.

### S07 — Save after a denied write at 1160 × 820

**Steps** Repeat S01. Keep gemx in Search while the browser has no matches. Deny the button save, restore permissions and retry with Ctrl+S.

![Keyboard retry keeps the temporary filter and saves the painting](S07.gif)

**Result** Pass. The retry saved only the pixel at index 26. The filter remained gemx. Clearing it and discarding later strokes left the saved file intact.

### S08 — Save without clearing the filter at 848 × 620

**Steps** Repeat S02 and press Ctrl+S with gemx still focused. Verify the saved data and the query separately. Discard subsequent changes and return to A.

![Saving a painted pixel while the active sheet is filtered out](S08.gif)

**Result** Pass. The filter stayed visible and no extra letter appeared. The saved data matched S07. The focused regression test also reopens the project without clearing the query first.

## Code and packages

Static trace checked against the recordings. [Workspace dispatch](../../../../internal/smsengine/gui/editor/workspace.go#L196) allows Save in Tiles search before processing text. Other focused fields retain their current shortcuts. The [Save action](../../../../internal/smsengine/gui/editor/shell.go#L36) remains available by pointer. [Search input](../../../../internal/smsengine/gui/editor/tiles/search.go#L30) records reversible text changes through [RecordSearch](../../../../internal/smsengine/history/history.go#L46). The [browser](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go#L103) caches matches by revision. [Sheet commits](../../../../internal/smsengine/gui/editor/tiles/sheet.go#L195) change project data. [Save](../../../../internal/smsengine/gui/editor/assets.go#L155) persists the project. [Close](../../../../internal/smsengine/gui/editor/workspace.go#L120) can cancel or discard.

Passed the focused [search tests](../../../../internal/smsengine/gui/editor/tiles/search_test.go) and [combined history test](../../../../internal/smsengine/gui/editor/sheet_test.go#L289) under Xvfb. The recordings show discrete states. Timing comes from the deterministic debounce test.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant H as Tiles history
    participant D as Project files
    W->>T: Focused text input
    T->>H: Record reversible query
    T->>T: Apply filter after idle or clear
    W->>T: Paint selected sheet
    W->>H: Finish asset edit
    W->>H: Undo or redo in order
    H->>T: Restore query or sheet
    alt Save button or Ctrl+S in search with committed edits
        W->>D: Write project
        D-->>W: Saved or keep dirty on failure
    else Discard
        W->>W: Close or replace without writing
    end
```

Direct imports checked with go list. The query restoration callback is a runtime call.

```mermaid
flowchart LR
    editor --> tiles
    editor --> history
    tiles --> history
    tiles --> interaction
    tiles --> ui
    history --> edit
    history --> tile
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a focused Search regression test for Ctrl+S. Check the file, query, caret, selection and history after success and a failed write. | editor | Implemented | [Focused Save test](../../../../internal/smsengine/gui/editor/sheet_test.go#L438) passed, including failure, retry, selection replacement and reopening. |
| R02 | Workflow | Let Ctrl+S save while Search is focused. Keep the field active and consume the keystroke even when there is nothing to save. | editor | Implemented | S07 and S08 show the same project delta as S03 and S04, with the original query still visible. |

## File review

S07 and S08 show the temporary filter during Save. Add any follow-up observations below.

**Reviewer notes**

1. Typing in text fields should not enable the Save button.

**Feedback log**

- F01 · File review · “Typing in text fields should not enable the Save button.” Implemented. [Save eligibility](../../../../internal/smsengine/gui/editor/workspace_dialog.go#L10) now distinguishes project edits from drafts. [Toolbar and action](../../../../internal/smsengine/gui/editor/shell.go#L28) share the same condition. Drafts still count when closing or replacing a project. The [search and actor test](../../../../internal/smsengine/gui/editor/sheet_test.go#L412), [tile name test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go#L483) and [Sound tests](../../../../internal/smsengine/gui/editor/sound/draft_test.go) cover these boundaries. S01 and S02 already had an unsaved stroke before the shortcut. R01 and R02 remain separate decisions.

- F02 · Chat · “search should not be saved.” Implemented. Search stays in memory. Save writes only project edits. A search alone leaves Save disabled. See S07 and S08.
