# M115 · Menu · Cut (`cut`)

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Move a highlight from the first gem to the third, keeping the middle copy intact. Save the move and discard later work.

## Starting point

- Revision `7fda095` · Local selection, dock and popup changes including second-click dismissal. Linux Xvfb, private library and fresh gotiles copies per run.
- Open clean with empty clipboard and history. Append gems with upper-left indices 2, 3 and 4 as IDs 2–4 in Gem 2 (3 × 1), Gem 3 and five extra sets, plus a private second palette. Select Gem 2 and zoom. Compare against this initial JSON.

## Control

Editor canvas, M for pixel selection, right-click then left-click Cut (tile.browser.cut) or Ctrl+X. Requires a solid selection, no text focus or room preview.

## Expected behavior

Cut a selected rectangle, verify identical neighbors stay unchanged and paste elsewhere.

Dismissal must leave pixels unchanged. Cut must capture before clearing, in one Undo step. Paste must restore the exact source at a new position as a separate edit. Only Save writes. Discard must preserve the saved move.

## Validation method

S01 at 1160 × 820 checks cancellation, denied save, retry and close. S02 at 848 × 620 checks replacement with a private gopickuproom project. Select (2,1)–(5,4), cut, undo and redo, paste to (18,3)–(21,6), save and compare the full decoded project. Cut again with Ctrl+X, undo, branch and try Redo. Cancel then confirm discard and reopen. Use xdotool and paced real-window GIFs. Coordinates are inclusive and zero-based.

S03 at 1160 × 820 follows menu Cut with Ctrl+X after 230 ms and a pause. Paste elsewhere to determine which pixels survived. Check for an extra history step.

S04 and S05 repeat S03 at both sizes after the fix. Expect the original highlight on Paste, followed by two independent Undo steps.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S04 and S05 preserve the highlight after the repeat that failed in S03. |
| Undo | Pass | S01–S03 undo Paste and Cut separately. Undoing the first Cut returns to a clean project. |
| Redo | Pass | S01 and S02 restore each edit. A new pencil mark after Undo prevents the later shortcut Cut from being redone. |
| Save | Pass | S01 denies Save then retries. S01 and S02 match the full expected JSON and reopened artwork. |
| Discard changes | Pass | S01 cancels and confirms close. S02 cancels and confirms replacement. Reopened bytes match the saved versions. |
| Runtime calls | Pass | The sequence below matches the visible edits and permanent regression test. |
| Package imports | Pass | Verified direct dependencies with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 and S02 show the Cut hint, removal of the highlight and dirty indicator. |
| Repeated work | One capture per valid Cut by static inspection. S04 and S05 retain the clipboard through the pause. |
| Undo unit | One history revision for the first Cut and none for the second in the probe. Paste has its own step. Search ordering tested separately. |
| Repeated activation | S03 exposed clipboard loss. S04 and S05 repeat the command without losing pixels. |
| Cancellation and focus | Escape returns to the selection. Text focus is guarded in commands.go. OS focus loss was not exercised. Cut has no draft. |

## Scenarios

### S01 — Move the highlight and retry Save at 1160 × 820

**Steps** Follow the wide route above. Hover Cut and press Escape before activating it in a reopened menu. Temporarily remove directory write access for Save and restore it for Ctrl+S. After branching, cancel close then confirm discard.

![Cut on the first gem, Paste on the third, retry and reopen](S01.gif)

**Result** Pass. All 16 source indices cleared. Nine destination indices changed and seven already matched. The middle gem and all unrelated data stayed identical. Denial left disk unchanged. Retry and reopen retained the move without the branch.

### S02 — Move the highlight and replace the project at 848 × 620

**Steps** Repeat the same move, save normally, branch, cancel opening the second project, select the pixel tool, then open the second project and discard. Reopen the original.

![Compact Cut, history and discard during project replacement](S02.gif)

**Result** Pass. Same 16 source and nine destination changes. Both Undo and Redo steps worked independently. Cancellation returned to the editable sheet and the saved project survived replacement.

