# M115 · Browser resize grip

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** R01–R05 implemented · Follow-up recordings ready

## Process

Resize Project tile sets, open the last visible card, shrink the browser and save a highlight. Discard a later change.

## Starting point

- Revision `7fda095` · Linux, isolated Xvfb displays and libraries. Working tree includes the pending Toggle selection and Arrow navigation changes.
- Use the [eight-card fixture](../115-toggle-selection/review.md#starting-point). Start with the first card selected, a single row, default card zoom, empty history and clean disk.

## Control

Tiles → Editor → Project tile sets. Hover and left-drag the divider above the cards. No keyboard binding for the grip. Use the wheel or arrows to reach cards without resizing.

## Expected behavior

Resize the dock and edit the final visible item.

The dock follows the pointer within its limits. Check how much space is available for more rows. Resizing must preserve the active card, project and history. Only paint changes data. Verify one ink at (3,2) in the last visible set and no unrelated changes.

## Validation method

S01 at 1160 × 820 checks the last card in the second row, save denial, retry and close. S02 at 848 × 620 checks the last accessible card and project replacement. Use paced X11 frames, fast motion with pauses, Escape mid-drag, both size limits, undo, redo, branching and full JSON comparison after reopen.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S07 and S08 show the hover label, cancellation, stable release and two usable rows. |
| Undo | Pass | S07 and S08 undo the highlight in a single step. Dock changes do not enter history. |
| Redo | Pass | S07 and S08 restore the highlight. Undoing a second edit and painting a different pixel cleared Redo. |
| Save | Pass | S07 write denial left the file intact. Both follow-ups saved only Stone 8. |
| Discard changes | Pass | S08 cancelled replacement and then switched to B. S07 cancelled close and then discarded. Reopen preserved the saved file. |
| Runtime calls | Pass | UpdateAt probe and desktop frames below. Calls shown in the sequence are inferred from the handlers. |
| Package imports | Pass | Checked both editor packages with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The divider moves and the canvas resizes. S05 shows the second row appearing. The marker is 50 × 3 px inside a full-width 12 px drag area. The cursor change comes from Draw and is not captured by the pointer ring. |
| Repeated work | Dragging updates the requested height and requests a reveal on each sample. Row layout uses the resulting bounds. No project commit or delayed resize. Thumbnail rebuild counts were not measured. |
| Undo unit | View changes do not dirty the file. Painting after resize produced one undo unit. TestSheetSearchAndPaintShareHistory separately covers both orders of search and paint. |
| Repeated activation | S03 shows a quick pointer move after mouse-up changing the final height. S05 holds the pointer still after release. S07 and S08 keep the height even with immediate movement. No button or shortcut duplicates the drag. |
| Cancellation and focus | S01 and the original probe showed Escape leaving resizing active. S07 and S08 restore the starting height and stop capture. releaseInput clears capture on workspace deactivation. OS-level focus loss was not exercised. |

## Scenarios

Use the center mark at x = half the window width and y = window height minus 147. Click the final visible card after dragging, shrink the browser, zoom five steps and paint (3,2) with index 1. Undo, redo and save. Click (2,2), which already holds ink 1, undo the saved highlight, paint (5,2) and try Redo. Cancel and repeat the discard route, reopen A and compare the file. Recordings are paced snapshots, not continuous motion. Rings mark the measured pointer. Failed automation attempts are retained separately.

### S01 — Maximum expansion at 1160 × 820

**Steps** Drag up 45 px, press Escape without releasing and continue upward. Try to reduce the height before selecting the second card in row two. Test Save with write permission removed from A, then restore it and retry.

![The dock expands past the last populated row and the click misses Stone 8](S01.gif)

**Result** Fail. Escape did not stop the drag. At 314 px the browser had room for four rows, with only two occupied. The return drag did not settle at the intended height. The script clicked empty space and painted the initial sheet, creating a stored cell there. The JSON comparison rejected the result. This was a targeting error in the disposable fixture.

### S02 — Compact first attempt at 848 × 620

**Steps** Try the same upward drag. Open Stone 4 at the end of the visible row, edit, save, cancel replacement and then open B. Return to A.

![Stone 4 remains accessible in a single row](S02.gif)

**Result** Partial. The recorded mark stayed at y = 473. Stone 4 saved correctly, with only ID 6 at pixel offset 19 changing from 7 to 1. The run did not establish how far the grip could travel.

### S03 — Move away immediately after release at 1160 × 820

**Steps** Pull up 100 px in five steps, release and immediately move the pointer to the top left. Try to select Stone 8 and continue the task.

![The dock changes height after the release frame and the expected card is missed](S03.gif)

**Result** Fail. The mark appeared at y = 573, then moved to 467. The scripted click missed Stone 8. No file change occurred. The window closed before the planned cancellation input, ending the recording early. S05 repeats the task with a pause.

### S04 — Measure compact travel at 848 × 620

**Steps** Repeat the 100 px pull, select Stone 4, shrink and attempt the edit and replacement flow.

![The divider moves by six pixels and the bottom browser still shows only four cards](S04.gif)

**Result** Partial. The mark moved from 473 to 467 and back to 473. No second row appeared. The paint landed at (3,5) and the file stayed unchanged. The intended save was not demonstrated in this attempt.

### S05 — Hold the release position at 1160 × 820

**Steps** Repeat S03 with a 1.1 second pause after mouse-up before moving away. Reduce the browser after selecting Stone 8. Deny the first Save and retry. Cancel close, check M, then close with discard and reopen.

![Stone 8 stays visible through collapse and the highlight survives reopen](S05.gif)

**Result** Pass. The dock grew from 108 to 208 px and shrank to 108. Stone 8 remained visible on the second row after collapse. The successful save matched the expected JSON with only ID 10 at offset 19 changed to 1.

### S06 — Pause before moving off the grip at 848 × 620

**Steps** Use the S05 release timing and allow the compact window to settle before each capture. Pick Stone 4. Save, branch, cancel opening B, open B with discard, check M and reopen A.

![The compact dock stays at one row and Stone 4 retains the saved highlight](S06.gif)

**Result** Partial. The saved project matched exactly with only ID 6 pixel offset 19 changed to 1. The compact dock still could not show a second row.

### S07 — Cancel and release at 1160 × 820

**Steps** With R01–R05 applied to the working tree, hover near the left edge and center. Drag up 50 px, press Escape and move farther while still held. Release and drag up 100 px. Move to the top left immediately after mouse-up. Open Stone 8 and shrink to one row. Paint (3,2), undo and redo. Deny Save and retry. Paint (4,2), undo, branch at (5,2) and try Redo. Cancel close, check M, then discard and reopen.

![Hover, cancellation, immediate release and the saved Stone 8 edit](S07.gif)

**Result** Pass. The label disappeared during the drag. Escape restored 108 px. The next drag held at 208 px. Stone 8 stayed visible when collapsed. Only ID 10 at offset 19 changed to ink 1. The saved file remained byte-identical after reopening.

### S08 — Two rows at 848 × 620

**Steps** Repeat S07 at compact size. Save directly, cancel replacement once and then discard to open B. Check M there, reopen A and use the second row to inspect Stone 8.

![Eight cards visible in two rows, then Stone 8 selected after collapse](S08.gif)

**Result** Pass. The same pull stopped at 174 px, enough for all eight cards. The center and edge both showed the tooltip. The rail, canvas and color swatches remained accessible. Scroll the inspector for the lower sections. The saved JSON matched the same single-pixel change as S07 and stayed byte-identical through replacement and reopen.

## Code and packages

[Draw](../../../../internal/smsengine/gui/editor/tiles/draw.go) sets the resize cursor. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) sends active drags straight to [dockInput](../../../../internal/smsengine/gui/editor/tiles/browser.go). It records the pointer offset, requests a height and marks the active set for reveal. S03 exposed the old release behavior. Now only held samples request new heights. Release keeps the displayed height. Escape restores the starting preference and row.

