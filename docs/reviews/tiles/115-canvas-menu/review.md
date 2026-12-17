# M115 · Canvas context menu

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Cut across a seam using the canvas menu, save and discard a later edit.

## Starting point

- Revision `7fda095` · Local dock and selection revisions, Linux Xvfb, private library and separate gotiles copies.
- Open clean with empty history and clipboard. Choose Gem 2 (three gems with different upper-left indices), zoom and use M to select pixels (6,2) through (9,5). Keep the initial JSON for comparison.

## Control

Editor canvas right button with selection tool. tile.browser.cut/copy/paste share availability with shortcuts. Paste requires clipboard contents.

## Expected behavior

Right-click inside and outside a selection. Check the target, unavailable actions and dismissal without a clipboard edit.

Inside preserves the region, outside targets one pixel. Escape and disabled Paste leave artwork untouched. One Cut clears only the selected area, Undo restores it, Redo reapplies it. Only Save persists.

## Validation method

S05 checks whether two quick right clicks at the same pixel accidentally activate Cut. Expect no edit without explicit confirmation of a menu item.

S01, S03 and S06 at 1160 × 820 check failed save, retry and close. S02 and S04 at 848 × 620 check replacement. Compare decoded project and reopened sheet after branching. Use xdotool and paced GIFs.

S07 and S08 repeat the right click, inspect each hint and check left-click Cut followed by Undo after the fix. Expect no edit until the left click.

Each run starts with a separate copy. Append three copies of the gotiles pattern as tile IDs 2–4 in a 3 × 1 sheet named Gem 2, with a separate Gem 3 and five extra sets in the dock. Use a private second palette and a copy of gopickuproom as project B. Coordinates are zero-based. The GIFs show real window states paced for reading. Input timing comes from xdotool, not GIF playback.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S07 and S08 verify safe dismissal and readable hints after the S05 failure. |
| Undo | Pass | S04 and S05 restore the gems and clean indicator in one step. |
| Redo | Pass | S04 reapplies Cut. After undoing Fill and painting a new pixel, Redo leaves the branch intact. |
| Save | Pass | S04 matches the full expected JSON. S03 exercises denial and retry with a smaller target. See S06 for the full size retry. |
| Discard changes | Pass | S03 close and S04 replacement both allow cancellation. Confirming and reopening keeps the saved Cut without the branch. |
| Runtime calls | Pass | S04 and S05 agree with the static routing below and the focused clipboard test. No instrumentation of individual UI frames. |
| Package imports | Pass | Direct dependencies below checked with go list on editor and editor/tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Before the fix S03 and S04 show a menu at the pointer. Right-clicking outside shrinks the target to a pixel before a command runs. |
| Repeated work | Before the fix S05 showed one edit after two clicks and no further visible change after a second. No delayed search or save is required to show this menu. |
| Undo unit | S04 shows a single Cut across two tiles. Copy has no revision in TestSheetClipboard. Search ordering is covered separately by TestSharedSearchHistoryAcrossModes. |
| Repeated activation | S05 exposed unintended Cut before the fix. Shortcut and menu share commands. Simultaneous keyboard and pointer activation was not measured. |
| Cancellation and focus | S04 Escape closes the menu and keeps the new target. Clicking away consumes the click. Text focus blocks commands in code. OS focus loss was not exercised. |

## Scenarios

### S01 — Locate Gem 2 at 1160 × 820

**Steps** Select the second card and zoom to locate the first tile for a seam selection.

![Wide canvas after zoom](S01.gif)

**Result** Partial. The recording script expected a yellow outline and stopped before input. Disk stayed clean. S03 uses the blue artwork bounds.

### S02 — Locate Gem 2 at 848 × 620

**Steps** Repeat the same setup on the compact canvas.

![Compact canvas after zoom](S02.gif)

**Result** Partial. Same capture limitation. S04 resumes the intended test from a fresh copy.

### S03 — Retarget, cancel and retry Save at 1160 × 820

**Steps** Right-click inside the selection, try disabled Paste, then right-click outside and dismiss with Escape. Repeat with an outside click. Reselect the seam, choose Cut, undo and redo. Remove folder write access for Save, restore it and retry. Fill, undo, paint a branch, try Redo, cancel close, then discard and reopen.

![Wide menu, one-pixel cut, save rejection and recovery](S03.gif)

**Result** Partial. The second drag did not leave the intended 4 × 4 selection. Cut affected only (7,3), changing index 4 to zero. The failed save left the original bytes intact. The retry preserved exactly this smaller edit after close. The recording does not establish why the drag fell short.

### S04 — Cut across the seam at 848 × 620

**Steps** Repeat S03 with normal write access. Cancel opening B, check that M still works, then open B and discard the branch. Reopen A.

![Compact menu, cut across two gems and replacement](S04.gif)

**Result** Pass for the edit lifecycle. Disabled Paste and both dismissals made no edit. The selected 16 pixels contained ten nonzero indices. Exactly those ten cleared. All other JSON values including the third gem matched. The Cut tooltip obscures Copy when the menu opens.

### S05 — Repeat right click at 1160 × 820