### S03 — Repeat Cut before Paste at 1160 × 820

**Steps** Click Cut, start Ctrl+X 230 ms later, pause, select the third gem’s destination and paste. Undo twice.

![A repeated Cut makes Paste clear the destination instead of transferring the highlight](S03.gif)

**Result** Partial. The repeated command captured the cleared rectangle. Paste cleared the target. Two Undos restored both gems, with no extra step for the repeat. Disk stayed unchanged. This pre-fix result is superseded by S04 and S05.

### S04 — Repeat Cut after the fix at 1160 × 820

**Steps** Repeat S03 using the same menu and shortcut sequence. Paste on the third gem and undo twice.

![The original highlight survives the repeated Cut](S04.gif)

**Result** Pass. Paste transferred the highlight. Undo restored the destination and then the source. No extra history step or disk change.

### S05 — Repeat Cut after the fix at 848 × 620

**Steps** Repeat S04 at compact size and inspect the untouched middle tile throughout.

![Compact view of the preserved highlight and two Undo steps](S05.gif)

**Result** Pass. The middle gem stayed intact. Paste used the original indices after the pause and both edits undid independently. Disk stayed unchanged.

## Code and packages

The diagrams are static traces verified against the recordings and tests. [clipboardMenu](../../../../internal/smsengine/gui/editor/tiles/browser.go) and [toolbarShortcut](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) share the [command](../../../../internal/smsengine/gui/editor/tiles/commands.go). An empty selection, room preview or text focus prevents activation. [Irregular selections](../115-menu-copy/review.md) are now supported. [applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) captures the selection once. Copy stores that snapshot immediately. Cut clears nonzero indices and stores the snapshot only if pixels changed.

[finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go) calls [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) on displayed cells. The workspace coordinates [history](../../../../internal/smsengine/gui/editor/history.go), [save](../../../../internal/smsengine/gui/editor/assets.go), [close](../../../../internal/smsengine/gui/editor/workspace.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant P as ROMKit
    W->>T: Menu Cut or Ctrl+X
    alt Dismissed or disabled
        T->>T: Leave clipboard and sheet alone
    else Enabled and valid
        T->>T: Capture once and compare against zero
        alt All zero
            T->>T: Keep clipboard and revision unchanged
        else Pixels changed
            T->>T: Store captured source in clipboard
            T->>P: PaintSheet
            P-->>T: Updated project or error
            T-->>W: Revision on success
            W->>T: Undo or redo one edit
            W->>W: Save snapshot or discard later edits
        end
    end
```

Direct imports checked with `go list` for editor and editor/tiles. Workspace history remains outside the Tiles package.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> R[romkit/tile]
    T --> C[romkit/tileui]
```

[Clipboard tests](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) and [shared history tests](../../../../internal/smsengine/gui/editor/tiles/search_test.go) passed. Before the fix a temporary Go test overlay preloaded index 3 in the clipboard and selected a pixel at index 1. A masked Cut preserved both. Two unmasked Cut commands yielded clipboard indices 1 then 0, with only one revision. The new [TestSheetClipboardRepeatCutAcrossSeam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) checks a mixed selection across a flipped tile, repeated Cut, Paste, unchanged neighbors and explicit Copy of zeros.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Capture the selected pixels once in applyPixels and reuse the snapshot for clearing and clipboard data. Verify a cross-tile cut and paste with an unchanged neighbor. | Tiles | Implemented | [Single capture](../../../../internal/smsengine/gui/editor/tiles/pixels.go) verified by the seam test and [S04](S04.gif). |
| R02 | Workflow | Preserve the clipboard when Cut finds only index 0. Keep Copy available for intentionally copying zeros. Test menu and shortcut repeats, Paste and history. | Tiles | Implemented | [Regression test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [S04](S04.gif) and [S05](S05.gif) verify the fix for S03. |

## File review

Cut preserves the clipboard for an all-zero selection. Copy explicitly transfers index 0, including visible background colors.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement the suggestions” · Implemented and verified in S04 and S05.
