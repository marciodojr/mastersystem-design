# M116 · Horizontal scrollbar

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Scroll across a zoomed sheet, paint the rightmost pixel column and verify that moving the scrollbar leaves the drawing history intact.

## Starting point

Revision `703806e3` with local Edges, Copy, Paste and Pan changes. Linux Xvfb with X11 EGL and isolated settings and library. Use the [Canvas pan fixture](../116-editor-canvas-pan/review.md) with a fresh disposable gotiles A and nested gopickuproom B. Move the gem to tile (39,15) in the 40 × 30 sheet. Start clean in Pencil, ink 1, with no selection or history.

## Control

Tiles → Editor → Horizontal scrollbar below the canvas. Use the thumb and the empty track.

## Expected behavior

Only horizontal offset changes. Reaching the limit should expose column 319 without painting or changing the sheet dimensions. Paint local (7,7) of the gem. Expect only pattern 3 offset 63 to change from 0 to 1. One Undo removes the mark and moving the bar must preserve Redo.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 record paced X11 frames. Open the second sheet, zoom three steps, hover and drag to the end. Mark the last column, undo, click the track at both ends, redo and save. S01 denies the first save and retries. Branch after undoing another mark. Cancel then confirm discard by closing in S01 or opening B in S02. Reopen A and compare all manifest snapshots.

S03 isolates wide track clicks with longer holds and a pause after release. Expect the thumb to move left, then right with no drawing or write.

A temporary Go overlay used newSheetZoomView at both sizes, added one screen pixel to the centered X offset, pressed the thumb center without motion, dragged past the end, released over the viewport and repeated left track presses. Compare X and Y, capture state and revision.

S04 (compact) and S05 (wide) repeat the drag after R01 and R02. Hold the thumb still before moving it. Check visible column numbers during movement and at the right edge, then check tool feedback on release. Repeat both track clicks and confirm no project writes.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both sizes reached pixel column 319. R01 fixed the stationary press and R02 added visible columns. |
| Undo | Pass | Frame 8 removed just the Pencil mark. Scrolling did not add an edit. |
| Redo | Pass | Frame 11 restored the mark after track input. A later branch replaced the undone draft. |
| Save | Pass | Both saves changed only pattern 3 offset 63. Denial left S01 unchanged before retry. |
| Discard changes | Pass | Cancel kept the draft. Confirming Close or opening B discarded it. Reopening A showed the saved mark. |
| Runtime calls | Pass | Source trace and temporary test verified horizontal capture, release and offset conversion. |
| Package imports | Pass | Direct imports checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S02 shows the drag and track hint. The thumb moves with the view. S04 and S05 show the active range. Retesting confirmed no shift before motion. |
| Repeated work | Three successive presses at the left edge clamped at zero without a revision. |
| Undo unit | Dragging and track clicks are view operations. The Pencil click was one edit. |
| Repeated activation | No shortcut shares the drag. Repeated track clicks left the drawing unchanged. |
| Cancellation and focus | The temporary test released outside the track over the viewport without painting or retaining capture. OS focus loss was not tested. |

## Scenarios

### S01 — Drag, save retry and close at 1160 × 820

**Steps** Drag right, paint the last column and undo. Click the track ends, redo, deny Save and retry. Make a second edit, undo and branch. Cancel Close, confirm discard and reopen.

![Wide scrollbar and saved edge pixel](S01.gif)

**Result** Partial. The edge edit, save recovery and discard worked. Frame 9 did not show the intended return to the left. S03 isolates that click.

### S02 — Track clicks and replacement at 848 × 620

**Steps** Repeat S01 with a normal save. Open B, cancel, then confirm replacement. Reopen A and return to the final column.

![Compact scrollbar and project replacement](S02.gif)

**Result** Pass. Frames 9–11 show both ends and Redo. The rightmost pixel survived replacement and reopen. The other 1,199 cells and first sheet were unchanged.

### S03 — Isolated track clicks at 1160 × 820

**Steps** Drag to the end. Click near the left end of the track and then the right, pausing after release. Hover the last pixel.

![Wide track clicks and final tile coordinates](S03.gif)

**Result** Pass. Frames 6–7 show both limits. Frame 8 identifies tile (39,15). No file changed. All 68 snapshots across the three runs matched the expected on-disk states and B remained byte-identical.

