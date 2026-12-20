# M116 · Paint tile rectangle

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Paint a 2 × 1 tile rectangle across a seam between two occurrences of a gem. Leave a third identical occurrence unchanged and undo the fill in one step.

## Starting point

- Revision `3fe2faba` · With the local Fit and Fill tooltips and regression tests. Linux Xvfb, private library and separate gotiles copies. A gopickuproom copy is the replacement project.
- Use a 3 × 1 sheet referencing ID 1 three times. Mirror the middle cell horizontally. Start clean with no selection, empty history and primary index 1. Zoom to see each pixel. Retain the initial manifest.

## Control

Editor → Select tiles (select_tiles), drag from (2,2) to (13,5) inclusive or in reverse, then Fill via the toolbar, G or Enter. Fill requires an active selection.

## Expected behavior

Fill selected tiles in one action without changing unselected copies.

Selection and cancellation leave artwork untouched. Fill writes only the 128 displayed pixels, including the mirrored side. Preserve the outline through Undo and Redo. One Save persists both changed occurrences. The original pattern, third cell, map and palettes must remain unchanged.

## Validation method

S01 at 1160 × 820 uses a forward drag, toolbar Fill, denied Save, retry and close. S02 at 848 × 620 reverses the drag, uses Enter and tests replacement. Repeat with G, pause, Undo and Redo. Compare the full project before Save and exact displayed indices afterward. Branch after undoing a later Clear, cancel then confirm discard and reopen. Use xdotool and paced window captures.

S03 and S04 repeat the wide and compact routes with longer key holds. After undoing Clear, paint the bottom of the untouched gem so the new Pencil mark differs from the saved color. Check that Redo cannot bring Clear back.

S05 and S06 check the updated Fill tooltip at wide and compact sizes for one tile, two adjacent tiles and two disconnected tiles. Fill the disconnected selection and undo without saving.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 snap opposite drags to exactly two cells. Escape cancels the draft. |
| Undo | Pass | One Undo restores both gems with the selection retained. |
| Redo | Pass | Redo restores both filled cells. S03 and S04 also check a replacement edit after Undo. |
| Save | Pass | Both sizes produced the exact expected manifest. Denied writes retained the original bytes. |
| Discard changes | Pass | Cancel returns to the draft. Close or replace and discard, then reopen to see the saved fill. |
| Runtime calls | Pass | Traced the step of eight pixels through selection, painting and history. A temporary test checked both directions. |
| Package imports | Pass | Direct imports checked with go list for editor and editor/tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Fill explains its prerequisite. A dashed outline covers whole cells before release. |
| Repeated work | A repeated Fill compares 128 indices and skips the sheet commit when none change. |
| Undo unit | The fill is one edit. S03 and S04 exercise branching. Shared search history is covered by separate tests. |
| Repeated activation | Each recording repeats Fill with G and pauses. The temporary test checks consecutive Enter and G, one revision and two stored patterns. |
| Cancellation and focus | Escape cancels dragging. M responds after cancelling discard. OS focus loss was not tested. |

## Scenarios

### S01 — Forward toolbar fill at 1160 × 820

**Steps** Try disabled Fill. Select tiles, cancel a drag, drag again and click Fill. Repeat with G, pause, undo and redo. Deny writes, try Save, restore permissions and save again. Clear, attempt Undo, deselect, paint and try Redo. Cancel close, press M, close again, discard and reopen.

![Forward whole-tile selection and failed Save recovery](S01.gif)

**Result** Partial. The fill, history, Save retry and reopen worked. The later Undo after Clear did not visibly restore the fill before the Pencil mark. S03 repeats this check.

### S02 — Reverse keyboard fill at 848 × 620

**Steps** Reverse the drag, use Enter then G, undo, redo and save. Repeat the branch attempt. Cancel project replacement, press M, replace and discard, then reopen the original.

![Reverse whole-tile selection with a same-color Pencil attempt](S02.gif)

**Result** Partial. The fill and saved file match S01. After undoing Clear the attempted Pencil mark used the existing ink. Redo correctly remained available. S04 targets a different color.

### S03 — Wide branch after Clear

