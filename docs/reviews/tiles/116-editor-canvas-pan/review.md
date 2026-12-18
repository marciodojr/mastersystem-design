# M116 · Canvas pan

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Reach the lower-right corner of a large sheet, paint one pixel, undo, move the view and redo the mark.

## Starting point

Revision `703806e3` plus local Edges, Copy and Paste changes. Linux Xvfb, X11 EGL, isolated settings and library. Reuse the [full-set canvas fixture](../116-full-set-canvas/review.md) in a fresh gotiles copy A with gopickuproom B. Start clean in Pencil with no selection or history. Open Far corner, a 40 × 30 sheet with one gem in the last cell. Zoom three steps.

## Control

Tiles → Editor → Canvas pan. S01 uses middle drag at 1160 × 820. S02 uses Space+left drag at 848 × 620, releasing Space first.

## Expected behavior

Capture the initiating button until release even outside the canvas. Clamp both offsets. A pan alone must leave artwork, dirty state and history unchanged. The next Pencil click should affect only local (1,7) in the final tile. Moving the view after Undo must leave Redo available.

## Validation method

Record paced X11 frames of each drag, limit, hover, click, Undo, short reverse pan, Redo and Save. Compare the entire saved manifest to A with just pattern 3 offset 57 changed to ink 1. Reuse full-set canvas S01–02 for branching, failed save, retry, discard and reopen.

S03 and S04 repeat the wide and compact checks with explicit palette IDs [1,1] on Far corner. Use four shorter drags ending inside the canvas, release Space before the last movement in S04, and reverse by 12 × 9 screen pixels so the mark stays visible. Require an exact one-pixel manifest difference.

S05 repeats S03 with six longer vertical drags and a longer pause after each press to reach the lower limit before sampling the gem.

S06 (compact, Space+drag) and S07 (wide, middle drag) repeat the corner edit after R02. Check “Panning” and tile coordinates during capture, no brush outline, and restoration of Pencil feedback on release at the same location.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S04 and S05 reach the last gem and place a single mark. |
| Undo | Pass | One Undo removed the mark. The next pan kept the sheet clean. |
| Redo | Pass | The mark returned at its original artwork coordinate after the view moved. |
| Save | Pass | S04 and S05 matched the expected manifest. See full-set canvas S01 for denial and retry. |
| Discard changes | Pass | Reused [close](../116-full-set-canvas/S01.gif) and [project replacement](../116-full-set-canvas/S02.gif). Each cancelled, confirmed and reopened with only the saved mark. |
| Runtime calls | Pass | Gesture capture, clamping and history checked by source trace, desktop runs and Go tests. |
| Package imports | Pass | Direct dependencies checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Scrollbar thumbs moved with the viewport. The last gem provided a visible target on the otherwise blank sheet. |
| Repeated work | Repeated drags clamped at the edge. Captured frames update geometry and return before drawing. |
| Undo unit | Only the Pencil click added an edit. The permanent workspace regression exercises both gestures before painting and between Undo and Redo. |
| Repeated activation | Dragging again at the limit caused no duplicate paint or extra history. Pan is a continuous gesture with no separate button command. |
| Cancellation and focus | S02 released Space before the mouse outside the viewport. The workspace regression releases over the application toolbar. OS focus loss was not exercised. |

## Scenarios

### S01 — Middle drag at 1160 × 820

**Steps** Zoom in on Far corner and make two middle drags ending outside the viewport. Locate the blue gem before painting.

![Wide first approach to the corner](S01.gif)

**Result** Partial. The vertical thumb was short of the bottom. The recorder stopped before clicking because it found no gem.

### S02 — Space release at 848 × 620

**Steps** Start with Space and left drag, release Space first, move outside and release the button. Paint, undo, pan back, redo and save.

![Compact pan with early Space release](S02.gif)

**Result** Partial. The correct pixel changed. The disposable second set omitted paletteIds and Save populated [1,1]. The full manifest comparison therefore failed. S04 includes the pair at setup.

### S03 — Repeated middle drag at 1160 × 820

**Steps** Repeat S01 with explicit palette IDs and four drags ending inside the canvas.

![Wide pan stopping above the gem](S03.gif)

**Result** Partial. The horizontal thumb reached the end. The vertical thumb still had room to travel. The recorder stopped without painting.

### S04 — Short reverse pan at 848 × 620

