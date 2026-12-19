# M116 · Wheel zoom

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Magnify a known red pixel away from the canvas center, zoom back one step and paint without moving the pointer. Zoom again between Undo and Redo and save just that edit.

## Starting point

Revision `703806e3` plus local changes through Vertical scrollbar. Linux Xvfb with X11 EGL and private settings and library. Reuse the [Zoom in shortcut fixture](../116-editor-zoom-in/review.md) in a fresh disposable gotiles A with nested gopickuproom B. Three cells reference pattern 1 and the middle cell is mirrored. Start clean in Pencil with ink 1, no selection or history. Use five Ctrl+wheel steps to expose the pixels.

## Control

Tiles → Editor canvas → Ctrl+wheel, both directions. Compare the [Zoom out shortcut](../116-editor-zoom-out/review.md). Ordinary wheel input scrolls.

## Expected behavior

The pointer should remain over pixel (20,4) during magnification and reduction where the viewport has room. The click changes only offset 36 in the third cell from ink 2 to 1. Its new sheet-only pattern should leave the first two references and all other project data intact. Zoom alone must preserve the saved state and Redo.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 use paced X11 captures. Zoom up twice then down once over the red pixel. Click, undo, zoom down and redo. Deny Save and retry in S01, save normally in S02. Clear all, cancel then confirm discard via Close or opening B, reopen A and compare each on-disk snapshot.

A temporary Go overlay ran ten cycles of two upward and two downward wheel events at a stationary pointer, followed by idle updates. Compare the hit-tested pixel, content origin, zoom and revision. Exercise both scale limits separately.

S03 and S04 repeat the stationary target at both sizes after R01 and R02. Compare the grid before and after two upward and two downward steps. Verify the tile, pixel, index, ink and palette before painting, then Undo, Redo and Save.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03 and S04 returned to identical frames after zooming. Both showed the target coordinates before painting. |
| Undo | Pass | Frame 7 restored the red pixel with one Undo. |
| Redo | Pass | Zooming after Undo kept Redo available. Frame 9 restored the white mark. |
| Save | Pass | Retry in S01 and normal Save in S02 changed only the third cell, its new pattern and the next ID. |
| Discard changes | Pass | Cancel kept the deletion. Confirming Close or replacement and reopening restored the single saved mark. |
| Runtime calls | Pass | Recorded results and focused Go checks support the source trace below. |
| Package imports | Pass | Verified direct dependencies with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Frames 3–5 show the artwork resizing around the same red pixel. |
| Repeated work | Ten rapid cycles kept the target and starting scale. Before R01 the origin moved (+2,+2) after cycle one and (+3,+3) total after cycle two, then stayed there. After R01 total drift was (0,0) at both sizes. Idle updates added no edits. |
| Undo unit | A single click added one edit. The 40 wheel events at each size did not change the revision. |
| Repeated activation | The temporary check reached 1× and 160× without exceeding either limit. Shortcut tests cover the alternate keyboard route. |
| Cancellation and focus | TestCanvasWheelOwnership checks all three held buttons, release and the viewport boundary. Wheel input has no pending stroke to cancel. OS focus loss was not tested. |

## Scenarios

### S01 — Anchored zoom and save retry at 1160 × 820

**Steps** At 7× point to (20,4), zoom in twice and out once. Paint without moving. Undo, zoom out again and redo. Deny the first save, retry, clear the sheet and cancel Close. Confirm discard and reopen.

![Wide pointer zoom, Pencil mark and close](S01.gif)

**Result** Pass for targeting and recovery. The pointer stayed at screen (488,434) through the click. The denied write left A intact. Retry persisted the intended white pixel. Reopening removed the subsequent deletion.

### S02 — Compact zoom and project replacement at 848 × 620

**Steps** Repeat the zoom and edit at 6× with the pointer at (367,309). Save normally and clear the sheet. Cancel opening B, then confirm replacement and reopen A.

![Compact pointer zoom and project replacement](S02.gif)