**Steps** Repeat S01 with longer key holds. After undoing Clear press Escape and B, then draw at (18,7) and try Redo.

![A new Pencil mark on the third tile followed by close and discard](S03.gif)

**Result** Pass. Redo leaves the fill and the new mark intact. Cancelling close preserves the mark. Discard and reopen restore the third gem.

### S04 — Compact branch after Clear

**Steps** Repeat S02 using the new mark from S03. Cancel replacement, then discard and reopen.

![Compact branch, replacement and reopen](S04.gif)

**Result** Pass. The new mark survives the attempted Redo and cancellation. The saved version reopens without it. The replacement project remains unchanged.

### S05 — Count selected tiles at 1160 × 820

**Steps** Hover Fill before selecting. Select one tile, drag across two, then select the first and Ctrl+click the third. Hover Fill after each selection. Fill and undo.

![Wide tooltip counts and disconnected fill](S05.gif)

**Result** Pass. The hints show 1 tile, 2 tiles and 2 tiles. The middle gem remains untouched. One Undo restores both outer gems.

### S06 — Count selected tiles at 848 × 620

**Steps** Repeat S05 at compact size. Check the full hint, selected cells and Undo.

![Compact tooltip counts and disconnected fill](S06.gif)

**Result** Pass. The count and shortcut guidance fit. Both outer cells fill and undo together. Neither recording changed the saved file.

## Code and packages

This is a static trace checked against recordings and tests. [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) and [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) route the drag to [selectShape](../../../../internal/smsengine/gui/editor/tiles/pixels.go). For select_tiles, startStroke sets step to 8. GridRectangle includes both endpoint cells and selectShape converts the result back to pixel bounds [0,16) × [0,8). [toolbarInput and toolbarShortcut](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) share [tile.editor.fill](../../../../internal/smsengine/gui/editor/tiles/commands.go). The command requires a selection and rejects text focus or room preview. [applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) compares displayed indices before calling [finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go). [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) delegates in-bounds changes to [EditSheet](../../../../internal/romkit/tile/sheet_edit.go), which reverses the display transform before storing each changed occurrence.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant R as ROMKit
    W->>T: Drag between two tile interiors
    alt Escape before release
        T->>T: Restore previous selection
    else Release
        T->>T: Keep selection without project revision
        W->>T: Click Fill or press Enter or G
        alt Disabled or no changed pixel
            T->>T: Skip project commit
        else Changed rectangle
            T->>R: PaintSheet and EditSheet
            R-->>T: Two independent occurrences
            T-->>W: One revision
            W->>T: Undo or redo with selection retained
            W->>W: Retry failed Save or discard later draft
        end
    end
```

Direct imports are shown below. The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go), [close](../../../../internal/smsengine/gui/editor/workspace.go) and [discard confirmation](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> E[internal/edit]
    T --> R[romkit/tile]
```

Comparing every captured manifest against the initial and saved files showed exactly two new sheet-only patterns, IDs 2 and 3, and next ID 4. Both patterns contain 64 copies of ink 1. Four pixels already used that ink. The middle flip, original pattern, third cell, map and palettes are unchanged. Uniform ink cannot demonstrate flip direction alone. The [pixel seam case](../116-paint-pixel-rectangle/review.md) covers that distinction.

Run `EGL_PLATFORM=x11 go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/romkit/tile`. Both passed. A temporary Go overlay adapted [the seam test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) for whole tiles and checked the exact selection, displayed pixels, revision, stored count, repeated Fill and restored history in both directions.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Parameterize the pixel seam test to cover whole tiles in both directions. | Tiles tests | Implemented | [Shared seam test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed for both tools and directions. |
| R02 | Workflow | Include the selected tile count in the enabled Fill tooltip for whole-tile selections. | Tiles toolbar | Implemented | [Toolbar](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) uses mask length for disconnected tiles and rectangle dimensions otherwise. [Hint tests](../../../../internal/smsengine/gui/editor/tiles/layout_test.go), [S05](S05.gif) and [S06](S06.gif) passed. |

## File review

The count precedes the existing shortcut guidance.

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement the two suggestions.” · R01 and R02 implemented and verified in the shared regression tests and S05–S06.