[artworkRegions](../../../../internal/smsengine/gui/editor/tiles/layout.go) requests at least one card height plus 47 px. [LayoutArtworkRows](../../../../internal/frontend/ui/panels.go) reserves 240 px for the upper Tiles editor and 12 px for the gap. Other modes retain 300 px. The [card grid](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) subtracts 52 px before dividing by 61 px per row. Two default rows need 174 px. At 848 × 620 the new ceiling is 174 px, up from 114 px.

[Deactivate](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) calls [releaseInput](../../../../internal/smsengine/gui/editor/tiles/modes.go). [Commands](../../../../internal/smsengine/gui/editor/tiles/commands.go) gate editing during capture. Only a later [paint operation](../../../../internal/smsengine/gui/editor/tiles/sheet.go) changes project pixels. The [workspace](../../../../internal/smsengine/gui/editor/workspace.go) owns saving.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant U as Shared UI
    participant P as ROMKit
    W->>T: UpdateAt with pointer press
    alt Outside divider
        T->>T: No resize capture
    else Inside divider
        T->>T: Store initial height, row and grab offset
        loop While held
            T->>T: Set height and request reveal
            T->>U: LayoutArtworkRows
            U-->>T: Constrained browser bounds
        end
        alt Escape
            T->>T: Restore height and row
        else Release
            T->>T: Keep displayed height
        end
    end
    Note over T: No project or history write
    W->>T: Select card and paint
    T->>P: PaintSheet
    W->>W: Undo and redo the pixel
    W->>W: Save or report failure and retry
    W->>W: Discard later edits on close or switch