**Steps** With pixel selection active, right-click twice at (7,3) 230 ms apart, wait one second and undo. No left click or clipboard shortcut is sent.

![Repeated right click produces an unsaved edit that Undo removes](S05.gif)

**Result** Fail. Cut runs on the second right click. The sheet becomes dirty and one Undo restores it. Disk stays unchanged. The initial selection was smaller than planned, but the menu still opened directly under the pointer.

### S06 — Hold the drag endpoint at 1160 × 820

**Steps** Repeat S03 with 650 ms at press and after release before moving the pointer away. Check the selected area before choosing Cut.

![Full seam cut, rejected save, retry and reopened artwork](S06.gif)

**Result** Pass for the lifecycle. Both sides of the seam clear. The failure left the project unchanged and dirty. Retry matched the expected decoded project from S04. Close cancellation kept the draft and confirmed discard preserved the saved bytes on reopen.

### S07 — Dismiss without editing at 1160 × 820

**Steps** Select the seam, double right-click 230 ms apart, pause and reopen. Hover each row and right-click Paste. Left-click Copy, right-click enabled Paste, then left-click Cut and undo.

![Wide menu keeps all three rows readable and dismisses without cutting](S07.gif)

**Result** Pass. The selection survived repeated clicks. All hints appeared above Cut. Paste stayed unavailable until Copy. Only the explicit Cut cleared pixels. Undo restored the artwork and the file stayed byte-identical.

### S08 — Dismiss without editing at 848 × 620

**Steps** Repeat S07 in the compact window, inspecting the longer unavailable Paste hint.

![Compact menu with hints above all commands and explicit Cut followed by Undo](S08.gif)

**Result** Pass. All three commands remained visible. Right-click dismissed both disabled and enabled Paste without retargeting. Left-click Cut and Undo worked and disk stayed unchanged.

## Code and packages

Static trace updated after F01. A second right click returns before row hit testing. Each row sets its hint relative to the first row’s top edge. [TestSheetClipboardRightClickDismisses](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) checks all three enabled commands with a preloaded clipboard, a distinct source pixel and an existing selection. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes an open popup to [browserInput and clipboardMenu](../../../../internal/smsengine/gui/editor/tiles/browser.go). [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) anchors its first row to the pointer. Outside the selection it chooses a single pixel or an aligned 8 × 8 tile in tile mode. Inside it tests the bounding rectangle. [Command guards](../../../../internal/smsengine/gui/editor/tiles/commands.go) reject room preview and text focus. The [Copy follow-up](../115-menu-copy/review.md) enabled irregular selections. Only the pixel route was recorded.

[applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) captures before clearing. [finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go) uses [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). The workspace owns [history restoration](../../../../internal/smsengine/gui/editor/history.go), [save](../../../../internal/smsengine/gui/editor/assets.go), [close](../../../../internal/smsengine/gui/editor/workspace.go) and [discard confirmation](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

Focused checks passed with `EGL_PLATFORM=x11 go test -count=1 ./internal/smsengine/gui/editor/tiles -run 'SheetClipboard|Search|Mask'`. See [TestSheetClipboard](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) and [search history](../../../../internal/smsengine/gui/editor/tiles/search_test.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant R as ROMKit
    W->>T: UpdateAt with right click
    T->>T: pixelInput selects target and opens menu
    alt Second right click, Escape, outside click or disabled row
        T->>T: Close without edit
    else Left click on enabled row
        T->>T: clipboardMenu executes command
        alt Copy
            T->>T: Capture only
        else Paste larger than target
            T->>T: Report size error
        else Cut or fitting Paste with changes
            T->>R: finishPixels calls PaintSheet
            R-->>T: Updated project on success
            T-->>W: Changed revision for history
            W->>T: Restore on Undo or Redo
            W->>W: Save snapshot or discard later changes
        end
    end
```

Direct imports verified with go list. The history and save arrows above describe runtime coordination.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> R[romkit/tile]
    T --> C[romkit/tileui]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Separate dismissal from activation in browserInput. Only left clicks should activate rows. Test repeated right clicks on all three rows with unchanged pixels, clipboard and revision. | Tiles | Implemented | [Dismissal](../../../../internal/smsengine/gui/editor/tiles/browser.go) verified in [S07](S07.gif) and [S08](S08.gif). TestSheetClipboardRightClickDismisses covers the former combined click flag. |
| R02 | Workflow | Keep hints outside the entire menu using [PlaceHintAbove](../../../../internal/frontend/ui/hint.go). Check all labels at both sizes. | Tiles | Implemented | [Menu hints](../../../../internal/smsengine/gui/editor/tiles/browser.go) verified in [S07](S07.gif) and [S08](S08.gif) after the overlap in S04. |

## File review

The second right click now dismisses the menu. Escape still keeps the selection made when the menu opened.

**Reviewer notes**

**Feedback log**

F01 · Chat · S05 · “implement the suggestions, a second right-click should dismiss the menu.” Applied to [browserInput and clipboardMenu](../../../../internal/smsengine/gui/editor/tiles/browser.go). See S07 and S08.
