# M118 · Groups · Zoom to

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Roadmap](../../../roadmaps/v1.19.0.md)

**Status** Approved in chat and implemented. See [production verification](review.md).

## Purpose

Inspect a named drawing up close without changing it, then see it in the surrounding tile set. Keep ordinary thumbnail clicks at the current zoom.

## Proposed interaction

Use one standard icon-only button between Find group and Grid. The search field gives up one button width and gap. All other controls and the thumbnail area keep their positions. Hover explains the action. Select a named group to enable it. Click the four corners to center the complete drawing at the largest fitting integer zoom with a small margin. The highlighted arrow returns to the full canvas with the group still selected.

## Prototype checks

Use the standalone Linux X11 preview build based on feb2d48f plus local changes through Named group. Start on a clean disposable gopickuproom copy with no selection. In S01 (1160 × 820) and S02 (848 × 620), expand Groups, select Northwest tree, hover the new button, zoom in, inspect the return action and restore the full canvas. Check the saved manifest remains byte-identical. Capture paced desktop GIFs and stills. This preview tests layout and interaction direction only.

## S01 — 1160 × 820

The 8 × 8 tree fits at 5×. The return button uses the existing Back icon and occupies the same space as Zoom to. Both controls leave Grid at the right edge.

![Full canvas at the wide size](canvas-01.png)

![Northwest tree framed at 5×](detail-01.png)

![Wide prototype interaction](S01.gif)

## S02 — 848 × 620

The tree fits at 2× with the proposed margin. The compact inspector keeps its first thumbnail row visible. Scroll limits keep the tree toward the left edge. Returning uses the editor's normal 1× fit, where this 32 × 25 sheet extends beyond the viewport.

![Standard fit at the compact size](canvas-02.png)

![Northwest tree framed at 2×](detail-02.png)

![Compact prototype interaction](S02.gif)

Both sessions retained the selected tree on return. Each of the 20 recorded manifest snapshots matched the original project. The captures came from a temporary Go build overlay. No application source was changed for this design review.

## Implementation after layout approval

- **Ownership** — Keep the operation in [Tiles group input and layout](../../../../internal/smsengine/gui/editor/tiles/group_browser.go). Share the click and draw bounds. Reuse [group centering](../../../../internal/smsengine/gui/editor/tiles/groups.go), [canvas zoom](../../../../internal/smsengine/gui/editor/tiles/canvas.go) and the existing [Fit canvas command](../../../../internal/smsengine/gui/editor/tiles/commands.go). Keep presentation in the Tiles manifest. Map retains its current layout.
- **State** — Keep camera changes local to the current view. Return resets to Fit canvas, as does F. Manual zoom or pan ends the temporary framing state. Closing a tab or changing groups must not leave a stale return action. Selection alone must never change project assets, dirty status or Undo and Redo.
- **Verification** — Cover disabled states, search focus, tiny and oversized groups, edge clamping, tab changes and canvas shortcuts. Compare both window sizes and complete the Tiles lifecycle with an edit, Undo, Redo, Save and Discard.

## File review

Should Zoom to sit between Find group and Grid and switch to the return arrow shown above? The return action fits the canvas and preserves the selected group.

**Reviewer notes**
