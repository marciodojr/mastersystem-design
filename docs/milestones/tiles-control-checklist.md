# Tiles control checklist

[Roadmap](../roadmaps/v1.19.0.md) · [Record template](114-tiles-review.md#control-record) · [Lifecycle procedure](114-tiles-review.md#lifecycle-procedure) · [Diagram checks](114-tiles-review.md#validate-the-diagrams)

Each row starts a separate review. Read the task together with the lifecycle procedure. Finish the edit, test Undo and Redo, save and reopen, then make another change, cancel the discard prompt and finally discard and reopen. If a task ends in cancellation or rejection, repeat it successfully to exercise persistence. For a view control, use it to make a meaningful edit and check it creates no history entry of its own.

**Use** covers behavior and usability at both sizes. **Calls** and **Imports** cover the runtime sequence and package diagram respectively. Replace each dash with a linked result in the control record. Use Partial or Fail while evidence is incomplete. Only seven passes close a row. Shared test runs may supply multiple rows when each has its own assertion.

This is the starting inventory. Add missing controls as they are discovered. For repeated values, dynamic lists, alternate routes and conditional controls, list each case in the linked record. Include the visible toolbar and overflow routes separately. A hidden control needs evidence of the condition that exposes it. Never infer a pass from another control with the same caption.

## M114

[Initial evidence and open cases](114-tiles-review.md#initial-evidence)

Start with an asymmetric tile and two distinguishable strokes. Use separate disposable projects for replacement and closing.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Tiles tab | Return from Map, identify the active set and tile and paint one pixel. See [feedback](../reviews/tiles/114-tiles-tab/review.md#suggestions). | [Partial][tab-review] | [Pass][tab-review] | [Pass][tab-review] | [Pass][tab-review] | [Pass][tab-review] | [Pass][tab-review] | [Pass][tab-review] |
| Undo | Reverse only the last stroke. Try again with no undo history. | — | — | — | — | — | — | — |
| Redo | Reapply that stroke. Undo and branch to check the obsolete redo disappears. | — | — | — | — | — | — | — |
| Save | Persist a stroke and revisit the save point through undo and redo. Keep history after saving. Verify Save is disabled while clean and enabled after a failed write. See [F01–F02][backdrop-feedback]. | — | — | — | — | — | — | — |
| Open folder | Use a folder picker like Import. Cancel once, then switch from edited A to B. Verify discard and invalid paths. | [Partial](../reviews/tiles/114-open-folder/review.md) | [Pass](../reviews/tiles/114-open-folder/review.md) | [Pass](../reviews/tiles/114-open-folder/review.md) | [Partial](../reviews/tiles/114-open-folder/review.md) | [Pass](../reviews/tiles/114-open-folder/review.md) | [Pass](../reviews/tiles/114-open-folder/review.md) | [Pass](../reviews/tiles/114-open-folder/review.md) |
| Project folder field | Enter the destination with text focus. Check editing keys do not affect tile history. | — | — | — | — | — | — | — |
| Open confirmation | Submit a valid destination and an empty path. Inspect the prompt or validation. | — | — | — | — | — | — | — |
| Folder Cancel | Return to A with its previous unsaved stroke. | — | — | — | — | — | — | — |
| Replacement Cancel | Back out of replacing A. Check the folder dialog and then the original edit. | — | — | — | — | — | — | — |
| Replacement Discard changes | Open B and return to A. Only the last saved version should remain. | — | — | — | — | — | — | — |
| Window close | Close once with a draft and once with a committed unsaved edit. Compare prompts. | — | — | — | — | — | — | — |
| Close Cancel | Continue editing and undo the pending stroke. | — | — | — | — | — | — | — |
| Close Discard changes | Restart A and compare its contents with the last successful save. | — | — | — | — | — | — | — |
| Floating labels | Hover each target before using it. Move away, drag and open a modal. Check no mutation and no stale label. | — | — | — | — | — | — | — |
| Set backdrop pilot | Assign ink 04, pick 11, apply and verify pixels using the worked example. See [F01–F05][backdrop-feedback]. | [Partial][backdrop] | [Pass][backdrop] | [Pass][backdrop] | [Pass][backdrop] | [Pass][backdrop] | [Partial][backdrop-code] | [Pass][backdrop-code] |

[tab-review]: ../reviews/tiles/114-tiles-tab/review.md#validation-method
[backdrop-feedback]: ../reviews/tiles/114-set-backdrop/review.md#file-review
[backdrop]: ../reviews/tiles/114-set-backdrop/review.md#validation-method
[backdrop-code]: ../reviews/tiles/114-set-backdrop/review.md#code-and-packages

## M115

Use a multi-set project with more tiles than fit in the dock. Edit the located tile and check its stable ID.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Tile set list (planned) | Select a set from the bottom list and return from Map. | — | — | — | — | — | — | — |
| Editor rail | Return from another mode and edit the intended tile. | — | — | — | — | — | — | — |
| More actions | At compact width activate a hidden tool. Compare with the full toolbar. | — | — | — | — | — | — | — |
| Set filter | Choose each set and clear the filter. Verify which IDs can be edited. | — | — | — | — | — | — | — |
| Find ID | Jump to an existing ID and try an invalid ID. Check text focus. | — | — | — | — | — | — | — |
| Tile thumbnail | Select a visible tile, then edit it and confirm its identity. | — | — | — | — | — | — | — |
| Range selection | Shift-select a range and edit across its boundary. | — | — | — | — | — | — | — |
| Toggle selection | Ctrl-select disconnected tiles and check which cells receive an edit. | — | — | — | — | — | — | — |
| Arrow navigation | Exercise all four directions near row and page edges. | — | — | — | — | — | — | — |
| Browser resize grip | Resize the dock and edit the final visible item. | — | — | — | — | — | — | — |
| Browser wheel | Scroll to the last row without changing pixels. | — | — | — | — | — | — | — |
| Thumbnail zoom gesture | Use Ctrl+wheel and select the same stable ID. | — | — | — | — | — | — | — |
| Dock · Set (`sets`) | Open the set menu and rename a collection. | — | — | — | — | — | — | — |
| Dock · + (`add`) | Add a tile and check its identity and position. | — | — | — | — | — | — | — |
| Dock · Dup (`duplicate`) | Duplicate a tile and edit the copy independently. | — | — | — | — | — | — | — |
| Dock · Del (`remove`) | Remove a tile, cancel once and test a referenced tile. | — | — | — | — | — | — | — |
| Dock · < (`left`) | Move a tile earlier and verify references. | — | — | — | — | — | — | — |
| Dock · > (`right`) | Move a tile later and verify references. | — | — | — | — | — | — | — |
| Dock · C (`copy`) | Copy a tile, select a different target and paste. | — | — | — | — | — | — | — |
| Dock · V (`paste`) | Paste a copied tile and inspect the destination. | — | — | — | — | — | — | — |
| Dock · - (`out`) | Shrink thumbnails and select the same ID. | — | — | — | — | — | — | — |
| Dock · + (`in`) | Enlarge thumbnails and reach the last row. | — | — | — | — | — | — | — |
| Dock · ID (`ids`) | Toggle IDs and locate a known tile. | — | — | — | — | — | — | — |
| Dock · # (`grid`) | Toggle separators and edit continuous artwork. | — | — | — | — | — | — | — |
| Dock · Rows (`expand`) | Expand and collapse the dock while preserving the target. | — | — | — | — | — | — | — |
| Dock · Size (`arrange`) | Choose an arrangement and draw across cells. | — | — | — | — | — | — | — |
| Menu · Add tile (`add`) | Add a tile via the menu and verify its new ID. | — | — | — | — | — | — | — |
| Menu · Duplicate tile (`duplicate`) | Duplicate via the menu and compare the original. | — | — | — | — | — | — | — |
| Menu · Remove tile (`remove`) | Remove via the menu and check the confirmation. | — | — | — | — | — | — | — |
| Menu · Move left (`left`) | Move earlier through the menu and compare references. | — | — | — | — | — | — | — |
| Menu · Move right (`right`) | Move later through the menu and compare references. | — | — | — | — | — | — | — |
| Menu · Copy (`copy`) | Copy via the menu and paste elsewhere. | — | — | — | — | — | — | — |
| Menu · Paste (`paste`) | Paste via the menu and verify the target. | — | — | — | — | — | — | — |

## M116

Use an asymmetric multi-tile area with a bounded region and two ink colors. Verify exact changed and unchanged indices.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Saved area indicator (planned) | Paint once in an arbitrary tile. Extend up and left, undo and compare the gold boundary and count with the saved cells. | — | — | — | — | — | — | — |
| Full-set canvas (planned) | Check 32 × 24 minimum, larger dimensions, zoom and pan to the far corner. | — | — | — | — | — | — | — |
| Paint pixel rectangle (planned) | Fill selected pixels across a tile boundary in one action. | — | — | — | — | — | — | — |
| Paint tile rectangle (planned) | Fill selected tiles in one action without changing unselected copies. | — | — | — | — | — | — | — |
| Pencil (`pencil`) | Drag across two tiles and verify one committed stroke. | — | — | — | — | — | — | — |
| Eraser (`erase`) | Erase a known line and check the replacement index. | — | — | — | — | — | — | — |
| Pick color (`pick`) | Sample a known pixel and paint the sampled index elsewhere. | — | — | — | — | — | — | — |
| Flood fill (`fill`) | Fill a bounded shape and inspect its exterior. | — | — | — | — | — | — | — |
| Line (`line`) | Draw between two known endpoints and cancel a second line. | — | — | — | — | — | — | — |
| Rectangle (`rect`) | Outline a rectangle and check the interior. | — | — | — | — | — | — | — |
| Filled rectangle (`solid`) | Fill a rectangle and check its outer bounds. | — | — | — | — | — | — | — |
| Select pixels (`select`) | Select a region and move its contents through copy and paste. | — | — | — | — | — | — | — |
| Flip horizontally (`flip_horizontal`) | Mirror left and right twice and compare the original. | — | — | — | — | — | — | — |
| Flip vertically (`flip_vertical`) | Mirror top and bottom twice and compare the original. | — | — | — | — | — | — | — |
| Rotate left (`rotate_left`) | Rotate an asymmetric shape left and verify orientation. | — | — | — | — | — | — | — |
| Rotate right (`rotate_right`) | Rotate it right and verify orientation. | — | — | — | — | — | — | — |
| Shift pixels right with wrap (`shift`) | Shift the last column across the wrapped edge. | — | — | — | — | — | — | — |
| Clear pixels (`clear`) | Clear a selection and compare with clearing the whole area. | — | — | — | — | — | — | — |
| Zoom out (`minus`) | Zoom out and paint at a known coordinate. | — | — | — | — | — | — | — |
| Fit canvas (`fit`) | Fit the canvas and reach the corner pixel. | — | — | — | — | — | — | — |
| Zoom in (`plus`) | Zoom in and paint at the pointer. | — | — | — | — | — | — | — |
| Pixel grid (`grid`) | Toggle the pixel grid and paint along a grid edge. | — | — | — | — | — | — | — |
| Tile boundaries (`edges`) | Toggle tile boundaries and paint across a seam. | — | — | — | — | — | — | — |
| Swap colors (`swap`) | Exchange inks and verify the next stroke uses the other index. | — | — | — | — | — | — | — |
| Pixel Copy | Copy a selection and paste into a different region. | — | — | — | — | — | — | — |
| Pixel Paste | Paste at the selection origin and test a destination too small. | — | — | — | — | — | — | — |
| Canvas pan | Pan to a far corner and paint exactly one pixel. | — | — | — | — | — | — | — |
| Horizontal scrollbar | Reach the final column and paint it. | — | — | — | — | — | — | — |
| Vertical scrollbar | Reach the final row and paint it. | — | — | — | — | — | — | — |
| Wheel zoom | Zoom at a known point and verify the pixel under the cursor. | — | — | — | — | — | — | — |
| Cancel gesture | Escape during a drag and confirm no partial edit or history step. | — | — | — | — | — | — | — |

## M117

Change one known index. Distinguish shared color changes, project preview references and temporary view choices.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Preview header | Collapse and reopen this section, then inspect the selected tile during an edit. | — | — | — | — | — | — | — |
| Active colors header | Collapse and reopen this section, then inspect the selected tile during an edit. | — | — | — | — | — | — | — |
| Palette header | Collapse and reopen this section, then inspect the selected tile during an edit. | — | — | — | — | — | — | — |
| Shared project color header | Collapse and reopen this section, then inspect the selected tile during an edit. | — | — | — | — | — | — | — |
| SMS master colors header | Collapse and reopen this section, then inspect the selected tile during an edit. | — | — | — | — | — | — | — |
| Tile information header | Collapse and reopen this section, then inspect the selected tile during an edit. | — | — | — | — | — | — | — |
| Region (`region`) | Switch between a tile and the full region while inspecting an edit. | — | — | — | — | — | — | — |
| Repeat (`repeat`) | Cycle the repeat count and check a seam after painting. | — | — | — | — | — | — | — |
| Compare (`compare`) | Compare palettes on one unchanged pattern before recoloring. | — | — | — | — | — | — | — |
| Primary swatches | Left-click each index and verify the painted value. | — | — | — | — | — | — | — |
| Secondary swatches | Right-click each index and verify the secondary stroke. | — | — | — | — | — | — | — |
| Swap in inspector | Exchange the two inks and verify both mouse buttons. | — | — | — | — | — | — | — |
| Palette 0 | Switch to the first bank and paint an index. | — | — | — | — | — | — | — |
| Palette 1 | Switch to the second bank and test the mirrored fallback. | — | — | — | — | — | — | — |
| Palette 0 selector | Assign a library preview and restore Map colors. Try a missing entry. | — | — | — | — | — | — | — |
| Palette 1 selector | Repeat independently and verify the first reference is unchanged. | — | — | — | — | — | — | — |
| Red levels | Exercise 0–3 and check only the red channel changes. | — | — | — | — | — | — | — |
| Green levels | Exercise 0–3 and check only the green channel changes. | — | — | — | — | — | — | — |
| Blue levels | Exercise 0–3 and check only the blue channel changes. | — | — | — | — | — | — | — |
| SMS master swatches | Compare the displayed values and assigned colors. Exercise read-only mode. | — | — | — | — | — | — | — |
| Inspector scroll | Reach the bottom control, activate it and check clipped targets. | — | — | — | — | — | — | — |
| Optional transform · `flip_horizontal` | Verify hidden by default. Enable in a disposable configuration and compare with the matching toolbar command. | — | — | — | — | — | — | — |
| Optional transform · `flip_vertical` | Verify hidden by default. Enable in a disposable configuration and compare with the matching toolbar command. | — | — | — | — | — | — | — |
| Optional transform · `rotate_left` | Verify hidden by default. Enable in a disposable configuration and compare with the matching toolbar command. | — | — | — | — | — | — | — |
| Optional transform · `rotate_right` | Verify hidden by default. Enable in a disposable configuration and compare with the matching toolbar command. | — | — | — | — | — | — | — |

## M118

Use repeated transformed patterns, an allocated set and a stored sheet. Inspect links, slot counts and references.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| New group (planned) | Name a tile rectangle. Reject a duplicate name and verify blank margins and local coordinates after reopening. | — | — | — | — | — | — | — |
| Groups · Whole set (planned) | Select the entire saved matrix, including blank cells. Check a single-tile set. | — | — | — | — | — | — | — |
| Groups · Named group (planned) | Return to the same regional drawing after growing the sheet above it. | — | — | — | — | — | — | — |
| Groups · Zoom to (planned) | Frame the current group and return to the full canvas without changing assets. | — | — | — | — | — | — | — |
| Groups · Rename (planned) | Rename a group and verify its identity and source cells survive. | — | — | — | — | — | — | — |
| Groups · Remove (planned) | Remove a named rectangle and verify all artwork remains. | — | — | — | — | — | — | — |
| Saved set layout (planned) | Round-trip unpainted cells and shared or transformed pattern references. | — | — | — | — | — | — | — |
| Set · Import artwork (`artwork`) | Invoke import from the Set menu and compare the rail route. | — | — | — | — | — | — | — |
| Set · New sheet (`new_sheet`) | Create a blank sheet and verify storage. | — | — | — | — | — | — | — |
| Set · Resize sheet (`resize_sheet`) | Resize a sheet and inspect retained cells. | — | — | — | — | — | — | — |
| Set · Arrange as sheet (`arrange_sheet`) | Arrange a set into a sheet and verify order. | — | — | — | — | — | — | — |
| Set · New tile set (`new`) | Create an independently named collection. | — | — | — | — | — | — | — |
| Set · Rename tile set (`rename`) | Rename a collection and verify references. | — | — | — | — | — | — | — |
| Set · Duplicate tile set (`duplicate`) | Duplicate a collection and edit the copy. | — | — | — | — | — | — | — |
| Set · Remove tile set (`remove`) | Try removal with dependencies and a removable copy. | — | — | — | — | — | — | — |
| Size · 1 × 1 (`one`) | Retire with the Size menu. Verify the full-set canvas covers this extent. | — | — | — | — | — | — | — |
| Size · 2 × 1 (`wide`) | Retire with the Size menu. Verify the full-set canvas covers this extent. | — | — | — | — | — | — | — |
| Size · 1 × 2 (`tall`) | Retire with the Size menu. Verify the full-set canvas covers this extent. | — | — | — | — | — | — | — |
| Size · 2 × 2 (`square`) | Retire with the Size menu. Verify the full-set canvas covers this extent. | — | — | — | — | — | — | — |
| Size · 4 × 4 (`large`) | Retire with the Size menu. Verify the full-set canvas covers this extent. | — | — | — | — | — | — | — |
| Set name | Enter and confirm a name. Retry an invalid name and Escape. | — | — | — | — | — | — | — |
| Columns slider | Resize the sheet width and check retained cells. | — | — | — | — | — | — | — |
| Rows slider | Resize the height independently. | — | — | — | — | — | — | — |
| Create sheet | Confirm dimensions and verify the new sheet. | — | — | — | — | — | — | — |
| Resize confirmation | Check the result against the preview. | — | — | — | — | — | — | — |
| Sheet dialog Cancel | Return with dimensions and links unchanged. | — | — | — | — | — | — | — |
| Sheet | Open the assembled artwork and paint a known occurrence. | — | — | — | — | — | — | — |
| Patterns | Edit the underlying pattern and inspect linked cells. | — | — | — | — | — | — | — |
| Detach | Isolate the active cell, paint and check other copies and placements. | — | — | — | — | — | — | — |
| Edit in place | Paint twice without adding patterns. Check transformed copies, then grow the sheet with Pencil. | — | — | — | — | — | — | — |
| Update shared | Confirm the edit and test a conflicting stroke. | — | — | — | — | — | — | — |
| Shared edit Cancel | Decline the update and inspect every linked cell. | — | — | — | — | — | — | — |
| Remove confirmation | Accept deletion and check allocation and references. | — | — | — | — | — | — | — |
| Remove Cancel | Decline deletion and keep the selection usable. | — | — | — | — | — | — | — |

## M119

Use an image with transparency, repeated tiles and partial edges. Commit draft controls through Apply and inspect the reopened sheet.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Import rail | Choose an image and enter the review. | — | — | — | — | — | — | — |
| Up | Navigate to the parent folder and import a file. | — | — | — | — | — | — | — |
| Folder row | Open a folder and select an image. | — | — | — | — | — | — | — |
| File row | Choose a valid image and try an invalid source. | — | — | — | — | — | — | — |
| Picker Cancel | Cancel choosing a file and inspect the prior draft. | — | — | — | — | — | — | — |
| Choose image | Confirm draft replacement and inspect the new preview. | — | — | — | — | — | — | — |
| Replace Cancel | Keep the previous draft and corrections. | — | — | — | — | — | — | — |
| Import info header | Inspect dimensions and budget before applying. | — | — | — | — | — | — | — |
| Tile set header | Expand settings and change dimensions. | — | — | — | — | — | — | — |
| Palette header | Expand colors and assign a backdrop. | — | — | — | — | — | — | — |
| Destination header | Expand destination and choose placement. | — | — | — | — | — | — | — |
| Tile Set name | Rename the result and try a rejected name. | — | — | — | — | — | — | — |
| Columns field | Enter a width and check the calculated sheet. | — | — | — | — | — | — | — |
| Rows field | Enter a height and check the calculated sheet. | — | — | — | — | — | — | — |
| Columns slider | Match a typed width by dragging. | — | — | — | — | — | — | — |
| Rows slider | Match a typed height by dragging. | — | — | — | — | — | — | — |
| Original size | Preserve source dimensions and check partial tiles. | — | — | — | — | — | — | — |
| Keep aspect ratio | Change one dimension with the lock on and off. | — | — | — | — | — | — | — |
| Reuse flips and rotations | Compare unique pattern counts and output orientation. | — | — | — | — | — | — | — |
| Exact pixel grid | Compare sampling on a source with clear pixel blocks. | — | — | — | — | — | — | — |
| Palette 0 | Convert with the first bank and verify stored indices. | — | — | — | — | — | — | — |
| Palette 1 | Repeat with distinct colors in the second bank. | — | — | — | — | — | — | — |
| Ink swatches | Exercise indices 00–15 and check the assigned backdrop stays unchanged. | — | — | — | — | — | — | — |
| Set backdrop | Repeat the M114 case after changing palette and crop. Check draft Undo and Redo. Follow the [selection workflow][backdrop-feedback]. | — | — | — | — | — | — | — |
| Pixel selection | Drag a rectangle backwards across a tile boundary. Verify the interior and edges. Release to retain the selection. Cancel without editing. | — | — | — | — | — | — | — |
| Whole tile selection | Drag a 2 × 2 rectangle and shrink it to one row. Verify only the two remaining tiles are selected. | — | — | — | — | — | — | — |
| Fill selection with backdrop | Apply once in each selection mode. Undo and redo as one draft edit. Check unselected cells sharing a pattern. | — | — | — | — | — | — | — |
| Original | Inspect the cropped source and try to edit the read-only view. | — | — | — | — | — | — | — |
| Indexed | Return to the same canvas and verify corrections survive switching. | — | — | — | — | — | — | — |
| Pencil | Correct one indexed pixel, then apply. | — | — | — | — | — | — | — |
| Pick | Sample a converted index and reuse it. | — | — | — | — | — | — | — |
| Erase | Erase a correction and compare the underlying pixel. | — | — | — | — | — | — | — |
| Undo draft edit | Reverse a fill without touching project history. Verify the empty state and Ctrl+Z. | — | — | — | — | — | — | — |
| Redo draft edit | Restore the fill with Ctrl+Y, then undo and branch to invalidate Redo. | — | — | — | — | — | — | — |
| Reset edits | Remove corrections and check availability when none remain. | — | — | — | — | — | — | — |
| Crop | Enter crop mode and inspect focus and visible controls. | — | — | — | — | — | — | — |
| Crop selection | Draw a new region and verify bounds. | — | — | — | — | — | — | — |
| Crop handles | Move and resize each edge and corner. Compare keyboard adjustments. | — | — | — | — | — | — | — |
| Full image | Restore full crop bounds before applying. | — | — | — | — | — | — | — |
| Crop Cancel | Leave crop mode without changing the accepted region. | — | — | — | — | — | — | — |
| Use crop | Commit a crop to the draft and check prior corrections. | — | — | — | — | — | — | — |
| Uncrop | Restore the source extent and check availability. | — | — | — | — | — | — | — |
| Show transparency and padding | Compare transparent, padded, partially covered and opaque pixels. Toggle around a correction. Check [both sizes](../reviews/tiles/114-set-backdrop/review.md#scenarios). | Partial | — | — | — | — | — | — |
| Grid | Toggle lines and edit an edge pixel. | — | — | — | — | — | — | — |
| Zoom out | Compare visible bounds and edit a known pixel. | — | — | — | — | — | — | — |
| Fit | Fit the preview and reach its far corner. | — | — | — | — | — | — | — |
| Zoom in | Magnify an edge and correct a pixel. | — | — | — | — | — | — | — |
| Preview pan and wheel | Exercise each gesture and verify coordinates after zoom. | — | — | — | — | — | — | — |
| Inspector scrollbar | Reach the bottom destination controls at compact width. | — | — | — | — | — | — | — |
| Set only | Import without changing any map cells. | — | — | — | — | — | — | — |
| Base | Place on the base layer without changing scenery. | — | — | — | — | — | — | — |
| Scenery | Place on scenery without changing base. | — | — | — | — | — | — | — |
| Column | Set a destination column and test the right boundary. | — | — | — | — | — | — | — |
| Row | Set a destination row and test the lower boundary. | — | — | — | — | — | — | — |
| Scene 1× | Choose the destination by clicking and compare numeric coordinates. | — | — | — | — | — | — | — |
| Preview | Refresh a stale draft and compare updated data. | — | — | — | — | — | — | — |
| Cancel | Leave a corrected draft and verify no project edit. | — | — | — | — | — | — | — |
| Apply | Commit a verified draft and reject changed inputs before mutation. | — | — | — | — | — | — | — |

## M120

Use a disconnected sheet selection with a reused pattern. Compare both room layers and allocation counts.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Map · Source tile set (planned) | Switch sources. List Whole set and named groups only. | — | — | — | — | — | — | — |
| Map · Whole set (planned) | Place a single tile, then a complete room. Compare every destination cell. | — | — | — | — | — | — | — |
| Map · Named group (planned) | Preview a chest, stamp it once and verify regrouping preserves the arrangement. | — | — | — | — | — | — | — |
| Map · Skip blanks (planned) | Preserve room cells under fully blank tiles and replace partially painted tiles. | — | — | — | — | — | — | — |
| Map · Replace all (planned) | Include blank tiles while preserving other layers and cells outside the rectangle. | — | — | — | — | — | — | — |
| To Map | Send the sheet selection to the intended room. | — | — | — | — | — | — | — |
| Base | Choose the base layer and inspect holes in the selection. | — | — | — | — | — | — | — |
| Scenery | Choose scenery and verify the base is untouched. | — | — | — | — | — | — | — |
| Placement canvas | Pick a valid cell and try an out-of-bounds destination. | — | — | — | — | — | — | — |
| Placement pan | Pan and select a corner cell accurately. | — | — | — | — | — | — | — |
| Placement zoom | Zoom and verify the selected origin. | — | — | — | — | — | — | — |
| Placement scrollbars | Reach both extremes on each axis. | — | — | — | — | — | — | — |
| Cancel | Return to Tiles without allocating or placing patterns. | — | — | — | — | — | — | — |
| Apply | Commit once, exceed capacity and retry a smaller selection. | — | — | — | — | — | — | — |

## M121

Fix a seed and distinguish preview-only choices from insertion. Compare candidate pixels, counts and project revisions.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Preview room (`room`) | Preview a candidate in the room and add it. | — | — | — | — | — | — | — |
| Individual tile (`single`) | Inspect a single tile and then insert it. | — | — | — | — | — | — | — |
| Seamless texture (`repeat`) | Check a repeated texture for seams before insertion. | — | — | — | — | — | — | — |
| Generated collection (`collection`) | Compare the collection with the added tiles. | — | — | — | — | — | — | — |
| Zoom out (`minus`) | Zoom out and select a known candidate. | — | — | — | — | — | — | — |
| Fit preview (`fit`) | Fit the generated preview before adding a candidate. | — | — | — | — | — | — | — |
| Zoom in (`plus`) | Zoom in and inspect a candidate before insertion. | — | — | — | — | — | — | — |
| Tile grid (`grid`) | Show tile boundaries and compare the added tiles. | — | — | — | — | — | — | — |
| Generator rail | Enter with pending edits and insert a variation. | — | — | — | — | — | — | — |
| Tile role | Exercise each role and check the applicable options. | — | — | — | — | — | — | — |
| Terrain material | Choose each material and inspect the generated pattern. | — | — | — | — | — | — | — |
| Asset type | Choose each type available for the selected role. | — | — | — | — | — | — | — |
| Room material | Change the material while retaining the role. | — | — | — | — | — | — | — |
| Seed field | Repeat a seed and try invalid input. | — | — | — | — | — | — | — |
| Random | Generate a new seed and test the locked state. | — | — | — | — | — | — | — |
| Lock | Keep the seed while varying the other settings. | — | — | — | — | — | — | — |
| Candidate card | Select a candidate and verify its preview. | — | — | — | — | — | — | — |
| Candidate multiselect | Toggle individual candidates and add only those chosen. | — | — | — | — | — | — | — |
| Candidate dock grip | Resize the browser and select the final candidate. | — | — | — | — | — | — | — |
| 2 candidates | Check the batch size and insert the final candidate. | — | — | — | — | — | — | — |
| 4 candidates | Check the batch size and insert the final candidate. | — | — | — | — | — | — | — |
| 8 candidates | Check the batch size and insert the final candidate. | — | — | — | — | — | — | — |
| New batch (`batch`) | Compare locked and unlocked batches before insertion. | — | — | — | — | — | — | — |
| Open in Editor (`open`) | Continue editing the selected variation. | — | — | — | — | — | — | — |
| Add selected (`selected`) | Insert only the chosen candidates. | — | — | — | — | — | — | — |
| Add all (`all`) | Add the full batch and try exceeding capacity. | — | — | — | — | — | — | — |

## M122

Use an isolated library and two project copies. Inspect project and library files independently.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Reverse name order (`sort`) | Reverse sorting and import the intended set by identity. | — | — | — | — | — | — | — |
| Toggle grid or list (`list`) | Switch grid and list while retaining the chosen set. | — | — | — | — | — | — | — |
| Smaller cards (`minus`) | Shrink cards and choose a known set. | — | — | — | — | — | — | — |
| Larger cards (`plus`) | Enlarge cards and reach the final set. | — | — | — | — | — | — | — |
| Library rail | Open the library and return with a copied set. | — | — | — | — | — | — | — |
| Browse | Find an existing shared set for import. | — | — | — | — | — | — | — |
| Publish | Choose a local set and inspect publication readiness. | — | — | — | — | — | — | — |
| Search tile sets | Try matching, empty and missing results. | — | — | — | — | — | — | — |
| Gallery card | Select by identity and compare the preview to the imported set. | — | — | — | — | — | — | — |
| Gallery scroll | Reach the last set and import it. | — | — | — | — | — | — | — |
| Set contents thumbnail | Inspect individual tiles before copying. | — | — | — | — | — | — | — |
| Set contents zoom | Change thumbnail size and select a known pattern. | — | — | — | — | — | — | — |
| Library dock grip | Resize the dock and inspect the selected set. | — | — | — | — | — | — | — |
| Set name | Choose a destination name and try a conflict. | — | — | — | — | — | — | — |
| Import set and open in Editor | Copy a set and compare both preview palettes and project colors. | — | — | — | — | — | — | — |
| Review publication | Inspect the proposed copy and back out. Try a stored-only set. | — | — | — | — | — | — | — |
| Confirm publication | Publish an independent copy, then discard a later project edit. | — | — | — | — | — | — | — |

## M123

Replay these controls across editor boundaries. Link the contributing rows and identify the exact transaction under review.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Previous pose (planned) | Step back with a fixed foot position and check the first-to-last wrap. | — | — | — | — | — | — | — |
| Next pose (planned) | Step through four player groups. Check alignment and identify their corresponding sprite references. | — | — | — | — | — | — | — |
| Build pattern usage (planned) | Verify unused and duplicate removal, rendered transforms and unchanged saved layout. | — | — | — | — | — | — | — |
| Apply imported sheet | Import, correct one occurrence and verify the reopened sheet. | — | — | — | — | — | — | — |
| Apply placement | Place the selection, inspect Map and restore through the owning history. | — | — | — | — | — | — | — |
| Confirm publication | Publish edited generated artwork and compare the isolated library. | — | — | — | — | — | — | — |
| Import into project B | Copy the published set and verify project A stays unchanged. | — | — | — | — | — | — | — |
| Save and project switch | Repeat both journeys across a saved position and a discarded follow-up change. | — | — | — | — | — | — | — |
