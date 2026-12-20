# M120 · Centered Map brush preview

Select Broken pillar → Whole set in the Grimoires village. Move over two valid intersections, then the top-left edge and back. The 2 × 2 group follows the pointer at 75% opacity. The outline marks the destination. The edge shows a blocked cursor because the group would cross the room boundary. Hovering leaves the room clean.

Click near the intersection at (4,4), move away, undo, redo, save and reopen. In both runs only Base at (3,3) through (4,4) changed. The saved manifest matched the [earlier stamp](../120-map-source-tile-set/review.md) byte for byte. The earlier reviews use the former top-left pointer convention.

## 1160 × 820

![Wide Map brush](S01.gif)

## 848 × 620

![Compact Map brush](S02.gif)

Paced Xvfb recordings use scripted pointer input. The system cursor is outside the captured framebuffer. The [placement origin](../../../../internal/smsengine/gui/editor/maps/stamp_preview.go) is shared by hover, press and drag. Tests cover rotation, zoom, panning, blank tiles, scenery transparency and cancellation.

## Current placement path

The [brush route](../../../../internal/smsengine/gui/editor/maps/placement.go) uses the same origin as the [preview](../../../../internal/smsengine/gui/editor/maps/stamp_preview.go). See the [named group review](../120-map-named-group/review.md) for the edit, save and discard checks. M123 checked the direct dependencies with `go list`.

```mermaid
sequenceDiagram
    participant Room
    participant Edit
    participant Brush
    Room->>Edit: StampOrigin with zoom and group size
    Edit-->>Room: Centered top left
    Room->>Room: drawStampPreview at origin
    Room->>Brush: beginPlacement on press
    Brush-->>Room: Validate and stage the stamp
```

```mermaid
flowchart LR
    maps --> edit
    maps --> tilemap
    maps --> groupgrid
    maps --> tile
```
