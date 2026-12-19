# M115 · Active colors · Swap

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All seven checks passed. Both suggestions implemented.

## Process

Swap the two inks before placing dark accents inside a gem. Check that resizing preserves the choice and only the paint reaches disk.

## Starting point

Build the Linux desktop from 02880b2 with local M115 toolbar wrapping, shared wheel navigation and the approved 20× Pixel grid rule. Use private Xvfb displays, settings and empty libraries. Start each run with disposable copies of gotiles (A) and gopickuproom (B) and the [three-pattern fixture](../115-second-row-pixel-grid/review.md#scenarios). Gem 2 has three cells in one row, using pattern IDs 2, 3 and 4 with the same drawing. Start clean with empty history. Select Gem 2, first cell, palette 0 and Pencil ink 1. Secondary ink is 0. Include the approved blue-gray canvas and boundary hint.

## Control

Tiles → Editor → Swap colors (tile.editor.swap). The only button is the opposing-arrows icon beside the swatches. S01–S05 document the previous design. S06–S09 cover the revised build. The X shortcut and Active colors inspector share the Editor command. Search should own typed text.

## Expected behavior

Exchange inks 1 and 0 immediately without dirtying the project or adding history. Two Pencil clicks at (2,3) and (3,3) should change only pattern 2 offsets 26 and 27 from 7 to 0. Undo and redo each click independently. A failed save must leave disk intact. Discard only edits after the successful save.

## Validation method

Use paced X11 captures, snapshot A after each step and check the decoded save, B, sources and library.

- S01 · Hover and swap at 848 × 620, widen to 1160 × 820, paint, use toolbar history, save, cross the save point, branch, cancel replacement, discard and reopen.
- S02 · Start wide, swap, paint, use keyboard history, deny a save, retry, branch, cancel close, discard and reopen.
- S03 · Compare rapid clicks, pause, inspector, X and search focus. Expect no project write.
- S04 · Wide continuation of S01, split at the resize for fixed-size GIFs.
- S05 · Repeat toolbar history with the wide positions after S04 used stale coordinates. Check exact pixel colors after Undo, Redo and branching.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S07 and S09 show the single button. TestQuickPencilReleaseHistory checks resizing. |
| Undo | Pass | S02 frames 9–10 restore one cyan pixel per step. The ink order stays swapped. |
| Redo | Pass | S02 frames 11–12 reapply both clicks. Frame 20 retains the new branch. |
| Save | Pass | S02 frames 13–14 show denial and retry. S04 frame 10 saves by pointer. Both reopened files have only the intended edits. |
| Discard changes | Pass | S02 cancels then confirms close. S04 cancels then confirms replacement. Both restart on A. |
| Runtime calls | Pass | Static trace below agrees with ink labels and decoded paint values. |
| Package imports | Pass | Direct dependencies below checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 and S02 frame 4 show black L 0 and white R 1. Hover shows “Swap colors [X]”. |
| Repeated work | S03 ends a rapid pair and a pause in the same state. The handler exchanges two bytes per invocation with no project I/O or deferred work. |
| Undo unit | S02 undoes individual Pencil gestures. Swap changes session state without incrementing the edit revision. |
| Repeated activation | S03 uses X and the inspector in succession. S02 retries a denied save without repeating the paint. |
| Cancellation and focus | S03 frame 10 shows x in search with unchanged inks. Clicking Swap still works. Swap has no pending draft. S02 and S04 retain edits on Escape. |

## Scenarios

### S01 — Swap at 848 × 620

**Steps** Select Gem 2. Hover over the last icon in row two and click once. Watch Active colors.

![Compact toolbar and ink exchange](S01.gif)

**Result** Pass. The swatches trade places without a paint mark. Continue in S04 with the same window.

### S02 — Save and close at 1160 × 820

**Steps** Swap, zoom, paint twice, undo twice and redo twice with shortcuts. Remove write permission from A’s directory for Save, restore it and press Ctrl+S. Undo and redo across the save point. Paint at x=4, undo, paint at x=5 and try Redo. Cancel close, close again, discard and reopen A.

![Keyboard history, permission error, retry and close](S02.gif)

**Result** Pass. The two sampled pixels went from black to cyan one by one and back. Frame 13 retains the original manifest. Frame 14 changes only the two expected indices. Frames 19–20 show x=4 cyan and x=5 black. The branch survives Escape and disappears after discard.

### S03 — Compare input routes at 1160 × 820

**Steps** Swap once, click twice 240 ms apart, pause one second, press X and click the inspector’s Swap X button. Focus search, type x and click the toolbar icon.

![Ink labels during repeated clicks, shortcut, inspector and search](S03.gif)

**Result** Pass. Frames 5 and 6 retain L 0. X changes it to 1 and the inspector restores 0. The search keystroke inserts text. The final click restores L 1. No manifest changes.

### S04 — Widen S01 to 1160 × 820 and replace the project

**Steps** Widen without reselecting the set. Zoom, paint twice, attempt toolbar history, save, add edits and open B. Cancel, retry, discard and reopen A.

![Resized window, pointer save and project replacement](S04.gif)

**Result** Partial. The swapped ink survived resizing and the saved pixel values matched S02. The driver clicked the former compact Undo and Redo positions after the toolbar moved. Neither click changed the pixels. S05 covers those controls. Frame 20 retains the extra paint after cancellation, frame 25 shows B and frame 28 shows the reopened saved gem.

### S05 — Check toolbar history at 1160 × 820

**Steps** Swap and paint twice. Click the wide Undo and Redo buttons twice each. Undo the second mark, paint at x=5 and attempt Redo.

![Pointer history with the wide toolbar positions](S05.gif)

**Result** Pass. Frames 9–12 remove and restore each mark. Frames 14–15 preserve the replacement mark with the second original mark absent. No save occurred.

### S06 — Locate the compact panel at 848 × 620

**Steps** Try the old inspector location, shortcut, search and zoom after removing the toolbar button.

![Old coordinates after the toolbar fits in one row](S06.gif)

**Result** Partial. The toolbar fits in one row. The previous coordinate opened and closed Palette. Zoom moved the gem outside the capture driver’s sampling area. No writes.

### S07 — Use the single Swap button at 1160 × 820

**Steps** Hover over the arrows in Active colors and click. Press X twice. Type x in search, clear it and click the arrows twice. Zoom and paint at (2,3), undo, redo and save.

![Wide inspector icon, tooltip and paint history](S07.gif)

**Result** Pass. Frame 3 shows the full hint and X shortcut. The swatches exchange immediately. Search keeps the typed x. Frames 15–18 show black, cyan, black and saved black. Only pattern 2 offset 26 changed from 7 to 0.

### S08 — Verify compact input at 848 × 620

**Steps** Repeat S07 with the panel button at its new height.

![Compact button, shortcut and search](S08.gif)

**Result** Partial. The icon, hint and exchanges work. The old zoom anchor still moved the gem outside the sampling area. No writes.

### S09 — Paint with swapped ink at 848 × 620

**Steps** Repeat S08 with zoom centered on the relocated gem.

![Compact Active colors swap and saved pencil mark](S09.gif)

**Result** Pass. The toolbar has no Swap button. The inspector icon and X exchange the inks. Undo restores cyan and Redo restores black. The decoded save matches S07. All 62 additional manifest snapshots matched expectations across S06–S09.

## Code and packages

Source trace, cross-checked against the desktop captures. Calls were not instrumented. [Keyboard shortcut](../../../../internal/smsengine/gui/editor/tiles/toolbar.go#L279) and the [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go#L278) share the [swap command](../../../../internal/smsengine/gui/editor/tiles/commands.go#L85). The [availability check](../../../../internal/smsengine/gui/editor/tiles/commands.go#L20) excludes other modes, active gestures, dialogs and resizing. [Stroke creation](../../../../internal/smsengine/gui/editor/tiles/pixels.go#L191) reads the current ink.

```mermaid
sequenceDiagram
  participant T as Tiles
  participant C as Command registry
  participant W as Workspace
  participant H as History
  T->>C: Active colors icon or X
  alt Editor ready
    C->>T: Exchange selectedColor and secondary
    T->>T: Redraw both swatches
  else Blocked
    C-->>T: Disabled
  end
  T->>T: Pencil captures ink and commits stroke
  W->>H: Record changed revision
  alt Save succeeds
    W->>W: Write project and mark saved position
  else Cancel close or replacement
    W->>W: Keep current project and edits
  else Confirm discard
    W->>W: Close or replace without saving
  end
```

[Sheet commit](../../../../internal/smsengine/gui/editor/tiles/sheet.go#L195), [workspace history](../../../../internal/smsengine/gui/editor/workspace.go#L238), [save](../../../../internal/smsengine/gui/editor/assets.go#L155) and [close](../../../../internal/smsengine/gui/editor/workspace.go#L120) handle the edit lifecycle. Focused Go tests under Xvfb passed for [mode and focus](../../../../internal/smsengine/gui/editor/tiles/commands_test.go#L72), Pencil gestures, [save points, retry, replacement and cancellation](../../../../internal/smsengine/gui/editor/project_history_test.go).

Selected direct imports from go list. Arrows point to dependencies.

```mermaid
flowchart LR
 W[gui/editor] --> T[editor/tiles]
 W --> H[smsengine/history]
 T --> H
 T --> C[command]
 T --> I[frontend/interaction]
 T --> U[frontend/ui]
 T --> P[frontend/tilepreview]
 P --> U
 P --> R[romkit/tile]
```

All 84 original manifest snapshots matched the expected state. B, both source trees and the private libraries remained unchanged.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a Swap test with distinct inks. Check X and pointer parity, unchanged revision, blocked activation during a stroke and two swaps restoring both inks. | editor/tiles | Implemented | [Pointer and shortcut parity test](../../../../internal/smsengine/gui/editor/tiles/commands_test.go#L273) and [pointer and resize test](../../../../internal/smsengine/gui/editor/sheet_test.go#L232) passed. |
| R02 | Workflow | Use “Swap primary and secondary inks” for both hover labels and retain the generated X shortcut. | editor/tiles | Implemented | F01 replaces the duplicate button. The [single label](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml#L122) fits at both widths in S07 and S09. |

## File review

In S07 and S09, is the icon beside the swatches easy to find and use?

**Reviewer notes**

1. Swap now is easy to find and use, the icon is good.

**Feedback log**

- F01 · Chat review of S01–S05 · “Instead of having the swap button at top toolbar can we keep only the Swap inside the panel active colors? (and there use a icon_only button)” Implemented in the [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go#L289). X still works. See S07 and S09.

- F02 · File review of S07 and S09 · “Swap now is easy to find and use, the icon is good.” Approved. Keep the single icon in Active colors. The regression test checks both inks immediately after a click, reverses the swap with X and checks that a stroke blocks both inputs.
