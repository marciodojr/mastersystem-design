# 113. Compare Original and Indexed

[Roadmap](../roadmaps/v1.18.0.md#113-try-the-workflow-on-artwork-comparison) · [Artwork study](../concepts/22-artwork-import-filters.md) · [Tiles guide](../guides/smstile.md#import-artwork)

## One canvas at both sizes

Following the [planning workflow](111-frontend-planning.md), the maintainer chose one canvas at both widths after reviewing a temporary desktop prototype. **Original** and **Indexed** switch the same crop in place. Compare the star beside the bridge. It stays at the same position as the colors and resolution change. Two equal panes would fit this example at only 1× zoom at minimum width.

| Original, read only | Indexed, editable |
|---|---|
| ![Original at 848 × 620](../images/frontend/comparison/original-848.png) | ![Indexed at 848 × 620](../images/frontend/comparison/indexed-848.png) |
| ![Original at 1160 × 820](../images/frontend/comparison/original-1160.png) | ![Indexed at 1160 × 820](../images/frontend/comparison/indexed-1160.png) |

These captures show the running editor. To reproduce them, create a disposable project and import the [dungeon concept](../games/grimoires/art/environments/dungeon/concept.webp). Keep the default palette and linked dimensions. Set Columns to 24, press Enter and hide Grid. The 724 × 544 source becomes 24 × 18 tiles. The indexed preview fits at 2× in the narrow window and 3× in the default window. The status log records the dimensions at opening, before resizing.

## Operation and state

- The [Tiles control definitions](../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) supply the labels. The [layout](../../internal/smsengine/gui/editor/import_layout.go) reserves room in the shared canvas header, leaving the rail, toolbar, viewport, inspector and footer in place. [Clicks](../../internal/smsengine/gui/editor/import_input.go) and [keyboard navigation](../../internal/smsengine/gui/editor/import_focus.go) share the same availability rules.
- The [converter](../../internal/romkit/artwork/convert.go) retains the original and the SMS-rounded source from one decode for the [display-free review](../../internal/smsengine/gui/editor/project/import.go). Ordinary conversion can still round in place. Crop and Import info retain the SMS preview. The [renderer](../../internal/smsengine/gui/editor/import_draw.go) caches only the visible region of Original on the GPU and reuses the indexed grid.
- The [Import session](../../internal/smsengine/gui/editor/import.go) owns the selected view, pan and zoom. Switching does not read a file, run conversion, change a recipe or create an edit. Original disables pixel tools. Apply revalidates and commits the indexed result in either view. The pilot leaves project formats, palette choice and conversion algorithms unchanged.

## Verification and lessons

The first running layout matched the agreed placement at both sizes. The indexed viewport matched the prototype pixel for pixel. The production view adds standard focus borders and uses a clipped source renderer. The first pass blurred enlarged pixel art. Using nearest-neighbor enlargement made pixel edges sharp, while reducing large previews still uses bilinear display scaling. This required no layout rewrite. No asset rule was duplicated in the view.

- [Conversion tests](../../internal/romkit/artwork/convert_test.go) cover partial alpha, RGB rounding boundaries and identical results with and without retaining the source.
- [Interaction tests](../../internal/smsengine/gui/editor/import_tools_test.go) exercise clicks, Tab, Shift+Tab, Enter and Space, pan and zoom in both views, a nonzero crop origin, original-size padding, sharp pixel boundaries and switching after the file is removed. The reviewed pixels, corrections and history survive a round trip. [Workspace tests](../../internal/smsengine/gui/editor/import_test.go) cover replacing a draft and applying from Original with one combined undo, redo, save and reopen.
- Repeated the [orientation comparison](110-editor-operations.md#verification) after switching views and applying from Original. The saved project, inspected layout and PNG matched the CLI and the pre-pilot output byte for byte. The final enlargement fix also passed the CLI comparison.
- The [visual check](112-frontend-checks.md) now compares [Original](../images/frontend/original-848.png) and [Indexed](../images/frontend/import-848.png) at both sizes and checks focus after switching. Updated the Import, disabled, confirmation and guide images because the canvas header now contains two view buttons. Kept the other editor and Crop references intact. The unchanged Tiles captures passed. The other editor packages passed their tests. Linux Xvfb and a substitute picker provided the desktop evidence.
