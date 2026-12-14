# Milestone 50 — Migrate the Map Editor

[v1.9.0 roadmap and exit criteria](../roadmaps/v1.9.0.md#50-migrate-the-map-editor) · [Component catalog](../frontend-catalog.md)

## Map Editor redesign

The [workspace](../../internal/smsengine/gui/editor/maps/ui/workspaces/map.yaml) composes a mode rail, a flexible [shared canvas](../../internal/frontend/ui/canvas.yaml) and a resizable [right inspector](../../internal/smsengine/gui/editor/maps/ui/panels/map-inspector.yaml). The [toolbar](../../internal/smsengine/gui/editor/maps/ui/toolbars/map.yaml) groups Undo, Redo and Grid. Map rendering, placement, history and project changes stay in Go.

### Visual mode and tile selection

- **Brush** previews the active pattern and exposes placement transforms, palette and priority.
  The tile picker below the transforms shares the Brush section and its collapse control. Filter by set or search by decimal or hexadecimal ID. Grid and IDs affect the picker independently of the canvas. Ctrl+wheel (Command+wheel on macOS) zooms the surface under the pointer from 1× to 8×.
- **Painting** selects the base or scenery layer.
- **Visibility** groups overlay checkboxes and priority filters. Its heading font and bottom margin belong to the checkbox group. Each label shares its checkbox's hit region. Display changes leave authored cells untouched.

The Brush heading stays fixed. The line under it shows the decimal and hexadecimal tile ID or a transform hint. On MARCIO-DIAS, Xvfb and xdotool selected tile 3 and enabled IDs at 1160 × 820 and 848 × 620. Collapsing Brush hid the picker and moved Painting and Visibility up. Reopening reproduced the original 358 × 404 inspector crop pixel for pixel at each size. The smaller test used an initial-size Go overlay.

Environment, Entities and Selection replace the editing controls while keeping Visibility available. The canvas supports scrollbar dragging, middle-button panning and Space-drag. [Workspace guide](../guides/smsengine-workspace.md) · [Map configuration example](../frontend-guide.md#map-configuration-example)

## Layout and interaction checks

On `MARCIO-DIAS`, isolated Xvfb with `EGL_PLATFORM=x11` rendered the sidebar from 848×620 through 1920×1080. A pointer probe at 1160×820 and 848×620 opened Map, created a map, clicked the configured Grid control, and observed a change in the canvas crop. The shared toolbar hover probe passed at both sizes. Pointer checks also exercised tile selection, hexadecimal search, mode switches, and scrolling with Painting and Visibility open. The layout-driven region geometry is covered by `TestWorkspaceLayoutUsesWindowDimensions`. Workspace and toolbar generator and geometry tests cover toolbar order/actions, title inset validation, both zoom bounds, scrollbar gutter, and grid color validation.

The Map tool rail now takes mode order and labels from workspace YAML. A build with Select moved first and Visual last passed an isolated Xvfb pointer check at 1160×820 and 848×620. Each relocated button activated the intended mode and showed the selected state.

The Map inspector generates the labels and order for base and scenery painting and the four Priority art filters. Workspace tests passed with both lists reversed in generated Go from a temporary YAML variant.

The Tileset Grid and IDs toggles now use generated labels and order. A YAML variant with the two toggles swapped passed desktop checks at 1160×820 and 848×620 under Xvfb. Each toggle changed the picker independently of the canvas. Clicking the canvas with the set dropdown open dismissed the menu without painting, and a fresh click painted the cell. Dragging the vertical canvas scrollbar outside its track kept scrolling without creating an unsaved edit.

The Environment buttons and default entity shortcuts now take their labels and order from the inspector YAML. Xvfb checks at 1160×820 and 848×620 confirmed that reordered Solid brush, Inspect cell, Player Spawn, and Pickup buttons selected the intended state. The workspace suite passed with both lists reversed and exercised Clear properties, placement, save/reopen, and build.

Selection now generates its layer menu, transform and attribute button order, and clear button label. Workspace tests passed with both lists reversed. The reversed build also passed Xvfb pointer checks at 1160×820 and 848×620 for both layer choices and the relocated Palette button.

The body layout now sets the rail width and the inspector's starting width within its resize limits. Disabling the secondary toolbar reclaims its space and keeps Create map accessible. The generator validates shared shell regions and the Map body stack against the supported composition. Xvfb checks at 1160×820 and 848×620 exercised a 104 px rail and 330 px inspector with the toolbar disabled. The frontend guide records the [Map configuration example](../frontend-guide.md#map-configuration-example).

The Brush attribute rows, choice labels, and previous and next buttons now come from inspector YAML. Workspace YAML supplies the empty Map message and creation button label. Xvfb checks at 1160×820 and 848×620 created maps using a renamed button, reversed the navigation and attribute rows, and verified the saved tile, palette, and priority values.

## Pickup Room and export compatibility

The Pickup Room desktop check used temporary project copies on the same Xvfb host at 1160×820 and 848×620. Undo restored the original canvas crop and cleared the Unsaved indicator. Redo restored the edited crop and the indicator. Save cleared the indicator, and the reopened canvas matched the edited crop. Build & Play produced a changed 32 KiB cartridge. The compiled name table contained pattern 1 at row 1, column 1, and the playback crop showed the painted tile at both sizes. Rebuilding the same saved project with the v1.8.0 release baseline produced a byte-for-byte match. Focused workspace and generator checks and `validate-ui` passed. This records one authored visual tile and isolated X11 playback.

The final suite passed with `EGL_PLATFORM=x11 xvfb-run -a go test ./...` and `go run ./cmd/smsengine-gui validate-ui`. The Map tests cover viewport zoom, overlay bindings and priority filtering, scrollbar drag capture, history, and saved data. The final Pickup Room desktop check repeated paint, Undo, Redo, Unsaved status, save/reopen, and Build & Play at both window sizes. Both generated cartridges matched the previously built v1.8.0 baseline byte for byte. Physical desktop behavior remains outside the recorded Xvfb checks.

## Contextual inspector redesign

The four stages below extend M50. They supersede the earlier Environment shortcuts, entity list and Selection attribute toggles. See the [editing guide](../guides/smsengine-workspace.md#work-with-map-layers) for keyboard and pointer workflows. All stages use the build-time [Map panel](../../internal/smsengine/gui/editor/maps/ui/panels/map-inspector.yaml) and generated `panel_config_gen.go`. Go paths below are relative to `internal/smsengine/gui/editor` unless marked otherwise.

### 1. Environment

- Added a Solid brush and graphical property row, Paint, Erase, Inspect, cell details, explicit clear, stroke shapes and three overlay strengths. The hatch, border and footprint are editor drawing only.
- Reused the inspector scroll area, Visibility, icon buttons and stroke history. Extracted `GridLine` in `internal/edit/grid.go` for the tile and environment brushes. Shared section bounds in `room_tools.go` replace separate control positioning for drawing and clicks.
- Changed `room_environment.go`, `room.go`, `room_view.go`, `room_inspector.go`, `workspace.go`, `ui_config.go` and `workspace_test.go`. The generator uses `internal/uigen/main.go` and `internal/uigen/map_tools.go`.
- `TestEnvironmentStroke` checks one-step history, protected placements, unchanged artwork and preservation of other flags during flood erase. `TestPickupRoomUsesAuthoredGameplay` exercises collision at both priorities. Solid is the only paintable runtime property. Clear removes all stored flags.

### 2. Entities

- Replaced the fixed player and pickup shortcuts with searchable project definitions. Brush, browser and instance thumbnails share the project sprite renderer. Added a translucent placement preview, markers, optional names and hitboxes, selected outlines, placement actions and budget bars.
- Reused the actor library, tile renderer, text fields, panel bindings and gameplay estimates. `room_entities.go` supplies thumbnail drawing. `room_position.go` shares X/Y editing with Select. Integration changes span `room.go`, `room_view.go`, `room_history.go`, `room_inspector.go`, `room_tools.go`, `shell.go`, `workspace.go`, `ui_config.go` and `workspace_test.go`.
- `TestEntityBrowserPlacementAndDuplicate` checks name and kind filtering, duplicate IDs and undo. `TestHiddenPickupCanMoveWithSpritePreview` moves Pickup Room's hidden coin. The authored gameplay test separately verifies collection, priority and the chime. Placement uses the existing 8 × 8 grid. Thumbnails use frame zero. Budget bars show the existing capacity and initial scanline estimates, not live VDP measurements.

### 3. Select

- Added a region summary, Cell, Box, All and Clear, explicit affected layers, clipboard actions, numeric and keyboard movement, dashed edges and previews. Tiles in place changes tile orientations. Region also transforms cell and placement coordinates while preserving sprite orientation. Palette and priority support independent Keep choices and a single Apply edit.
- Reused Visual's transform controls and attribute definitions, the Painting target buttons, position inputs, history and `Layers.ValidatePlacements`. The staged transfer in `room_region.go` replaces the visual-only move loop. Changes also cover `room_region_view.go`, `room_selection.go`, `room_menu.go`, `room_view_test.go`, `room_history.go`, `room_tools.go`, `room_position.go`, `room_inspector.go`, `room.go`, `room_view.go` and `workspace.go`.
- Region tests in `room_tools_test.go` cover isolated visual moves, overlapping destinations, blocked rotations, copied and moved IDs, cut, paste, undo and redo. The clipboard is workspace-local. Each operation targets one visual sublayer. Priority filters continue to protect hidden artwork. A default base cell is treated as an available destination.

### 4. Consolidation and verification

- Removed the old context controls, standalone selection action enum, duplicate transform drawing and attribute cycling. Both browsers share bound text input and visible-window helpers. All four tools use the existing Visibility group. The [component catalog](../frontend-catalog.md) and [frontend guide](../frontend-guide.md) describe the composition.
- `internal/uigen/map_tools_test.go` checks invalid actions, duplicate sections, icon names, field bindings, unsupported properties and unsafe heights. `TestToolInspectorGeometry` checks separation between the artwork buttons and layer toggles, plus scroll reachability at both supported test sizes.
- Passed generation freshness, `validate-ui`, `go vet ./...`, `go build ./cmd/...` and the Go suite under Xvfb. The X11 desktop checks used temporary Pickup Room copies at 1160 × 820 and 848 × 620. The smaller build used a Go overlay to change the initial window size. Captures verified section layout, dropdown separation and scrolling to Visibility.
- At 1160 × 820, automated input searched for Gold Coin, placed it, edited X, duplicated and saved. The saved data retained `pickup-3-18` at column 17 and assigned `pickup-3-11` at column 11. Both referenced `gold-coin`. A separate capture showed the pending duplicate footprint. These checks do not establish native desktop or physical hardware behavior.
