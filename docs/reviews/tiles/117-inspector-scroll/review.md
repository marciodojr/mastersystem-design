# M117 · Inspector scroll

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Find Tile colors below Painting, reach Preview and return to the upper swatches. Use a scrolled swatch to paint one pixel, save it and discard a later change.

## Starting point

Linux X11 EGL on Xvfb, b6900443 with local M117 changes including the Sprite hint. Reuse the [three-cell fixture](../117-show-palette-slots/review.md) in private settings with disposable projects A and B. One shared pattern with a mirrored middle occurrence, slots 0, 1, 0. Clean Background view, no selection, Pencil 1 px, left index 1 and right index 0.

## Control

Tiles → Editor → right inspector. Wheel over the panel to scroll. The bottom chevron indicates more content below. There is no dedicated shortcut.

## Expected behavior

Show the cue only while content remains below. Clamp at each end, reject clicks outside the visible controls and leave zoom and history alone. Painting (20,4) should isolate the last cell on release and set offset 36 to index 1. Only the isolated drawing and allocation metadata should change on Save.

## Validation method

S01 at 1160 × 820 opens Tile colors to cause overflow. S02 at 848 × 620 starts with overflow. Scroll to the bottom, repeat, reverse, return to the top and scroll one step to select a swatch. Check the bottom inset and clipped targets. Paint, undo, scroll, redo and save. S01 denies writes before retry and discards through Close. S02 discards through opening B. In both, branch after Undo, try Redo, cancel discard, confirm and reopen. Compare raw canvas pixels, project snapshots, saved JSON and B. GIFs show discrete X11 states at 800 ms per frame with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 frames 3–8 and S02 frames 4–9 show the cue, the bottom and the first reverse step. A clipped header ignored a press above the viewport. |
| Undo | Pass | Undo removed the Pencil stroke while retaining the scrolled view. |
| Redo | Pass | Scrolling after Undo preserved Redo. A new stroke after Undo replaced the redo branch. |
| Save | Pass | Only the expected third-cell edit persisted. See S01 for permission failure and retry. |
| Discard changes | Pass | Escape retained the branch. Both discard routes restored the saved state on reopen. |
| Runtime calls | Pass | Pointer input and screen captures agree with the inspector path below. |
| Package imports | Pass | Direct dependencies checked with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The scroll thumb moves with the panel. The down chevron disappears at the limit and reappears one step above it. |
| Repeated work | The layout sums panel heights and clamps the offset. Twenty consecutive steps and a pause held the limit without a project edit. |
| Undo unit | Wheel events and header clicks left the revision and history unchanged. One Undo removed the stroke. |
| Repeated activation | Another four wheel steps at the bottom left the same controls in view. Clicking the chevron did nothing. |
| Cancellation and focus | Scrolling creates no pending edit. Escape cancelled discard. Shared search and paint history tests passed. |

## Scenarios

### S01 — Expand the wide inspector at 1160 × 820

**Steps** Open Tile colors below Painting. Scroll up, click the cue, move one step down, scroll beyond the end twice and reverse one step. Return to the top, scroll once, click Primary 1 and zoom in. Paint (20,4), undo, scroll to the bottom and redo. Deny writes to A, try Save, restore access and use Ctrl+S. Paint (18,5), undo, paint (17,5) and try Redo. Cancel Close, then close with discard and reopen A.

![Wide inspector overflow, reversal, history, retry and discard on Close](S01.gif)

**Result** Pass. The entire inspector initially fit. Opening Tile colors caused overflow. Preview was visible at the end and the cue returned on reversal. The failed save retained the dirty stroke. Retry saved the third cell and discard removed only subsequent changes.

### S02 — Reach the compact inspector footer at 848 × 620

**Steps** Scroll down two steps to reveal Tile colors. Open it and repeat the top, cue, bottom and reversal checks. Select Primary 1 at the scrolled position, zoom, paint, undo, scroll and redo. Save normally and branch as in S01. Open B, cancel discard, repeat and confirm. Reopen A.

![Compact inspector scrolling, save and discard through project replacement](S02.gif)

**Result** Pass. The cue appeared on startup. At the bottom the Preview header was reachable and the cue disappeared. Reopening A retained the saved pixel alone. Project B remained byte-identical to the example.

### S03 — Hover the wide chevron at 1160 × 820

**Steps** Expand Tile colors, scroll to the top and hover the chevron. Scroll to the bottom and hover the same position. Reverse one step and hover again.

![Wide inspector hint before and after reaching the bottom](S03.gif)

**Result** Pass. The hint appeared in the bottom inset’s hover area, disappeared with the chevron at the limit and returned after one reverse step. The file stayed unchanged.

### S04 — Hover the compact chevron at 848 × 620

**Steps** Scroll down twice to reveal Tile colors, expand it and return to the top. Repeat the three hover checks from S03.

![Compact inspector hint, bottom limit and reversal](S04.gif)

**Result** Pass. The complete hint fit at compact width. Hovering the empty inset at the bottom produced no hint. The file stayed unchanged.

## Code and packages

[Canvas input](../../../../internal/smsengine/gui/editor/tiles/canvas.go) routes the pointer into the [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go). It uses [expansion geometry](../../../../internal/frontend/ui/expansion.go) for both clipping and header hit testing. The offset stays outside [drawing history](../../../../internal/smsengine/gui/editor/tiles/history.go).

```mermaid
sequenceDiagram
    participant U as Artist
    participant C as pixelInput
    participant I as inspect
    participant L as inspectorLayout
    U->>C: Wheel over right inspector
    C->>I: Route input before canvas zoom
    I->>I: Subtract integer wheel delta scaled by 38
    I->>L: Measure panels in inset viewport
    L-->>I: Clamped offset, limit and panel rectangles
    opt Header press inside viewport
        I->>L: Toggle panel and recompute scroll range
    end
    Note over I: drawTileInspector calls inspect again for rendering
    opt Offset below limit
        I->>I: Draw chevron in bottom inset
    end
    I->>I: Clip content to viewport
```

Relevant direct imports and the history boundary follow.

```mermaid
flowchart LR
    E[smsengine/gui/editor] --> T[editor/tiles]
    E --> H[smsengine/history]
    T --> H
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> A[romkit/tile]
```

### Supporting checks

The permanent TestInspectorScroll drove UpdateAt at both widths. The full Tiles package passed. With Tile colors open the scroll limits were 140 and 288 px. A half step moved 19 px. Pressing the Painting header 2 px above the clip did nothing. Pressing 3 px inside collapsed it and clamped the range. Zoom, dirty state, revision and history stayed unchanged. Existing drawing inspector, header, group grid wheel routing, search history and save tests passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Retain a permanent wheel regression covering both limits, reversal, clipped and visible header presses, and unchanged zoom and history. | gui/editor/tiles | Implemented | [TestInspectorScroll](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) passed at both widths, including the clipped header and half-step checks. |
| R02 | Workflow | Add a hover hint on the down chevron saying “Scroll down to see more controls.” Keep it outside the panel hit targets. | Tiles | Implemented | The [chevron hint](../../../../internal/smsengine/gui/editor/tiles/inspector.go) follows the visible cue in [S03](S03.gif) and [S04](S04.gif). |

## File review

Is the chevron easy to notice? Does the hint in S03 and S04 explain how to reach more controls?

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement these” · Added permanent wheel and clipping coverage and verified the hover hint at both sizes.
