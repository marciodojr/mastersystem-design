# M115 · Search · Enter

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Feedback implemented · S04 and S05 show the current behavior. S01–S03 document the previous behavior.

## Process

Filter the sheet cards, explicitly choose one, then paint and save one pixel. Try an unavailable name before painting to detect an accidental change of sheet.

## Starting point

Linux Xvfb, revision `b33e83b` with local Swap and search changes. Reuse the [isolated two-project setup](../115-search-tile-sets/review.md#starting-point). Add Gem 3 after Gem 2 with one copy of the original pattern and first ink 5. Begin clean on Default Tile Set with no history, a private library and no filter.

## Control

Tiles → Editor → Project tile sets → Search tile sets. Focus the field and use Enter or keypad Enter (the confirm binding). Pick a card to open the sheet.

## Expected behavior

Both Enter keys have no effect. Keep typing to narrow the results, then choose a card. No match should preserve the active sheet. Switching sheets alone should never dirty the project or add an asset undo step.

## Validation method

Launch the current desktop build in private X11 sessions. Capture paced window states with xdotool and the Tiles capture helper. Compare each manifest snapshot with the original or saved bytes. Only pixel 26 of the second pattern should change from 7 to 1. Verify B and the library remain unchanged.

- S01 at 1160 × 820. Type gem and immediately confirm. Check the first match, a miss, Undo and Redo, denied Save and retry. Branch, cancel close, discard and reopen.
- S02 at 848 × 620. Select Gem 3 by pointer. Pause after typing gem and confirm with keypad Enter. Check a miss, painting, history, Save, branching and replacement with B. Cancel once, discard and reopen A.
- S03 at 848 × 620. Add five more sets to overflow the dock. Find the offscreen Oak 7 ahead of Oak 8, repeat Enter, paint and save. Only pattern ID 9 should change.

- S04 and S05 after F01. At both widths, start on Default, type gem, press Enter, narrow to Gem 2, press keypad Enter, try a miss and correct it. Only clicking the card should switch sheets. Paint and verify the saved pattern.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S04 and S05 keep Default active until the card click. |
| Undo | Pass | Ctrl+Z reverses the pixel edit. Selecting a sheet creates no project edit. |
| Redo | Pass | Ctrl+Y restores the pixel. A later stroke after Undo replaces the previous branch. |
| Save | Pass | S01 denies a write, retries and checks the saved pixel. S02 checks the same edit at minimum width. |
| Discard changes | Pass | S01 closes and S02 replaces A. Both cancel first and reopen A after discard. |
| Runtime calls | Pass | Input, filter, selection and commit paths traced below. |
| Package imports | Pass | Checked with go list on editor, tiles and history. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The current title changes only on a card pick. A miss shows “No matching tile sets.” |
| Repeated work | S01 confirms immediately after typing. S02 waits for filtering. After F01, Enter leaves the normal debounce active. No runtime call counter was used. |
| Undo unit | Search edits join the Tiles timeline. Opening a card is navigation. Painting is the project edit. |
| Repeated activation | S04 and S05 retain focus through repeated Enter presses. S01 retries a denied write. |
| Cancellation and focus | Enter keeps the query editable. After a miss the previous artwork stays on screen. Clearing the query restores the cards. |

## Scenarios

### S01 — Confirm immediately at 1160 × 820

**Steps** Type gem and send Enter without an idle pause. Expect Gem 2. Replace the query with zzz and confirm. Clear it, paint, undo and redo. Make A read-only, attempt Save, restore permissions and retry with Ctrl+S. Branch the history, cancel close, then discard and reopen.

![Immediate confirmation, empty result, failed save and close](S01.gif)

**Result** Pass. The latest text selected Gem 2. A miss kept it open. The denied write preserved the file. Retry saved the intended pixel and reopening retained only that change.

### S02 — Keypad confirmation at 848 × 620

**Steps** Open Gem 3 by pointer. Type gem and wait for both cards. Use keypad Enter, then test zzz with Enter. Clear the query, paint, undo, redo and save. Branch, cancel replacement, open B and reopen A.

![Keypad Enter switches from Gem 3 to Gem 2](S02.gif)

**Result** Pass. The first result won over the active card. The empty result kept Gem 2 open. Cancel retained the later edit. Replacement opened Pickup Room and A retained only the saved pixel.

### S03 — Offscreen matches and repeated Enter at 848 × 620

**Steps** Start with four of eight cards visible. Type oak, wait and press Enter twice. Paint Oak 7, undo, redo and save.

![Oak 7 opens from outside the visible row and remains active](S03.gif)

**Result** Pass. The second Enter left Oak 7 active. Only index 26 of pattern ID 9 changed. Oak 8 was untouched. Across all three runs, 74 manifest snapshots matched the expected state. B and the private libraries remained unchanged.

### S04 — Explicit card pick at 1160 × 820

**Steps** Type gem and press Enter. Type a space and 2 without refocusing. Press keypad Enter on the single match. Add x and press Enter with no matches. Correct with Backspace, then click Gem 2, paint, undo, redo and save.

![Search retains focus until the explicit card pick at 1160 × 820](S04.gif)

**Result** Pass. The title stayed Default Tile Set until the click. Typing continued after both keys. The saved file changed only pixel 26 of pattern ID 2 from 7 to 1.

### S05 — Explicit card pick at 848 × 620

**Steps** Type gem and press Enter. Type a space and 2 without refocusing. Press keypad Enter on the single match. Add x and press Enter with no matches. Correct with Backspace, then click Gem 2, paint, undo, redo and save.

![Search retains focus until the explicit card pick at 848 × 620](S05.gif)

**Result** Pass. The title stayed Default Tile Set until the click. Typing continued after both keys. The saved file changed only pixel 26 of pattern ID 2 from 7 to 1.

## Code and packages

Static trace checked against S04 and S05. The [sheet browser](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go#L127) ignores the [confirm binding](../../../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml#L7) before [text handling](../../../../internal/smsengine/gui/editor/tiles/search.go#L30). This preserves typed characters and leaves the debounce alone. Clicking a filtered card calls [chooseSet](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go#L94). [RecordSearch](../../../../internal/smsengine/history/history.go#L46) handles typing separately. A later [stroke](../../../../internal/smsengine/gui/editor/tiles/sheet.go#L195) supplies the data for [Save](../../../../internal/smsengine/gui/editor/assets.go#L155). [Close](../../../../internal/smsengine/gui/editor/workspace.go#L120) checks for pending changes.

Focused [filter tests](../../../../internal/smsengine/gui/editor/tiles/search_test.go) and [history tests](../../../../internal/smsengine/gui/editor/sheet_test.go#L289) passed under Xvfb. The recordings cover the choice between two matches.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant F as Text field
    participant H as History
    W->>T: Type query
    T->>H: Record query change
    W->>T: Enter or keypad Enter
    T->>F: Preserve focus and query
    T->>T: Filter on normal idle delay
    opt User clicks a matching card
        T->>T: Open chosen sheet
    end
    W->>T: Paint pixel
    W->>H: Record project edit
    W->>W: Save or discard later edits
```

Direct package imports verified with go list.

```mermaid
flowchart LR
    editor --> tiles
    editor --> history
    tiles --> history
    tiles --> interaction
    tiles --> ui
    tiles --> tile
    history --> tile
    history --> edit
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a regression test that confirms before the delay expires, then confirms a miss. Check the active set ID, focus and unchanged project revision with both Enter keys. | editor/tiles | Implemented | [Navigation test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go#L184) and [typing test](../../../../internal/smsengine/gui/editor/tiles/search_test.go#L97) cover F01, including a character delivered with Enter. |
| R02 | Workflow | Extend the Search hover label to explain that Enter opens the first match. | editor/tiles | Rejected | F01 requires an explicit pick. The tooltip now says “Filter by name, then pick a tile set”. See S04 and S05. |

## File review

S04 and S05 show the updated behavior at both widths.

**Reviewer notes**

1. Pressing Enter on Search will not have any effect. User will have to pick the filtered tileset even if it is just one listed after searching.

**Feedback log**

- F01 · File review · “Pressing Enter on Search will not have any effect. User will have to pick the filtered tileset even if it is just one listed after searching.” Implemented in S04 and S05. Both keys retain focus and only an explicit pick opens the result.
