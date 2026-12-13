# Milestone 43 — Migrate Tiles and Sound and open the Component Gallery

[v1.8.0 roadmap and exit criteria](../roadmaps/v1.8.0.md#43-migrate-tiles-and-sound-and-open-the-component-gallery) · [Composable editor views](../frontend-decisions/33-composable-editors.md)

Migrate the shared Tiles view first so the workspace and direct-entry command use the same controls. Then migrate the Sound view and open a project-free gallery built from production controls. Keep SMS asset colors and rendering in the editor layer.

## Tiles migration

The Tiles view uses the Map theme and shared rectangle, label, and centered button drawing. The centered button supports default, hover, selected, and disabled states. The main editor, terrain generator, and library use the same theme. Editor input and project data still belong to the view.

## Verification

Compare a resized embedded Tiles view and direct-entry exports against the previous build. Sound preview, the remaining editor layout migration, and dirty-close coverage are pending.

- The full ROM-free suite, vet, and both executable builds passed.
- On Ubuntu 26.04.1 x86-64 in isolated Xvfb with `EGL_PLATFORM=x11`, embedded Tiles painted and saved the intended pixels at 1160 × 820 and 780 × 620. The direct-entry editor exported byte-identical `tiles.bin` and `palette.bin` files before and after the change. Projects and exports stayed in temporary directories. Xvfb reported that DRI3 acceleration was unavailable. The check did not exercise reopen or unsaved-close behavior.

## Full-window Tile Editor redesign

The workspace hosts Tiles at native scale across the entire content area. The standalone editor uses the same responsive layout and supports resizing. Editor, Generator, and Library share a left mode rail, flexible canvas, right inspector, and bottom asset strip. Editor mode grows the pixel grid using integer scaling. The Generator uses a horizontal candidate browser and keeps the room preview in the central canvas. The legacy Tile Library and generation actions continue to work in their new regions.

## Local Tile Set foundation

Map and Tiles share an icon-above-label tool button. Repository guidance requires icons in workspace left tool rails.

Flat projects acquire a Default Tile Set when the editor opens them. Saving writes an optional catalog alongside the existing pattern order and SMS palette. The catalog gives each slot a stable tile identifier and set membership. Pattern and identity move together when a tile is reordered. Existing Map and sprite references still use pattern slots and follow the existing reorder handlers. Reading and writing the catalog leaves the encoded pattern and palette formats intact.

The Tiles inspector can create a named set with a blank tile and rename the selected tile’s set. The editor rejects duplicate names. New individual tiles and added candidates join the selected tile’s set. Tiles and Map share a selector for browsing all tiles or one named set. Changing the filter preserves existing artwork and Map cells. The inspector can duplicate the selected tile’s set. The copy appends independent patterns and receives fresh tile and set IDs.

- The full ROM-free suite, focused layout and preview tests, vet, and both executable builds passed after the full-window redesign. The layout tests covered minimum and larger window sizes, integer pixel scaling, and scrolling a clipped room preview to its far edge.
- In isolated Xvfb with `EGL_PLATFORM=x11`, the integrated editor painted and saved the intended pixels at 1160 × 820 and 780 × 620. The probe also selected a different Generator candidate and opened Library at both sizes. The standalone window resized to 780 × 540 and exported tile and palette bytes identical to the earlier baseline. The saved workspace built a cartridge headlessly. Temporary projects, exports, and the cartridge stayed outside the repository.

- The catalog round-trip test verified idempotent flat migration, byte-identical encoded graphics and palette after migration, rename and reorder identity preservation, and duplicate-name and duplicate-ID rejection. The full ROM-free suite, vet, and both executable builds passed.
- A 780 × 620 Xvfb workspace check with `EGL_PLATFORM=x11` verified that the Tiles rail switches Editor, Generator, and Library. The inspector created and renamed a set, and saving preserved its first tile's identity and all original patterns. The saved project compiled headlessly. Xvfb reported no DRI3 hardware acceleration.
- On `MARCIO-DIAS`, a 1160 × 820 workspace in isolated Xvfb with `EGL_PLATFORM=x11` showed the named set in Tiles and Map. Painting from the filtered Map picker updated the canvas and saved the named set’s pattern slot. Switching back to All tiles preserved the cell. The command-line build compiled the saved project into a cartridge. Xvfb reported no DRI3 hardware acceleration.

- Tile Set duplication passed the full Go test suite and vet, and the desktop wrapper built both executables. On `MARCIO-DIAS`, a 1160 × 820 workspace in isolated Xvfb with `EGL_PLATFORM=x11` duplicated a set whose two tiles occupied nonadjacent slots. The saved copy had fresh IDs and preserved tile order, Map cells, and sprite references. The command-line build compiled the saved workspace into a cartridge. Xvfb reported no DRI3 hardware acceleration.

## Reference-safe tile and set removal

Tiles can remove unused tiles and sets. The editor checks live Map base and scenery cells, sprite parts, and the room preview, then updates surviving references when slots move. The standalone editor blocks removal that would require editing an external preview file. The confirmation reminds users to review numeric references in Go source and external assets.

The full Go suite, vet, and both executable builds passed. Focused tests covered atomic rejection for Map base, scenery, sprites, and room preview references, compaction of surviving references, and retirement of removed identities after reopen. On `MARCIO-DIAS` in Xvfb with `EGL_PLATFORM=x11`, the workspace identified the Gold coin sprite when blocking removal, honored Escape, and removed an unused set and an unused tile. The saved project retained the original Map and sprite references and built into a cartridge. Xvfb reported no DRI3 hardware acceleration.

## Stable Map references

Map base and scenery cells are saved by tile ID. Older workspaces can be opened and built directly from their existing numeric slots. Save converts those cells to stable IDs, and the workspace and builder resolve identities through the same catalog. Invalid IDs report the affected Map or scenery cell. Sprite parts and standalone preview layouts continue to use numeric slots.

The full Go suite, vet, and both executable builds passed. On `MARCIO-DIAS`, the 1160 × 820 workspace ran in Xvfb with `EGL_PLATFORM=x11`. Saving Pickup Room converted every base and scenery reference, reopening produced identical visible Map pixels, and the second save produced identical JSON. Headless builds before and after migration produced byte-identical ROMs with SHA-256 `4db02cd2181550a59e48ae5a8f84d38d85ab408d0c26049d19c903247e4b1845` from the worktree based on `2b44fa6`. Xvfb reported no DRI3 hardware acceleration.

## Tile Set library

Library mode provides name search, a scrollable Tile Set preview, import with a local name, and publication with a unique library name. Imported patterns receive fresh local identities and retain the source library ID. Import requires exact palette compatibility and preserves the destination hardware palette. Publishing saves a snapshot in the shared library and preserves the local project. The bundled visual catalog contains one published set for each Go example. In Generator, add a candidate to the local project before publishing its set from Library.

The full Go suite, vet, and both executable builds passed. Unit tests covered exact color remapping, rejection of incompatible palettes and duplicate names, and independent named publications. On `MARCIO-DIAS` in Xvfb with `EGL_PLATFORM=x11`, a 1160 × 820 workspace published a two-tile set to a shared directory. A second workspace found it by name, imported it with fresh local IDs, and saved a Map cell painted with the imported tile. The source project and library snapshot remained unchanged. The destination built into a ROM. Xvfb reported no DRI3 hardware acceleration.

The bundled catalog now contains nine example Tile Sets. The maintained-workspace tests build all examples and compare their published patterns and palettes with the source manifests. In Xvfb on `MARCIO-DIAS` with `EGL_PLATFORM=x11`, Tiles found and imported the Mode 4 starter from the default catalog, and the saved workspace built into a ROM. The installer copied all nine sets and the sound catalog. The full Go suite, vet, and both executable builds passed.

## Shared button sizing

Map’s tool rail supplies the button sizing reference. Button labels use 11 logical pixels and buttons with icons use an 18-pixel icon box and a 1.5-pixel stroke. The shared sizing applies to the workspace shell and editor buttons, including the standalone Tiles and Sound views. The embedded Sound view compensates for canvas scaling so its labels retain the same displayed size when the window shrinks. Asset graphics and text fields keep their own layout.

The full ROM-free suite passed after centralizing button sizing, and focused frontend tests, vet, and both executable builds passed after wrapping the Sprites hint. In isolated Xvfb with `EGL_PLATFORM=x11`, all six tabs rendered at 1160 × 820 and 780 × 620. The check exercised Map zoom and saved an added Sound step at the minimum size. A screenshot confirmed the Sprites hint clears the Animations button at that width.

## Shared side panels

Tiles defines the shared side-panel geometry. Tool rails are 88 logical pixels wide with 52-pixel icon buttons. Inspectors follow the same responsive 294–380-pixel width in Tiles, Map, Sprites, and Entities. Workspace margins, panel gaps, and inspector padding are 12 pixels. Inspector action rows use 30-pixel buttons with 6-pixel spacing. Sprites, Entities, and Sound use the shared 174-pixel width for their left asset or step lists. Sound retains its channel editor as the main content area. Side-panel action buttons use the shared Tiles colors and typography, including the normal and selected fills.

The full ROM-free suite, vet, and both executable builds passed. Isolated Xvfb checks with `EGL_PLATFORM=x11` exercised Map tools and zoom plus the Sprites inspector Grid action at 1160 × 820 and 780 × 620. The Sound step list added and saved a step at the smaller size. Screenshots confirmed that the side panels and their controls fit at the minimum supported size.

## Shared secondary toolbar

Tiles, Map, Sprites, Entities, and Sound use the same 54-pixel editor bar below main navigation, with 12-pixel side padding and 32-pixel actions. In the integrated workspace, Sound draws its toolbar at native size above the fitted editor body. Tiles and Map share the zoom slider and Grid toggle; Tiles uses integer scaling and defaults to a fit of the available canvas. Map places history actions at the right edge and keeps grid visibility as viewport state.

The full ROM-free suite passed for the toolbar and grid changes. Focused frontend tests, vet, and both executable builds passed after fitting the animation timeline to its available height. Isolated Xvfb checks with `EGL_PLATFORM=x11` exercised the Tiles and Map zoom sliders and Grid toggles, the Animations switch, and the Sound Generator toolbar at 1160 × 820 and 780 × 620. The check also saved a Sound step at the smaller size. Automated tests verified that toggling the Map grid does not mark the project dirty.

Tiles, Map, and Sprites now use a shared grid icon above the Grid label. Isolated Xvfb checks with `EGL_PLATFORM=x11` toggled all three at 1160 × 820 and 780 × 620. Captures showed the icon and label in both states. Focused frontend and command tests, vet, and both executable builds passed.

## Toolbar metrics and orientation

The shared UI package defines button icon size, margin, and label padding. Horizontal toolbars fill the available width and use a fixed height. Vertical rails fill the available height and use a fixed width. Their orientation determines the cross-axis centering of buttons. Application navigation, secondary editor bars, and tool rails use the same placement logic.

Orientation tests covered both cross-axis centering rules, rail spacing, and editor-toolbar padding. The full ROM-free suite, vet, and both executable builds passed. On isolated Xvfb with `EGL_PLATFORM=x11`, Grid controls worked at 1160 × 820 and 780 × 620 in Tiles, Map, and Sprites. Active button captures matched the preceding build pixel for pixel.

## Fixed toolbar button footprint

The application toolbar, secondary editor bars, and vertical tool rails now all use the same 59 × 36 logical-pixel action rectangle and 4-pixel gap. The main toolbar shifts the build group within the available space so all actions fit at the minimum width. Map transform buttons, Tiles browser actions, and the Sprites Grid action use the same dimensions. Sliders, fields, and asset lists retain their control-specific geometry.

The full ROM-free suite, vet, and both executable builds passed. The layout test checks exact button sizes across the application toolbar, Map rail and transform actions, and the Sprites toolbar. Isolated Xvfb verification with `EGL_PLATFORM=x11` exercised navigation, Grid, Map tools, Animations, and Sound generation at 1160 × 820 and 780 × 620. Save and Build also produced a cartridge at the smaller size.

A Map paint regression was reproduced in isolated Xvfb with `EGL_PLATFORM=x11`. The second cell of a held-button stroke was saved while its displayed pixels stayed stale. The fix invalidates the preview on every changed cell and keeps one undo entry per stroke. The desktop retest showed both painted cells before release and restored both with one Undo. The full ROM-free suite, vet, and both executable builds passed.

## Component Gallery

`smsengine gallery` opens without a workspace. It uses the production button states, toolbar, zoom slider, Grid control, dropdown, checkbox, and scrollbar. Its text-entry and confirmation examples exercise focus and input capture. They keep their interaction state inside the gallery until shared focus and modal handling lands in milestone 45. The command was retired during v1.10.0. [Current control checks](../../CONTRIBUTING.md#verify-shared-controls)

On `MARCIO-DIAS` in Xvfb with `EGL_PLATFORM=x11`, the gallery resized to 1100 × 760 and 780 × 540. At the minimum size it accepted zoom, Grid, checkbox, dropdown, and scrollbar input. Keyboard focus accepted text, Escape canceled reset and preserved it, and Enter confirmed reset. Xvfb reported no DRI3 hardware acceleration.

## Sound sliders and workspace sizing

Sound uses the shared slider track and thumb for Frames and Period. Frames retains its logarithmic range, Period uses the shared discrete mapping, and Attenuation retains its sixteen-step display. On `MARCIO-DIAS` in Xvfb with `EGL_PLATFORM=x11`, standalone and workspace Sound both saved a one-frame step at period 1023 after moving the sliders to their endpoints. This pass checked numeric input and save. Audio preview, export comparison, and dirty-close verification remain open.

The workspace minimum width follows the combined navigation and action toolbar width. With the current buttons it is 848 logical pixels. At minimum height Map reduces the brush preview before the two rows of controls would run past the inspector. Layout checks cover the toolbar spacing, Map controls, and viewport scroll limits.

## Shared SMS previews

Tiles, Map, and sprite previews share Mode 4 color conversion and pattern drawing in `internal/frontend/tilepreview`. Tiles and Map also share the integer-scaled grid drawing. Map keeps its native-size raster cache and sprite previews retain transparent index zero.

On `MARCIO-DIAS` in Xvfb with `EGL_PLATFORM=x11`, the 1160 × 820 Pickup Room workspace produced pixel-identical Tiles, Map, and Sprites content crops before and after this change. The Tiles and Map grid toggles responded in both builds. Xvfb reported no DRI3 hardware acceleration. The full Go suite and vet passed.

## Sound theme and attenuation

Sound uses the shared workspace theme across step editing, Generator, and Library. Its attenuation dial uses the shared segmented slider for drawing and pointer input. The PSG level range remains 0 through 15.

On `MARCIO-DIAS` in Xvfb with `EGL_PLATFORM=x11`, standalone and workspace Sound saved levels 0, 15, and 7 through the segment control. The standalone PSG export matched the pre-change export byte for byte for the same edit. The full Go suite and vet passed. This pass did not exercise playback, reopen, or dirty-close.

## Completion verification

The current Sound editor uses the same label, round-knob slider, and editable numeric field layout for Frames, Period, and Attenuation. The standalone and workspace desktop checks saved all three maximum values and then accepted precise typed values.

On `MARCIO-DIAS`, the standalone Tiles and Sound commands and both editors in the integrated workspace ran in Xvfb with `EGL_PLATFORM=x11`. Each editor saved a project, reopened after confirmation, and restored the saved values. An unsaved edit triggered a confirmation on the first close request and exited on the second without changing the saved file. Sound preview produced nonzero PCM in each launch mode through an isolated ALSA output. The check did not use speakers or hardware acceleration.

The earlier standalone export comparisons covered tiles, palettes, and PSG. During this completion pass, the Pickup Room workspace built with both the earlier and current executable. `tiles.bin`, `palette.bin`, `pickup.psg`, and the cartridge matched byte for byte. The cartridge SHA-256 was `4db02cd2181550a59e48ae5a8f84d38d85ab408d0c26049d19c903247e4b1845` from the worktree based on `036d7a6`. The full Go test suite, vet, and both executable builds passed.
