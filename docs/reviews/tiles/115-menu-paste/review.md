# M115 · Menu · Paste (`paste`)

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Paste a corner of the first gem into a larger selection on the third gem, leaving the middle gem intact. Use one pixel as the destination and grow the sheet to hold the entire copied shape.

## Starting point

- Revision `7fda095` · Local selection, dock and irregular clipboard updates. Linux Xvfb, separate gotiles copies with private libraries and a gopickuproom copy for replacement.
- Start clean with no history or clipboard. Append IDs 2–4 as three gems in Gem 2 (upper-left indices 2, 3 and 4 in S01–S03, all zero in S04–S08), plus Gem 3, five extra sets and a second palette. Open Gem 2, zoom, press M and select (0,0)–(3,3). All coordinates are inclusive and zero-based.

## Control

Editor canvas → right-click selection → Paste (tile.browser.paste). Ctrl+V uses the same command. Requires a selection, clipboard data and canvas focus.

## Expected behavior

Paste via the menu and verify the target.

The upper-left corner of the destination positions the full clipboard snapshot. Preserve source gaps and selected zeros. Allow overlap and automatically add whole tiles on the right and bottom. Leave the pasted shape selected. One Undo restores pixels and dimensions together. S01–S04 document the previous behavior.

## Validation method

S01 at 1160 × 820 tests a rectangle, denied Save, retry and discard on close. S02 at 848 × 620 excludes (2,2) in the source and (18,2) in the destination and tests project replacement. Use xdotool and paced GIFs. Check disabled Paste, Ctrl+C, rejection, cancellation, activation from (21,5) inside (17,1)–(22,6), Ctrl+V repeat and pause, Undo, Redo, full JSON comparison, branching, discard cancellation, confirmation and reopen.

S03 at 848 × 620 tests menu Paste alone. Copy two opposite corners, reject a small target, then use the other diagonal in an equally sized box. Verify no write without overlap, inspect the status and add one common point to retry.

S04 repeats S03 with three byte-identical gems, including a zero in the upper-left corner. Expect exactly one selected zero to overwrite color.

S05 and S06 verify the new anchor behavior at both sizes. Paste over the source, undo, then paste at (21,5) to grow the sheet from 3 × 1 to 4 × 2. Repeat, undo, redo, save and reopen.

S07 and S08 repeat the growth check at 6× and verify the zoom through Undo and Redo.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S07 and S08 use a one-point target for a disconnected shape. F01 supersedes the old intersection rule. |
| Undo | Pass | S01 and S02 undo the repeated Paste in one step. S07 and S08 undo painting and growth in one step. |
| Redo | Pass | Both sizes restore the new dimensions and indices in S07 and S08. Undoing a later Cut and painting a branch prevents Redo from restoring that Cut. |
| Save | Pass | S01 rejects a write to a read-only directory then retries. S05–S08 match the expected full JSON including five new stored tiles. |
| Discard changes | Pass | Close in S01 and replacement in S02 both return to the editor on cancellation. Confirming drops the branch only. |
| Runtime calls | Pass | Menu and shortcut paths checked against recordings and the probe below. |
| Package imports | Pass | Verified direct dependencies with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Disabled Paste with an empty clipboard. S07 and S08 show automatic growth and “Pixels already match” on repeat. |
| Repeated work | Each valid attempt inspects the patch. Only changed pixels trigger a sheet commit. No second revision in the probe. |
| Undo unit | Paste takes one history step. Rejection and cancellation take none. Shared search history checked separately. |
| Repeated activation | S01 and S02 start Ctrl+V 250 ms after the menu click and pause. S03 uses only the menu. |
| Cancellation and focus | Escape dismisses the popup without losing the clipboard. Text focus blocks Paste in code. No draft. OS focus loss was not exercised. |

## Scenarios

### S01 — Anchor inside a larger rectangle at 1160 × 820

**Steps** Follow the wide route above. Try disabled Paste, copy, reject the small target, cancel once on the larger target and retry. Temporarily deny folder writes, restore permissions and retry Save. Cut, undo, paint a branch, try Redo and exercise both close decisions.

![Upper-left alignment, one Undo, denied Save, retry and reopening](S01.gif)

**Result** Pass. Ten indices changed, including two written as zero. The pointer was near the lower right but the patch began at (17,1). Failure preserved disk bytes. Retry and reopening retained the expected edit.

### S02 — Respect gaps on both sides at 848 × 620

**Steps** Toggle the two exclusions described above. Repeat S01 with normal save permissions. Cancel project replacement, verify M responds, confirm replacement and reopen the original.

![Masked Paste and project replacement at compact size](S02.gif)

**Result** Pass. Copy reported 15 pixels. Eight changed. The source gap protected (19,3) and the destination gap protected (18,2). All other project data matched, including the middle gem.

### S03 — Retry on a disjoint selection at 848 × 620

**Steps** Copy (0,0) and (3,3). Reject a single point at (17,4), then add (20,1) and paste. Add (17,1), retry from the menu and undo, redo and save.

![A stale size error after selecting opposite corners and a successful one-point retry](S03.gif)

**Result** Partial. Both boxes were 4 × 4 on the second attempt. No pixels overlapped, yet the previous size error stayed visible. The final retry correctly changed only (17,1) from 4 to 2. The first comparison assumed the source was zero. Rechecking against the captured starting JSON confirmed an exact match for index 2.

### S04 — Transfer a selected zero at 848 × 620

**Steps** Repeat S03 with three identical gems. The first source pixel is now zero. Compare the entire saved project to the initial state with only (17,1) cleared.

