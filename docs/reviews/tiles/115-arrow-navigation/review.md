# M115 · Arrow navigation

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** R01–R03 implemented · Follow-up recordings ready

## Process

Find Gem 2 by keyboard, paint a highlight, save it and discard a second highlight.

## Starting point

- Revision `7fda095` · Linux Xvfb, separate temporary homes and libraries, including the uncommitted toggle cancellation and hint changes.
- Use the [eight-card fixture](../115-toggle-selection/review.md#starting-point) with a clean project, first card active, empty search, no history and one visible row.

## Control

Tiles → Editor → Project tile sets. The tile.navigate.left/right/up/down keys operate outside text input. Clicking a card is the pointer alternative.

## Expected behavior

Exercise all four directions near row and page edges.

Left and Right traverse cards, Up and Down move by one row. Keep the active card visible. Check what happens at the first and last row, including missing columns. Search should retain keyboard focus. Navigation alone must leave project data and history unchanged. Only Gem 2 tile ID 2 pixel (3,2) should change to ink 1 on save.

## Validation method

S01 at 1160 × 820 checks six columns, denied Save, retry and close. S02 at 848 × 620 checks four columns and project replacement. Use paced desktop GIFs and compare the entire saved JSON. Test rapid repeats, undo and redo after switching cards, branch and reopen.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03 and S04 keep the current card at row boundaries and start on the first match after filtering. The input sampling limitation is recorded below. |
| Undo | Pass | After painting Gem 2 and navigating to Gem 3, Ctrl+Z cleared the dirty state without navigating back. |
| Redo | Pass | Ctrl+Y restored the highlight. Both runs branched after undoing a second pixel. Redo left the new branch intact. |
| Save | Pass | S01 denied the first write and retried. Both runs matched the full expected JSON and reopened unchanged. |
| Discard changes | Pass | S01 cancelled close then discarded. S02 cancelled replacement then opened B. Both retained only the first highlight on disk. |
| Runtime calls | Pass | Desktop actions and a temporary UpdateAt probe support the source trace below. No profiler attached. |
| Package imports | Pass | Checked direct imports of editor and tiles with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The card highlight, tab and canvas follow accepted arrows. Leaving the visible row scrolls the dock. Visiting a new set also opens a tab. |
| Repeated work | sheetList skips chooseSet when the target is unchanged. Each accepted move reads the sheet and visits switchTab. Returning to Gem 2 restored 6× zoom. No delayed navigation was observed. Calls were not instrumented. |
| Undo unit | Arrow navigation makes no history entry. S01 and S02 undo the paint directly. TestSheetSearchAndPaintShareHistory covers query and paint in both orders. |
| Repeated activation | Three quick Right presses at 160 ms spacing followed by a 700 ms pause advanced two cards in each recording. Three separate input events in the probe advanced three. In S03 and S04 the browser handled every Right press reported by [ReadInput](../../../../internal/frontend/ui/input.go). Two of three simulated presses reached that boundary in S03 and three in S04. These observations do not establish where the missing input was lost. |
| Cancellation and focus | Right in focused search stayed in the field. Escape returned navigation to the cards. Cancelling the discard dialog returned keyboard control. Empty results ignored Down in the probe. OS focus loss was not tested. |

## Scenarios

Use the bottom search field, try Right, then Escape. From card 1 press **← ↑ → ↑ → ↓ → ↓ ↑ ←**, one key at a time. Try three quick Right presses. Return to the first card with Up and Left, press Right for Gem 2 and zoom five steps. Paint (3,2), move to Gem 3 and undo, redo and save. Click Gem 2, paint (11,2), undo, paint (19,2) and try Redo. Discard the branch and reopen. Recordings are paced, with a pointer ring on clicks.

### S01 — Six columns and an incomplete last row at 1160 × 820

**Steps** Follow the sequence above. Remove directory write permission before Save, check the file, restore permission and retry. Cancel close, press M, then close with discard. Reopen A.

![Six-column navigation, saved highlight and cancelled close](S01.gif)

**Result** Partial. The ten keys selected cards **1, 1, 2, 1, 2, 8, 8, 8, 2, 1**. Up from Gem 2 moved left despite there being no row above. Down from Gem 2 revealed Stone 8. The quick presses stopped at Gem 3. Save failure left the original bytes untouched. After retry the only change was ID 2 at offset 19, from 7 to 1. Discard and reopen preserved the saved bytes.

### S02 — Four columns and a full last row at 848 × 620

**Steps** Repeat without forcing a save error. Cancel replacement with B, press M, repeat replacement and discard. Check B accepts M and reopen A.

![Four-column navigation and replacement after editing Gem 2](S02.gif)

**Result** Partial. The sequence selected **1, 1, 2, 1, 2, 6, 7, 8, 4, 3**. Down from Stone 7 moved right to Stone 8 despite there being no lower row. The quick presses stopped at Stone 5. The saved project matched the same single-pixel change as S01. Reopening A removed the branch and retained the saved highlight.

### S03 — Revised navigation at 1160 × 820

**Steps** Use the working tree with R01–R03. After leaving search, press **← ↑ → ↑ ↓ → ↓ ↑ ←**. Click the first card, press Up and Left, send three quick Right presses, then Down and Up. Return to the first card and press Right. Repeat the S01 edit and save checks. After reopening Gem 2, type `stone`, click the Project tile sets caption and press Down.

![Up stays on Gem 2, Down reaches the shorter row and the first filtered match opens](S03.gif)

**Result** Pass. The nine keys selected **1, 1, 2, 2, 8, 8, 8, 2, 1**. From column three Down chose the nearest available column, Stone 8. The first filtered selection was Stone 4. The full JSON comparison passed after retry and the saved bytes survived discard and reopen.

### S04 — Revised navigation at 848 × 620

**Steps** Repeat S03 at four columns with the S02 replacement route. Both follow-ups used a temporary build overlay to log Right key samples and navigation requests. It left the input and target calculations unchanged.

![Down stays on Stone 7 in the last row and enters filtered results at Stone 4](S04.gif)

**Result** Pass. The nine keys selected **1, 1, 2, 2, 6, 7, 7, 3, 2**. Down on Stone 7 preserved the column. Down after leaving search selected Stone 4. The saved project retained only the expected pixel change through replacement and reopen.

## Code and packages

[Arrow bindings](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) reach [browserInput](../../../../internal/smsengine/gui/editor/tiles/browser.go) through [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go). In [sheetList](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go), search gets first refusal. In S01 and S02 the editor added ±1 or ±column count to the active index and clamped to the entire list. The revised sheetArrowTarget keeps horizontal steps sequential, checks for an adjacent row before moving vertically, and returns the first match when the current set is absent. [openSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go) reads the pixels and [switchTab](../../../../internal/smsengine/gui/editor/tiles/sheet_tabs.go) retains the camera. [Workspace](../../../../internal/smsengine/gui/editor/workspace.go) owns saving.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant I as Interaction
    participant P as ROMKit project
    W->>T: UpdateAt with arrow
    T->>I: Check field capture and shortcut
    alt Captured, empty or unchanged
        T->>T: Keep current sheet
    else Different card
        T->>P: SheetFor and SheetPixels
        alt Unavailable
            T->>T: Reset artwork and report error
        else Available
            T->>T: Switch tab and reveal active row
        end
    end
    Note over T: Navigation stops before project edits
    W->>T: Separate pencil stroke
    T->>P: PaintSheet
    W->>W: Undo and redo across cards
    W->>W: Save or report failure and retry
    W->>W: Discard later edit on close or replacement
```

```mermaid
flowchart LR
    editor --> tiles
    tiles --> interaction
    tiles --> ui
    tiles --> tile[romkit/tile]
    editor --> history
    tiles --> history
```

**Supporting checks.** [TestSheetBrowserNavigation](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [TestSharedSearchHistoryAcrossModes and TestSearchDebounce](../../../../internal/smsengine/gui/editor/tiles/search_test.go) and [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. The navigation test exercises card clicks and search. It does not assert the arrow sequence.

Before the change, a temporary Go test overlay used one default sheet and seven 1 × 1 sheets named Stone 2 through Stone 8. Send ArrowLeft, ArrowUp, ArrowRight and ArrowDown via UpdateAt, with an empty frame between keys. The first probe used display labels and produced no navigation. With the actual event names it reproduced both sequences above without changing the project, dirty flag or revision. From card 4, Down reached 8 even when the last row had only two cards. With the default active and a Stone filter applied, Down selected the sixth match at six columns and the fourth at four columns. The missing active index is −1. Adding the column count skips the first matches.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extract the card target calculation and add table tests for four and six columns, empty lists, hidden active cards and incomplete rows. | Tiles browser | Implemented | [TestSheetArrowTarget and TestSheetArrowNavigation](../../../../internal/smsengine/gui/editor/tiles/sheet_navigation_test.go) passed for both layouts. S03 and S04 confirm navigation and history. |
| R02 | Workflow | Keep Left and Right sequential. Make Up and Down stay put when no adjacent row exists. On a shorter row use the closest available column. | Tiles browser | Implemented | [sheetArrowTarget](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) passed the edge checks in [S03](S03.gif) and [S04](S04.gif). |
| R03 | Workflow | When the active set is filtered out, start any arrow at the first match. | Tiles browser | Implemented | [Navigation tests](../../../../internal/smsengine/gui/editor/tiles/sheet_navigation_test.go) cover all four keys. [S03](S03.gif) and [S04](S04.gif) verify Down after leaving the field. |

## File review

S03 and S04 show the revised behavior.

**Reviewer notes**

**Feedback log**

F01 · Chat · “proceed with the suggestions” · Applied R01, R02 and R03 and repeated both desktop checks.
