# M115 · Browser wheel

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** R01–R03 implemented · Follow-up recordings ready

## Process

Browse to Stone 15 without leaving the drawing, deliberately open its card, save a highlight and discard the next change.

## Starting point

- Revision `7fda095` · Linux with separate Xvfb sessions, homes and libraries. The build includes the pending Toggle selection, Arrow navigation and Browser resize grip changes.
- Extend the [eight-card fixture](../115-toggle-selection/review.md#starting-point) through Stone 15. Each Stone N has a copy of tile 1 with first index N, ID N+2 and slot 0. Start on Default Tile Set, clean history, one row, normal card scale, empty search.

## Control

Tiles → Editor → Project tile sets. Wheel over cards to browse. Ctrl+wheel changes card size. Arrow keys also navigate but open the target. Check search capture and the first and last row limits.

## Expected behavior

Scroll to the last row without changing pixels.

Scrolling changes the visible range without opening a card, altering zoom or creating history. Ctrl+wheel on a card changes preview size without zooming the drawing. After an explicit click, only Stone 15 pixel (3,2), ID 17 index 19, should change from 7 to 1 on disk.

## Validation method

S01 at 1160 × 820 checks six columns, failed Save, retry and close. S02 at 848 × 620 checks four columns and project replacement. Use paced desktop GIFs and compare the entire project JSON. Check rapid wheel events and a pause, reverse direction, undo and redo across scrolls, branch, discard and reopen.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03 and S04 browse with the search field focused. TestSheetBrowserWheel verifies fractional and multi-step motion. |
| Undo | Pass | After scrolling away from Stone 15, Ctrl+Z undid the highlight in one step. |
| Redo | Pass | Ctrl+Y restored the highlight. After a second paint, Undo and a different paint, Redo preserved the new branch. |
| Save | Pass | S01 rejected the first write. Retry and S02’s direct save matched the complete expected project. |
| Discard changes | Pass | S01 cancelled close and then discarded. S02 cancelled replacement and then switched to B. Both reopened A with only the saved edit. |
| Runtime calls | Pass | Desktop recordings, input probe and thumbnail call counts below. |
| Package imports | Pass | Verified direct imports of editor and editor/tiles with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Range and cards move together. The active canvas stays on Default Tile Set until Stone 15 is clicked. Ctrl+wheel changes the cards alone. |
| Repeated work | Three quick downward wheel events and a pause reached 13–15 at both sizes. Further downward input caused zero additional rasterizations in the probe. |
| Undo unit | Scrolling and card zoom have no project history step. TestSheetSearchAndPaintShareHistory separately checks both orders of typing and painting. |
| Repeated activation | At the first and last row the range stayed bounded. The original probe treated −3 and −0.2 alike. The regression test now verifies the full delta and accumulation across updates. |
| Cancellation and focus | S03 and S04 keep the caret while scrolling cards. Escape clears the filter. Applying a search, changing card zoom or releasing workspace input resets fractional motion. No pending scroll or draft to cancel. OS focus loss and a physical trackpad were not tested. |

## Scenarios

Hover the first card, scroll up at the top, focus the empty search field and scroll down over the cards. Press Escape. Return to the top, enlarge and restore cards with Ctrl+wheel. Scroll one row and reverse. Send three downward wheel events 120 ms apart, pause, scroll through the end and try another step. Click Stone 15. Zoom the drawing five steps, paint (3,2), scroll up in the browser, undo, redo and save. Paint (4,2), undo, paint (5,2) and try Redo. Discard the branch and reopen. The GIFs use paced X11 captures. Rings mark the pointer, not the timing of individual wheel events.

### S01 — Six columns at 1160 × 820

**Steps** Follow the sequence above. Remove directory write permission for the first Save, verify the original bytes, restore permission and retry. Cancel close, check M, then close with discard. Reopen A and wheel to the last card again.

![Six cards per row, a partial last row, failed Save, retry and reopen](S01.gif)

**Result** Partial. With search focused the range stayed at 1–6. After leaving search the first step showed 7–12 and reversing restored 1–6. The final row held Stone 13 through Stone 15. After painting, browsing back to 7–12 left Stone 15 open. Save changed only tile ID 17 at offset 19 from 7 to 1. Reopening retained the saved bytes.

### S02 — Four columns at 848 × 620

**Steps** Repeat with direct Save. Cancel opening B, check M, then discard and open B. Verify B accepts M before reopening A.

![Compact card scrolling and zoom, then an edit to Stone 15 and project replacement](S02.gif)

**Result** Partial. Focused search again kept the first row stationary. After Escape the first step showed 5–8 and the burst reached 13–15. An extra wheel step stayed there. The visible range moved to 9–12 after painting while Stone 15 stayed open. The same single-index edit survived replacement and reopen.

### S03 — Browse during search at 1160 × 820

**Steps** With the three suggestions applied, type `ston`, wait for the filter, move the caret left and wheel down on the first card. Press Right and type `e` without clicking. Scroll the updated results, press Escape and repeat S01 including the failed save and retry.

![The second filtered row opens for browsing while the caret stays in search](S03.gif)

**Result** Pass. The range moved from 1–6 to 7–12. The field accepted the final letter and displayed `stone`. The second scroll again showed 7–12. No set opened until the explicit click. The unfiltered burst reached 13–15 by the pause. The saved data matched the single expected pixel after reopening.

### S04 — Browse during search at 848 × 620

**Steps** Use the S03 search sequence and the S02 replacement route. Confirm that Ctrl+wheel affects the cards and that the last row remains reachable after returning to the default size.

![Four cards per row and continued typing after scrolling the filtered list](S04.gif)

**Result** Pass. The filtered range moved from 1–4 to 5–8 with search still focused. The burst reached 13–15 after clearing search. The active canvas remained unchanged until the card click. The saved highlight survived replacement and reopen.

## Code and packages

[ReadInput](../../../../internal/frontend/ui/input.go) samples the wheel. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes browser events through [browserInput](../../../../internal/smsengine/gui/editor/tiles/browser.go). [sheetList](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) calls [editSearch](../../../../internal/smsengine/gui/editor/tiles/search.go) first. Wheel input over the cards is handled before keyboard capture returns. scrollRows converts accumulated motion into whole rows and drops excess at boundaries or reversal. [wheelStep](../../../../internal/smsengine/gui/editor/tiles/canvas.go) remains specific to zoom in this path. Drawing evicts hidden thumbnails through keepVisible and obtains visible textures through sheetThumbnail. The wheel path stops before [openSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go). The [workspace](../../../../internal/smsengine/gui/editor/workspace.go) handles later saves.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant B as Sheet browser
    participant P as ROMKit
    W->>T: UpdateAt with wheel input
    T->>B: browserInput and sheetList
    alt Ctrl and pointer over cards
        B->>B: Resize cards and retain anchor row
    else Wheel over browser
        B->>B: Accumulate partial steps and clamp row
    end
    opt Search focused
        B-->>T: Keep search caret and consume keyboard input
    end
    T->>B: Draw visible cards
    opt Uncached thumbnail
        B->>P: Read sheet pixels
    end
    Note over T,B: Wheel stops without a history entry
    W->>T: Explicit card click and pencil stroke
    T->>P: Open sheet and commit changed pixels
    W->>W: Undo and redo the stroke
    W->>W: Save or retry after failure
    W->>W: Discard later changes on close or switch
```

```mermaid
flowchart LR
    editor --> tiles
    editor --> ui[frontend/ui]
    tiles --> ui
    tiles --> interaction[frontend/interaction]
    tiles --> tilepreview[frontend/tilepreview]
    tiles --> tile[romkit/tile]
```

**Supporting checks before implementation.** A temporary Go overlay counted sheetRaster calls and drove UpdateAt followed by sheetList drawing at both shell content sizes. Use one default sheet plus 14 one-tile sets and send vertical deltas +1, −3, −0.2, −0.2, −0.2, −1, 0, +1. At six columns the zero-based offsets were 0, 1, 2, 2, 2, 2, 2, 1. At four columns they were 0, 1, 2, 3, 3, 3, 3, 2. Both first passes rasterized exactly 15 cards. Returning one row brought totals to 21 and 19 because the previous row had been evicted. A second idle draw reused all visible thumbnails. Empty and single-result filters stayed at offset zero. Active sheet, tab count, project snapshot, revision and clean state stayed unchanged. The overlay was used only for these checks.

[TestSheetBrowserWheel](../../../../internal/smsengine/gui/editor/tiles/sheet_navigation_test.go) now checks both shell sizes. Five 0.2 inputs and ten 0.1 inputs each produce one row. A single three-step sample reaches the last row from the top in both layouts. The test also checks reversal, limits, idle updates, partial movement across zoom and search changes, focused caret position, continued typing, empty and single-result filters, selection and project state. Fractional events are supplied directly in Go. Desktop recordings use a simulated mouse wheel.

Passing repository checks include [TestSheetTabs](../../../../internal/smsengine/gui/editor/tiles/sheet_tabs_test.go), [TestSheetBrowserNavigation, TestSheetBrowserThumbnail and TestSheetFitAndMapWheelGestures](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go).

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a permanent wheel regression test at both widths covering partial last rows, empty results, card zoom isolation and unchanged selection and history. | Tiles browser | Implemented | [TestSheetBrowserWheel](../../../../internal/smsengine/gui/editor/tiles/sheet_navigation_test.go) passed at both widths. |
| R02 | Workflow | Allow wheel scrolling over cards while search retains its text, caret and keyboard focus. | Tiles browser | Implemented | [Search and pointer routing](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) verified in [S03](S03.gif) and [S04](S04.gif). |
| R03 | Workflow | Accumulate fractional vertical motion and use the full number of whole steps in a sample. Keep Ctrl+wheel zoom separate. | Tiles browser | Implemented | [scrollRows](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) passed direct event tests. [S03](S03.gif) and [S04](S04.gif) cover rapid wheel input and zoom. |

## File review

S03 and S04 show the revised behavior.

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement the suggestions” · Applied R01, R02 and R03. See the permanent regression test and S03–S04.