```

```mermaid
flowchart LR
    editor --> tiles
    tiles --> ui[frontend/ui]
    tiles --> interaction[frontend/interaction]
    tiles --> tile[romkit/tile]
    editor --> history
    tiles --> history
```

**Supporting checks.** Verified direct imports with go list for editor and editor/tiles. Before the fix, a temporary UpdateAt test used the window height minus 100 px of shell chrome. Press 3 px below the browser top, drag up 45 px, send Escape while held, move to y = 80 and release. At 1160 × 820 heights were 108, 153, 153, 314 and 314. At 848 × 620 they were 108, 114, 114, 114 and 114. Dragging back down restored 108. Escape left capture active, releaseInput cleared it, and revision, dirty flag and project snapshot stayed unchanged. Passing repository tests include [TestToolbarAndBrowserBounds](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go), [TestSheetBrowserNavigation](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [TestTileSessionRetainsDraftAndMode](../../../../internal/smsengine/gui/editor/tiles/module_test.go) and [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go).

[TestSheetBrowserGrip](../../../../internal/smsengine/gui/editor/tiles/sheet_navigation_test.go) exercises the actual shell content sizes, a stationary click, row reveal, cancellation, a distant release, enlarged cards, rail and viewport bounds, inspector scrolling and unchanged project state.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Use a single height calculation for input and layout. Add tests for both shell sizes, row count, active card reveal and unchanged history. | Tiles and shared UI | Implemented | [Grip regression tests](../../../../internal/smsengine/gui/editor/tiles/sheet_navigation_test.go) exercise default and enlarged cards. [Shared layout](../../../../internal/frontend/ui/panels.go) owns the limit. |
| R02 | Workflow | Allow two default rows at 848 × 620 when explicitly expanded. Keep one row by default and verify that the smaller canvas and inspector remain usable. | Tiles layout | Implemented | [Tiles layout](../../../../internal/smsengine/gui/editor/tiles/layout.go) and [S08](S08.gif) verify the compact second row. |
| R03 | Code | End capture before applying an unrelated mouse-up position. Test fast movement away after a held drag and a click without movement. | Tiles input | Implemented | [Release handling](../../../../internal/smsengine/gui/editor/tiles/browser.go) verified by [S07](S07.gif) and [S08](S08.gif). |
| R04 | Workflow | Let Escape restore the starting height and end capture. | Tiles input | Implemented | [Cancel handling](../../../../internal/smsengine/gui/editor/tiles/browser.go) restored the original height in [S07](S07.gif) and [S08](S08.gif). |
| R05 | Workflow | Add a floating label explaining that dragging changes the browser height. | Tiles drawing | Implemented | [Tooltip](../../../../internal/smsengine/gui/editor/tiles/draw.go) visible at the left edge and center in [S07](S07.gif) and [S08](S08.gif). |

## File review

See S07 and S08 for the revised behavior.

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement that” · Implemented all five suggestions. S07 and S08 repeat the desktop checks at both sizes.
