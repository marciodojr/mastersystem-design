# 109. Illustrated workspace catalog

[Roadmap](../roadmaps/v1.18.0.md#109-illustrate-reusable-workspace-layouts-and-controls) · [Workspace references](../frontend-catalog.md#workspace-references)

The catalog links each screen to its layout, controls, handlers and checks. Use the annotated [review](108-editor-references.md#visual-review) for the rationale. The captures show the production workspace on Linux under Xvfb.

## Reproduce the captures

1. Follow the [Pickup Room setup](108-editor-references.md#capture-and-verification). Use a fresh copy with no saved preferences. Leave the pointer off the controls for ordinary captures. The width in each filename identifies 1160 × 820 or 848 × 620.
2. At each size open Tiles, Palettes, Map and Sound in turn. Keep defaults. For [overflow](../images/frontend/tools-848.png), return to Tiles at minimum size, click the ellipsis, then dismiss it with Escape.
3. Select Import and open the generated `orientations.png`. Keep the initial 32 × 24 target, the name field focused and Import info collapsed. Capture at minimum size, then resize to the default. Click **Original** for the additional [source view](../images/frontend/original-1160.png) at each size, then return to Indexed. Scroll the inspector to check the pinned footer. The separate [4 × 3 example](../images/tiles-import.png) uses the orientation project with Exact pixel grid, Base at (14, 10), Import info open and Tile set collapsed.
4. At minimum size, focus the end of the name and append an uppercase X. The [unavailable preview](../images/frontend/disabled-848.png) leaves the text field focused and Apply disabled. Click Import again for the [confirmation](../images/frontend/confirm-848.png). Press Escape. The name, unrefreshed preview and disabled Apply must survive.

## Verification

Using the same disposable project as milestone 108, opened the overflow menu and saw Pixel grid, Tile boundaries and Swap colors. After cancelling replacement, the only changing pixels were the 2 × 17 text caret. Checked the captures against [toolbar overflow](../../internal/frontend/ui/toolbar_test.go) and [draft replacement](../../internal/smsengine/gui/editor/import_test.go) tests. The isolated picker supplied the image path. No system file chooser or hardware display was tested.
