# Sprites · Mode rail and expandable inspector

[Compare before, mockup and implementation](left-rail.html) · [Tab findings](review.md#suggestions) · [M139](../../../roadmaps/v1.22.0.md#139-entry-standards-and-recovery)

**Implemented.** The editor uses the [same group browser as Map and Tiles](../../../../internal/smsengine/gui/editor/groupgrid/grid.go), not the mockup’s custom cards. The source is on the right and the destination is below the canvas. The bottom actions follow the shared library order: Create, Copy, Rename, Delete.

## Desktop checks

| Window | Sprites · South 0, South 1 ready to stamp | Animations · Walk south, frame 2 |
|---|---|---|
| 1160 × 820 | [Fit](implemented/fit-1160.png) · [Edit](implemented/edit-1160.png) | [All sections open](implemented/animations-1160.png) |
| 848 × 620 | [Fit](implemented/fit-848.png) · [Edit](implemented/edit-848.png) | [Playback and Timeline](implemented/animations-848.png) |

Linux Xvfb, X11 EGL, desktop project open on a disposable copy of Grimoires. Filtered the shared picker by “south”, selected South 1 and zoomed the canvas to 8×. Created and renamed Walk south, added two frames using the rail, selected the middle frame and saved. Reopening the project in a fresh process showed all three poses in order, eight ticks each, with no unsaved changes. On South 2, stamping South 1 changed the pose from two to four parts. Undo then Redo returned to the four-part pose. The compact picker uses a shorter preview so both headers fit at default zoom. The seven-column revision was checked in Map, Tiles and Sprites at both sizes. At 1160 × 820 both Sprites sections fit open. The upper part in the captures is at (0, −8); the origin is (0, 0). Hovering shows both values without selecting a part. Snap and Move pose are now on the toolbar. The [hover tests](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) also check unselected parts, empty space, footer clicks and pose Undo.

The [workspace tests](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) exercise group selection, stamping, history, creation, selection on return, name filtering, animation creation, save/reopen and finding frame 20 in sequence 20 after resizing while away. The [conversion tests](../../../../internal/romkit/actor/stamp_test.go) cover orientation, repeated and transparent cells, stored artwork, overlap, offsets and capacity. The desktop build, generation check, dependency audit, display-free subset and targeted vet passed. The Xvfb run passed 19 test packages across SMS Engine, frontend, ROMKit core, actor, tile and UI generation. These are scripted checks, not artist acceptance or ROM playback. The [control checklist](../../../milestones/sprites-control-checklist.md) tracks the individual reviews.

## Single-tile picker

**Implemented after approval.** In the [comparison](left-rail.html), select **Implemented → Sprites**, then switch between **Groups** and **Tiles**. Toggle **Previous spacing** to compare the old group grid or the approved single-tile mockup with the running editor. The comparisons use captures, not live placement.

| Window | Previous paged Tiles | Shared grid mockup | Implemented Tiles | Implemented Groups |
|---|---|---|---|---|
| 1160 × 820 | [48 slots](design/paged-1160.png) | [24 px](design/picker-1160.png) | [40 px](implemented/patterns-1160.png) | [40 px](implemented/edit-1160.png) |
| 848 × 620 | [48 slots](design/paged-848.png) | [24 px](design/picker-848.png) | [31 px](implemented/patterns-848.png) | [31 px](implemented/edit-848.png) |

The [shared grid](../../../../internal/smsengine/gui/editor/groupgrid/grid.go) gives two thirds of the spare horizontal space to square thumbnails after reserving the scrollbar. In Sprites the left margin shrank from 82 to 26 px at standard size and 39 to 14 px at minimum size, rounded to whole cells. Removing Placement makes room for four rows at standard size and two at minimum size. Both inspector headers stay in view.

Both sources use [Map’s tile-set list](../../../../internal/smsengine/gui/editor/view/filter.go). **Groups** adds **Find group** beside the list. It matches group names only. **Tiles** displays the selected set’s project patterns without a text field. Pick a thumbnail to change the next placement. **All tile sets** restores the full grid and reveals the selected tile. Each source keeps its own set, selection, zoom, scroll and borders. The larger artwork shows fewer choices at once than the old 48-slot pages.

**Checks:** On Linux Xvfb, selected Default Tile Set, searched for “south” and picked South 1. Switched to Tiles and chose Signal bell. Its six tiles started at slot 313. Resized and switched back to Groups: Default Tile Set and South 1 were still selected. Checked the larger group grid in Map and Tiles at both sizes. [Workspace tests](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) exercise group-only search, set-list scrolling, source switching, zoom, one-part placement, Undo/Redo and save/reopen. [Grid tests](../../../../internal/smsengine/gui/editor/groupgrid/grid_test.go) verify cell sizes and scrollbar clearance. Artist comparison remains open in M141.

## Fixed origin study

**Approved and implemented.** [Compare the desktop captures](left-rail.html) or [try the original study](canvas.html) at both window sizes. **Fit** shows the whole board. **Edit** starts centered at 8× or 6×, with a clickable overview. Try **Align feet to (0, 0)** to compare the same two-part pose against the anchor. This is a demo preset, not a proposed automatic alignment rule. The surrounding desktop captures are static.

**Toolbar revision.** The editor puts **Snap** (magnet) and **Move pose** (four arrows) after Grid in the [standard icon-only toolbar](../../../frontend-guide.md#toolbar-button-formats). Show names on hover and highlight active toggles. Grid controls visibility independently of Snap. The Placement expansion was removed; the seven-column source picker now fits four rows at 1160 × 820 and two at 848 × 620. Sprite details stays below it. In the browser study, turning off Snap and dragging with Move pose moved both parts by (+3, −2) at both window sizes.

The [encoder](../../../../internal/romkit/actor/encode.go), [animation preview](../../../../internal/smsengine/gui/editor/animations/editor.go), [entity preview](../../../../internal/smsengine/gui/editor/entities/editor.go) and [Map](../../../../internal/smsengine/gui/editor/maps/preview.go) position artwork using **part − sprite origin**. Moving the origin right by 4 and down by 8 has the same visible effect as moving all parts left by 4 and up by 8. The entity hitbox stays put. A fixed crosshair and **Move pose** would retain this control without a separate anchor-edit mode. Never recenter a frame on its artwork: a swinging sword should not shift the planted foot.

- **Board:** Use a 256 × 256 px drawing area, with (0, 0) at the central grid intersection, right positive X and down positive Y. This is an editor policy, not a hardware sprite size. The [current format](../../../../internal/romkit/actor/library.go) limits part **positions** to −128…127. Keeping every 8 × 8 footprint inside the board means its top left must be −128…120 on each axis. This changes unsnapped positions at the positive edges. Part count and scanline pressure are separate constraints.
- **Editing:** Keep the [group anchor](../../../../internal/romkit/actor/stamp.go) at the bottom-left cell. Validate every nonblank part before placing a group, adding a tile or moving a selection. Show an invalid footprint in red with a reason; reject the whole gesture rather than clipping or clamping. **Move pose** translates all parts by one delta. Show the effective offset under the canvas. Fit, zoom, pan and switching tools are view-only.
- **Compatibility:** Display old poses relative to their stored origin without rewriting files on open. Preserve valid edge overhangs visibly; never trim them. If an edit needs rebasing, preserve all effective offsets before applying the requested change. Check byte-identical actor export for an equivalent rebase and check that animation and hitbox alignment do not move. The 13 Grimoires and six Pickup Room example sprites already have zero origins and fit the board; also test nonzero origins and +127 explicitly.
- **Implementation checks:** [Sprite input and drawing](../../../../internal/smsengine/gui/editor/sprites/canvas.go) share one projection. [ROMKit](../../../../internal/romkit/actor/stamp.go) checks the footprint of each changed part. On Linux Xvfb with X11 EGL, checked Fit and Edit on a disposable Grimoires project. At 848 × 620, turned off Snap, enabled Move pose and moved South 0 by (−4, −8). Its feet aligned with the anchor. Undid, redid and undid the move. A South 1 stamp at the top edge showed an invalid footprint and left the pose at two parts. [Workspace tests](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) cover both sizes, cancellation, navigation, boundaries and save/reopen. [ROMKit tests](../../../../internal/romkit/actor/stamp_test.go) compare actor export bytes before and after rebasing a legacy pose. A successful stamp or completed drag is one Undo step. Escape, lost capture or rejection restores the original parts. Verify Undo/Redo, save/reopen and discard at both sizes. In the browser study, both sizes rejected a group crossing the top and a tile at X=121, accepted X=120 and moved both parts together.

## Original design

Give the left bar one job: choose **Sprites** to assemble a pose or **Animations** to time a sequence. Put the assets in a browser below the canvas, as in [Tiles](../../../images/frontend/tiles-848.png) and [Palettes](../../../images/frontend/palettes-848.png). Keep the top Sprites tab. Remove the toolbar switch that shows only the *other* mode's icon.

## Try the layout

Open the [comparison](left-rail.html) locally and choose **Mockup**. In **Sprite source**, select **Thorns** and hover over empty canvas space. Compare the footprint and peak per line with **South 1**, then switch to **Tiles** for a single part. Choose **848 × 620**, expand **Placement**, visit **Animations** and come back. The source and open sections should be unchanged. Search, committing edits and playback are not simulated.

| Window | Sprites | Animations |
|---|---|---|
| 1160 × 820 | [Current](design/current-sprites-1160.png) → [Proposed](design/proposal-sprites-1160.png) | [Current](design/current-animations-1160.png) → [Proposed](design/proposal-animations-1160.png) |
| 848 × 620 | [Current](design/current-sprites-848.png) → [Proposed](design/proposal-sprites-848.png) | [Current](design/current-animations-848.png) → [Proposed](design/proposal-animations-848.png) |

![Proposed Sprites at 1160 × 820: two modes at left, selected pose above the canvas and project thumbnails below](design/proposal-sprites-1160.png)

![Proposed Animations at 848 × 620: selected sequence below, current pose and duration on the right](design/proposal-animations-848.png)

## What moves and why

- **Left:** Replace the 174 px name list with the shared 88 px rail. Use two 76 × 50 icon-and-label buttons with the standard selected color, hover hints and matching hit boxes. No separate Library mode: artists need the poses in sight while editing.
- **Bottom:** A resizable 108 px browser shows six cards per row, four at minimum width. Compare poses by thumbnail, name, pixel bounds and part count. Compare animations by representative frame, name, frame count and total ticks. Keep search, visible range and Create, Rename, Copy and Delete fixed while cards scroll. Use the shared 36 × 36 actions with specific hints such as “Copy sprite”. Disable actions without a valid visible target.
- **Center:** Keep Undo, Redo and Grid in the toolbar. Name the active asset above the canvas, even when its card scrolls away. In Animations, distinguish the sequence above from the current frame's pose and ticks below. A timeline row selects a frame, not a different animation.
- **Right:** Group related controls under independent **+/−** headers, matching [Tiles](../../../images/frontend/tiles-848.png). Keep the preview palette in the Sprites toolbar.

## Right inspector

| Sprites | Animations |
|---|---|
| **Sprite source** — Groups or Tiles, thumbnails and placement cost | **Playback** — Play/Pause, Restart and Loop |
| **Placement** — Snap and Set origin (the two numeric fields in the original mockup are now read-only canvas information) | **Frame editing** — Add, Remove, Duration, Earlier, Later and Next frame sprite |
| **Sprite details** — parts, patterns, bytes and color swatches | **Timeline** — ordered poses, durations and active frame |

Start with all sections open at 1160 × 820. At 848 × 620, leave **Sprite source** open and collapse **Placement** and **Sprite details** to fit the larger picker. In Animations, collapse **Frame editing** so playback and the timeline remain visible. Closed headers summarize the current setting, for example **+ Placement · Snap on** or **+ Frame editing · 8 ticks**.

Click anywhere on a header to toggle only that section. Follow the [Tiles inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) and [shared expansion component](../../../../internal/frontend/ui/expansion.go): use the same 28 px header for drawing and clicks, a dark body, 12 px vertical padding and 6 px between sections. Remove the body and its padding when closed. Scroll only the inspector on overflow; keep the browser fixed. Remember explicit choices per mode for the session, including across resizes. Collapsing a section must not change selection, interrupt playback, submit a draft or create an undo step.

**Tradeoff:** The viewport gains 86 px in width but loses 120 px in height. At 1160 × 820 it goes from 522 × 522 to 608 × 402; at 848 × 620, from 296 × 322 to 382 × 202. The compact timeline shows three rows instead of five. Scroll longer sequences and reveal the active frame when stepping or reordering. Before accepting the layout, try a tall pose at working zoom and a sequence longer than three frames. If vertical space is the limiting factor, test a collapsible browser rather than smaller controls.

## Groups or individual tiles?

**Use groups to assemble a pose, tiles to refine it.** A named rectangle from [Tiles → Groups](../../../guides/smstile.md#fill-group-and-frame-a-drawing) is a shortcut for placing ordinary 8 × 8 parts, not a new type of sprite. Keep the source picker on the right separate from the destination sprite browser below. Choosing a source must never replace the current pose.

1. **Choose.** Prefer Groups when the project has named groups; otherwise start in Tiles. In Groups, reuse the [thumbnail browser](../../../../internal/smsengine/gui/editor/groupgrid/) and choose a tile set before searching by group name. Include **Pose only** groups: that flag hides them from Map, not Sprites. Remember the last choice in each picker. Identify a group by set and group ID, not by its name. Don't assume a rectangle is a pose: a strip of frames should be sliced in Tiles first.
2. **Preview.** Show the source in the sprite palette with ink 0 transparent. Snap the bottom-left **cell** of the original rectangle to the pointer. Omit completely transparent cells without closing gaps or shifting the anchor. Show prospective part count and peak parts on one scanline separately from the current sprite's details.
3. **Create or add.** The browser **+** creates a sprite from the selected source at (0, 0), without an extra starter tile. A click on empty canvas stamps into the current pose without moving its origin. Keep clicking an existing part for selection and dragging. Suppress the stamp if it overlaps existing parts; use individual edits for deliberate overlap. Escape cancels the preview. Each successful creation or stamp is one Undo step.
4. **Refine.** Save ordinary [tile references and pixel offsets](../../../../internal/romkit/actor/library.go). Each part can move independently. Editing a shared pattern can still affect multiple sprites. Renaming, resizing or removing the source group does not rearrange placed parts. The tradeoff is no automatic layout updates across poses. A live link would need rules for local overrides, missing groups and changes to every dependent frame.

### Check against an existing game

A read-only comparison of [Grimoires](../../../../romkit/examples/grimoires/smsengine.json) found **13 of 13** saved sprites matched the same-named group's ordered parts, including all 12 walking poses and Bramble guard. For each group, resolve cell IDs to pattern slots in row order and compare nonblank cells at offsets `(8 × column, 8 × (row − height + 1))` with the saved sprite at origin (0, 0). For example, South 1 uses slots 46 and 51 at (0, −8) and (0, 0). This shows a useful starting anchor, not a universal origin rule or a playtest.

| Source in the mockup | Parts | Distinct patterns | Peak per scanline |
|---|---:|---:|---:|
| South 1 · 1 × 2 | 2 | 2 | 1 |
| Thorns · 2 × 1 | 2 | 1 | 2 |
| Fountain 1 · 2 × 2 | 4 | 4 | 2 |

**One click does not mean one hardware sprite.** Thorns reuses slot 182 twice but occupies two positions on the same line. The [scene budget](../../../guides/smsengine-workspace.md) is shared with other actors: 64 hardware sprites and eight per scanline in this workflow. Warn about the combined pose's peak, not just the incoming group. Map still needs to check the full scene.

**Feasibility check before committing.** A [sheet cell](../../../../internal/romkit/tile/sheet.go) can be stored without a slot, transformed or assigned a different background palette. Use its [displayed orientation](../../../../internal/romkit/tile/sheet_edit.go), not raw sheet indices or Map flip flags. In a first version, accept only cells with a matching usable pattern under the [sprite encoder](../../../../internal/romkit/actor/encode.go) rules. Report the offending cell rather than silently allocating patterns, recoloring or stamping just part of a group. Reject empty groups, invalid offsets and results over 64 parts before changing anything. Recheck the source on click. Put conversion and validation in display-free ROMKit; the editor owns preview and history. Verify gaps, repeated patterns, flipped and unallocated cells, invalidation, Undo/Redo and save/reopen before shipping.

## Interaction and verification plan

**Mode selection** is a view interaction. Follow [Tiles mode definitions](../../../../internal/smsengine/gui/editor/tiles/ui/modes.yaml) → [rail hit testing](../../../../internal/smsengine/gui/editor/tiles/modes.go) → [shared button geometry](../../../../internal/frontend/ui/toolbar.go). The [actor workspace](../../../../internal/smsengine/gui/editor/actors.go) selects the clicked mode explicitly, consumes the click and restores that mode's selection, search and scroll. Clicking the active mode does nothing. The [mode retest](../139-sprites-switch/review.md) separates pan and zoom and pauses the animation when leaving. Entities advances its own preview counter, not the animation being edited. Asset rules are unchanged.

**Selection and recovery.** Search filters cards, never the edit target. If the selected asset is filtered out, keep its name above the canvas and offer Clear search. On return or resize, reveal the selected card only if it is outside the visible range and matches the filter. Mode, filter and scroll changes must not alter asset IDs, parts, frame ticks, references, dirty state, history or saved bytes. Keep pending text separate from saved names; the [draft retest](review.md#s17--resume-a-name-then-cancel-another) confirms that a visit to another tab keeps the field. Finish or cancel it before changing modes. Enter submits, Escape cancels, and rejected edits leave the previous asset intact. Route a successful asset edit through the existing transaction once. The implemented [history restore](../../../../internal/smsengine/gui/editor/history.go) also restores the asset and part or frame selection (R03).

**Checks after implementation:** Test filtering and selection by ID without a display. Exercise both button edges, gaps, repeated clicks, text focus, modal blocking, empty results, long names and overflow at both sizes. Review the five remaining headers individually, including clicks on the marker and title, hidden controls, scroll limits and return after a mode change. Repeat [the hidden-selection scenarios](review.md#s11--find-pose-12-after-map), including resize while away. Compare both modes to these views and verify one part edit and one duration edit through Undo, Redo, Save and reopen.