**Result** Pass for targeting and recovery. A stored ink 1 at offset 36 of the third cell’s new pattern. The original and mirrored references stayed unchanged. B opened with its own artwork.

### S03 — Stationary round trip at 1160 × 820

**Steps** Hover over (20,4) with Pencil at 7×. Zoom up twice and down twice. Compare the full window, then paint, undo, redo and save.

![Wide zoom round trip with Pencil coordinates](S03.gif)

**Result** Pass. Frames 3 and 5 were pixel-identical. The status showed tile (2,0), pixel 20,4, index 2, the ink match and the Primary palette. The saved mark changed only the intended cell.

### S04 — Compact round trip at 848 × 620

**Steps** Repeat S03 at 6× and check that the coordinates, ink and palette remain readable before clicking.

![Compact zoom round trip and hover feedback](S04.gif)

**Result** Pass. Frames 3 and 5 also differed by zero pixels. Both follow-ups left A unchanged through Redo and saved the expected third-cell pattern in frame 9. B stayed byte-identical.

## Code and packages

The follow-up keeps the original pointer-to-content distance and scale together. A changed pointer or a different projected position starts a fresh calculation. Fit and artwork reset clear the anchor. Existing viewport limits still take precedence at an edge.

[ReadInput](../../../../internal/frontend/ui/input.go) samples the wheel. [Tiles pixelInput and zoomAt](../../../../internal/smsengine/gui/editor/tiles/canvas.go) route it through [CanvasWheelAt](../../../../internal/frontend/interaction/canvas.go). The zoom calculation scales the integer distance from the content origin, then [CanvasPanel.Content](../../../../internal/frontend/ui/canvas.go) clamps offsets. [Tiles layout](../../../../internal/smsengine/gui/editor/tiles/layout.go) applies the remaining shift where there is spare space. The next Pencil click uses the resulting cell mapping.

Source trace checked against the pointer recordings and automated input tests.

```mermaid
sequenceDiagram
    participant E as Tiles pixelInput
    participant I as interaction.Input
    participant U as ui.CanvasPanel
    E->>I: CanvasWheelAt with cursor and viewport
    alt Outside viewport or button held
        I-->>E: No wheel action
    else Ordinary wheel
        I-->>E: Scroll deltas
        E->>E: Adjust view offset
    else Ctrl and vertical wheel
        I-->>E: Zoom delta
        E->>E: wheelStep and zoomAt around cursor
        E->>U: Content with scaled size and desired offset
        U-->>E: Clamped bounds and offset
        E->>E: Apply remaining shift within spare space
    end
    Note over E: Wheel alone creates no drawing revision
```

Selected direct imports verified with go list.

```mermaid
flowchart LR
    W[gui/editor] --> T[gui/editor/tiles]
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    U --> I
    T --> H[smsengine/history]
    W --> H
```

Focused checks passed for [wheel ownership](../../../../internal/frontend/interaction/input_test.go), [cursor anchoring and clipping](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go), [sheet gestures and keyboard zoom](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [Fit history](../../../../internal/smsengine/gui/editor/sheet_test.go).

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Preserve the fractional position within the target pixel across wheel steps. Add a regression that checks the original canvas position as well as the target after repeated cycles with no edge clamping. | gui/editor/tiles | Implemented | [Zoom calculation](../../../../internal/smsengine/gui/editor/tiles/canvas.go) and [round-trip regression](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) verified at both sizes in [S03](S03.gif) and [S04](S04.gif). |
| R02 | Workflow | Show the pixel coordinates alongside the tile coordinates in Pencil hover feedback so the artist can verify the anchor before painting. Keep the ink and palette information readable at compact width. | Tiles Editor | Implemented | [Pencil labels](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) and [width regression](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) verified in [S03](S03.gif) and [S04](S04.gif). |

## File review

Compare frames 3 and 5 of S03 and S04 for the restored view and Pencil feedback.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement it.” Preserved the fractional zoom anchor and added Pencil pixel coordinates. Both follow-ups passed. See the [Tiles guide](../../../guides/smstile.md).
