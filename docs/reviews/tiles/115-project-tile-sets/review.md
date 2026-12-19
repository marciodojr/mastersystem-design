# M115 · Project tile sets

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed.

## Process

Find Gem 2 among eight similar sheets. Mark its bottom edge, inspect Map, return to Tiles and continue editing the same gem. Keep the first mark and discard the last.

## Starting point

Revision `02880b2`, no application changes. Use Linux X11 under Xvfb, a private configuration and library, and copies of gotiles (A) and gopickuproom (A/B). Start clean in Editor on Default Tile Set, pattern 1, with empty history. Append seven independent 1 × 1 sheets named Gem 2 through Gem 8. Give each sheet, set and pattern matching IDs 2–8. Copy the original pixels, set pixel 0 to the ID and use palette 0. Set nextTileId to 9. Preserve the original room and palette.

## Control

**Project tile sets** is the bottom browser in Editor. The heading labels a grid of cards keyed by set ID. Use a visible card or an arrow key with no text focus. Check the active card, hover name, canvas title, slot and zoom. Search and the Set menu have their own reviews.

## Expected behavior

Navigation and returning from Map should preserve project data and history. The active sheet should remain Gem 2. A Pencil click on release should change one pixel from 0 to 1 on pattern 2. Undo and Redo should restore just that change. Save only the first mark at (2, 7). Discard later marks without changing the saved sheet, other sets, room or library.

## Validation method

Capture paced window states with xdotool and the skill capture helper. Compare manifest bytes at every frame and decoded data after saving. S01 at 1160 × 820 uses a card, rapid repeat, a pause, keyboard history, a failed save and retry, then close cancellation and confirmed discard. S02 at 848 × 620 uses arrow navigation and toolbar history, then cancels and confirms project replacement. Try a branch after Undo and reopen the saved project in each run. A missed mark, extra history entry, wrong active sheet or unrelated file change is a failure.

S03 repeats S01 after restoring the missing pixel-coordinate helper in the capture driver.
S04 repeats S02. After Escape returns to the edited canvas, reopen the picker and choose B again before confirming discard.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03 and S04 retained the card, zoom and mark. F02 retains the existing hover label. F03 accepts the existing tileset highlight after returning from Map. |
| Undo | Pass | S02 and S03 frame 11 removed the mark immediately after Map. Navigation added no step. Undo after Save restored Unsaved. |
| Redo | Pass | Frame 12 restored the mark. S02 frame 19 and S03 frame 20 show Redo unavailable after branching. |
| Save | Pass | S03 frames 13–14 show a failed write and keyboard retry. S02 and S04 used the toolbar. All three saved only pattern 2 at index 58. |
| Discard changes | Pass | S03 cancelled close and then exited. S04 cancelled replacement, reopened the picker and switched to B. Both reopened A with only the saved mark. |
| Runtime calls | Pass | The trace agrees with the recordings and focused tests. Calls were inferred from the source. |
| Package imports | Pass | Direct production imports checked with go list. The history package passed its desktop dependency test. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The selected card gains a border and the canvas title changes to Gem 2. The range shows four of eight sets at compact size and six at standard size. |
| Repeated work | The browser opens a different set immediately. No query debounce is involved. S01 frames 4–6 keep the zoom after a pause and two clicks 135 ms apart. |
| Undo unit | Navigation stays outside asset history. The first completed Pencil mark contributes one entry. S02 and S03 frames 10–12 show both directions. |
| Repeated activation | S03 uses the pointer and S04 uses Right. Clicking the current card again in Sheet view leaves the zoom alone. Room view has a separate return path. |
| Cancellation and focus | The workspace releases pointer capture when leaving Tiles. S03 and S04 return to the selected sheet. Escape cancels a discard prompt. The focused search route is covered separately by TestSheetBrowserNavigation. |

## Scenarios

### S01 — Repeated activation at 1160 × 820

**Steps** Hover and open Gem 2, zoom, hover the active card and click it twice. Expect the same sheet and zoom. Then attempt the Pencil edit.

![Gem 2 remains selected at 14× after repeated activation](S01.gif)

**Result** Partial. Selection and zoom survived. The capture driver lacked its pixel-coordinate helper and stopped before painting. All six snapshots matched the original. S03 repeats this route.

### S02 — Arrow navigation and cancelled replacement at 848 × 620

**Steps** Hover Gem 2, move away and press Right. Zoom, click the active card twice, paint, visit Map and return. Use toolbar Undo, Redo and Save. Step across the saved position. Mark (3, 7), undo it, mark (4, 7) and try Redo. Choose B through Open folder, cancel the warning, try to confirm again and restart A.

![Keyboard selection, a Map round trip, toolbar history and cancellation at compact width](S02.gif)

**Result** Partial. The edit, navigation and history passed. Frame 13 saved only the intended pixel. Escape at frame 23 returned directly to the editor. The driver assumed the folder picker was still open and missed the second replacement. S04 repeats it with a fresh picker.

### S03 — Failed Save, retry and close at 1160 × 820

**Steps** Repeat S01, then paint, switch to Map and return. Press Ctrl+Z and Ctrl+Y. Remove write permission on disposable A, try Save, restore permission and press Ctrl+S. Cross the saved position and create the same branch as S02. Request window close, press Escape, close again and confirm discard. Restart A and select Gem 2.

![The marked gem returns from Map, recovers from a write failure and survives restart](S03.gif)

**Result** Pass. Frames 7–10 preserve the mark and zoom. Frame 13 retained Unsaved and the original bytes after permission denial. Frame 14 saved one pixel. Frames 21–23 show the two warnings and the retained draft between them. The saved bytes survived exit and restart. A fresh session opened the first set. The final click selected Gem 2 again.

### S04 — Confirm replacement and inspect the saved sheet at 848 × 620

