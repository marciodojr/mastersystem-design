# M115 · Second row · Zoom in

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Feedback implemented. S05–S07 verify the changes.

The original button was retired after S04. The [checklist](../../../milestones/tiles-control-checklist.md#m115) now tracks Editor zoom and scrolling.

## Process

Enlarge Gem 2 to check its lower edge. Add a two-pixel highlight, save it and discard a later experiment.

## Starting point

Use Linux X11 under Xvfb, a fresh build of 02880b2 with the local M115 toolbar wrapping and rail changes, and [the two-set fixture](../115-more-actions/review.md#starting-point). Each run has private copies of gotiles (A) and gopickuproom (B), isolated settings and an empty library. Start clean, with empty history, Gem 2 selected, Pencil ink 1, palette 0 and automatic fit.

## Control

Zoom in (+) between Fit and Pixel grid on the second row at 848 × 620. Compare the same button in the single row at 1160 × 820. Check Equal, Shift+Equal and NumpadAdd. The wheel is a pointer-anchored comparison.

## Expected behavior

One activation should increase the scale by one step around the viewport center. It should leave the drawing accessible and keep the selection, data, history and saved position unchanged. Fit should recover the view. Each Pencil release should make one history entry. Only indices 58 and 59 of pattern 2 should change from 0 to 1 on Save. Undo, Redo and discard should preserve that boundary.

## Validation method

Use paced screenshots of the running desktop with pointer rings for clicks. Compare the scale, gem position, history indicators, saved bytes per frame and reopened pixels. Verify B, source files and library separately.

- S01 compact. Hover and click +, repeat rapidly, pause and check visibility. Fit and zoom for precision. Paint, use toolbar history, save, cross the save point, branch, cancel replacement, retry and reopen.
- S02 wide. Compare the button and three keyboard bindings. Paint and repeat with keyboard history, failed Save and retry, branch, close cancellation, discard and reopen.
- S03 compact. Check shortcut focus in Search tile sets, Escape and recovery. Verify view changes stay out of project data.
- S04 compact. After observing Gem 2 move down, paint directly at 3× using + alone. Undo and redo, then increase past 4×, check the lower edge and use Fit to recover.

The original 89 manifest snapshots matched their expected stage. Only S01 from frame 17 and S02 from frame 20 changed A. Decoding showed exactly the two intended pixels. B, example source trees and the private library remained unchanged. The recordings are paced and do not measure frame latency.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05–S06 keep the gem centered through 6× and verify both axes. Before the fix S04 clips the lower edge at 5× despite room for all 40 × 40 pixels. S02 keeps the whole gem visible at 6×. |
| Undo | Pass | S01 frames 13–14 and S02 frames 15–16 remove the two marks independently. S04 frame 13 undoes the mark across zoom and Fit. |
| Redo | Pass | S01 frames 15–16 and S02 frames 17–18 restore both. Branching invalidates the prior redo. |
| Save | Pass | S01 toolbar Save and S02 keyboard retry persisted the expected pair. Denial left the original file intact. |
| Discard changes | Pass | S01 replacement and S02 close both supported cancellation. Reopening preserved only the saved highlight. |
| Runtime calls | Pass | The center anchor in zoomCanvas explains S04. Source trace and focused tests below. |
| Package imports | Pass | Direct dependencies below checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Hover shows Zoom in and the three bindings. The scale and grid change together on activation. |
| Repeated work | S01 advances from 2× to 4× after two clicks 190 ms apart and stays there. The zoom handler updates local coordinates without scheduling work or writing files. |
| Undo unit | S04 frames 5–7 undo and redo a single Pencil release. Fit and three further zooms do not add undo steps. |
| Repeated activation | S02 increases once per button or key activation. The scale stays at 6× during the pause. |
| Cancellation and focus | S03 routes Equal to focused search. Escape clears it. Equal then zooms. Fit resets the view. No zoom draft needs cancellation. |

## Scenarios

### S01 — Inspect and save at 848 × 620

**Steps** Select Gem 2, hover +, click once and twice rapidly, then pause. Press F, reselect the gem and use the wheel over it for precision. Paint (2,7) and (3,7). Undo twice, redo twice, save and cross the saved position in both directions. Paint (4,7), undo, paint (5,7) and try Redo. Open B, cancel the warning, retry, discard and restart A.

![Compact zoom, precision drawing and replacement](S01.gif)

**Result** Pass. The scale moved from 1× to 2× and then 4×. The lower edge approached the viewport boundary. Fit returned to 1×. Frame 27 retained the unsaved branch, frame 32 showed B and frame 35 showed the saved pair in A.

### S02 — Compare the full row and keyboard at 1160 × 820

**Steps** Hover and click +, then use Equal, Shift+Equal and NumpadAdd. Pause, Fit, reselect and wheel over the gem. Repeat the marks and keyboard history checks. Deny writes to A, try Save, restore permissions and retry with Ctrl+S. Branch as in S01, request close, cancel, retry, discard and reopen.

![Wide zoom and bindings, Save failure, retry and close](S02.gif)

**Result** Pass. Frames 2–8 show 2×, 3×, 4×, 5× and 6× with no extra step. The entire gem stayed visible. Frame 19 showed the rejected write, frame 20 saved both marks, frame 28 preserved the experiment and frame 32 showed only the saved pair.

### S03 — Protect search input at 848 × 620

**Steps** Hover +, click Search tile sets and type Equal. Press Escape, then Equal, click + and press F.

![Search focus and zoom recovery](S03.gif)

**Result** Pass. Frame 5 showed the equals sign in search with no zoom. Escape cleared the query. Frames 7–9 show 2×, 3× and Fit at 1×. All nine snapshots matched the original.

### S04 — Follow the lower edge at 848 × 620

**Steps** Click + twice, mark (2,7) at 3× and undo and redo it. Click + three more times, pause, press F and undo the mark. Expect the whole gem to remain accessible while it fits.

![Lower edge disappears as the compact viewport zooms](S04.gif)

**Result** Fail. Frames 8–11 show the full gem at 4×, a clipped bottom at 5× and only the upper portion at 6×. The viewport is 162 px tall and the gem is only 48 px tall at 6×. Fit restored the full view in frame 12. Undo removed the mark in frame 13. No saved data changed.

### S05 — Center and navigate at 848 × 620

**Steps** Open Gem 2. Ctrl-scroll at the center to 6×. Scroll down, then Shift-scroll. Fit with F, Ctrl-scroll both ways and Fit again. Zoom, mark the lower edge, undo, redo, Fit and undo.

![Compact Fit, wheel gestures and Pencil history](S05.gif)

**Result** Pass. The full gem remained centered through frame 7. Frames 8 and 9 moved it up and left without changing scale. Fit restored 1×. Frames 15–19 show one mark and its history across Fit.

### S06 — Compare at 1160 × 820

**Steps** Repeat S05 from the wider automatic scale of 2×.

![Wide Fit, both scroll axes and cursor zoom](S06.gif)

**Result** Pass. Frames 6–9 show 6×, vertical scrolling, horizontal scrolling and a centered 2× view. Frame 18 returned to clean state. Neither layout shows Editor zoom buttons.

### S07 — Empty Map brush and Escape at 1160 × 820

**Steps** Open Map in the disposable fixture, choose Create map, select the second group picture, press Escape and click the room.

![Empty brush, selected group and cleared brush](S07.gif)

**Result** Pass. Frame 5 shows Select a group. Frame 7 previews Gem 2. Frames 8–10 show an empty brush and unchanged room. Creating the map made the disposable project dirty. No Save was requested. Across S05–S07 all 47 file snapshots were byte-identical to their starting manifests. B, code and private library remained untouched.

## Code and packages

The current [pixel input](../../../../internal/smsengine/gui/editor/tiles/canvas.go) uses the same [CanvasWheel](../../../../internal/frontend/interaction/canvas.go) as Map and [ScrollCanvas](../../../../internal/frontend/ui/canvas_scroll.go) for clamping. [Layout](../../../../internal/smsengine/gui/editor/tiles/layout.go) centers the padded extent until manual navigation. Fit resets pan and zoom. Keyboard zoom remains available.

```mermaid
sequenceDiagram
  participant T as Tiles pixelInput
  participant I as interaction.Input
  participant U as Canvas geometry
  alt Pointer outside or drawing
    T->>T: Skip wheel navigation
  else Pointer over viewport
    T->>I: CanvasWheel
    I-->>T: Horizontal, vertical or zoom delta
    alt Ctrl wheel
      T->>T: zoomAt pointer
    else Plain or Shift wheel
      T->>U: ScrollCanvas
      U-->>T: Clamped offset
    end
  end
  Note over T,U: No project revision or history step
```

### Original button trace



This is a source trace checked against the recordings, not an instrumented call log. [Toolbar input](../../../../internal/smsengine/gui/editor/tiles/toolbar.go#L248) uses [row geometry](../../../../internal/frontend/ui/toolbar.go#L255) for clicks and [shortcut bindings](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) for keys. [Editor commands](../../../../internal/smsengine/gui/editor/tiles/commands.go#L92) route both to [zoomCanvas](../../../../internal/smsengine/gui/editor/tiles/commands.go#L124).

```mermaid
sequenceDiagram
  participant W as Workspace
  participant T as Tiles input
  participant C as Command registry
  participant V as Canvas
  participant H as History
  W->>T: UpdateAt
  alt Equal with text focus
    T-->>W: Text field consumes key
  else Click plus or press zoom shortcut
    T->>C: execute tile.editor.plus
    C->>V: zoomCanvas with delta 1
    V->>V: zoomAt viewport center
    V-->>W: View changed only
  end
  W->>H: Finish
  H->>H: Unchanged revision adds no step
```

[Layout](../../../../internal/smsengine/gui/editor/tiles/layout.go#L35) centers the gem in a padded working area. At 1× its 200 px height exceeds the compact viewport by 38 px. With zero scroll offset the gem starts below the viewport center. [zoomAt](../../../../internal/smsengine/gui/editor/tiles/canvas.go#L18) preserves the point at that center, so the distance to the gem grows. The wheel uses the pointer as its anchor. [History Finish](../../../../internal/smsengine/history/history.go#L92) checks revisions. A [sheet commit](../../../../internal/smsengine/gui/editor/tiles/sheet.go#L195) changes the revision, zoom does not.

Selected direct imports verified with go list. Arrows point toward dependencies.

```mermaid
flowchart LR
  W[gui/editor] --> T[editor/tiles]
  W --> H[smsengine/history]
  T --> H
  T --> C[command]
  T --> U[frontend/ui]
  T --> I[frontend/interaction]
  T --> R[romkit/tile]
  H --> R
  H --> E[edit]
```

Focused Go tests passed under Xvfb for [cursor zoom and bounds](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go#L221), [command focus](../../../../internal/smsengine/gui/editor/tiles/commands_test.go#L71), row wrapping, Pencil history, save failure and retry, replacement and close cancellation. The follow-up sheet test covers repeated Ctrl-wheel zooms after Fit.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a regression test for a one-tile set at both sizes. Check the visible tile bounds after Fit and each + step through 6×, plus unchanged history. | editor/tiles | Implemented | F01–F02. [Sheet regression](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go#L344) covers the replacement Ctrl-wheel input through 6× at both sizes. [S05](S05.gif) and [S06](S06.gif) passed. |
| R02 | Workflow | Center the artwork when opening or fitting a small set. Keep the viewport center as the zoom anchor after deliberate panning and preserve wheel zoom under the pointer. | editor/tiles | Implemented | F01–F02. [Centered layout](../../../../internal/smsengine/gui/editor/tiles/layout.go) and [wheel input](../../../../internal/smsengine/gui/editor/tiles/canvas.go) passed [S05](S05.gif) and [S06](S06.gif). |

## File review

In S04 frames 8–12, should + keep Gem 2 centered after opening or Fit? Should a deliberate pan keep its current focus on later zooms? Please indicate whether to implement R01 and R02.

**Reviewer notes**

1. Center artwork on opening and Fit.
2. Remove the Zoom In and Zoom Out buttons use the same behavior of the map where Mouse Scroll moves vertical scroll position, Shift + Mouse Scroll moves horizontal scroll and Ctrl + Mouse Scroll changes Zoom
3. Also while looking in the map I notice that is not possible to clear the brush, map should start with brush empty and ESC should clear the brush.

**Feedback log**



**F01 · Reviewer note 1 · S04 · Implemented**

> Center artwork on opening and Fit.

[Centered Fit](../../../../internal/smsengine/gui/editor/tiles/layout.go) passed [S05](S05.gif) and [S06](S06.gif).

**F02 · Reviewer note 2 · S01–S04 · Implemented**

> Remove the Zoom In and Zoom Out buttons use the same behavior of the map where Mouse Scroll moves vertical scroll position, Shift + Mouse Scroll moves horizontal scroll and Ctrl + Mouse Scroll changes Zoom

Removed the [Editor buttons](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml). [S05](S05.gif) and [S06](S06.gif) verified both axes, pointer zoom and Pencil history. Generator and Library retain their controls.

**F03 · Reviewer note 3 · Map · Implemented**

> Also while looking in the map I notice that is not possible to clear the brush, map should start with brush empty and ESC should clear the brush.

[Group synchronization](../../../../internal/smsengine/gui/editor/maps/groups.go) and [Escape handling](../../../../internal/smsengine/gui/editor/maps/input.go) passed [S07](S07.gif). The [workspace regression](../../../../internal/smsengine/gui/editor/map_module_test.go#L103) also verifies stroke cancellation and no edits when empty.