**Steps** Drag four times using Space, release the modifier first, mark the gem and undo. Move the artwork 12 pixels right and 9 down, redo and save.

![Compact corner edit with pan between Undo and Redo](S04.gif)

**Result** Pass. Frames 9–12 show Undo, pan and Redo. The saved project changed only the intended index. The other 1,199 cells and original sheet were unchanged.

### S05 — Longer middle drags at 1160 × 820

**Steps** Start each drag near the lower edge. Pause while holding the middle button, drag up and left and release. Repeat the S04 edit and recovery using the middle button.

![Wide corner edit with middle drag and history recovery](S05.gif)

**Result** Pass. The gem stayed at the boundary during additional outward drags. Redo restored the mark after the reverse pan. Only pattern 3 offset 57 changed. Across all five runs, pre-save snapshots and B stayed untouched.

### S06 — Space+drag feedback at 848 × 620

**Steps** Repeat S04 with the new status. After Undo, start a short Space+drag and keep the pointer still while releasing the mouse. Compare frames 11 and 12 before Redo and Save.

![Compact pan status and restored Pencil feedback](S06.gif)

**Result** Pass. Frame 11 showed “Panning · Tile (35,27)” without the Pencil outline or ink chip. Release restored both at (35,27). Redo restored the mark and Save changed only pattern 3 offset 57.

### S07 — Middle drag feedback at 1160 × 820

**Steps** Repeat S05 with five approach drags. After Undo, hold the middle button during a short reverse drag and release at the same point. Redo and save.

![Wide middle drag showing pan feedback before release](S07.gif)

**Result** Pass for the captured reverse drag. Frame 11 showed “Panning · Tile (31,24)” without the brush outline. Frame 12 restored Pencil feedback at (31,24). Earlier approach samples still show tool feedback, so those frames do not establish when capture began. The saved manifest matched the single-pixel expectation.

## Code and packages

[Tile input](../../../../internal/smsengine/gui/editor/tiles/canvas.go) gives the scrollbar first chance, then [CanvasPan.Update](../../../../internal/frontend/interaction/canvas.go) tracks the initiating button. The [UI wrapper](../../../../internal/frontend/ui/canvas_scroll.go) supplies cursor feedback. [CanvasPanel.Content](../../../../internal/frontend/ui/canvas.go) clamps both axes using the same viewport as [layout](../../../../internal/smsengine/gui/editor/tiles/layout.go). This trace follows the source. The recordings show the visible results.

```mermaid
sequenceDiagram
    participant E as Tiles pixelInput
    participant P as interaction.CanvasPan
    participant U as ui.CanvasPanel
    E->>P: Update after scrollbar declines input
    alt Middle or Space plus left inside viewport
        P-->>E: Capture button and initial point
    else Captured motion
        P-->>E: Cursor delta even outside viewport
    else Initiating button released
        P-->>E: Consume release and end capture
    else No pan
        P-->>E: Continue editor input
    end
    opt Captured frame including release
        E->>U: Content with offset minus delta
        U-->>E: Clamped offset
        Note over E: Return before drawing or history
    end
```

Direct imports verified with go list. The wrapper embeds the gesture tracker.

```mermaid
flowchart LR
    T[gui/editor/tiles] --> U[frontend/ui]
    T --> I[frontend/interaction]
    U --> I
```

Focused tests passed in interaction, UI, Tiles and the parent editor. [TestPanCapture](../../../../internal/frontend/interaction/input_test.go) checks both initiating buttons and release outside. [Layout tests](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) cover final pixel mapping. [TestSheetFitPreservesHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) covers Fit between Undo and Redo.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the temporary workspace regression for both gestures before painting and between Undo and Redo, including release over the toolbar. | gui/editor | Implemented | [TestSheetPanPreservesHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) passed for middle and Space+left, including toolbar release and the next Pencil click. |
| R02 | Workflow | While a pan is captured, hide Pencil hover feedback and show “Panning” with the tile coordinates. Restore tool feedback on release. | Tiles Editor | Implemented | [Canvas feedback](../../../../internal/smsengine/gui/editor/tiles/canvas.go) verified in [S06](S06.gif) and [S07](S07.gif), frames 11–12. |

## File review

Compare frames 11–12 in S06 and S07 to review the change from pan to tool feedback.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement them.” Added permanent workspace coverage and the pan status. Both gestures passed. See S06 and S07 and the [Tiles guide](../../../guides/smstile.md).