**Steps** Repeat S02. After cancelling, reopen Open folder, choose B again and confirm. Restart A, select Gem 2 and zoom into the bottom edge. Expect only (2, 7) to be white.

![Cancelling retains both marks, confirming opens Pickup Room and reopening A shows only the saved mark](S04.gif)

**Result** Pass. Frame 23 retained both marks after cancellation. Frames 24–28 went through the picker again and reached Pickup Room. Frame 31 shows the saved white pixel with no later mark. The original set, six other gems, catalog, palettes and all unrelated project fields matched. B, both source trees and the empty private library were unchanged. Across all four runs, 90 manifest snapshots matched their expected saved state. Map in A displayed its empty-room screen. No room was created or edited.

## Code and packages

[Workspace input](../../../../internal/smsengine/gui/editor/workspace.go#L230) routes the active view to [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go#L94). [browserInput](../../../../internal/smsengine/gui/editor/tiles/browser.go#L182) handles menus before [sheetList](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go#L133) resolves the visible set ID. A click on the current card in Sheet view returns before calling [openSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go#L52), which would reset zoom. [Deactivation](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go#L34) releases input without disposing the session.

[finishPixels and commitSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go#L106) change the revision on a valid edit. [History.Finish](../../../../internal/smsengine/history/history.go#L92) compares revisions. [Workspace restore](../../../../internal/smsengine/gui/editor/history.go#L44) prepares the [Tiles snapshot](../../../../internal/smsengine/gui/editor/tiles/history.go#L21) before committing it. [Save](../../../../internal/smsengine/gui/editor/assets.go#L151) only advances the saved position after [SaveConfig](../../../../internal/smsengine/gui/editor/project/project.go#L135) succeeds. [Dialog handling](../../../../internal/smsengine/gui/editor/shell/dialog.go#L44) separates cancellation, replacement and exit.

```mermaid
sequenceDiagram
    actor User
    participant W as Workspace
    participant T as Tiles
    participant H as History
    participant P as Project
    User->>W: Open a card or press Right
    W->>T: UpdateAt and browserInput
    alt Different sheet
        T->>T: Resolve ID and open sheet
    else Active sheet
        T-->>User: Keep the current view
    end
    W->>H: Finish with unchanged revision
    User->>T: Paint and release
    T->>T: Validate and commit pixels
    W->>H: Finish one changed revision
    User->>W: Visit Map and return
    W->>T: Deactivate then activate the same view
    User->>W: Undo or Redo
    W->>H: Restore checkpoint
    H->>W: Prepare through source callback
    W->>T: Restore and reload sheet
    User->>W: Save
    W->>P: SaveConfig
    alt Write rejected
        W-->>User: Keep Unsaved and allow retry
    else Saved
        W->>H: MarkSaved
    end
    User->>W: Edit again and request close or replacement
    alt Cancel
        W-->>User: Keep edited sheet
    else Confirm discard
        W-->>User: Exit or switch projects without saving A
    end
```

Selected direct dependencies. The reverse call from History uses an interface.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> S[editor/shell]
    W --> H[smsengine/history]
    W --> P[editor/project]
    T --> H
    T --> I[frontend/interaction]
    T --> V[frontend/tilepreview]
    T --> U[frontend/ui]
    T --> R[romkit/tile]
    H --> R
    H --> E[edit]
    P --> R
    P --> O[os]
```

The [browser test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go#L183) checks both widths, search, selection and unchanged project state. The [tab test](../../../../internal/smsengine/gui/editor/project_history_test.go#L252) checks history through Map. These tests passed along with the following checks.

```sh
e=internal/smsengine/gui/editor
go list -json ./$e ./$e/tiles ./$e/project ./internal/smsengine/history
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./$e ./$e/tiles -run 'SheetBrowserNavigation|SheetFilterRevision|TilesTabPreservesSelectionAndHistory|SheetSearchAndPaintShareHistory|TilesSaveFailureRetryAndCleanRepeat|CloseCancelKeepsUndoAndRedo|ReplacementDiscardCommitsOnlyAfterOpen'
go test -count=1 ./internal/smsengine/history
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend TestSheetBrowserNavigation to click the active card twice after zooming. Assert zoom, active ID and edit revision stay fixed at both sizes. | editor/tiles | Implemented | F01. The [regression test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go#L216) covers S01 frames 4–6 at both sizes. It failed with the active-card guard bypassed in a temporary Go overlay and passed with the original handler. |
| R02 | Workflow | Show “Current sheet · Gem 2 · 1 × 1” on the active card. Keep “Open” for other sheets and for returning from Room. | editor/tiles | Rejected | F02. The reviewer found no need for a different hover label. Keep the [existing hint](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go#L238) shown in S02 frames 2 and 5. |

## File review

Frames 7–10 of [S03](S03.gif) and [S04](S04.gif) show the selected tileset and painted pixel before and after visiting Map.

**Reviewer notes**

1. Do the regression coverage.
2. There is no need for label to change on hover.

**Feedback log**

**F01 · Reviewer note 1 · S01 and S03 · R01**

> Do the regression coverage.

Implemented in TestSheetBrowserNavigation. At both sizes a wheel event increases the rendered pixel size, then two clicks on the current card preserve the zoom, sheet ID and edit revision. Bypassing the guard reset zoom from 3× to 2× on the first click at standard width. No application behavior changed.

**F02 · Reviewer note 2 · S02 · R02**

> There is no need for label to change on hover.

Kept the same hover text for the active card and other cards. No visual change requested.

**F03 · Chat · S03 and S04 · Accepted**

> so I think the way it is is good enough

After clarifying that the highlighted card in Project tile sets identifies the tileset open in the Editor, the reviewer accepted the existing behavior. No UI changes requested.