![One selected zero overwrites color while both other gems remain untouched](S04.gif)

**Result** Partial. The same stale message appeared before retry. The retry, Undo, Redo and saved data passed. Only the destination pixel changed from 4 to 0.

### S05 — Place a disconnected shape at 1160 × 820

**Steps** Copy (0,0) and (3,3), select (1,1), paste and undo. Select just (21,5) and click Paste. Repeat with Ctrl+V, undo, redo, save and reopen.

![A single destination pixel grows the sheet and resets the zoom](S05.gif)

**Result** Partial. The correct pixels and dimensions persisted, but zoom dropped from 6× to 1× during growth.

### S06 — Verify the compact layout at 848 × 620

**Steps** Repeat S05 and inspect the number of selected pixels after growth.

![Two selected pixels across a newly expanded sheet](S06.gif)

**Result** Partial. The two pixels remained selected and all gaps survived. The same zoom reset prompted the camera fix.

### S07 — Grow and undo at 1160 × 820

**Steps** Repeat S05 with the camera fix. Check the zoom, repeat status, history and reopened project.

![Disconnected paste at 6× with Undo and Redo](S07.gif)

**Result** Pass. The sheet grew from 3 × 1 to 4 × 2 at 6×. Index 0 replaced color at (21,5) and index 7 landed at (24,8). Repeating made no edit. One Undo restored 3 × 1. Redo restored the growth. The full saved JSON matched the expected matrix.

### S08 — Repeat at 848 × 620

**Steps** Repeat S07 at the compact size, including reopening the saved project.

![Compact zoom preserved during growth and history](S08.gif)

**Result** Pass. Same output, zoom and history as S07. The five new cells were stored on the sheet. The rest of the project matched the initial state. A fresh session starts at the normal fitted zoom.

## Code and packages

Static trace compared with window recordings and a temporary test probe. [browserInput and clipboardMenu](../../../../internal/smsengine/gui/editor/tiles/browser.go) dismiss on Escape or right click and execute an enabled row on left click. [toolbarShortcut](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) uses the same [command](../../../../internal/smsengine/gui/editor/tiles/commands.go). Selection, clipboard, editor mode, focus and gesture state determine availability. The destination sets the starting position.

[pastePixels](../../../../internal/smsengine/gui/editor/tiles/paste.go) reads the independent snapshot from [capture](../../../../internal/smsengine/gui/editor/tiles/pixels.go). Only the source mask limits writes. [PasteSheet](../../../../internal/romkit/tile/sheet_paint.go) reuses sheet painting with explicit zero pixels included in growth. [reviewSheet and reloadSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go) reload on failure or commit the result with preserved zoom. The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [save](../../../../internal/smsengine/gui/editor/assets.go), [close](../../../../internal/smsengine/gui/editor/workspace.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant R as ROMKit
    W->>T: Click Paste or press Ctrl+V
    alt Dismissed or unavailable
        T->>T: No command
    else Destination selected
        T->>T: Place full snapshot at upper left and skip source gaps
        alt No change
            T->>T: Report matching pixels without history
        else Changed pixels or new cells
            T->>R: PasteSheet with outside indices
            R-->>T: Updated project or error
            T-->>W: One revision on success
            W->>T: Restore on Undo or Redo
            W->>W: Save snapshot or discard later branch
        end
    end
```

Direct imports checked with go list on editor and editor/tiles. The workspace owns history without a reverse import from Tiles.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    T --> C[romkit/tileui]
    T --> R[romkit/tile]
```

The [clipboard command tests](../../../../internal/smsengine/gui/editor/tiles/commands_test.go), [sheet tests](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [search history test](../../../../internal/smsengine/gui/editor/tiles/search_test.go) passed. Repeat with `EGL_PLATFORM=x11 go test -count=1 ./internal/smsengine/gui/editor/tiles -run 'Paste|Clipboard|SharedSearchHistory'`. Before F01 a separate temporary Go overlay triggered the menu row on a small target, a disjoint target and a one-pixel intersection, then repeated via Ctrl+V. Only the intersection advanced the revision. The old size error persisted on the disjoint target.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Make the probe permanent. Check undersized, disjoint, one-point and identical retries through the menu and Ctrl+V. Assert exact indices, status and one total revision. | Tiles tests | Implemented | [TestPasteShapeGrowth and TestPasteTilesUsesOnlyDestinationOrigin](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) cover the F01 rules. [Zero extent and limits](../../../../internal/romkit/tile/sheet_paint_test.go) passed. |
| R02 | Workflow | Replace stale feedback with “No selected pixels overlap” for disjoint shapes and “Pixels already match” for an identical paste. Keep the clipboard and history unchanged. | Tiles | Implemented | [Matching status](../../../../internal/smsengine/gui/editor/tiles/paste.go) verified in [S07](S07.gif) and [S08](S08.gif). F01 removes the disjoint rejection. |
| R03 | Workflow | On a size rejection, state the minimum area needed, for example “Paste needs at least 4 × 4 pixels”. Label this as required space, separate from the count copied. | Tiles | Rejected | F01 explicitly requests automatic growth instead of a size rejection. Verified in [S07](S07.gif) and [S08](S08.gif). |

## File review

A single pixel or tile supplies the starting position. The destination no longer clips the copied shape.

**Reviewer notes**

**Feedback log**

F01 · Chat · S03–S04 · “Paste should allow overlap, if destination is too small then the tiles must be automatically increased, paste should allow pasting  not only rectangles if copy allow not only rectangles.” Implemented and verified in S07 and S08.