### S04 — Compact column feedback at 848 × 620

**Steps** Hold the thumb, drag right, pause at the edge, release and click both track ends. Hover the gem.

![Compact column range during horizontal drag](S04.gif)

**Result** Pass. The range moved from 14–25 through 20–32 to 29–39. Release restored Pencil. Hover showed tile (39,15) and all ten snapshots matched A.

### S05 — Wide column feedback at 1160 × 820

**Steps** Repeat S04 with the wider viewport. Compare the range at the edge with the hover coordinate.

![Wide column range during horizontal drag](S05.gif)

**Result** Pass. The range moved from 10–29 to 14–33 and then 22–39. The edge range appears in frame 7. Frame 8 shows Pencil again. The final tile matched (39,15) and neither project changed.

## Code and packages

The [Tiles layout](../../../../internal/smsengine/gui/editor/tiles/layout.go) passes scaled sheet bounds and margins to [CanvasPanel.Content](../../../../internal/frontend/ui/canvas.go). [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) gives [CanvasScroll.Update](../../../../internal/frontend/ui/canvas_scroll.go) first access to pointer input. [Scrollbar.Grab and OffsetAt](../../../../internal/frontend/ui/scrollbar.go) convert the press and movement into a clamped offset. Layout maps the next Pencil click using the updated origin. This trace follows the source. Recordings verify the visible behavior.

```mermaid
sequenceDiagram
    participant E as Tiles pixelInput
    participant S as ui.CanvasScroll
    participant B as ui.Scrollbar
    E->>S: Update with bars, offset and pointer
    alt Press on active horizontal track
        S->>B: Grab at cursor
        B-->>S: Thumb anchor or half thumb width
        Note over S: Save start coordinate and exact content offset
    else Button released
        S->>S: Clear capture
    end
    alt Horizontal drag captured
        S->>B: OffsetAt using anchor
        B-->>S: Clamped X
        opt Thumb at original grab coordinate
            S->>S: Restore original offset within limits
        end
        S-->>E: Update X and consume input
        Note over E: Return before Pencil or history
    else No capture
        S-->>E: Continue editor input
    end
```

Selected direct imports verified with go list. The scrollbar types live together in frontend/ui.

```mermaid
flowchart LR
    W[gui/editor] --> T[gui/editor/tiles]
    W --> U[frontend/ui]
    T --> U
    T --> I[frontend/interaction]
    W --> H[smsengine/history]
    T --> H
```

[Canvas tests](../../../../internal/frontend/ui/canvas_test.go), [no-travel handling](../../../../internal/frontend/ui/panels_test.go), [final pixel mapping](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go) and [workspace history tests](../../../../internal/smsengine/gui/editor/sheet_test.go) passed.

The temporary check observed X changing from 621 to 620 at 1160 × 820 and from 602 to 601 at 848 × 620 on a stationary press. Y stayed at 449. Layout rounds the thumb position down. Reconstructing the original offset from that position loses precision. These measurements are from the automated check, not inferred from the GIFs.

After R01, the same check preserved (621,449) and (602,449) on press. The shared canvas handler preserves both axes. The Tiles status uses the intersection of content and viewport, including partial columns and excluding the extra drawing margins.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Preserve the exact starting offset on thumb press and while stationary. Add regression tests for non-round offsets, track clicks, both limits and release outside. | frontend/ui | Implemented | [CanvasScroll](../../../../internal/frontend/ui/canvas_scroll.go) and [TestCanvasScrollPreservesGrabOffset](../../../../internal/frontend/ui/canvas_test.go) passed both axes. See [S04](S04.gif) and [S05](S05.gif). |
| R02 | Workflow | During a horizontal drag, show the visible tile column range in the canvas status and restore the tool on release. Use the same numbering as hover. | Tiles Editor | Implemented | [Column status](../../../../internal/smsengine/gui/editor/tiles/canvas.go) and [boundary tests](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) verified with [S04](S04.gif) and [S05](S05.gif). |

## File review

See S04 and S05 for the new status during drag and the restored tool after release.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement the suggestions” — Preserved the starting offset, added regression coverage and displayed visible columns during horizontal drags. Both follow-up recordings passed.
