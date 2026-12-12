# Frontend guide

This guide describes how to compose the desktop frontend from the shared UI package and how to keep editor-specific behavior within its owning package. The [frontend catalog](frontend-catalog.md) lists the components, APIs, and canonical examples.

The YAML theme, Emulator toolbar, Map toolbar, workspace shell, Map workspace, panel definitions, and Tile Editor mode definitions are build inputs. After editing them, run `go generate ./internal/frontend/ui ./internal/smsengine ./internal/romkit/tileeditor` and rebuild. The generator validates the schema and writes Go source used by the desktop application. Typography and dimensions are emitted as Go constants. Colors, navigation, toolbar, action, workspace-region, and panel definitions are emitted as typed Go values. The Map toolbar owns its title, title inset, ordered Undo/Redo/Grid controls, and allow-listed actions (`map.undo`, `map.redo`, and `map.toggle_grid`). Go dispatches those actions to the Map editor state. The Map workspace sets the shared canvas and tile-picker grid color with an `#RRGGBBAA` value, configures canvas and tile-picker initial zooms from 1× to 8×, and declares workspace regions. Edit its ordered `tool_rail` entries to change Map mode labels or placement. The Emulator toolbar supports ordered buttons, separators, flexible spacers, reusable groups, inline groups, local references, alignment, spacing, padding, and button dimensions. References resolve during generation, so runtime layout consumes a flat ordered item list. Run `go run ./cmd/smsengine-gui validate-ui` to check schemas and generated files without a display. [Theme source](../internal/frontend/ui/theme.yaml) · [Toolbar sources](../internal/smsengine/ui/emulator-toolbar.yaml) · [Map toolbar](../internal/smsengine/ui/toolbars/map.yaml) · [Shell source](../internal/smsengine/ui/shell.yaml) · [Map workspace source](../internal/smsengine/ui/workspaces/map.yaml) · [Map inspector source](../internal/smsengine/ui/panels/map-inspector.yaml) · [Visual verification skill](../.agents/skills/verify-toolbar-visual/SKILL.md)

## Package boundaries

- `internal/frontend/ui` owns shared visual tokens, layout helpers, controls, drawing, and input primitives. It depends on Ebitengine and Go image/text types; it does not own SMS hardware, project data, or editor workflows.
- `internal/frontend` owns host-facing window, video, audio, controller, and playback integration. Emulated hardware stays independent of these APIs; the machine owns emulated time.
- `internal/frontend/gallery` demonstrates production UI components without opening a game project.
- `internal/smsengine` owns the multi-panel workspace, shell routing, editor-specific controls, and its use of the shared components.
- `internal/romkit/tileeditor` and `internal/romkit/soundeditor` own their asset workflows and expose views that can run standalone or inside the workspace. Their content model and edits stay in their packages.

Read [Architecture](architecture.md) before changing the boundary between host frontend services and emulated hardware. Follow [ROM provenance](../testdata/roms/README.md) when a verification task uses ROM data.

## Tokens and typography

Use `ui.DefaultTheme()` for application chrome and semantic theme colors for controls. Use the dimensions in `ui/draw.go`, `ui/panels.go`, and `ui/toolbar.go` for buttons, margins, panels, and toolbars. Use the named font roles in `ui/typography.go`; do not introduce local font sources or sizes for standard workspace controls. Hardware palettes and authored asset colors remain editor or emulator data, not frontend theme tokens.

Use the shared button drawing functions for text buttons and icon-above-label toolbar buttons. Keep labels and icons in the button's supplied bounds. Use `ui.ButtonSample` capture through the gallery when adding or changing production buttons so the Button Catalog reflects the rendered control.

## Layout and surfaces

Build a workspace from `ui.LayoutFrame`, `ui.WorkspaceBody`, and shared layout helpers. Use `ui.LayoutStack` for ordered fixed or flexible children, `ui.LayoutSplit` for two panes, and `ui.LayoutGrid` for row-major cells. Flexible stack children share the remaining space up to their maximum; when the parent is too small to honor every minimum, regions shrink to stay inside its bounds. Build-time layout YAML accepts `stack` and `split` definitions with horizontal or vertical axes and fixed/flexible region constraints, or `grid` definitions with row and column counts. Definitions may set a gap, scrollbar gutter, and whether the region is scrollable; generated records can be passed to shared geometry helpers without parsing YAML at runtime. The Map workspace uses its generated body stack to order the optional rail, flexible canvas, and resizable inspector, and its gutter reserves space for the canvas scrollbars. Other workspaces can use `ui.LayoutColumns` or `ui.LayoutWorkspaceRegions` while they migrate. Shared rail, asset-list, inspector, and gap dimensions are generated from the theme YAML at build time. Use `ui.LayoutEditorToolbar` for the secondary toolbar. `ui.EditorToolbar` positions standard buttons, centered groups, fields, Zoom, and Grid. Vertical rails center their controls across the width; horizontal bars center them across the height.

For an embedded editor with a fixed logical canvas, use `ui.FitSurface` to calculate its destination and `Surface.Local` to map pointer input back to editor coordinates. Draw and input should use the same surface transform. Clip content to its viewport before drawing scrollable content.

## Controls and input

Use `ui.Dropdown` for shared selection menus. The editor owns its option values and selection state; use `Trigger`, `Row`, and `RowAt` for geometry and `Theme.DrawDropdown`, `DrawDropdownOption`, or `DrawDropdownCheckbox` for rendering. The shared trigger and row sizes come from `ui/dropdown.go`.

Use `Theme.DrawCheckbox` and `Theme.DrawStepSlider` for standard controls. Sliders map pointer positions with `StepSlider.StepAt`. `ui.CanvasWheel` separates vertical and horizontal scrolling from Ctrl/Command zoom, while `CanvasScroll` and `CanvasBars` provide scrollbar geometry and drag capture. Use the shared `Scrollbar` for panels and text views.

Use one `ui.PanelState` per configured panel instance. `Layout` supplies header, body, resize, and scrollbar bounds; `Update` captures collapse, resize, scrollbar drag, and wheel scrolling before child controls. `Theme.DrawPanelSurface` draws the shared header and body using configured colors. Keep the panel state in its owning workspace so reused definitions remain independent.

Declarative panel children refer to typed binding IDs. Binding field paths are validated identifiers, never expressions; the workspace registers explicit Go adapters for values that can be read or edited. A checkbox requires an editable boolean value binding; a dynamic label can use a read-only string or numeric value. `visible_when`, `enabled_when`, and `selected_when` reference read-only boolean predicate bindings. Integer collection bindings expose available Map tiles, and an editable integer selection references such a collection with `options`. Clicking a tile in the Map picker writes the selection through its typed adapter. The Map adapters expose selected tile/transform values and whether tile data is available.

Use `type: text_input` for a single-line editable field. Give it a `label`, an editable string value `binding`, and a `max_length` in characters. Set `placeholder` for the hint displayed when the field is empty and unfocused. Define visibility and enabled conditions with `visible_when` and `enabled_when`. The shared `ui.TextInput` handles focus, typing, navigation, and the blinking caret. The owning workspace supplies the value and any domain-specific character validation.

Use `checkbox_group` when several checkboxes share a section title. Put the title in the group’s `label`, choose a generated typography token with `title_font_size`, and set `title_bottom_margin` in logical pixels. Define the checkboxes in its ordered `children`; the group owns both the heading and its controls.

The Map inspector declares section order and default collapse state in `sections`. The ordered `brush_controls` list selects registered transform actions and their icon, label, and tooltip. Use `brush_attributes` to order the palette and priority rows and label the two values in each row. Use `brush_navigation` to order and label the previous and next buttons. The ordered `tileset_controls` list sets the labels and positions of the thumbnail Grid and IDs toggles. The ordered `paint_targets` and `priority_filters` lists set the labels and positions of the Painting and Priority art choices. The ordered `environment_controls` and `entity_controls` lists configure the existing Environment buttons and default entity shortcuts. In Selection, `selection_layers` orders the artwork menu and `selection_controls` orders the transform and attribute buttons. `clear_selection_label` sets the clear button text. Tile search, scrolling, brush values, and changes to section state stay in Go. The Visibility expansion preference is stored in the user's application settings.

Process interaction in the editor's Update path and render the resulting state in Draw. Route input in a clear order: modal first, focused text entry next, toolbar and panel controls before the canvas. While a dropdown, scrollbar thumb, slider, or drag operation owns the pointer, prevent the same event from editing content underneath it. Workspace shortcuts must yield to text fields and modal dialogs.

## Dialogs and status

Use `ui.ConfirmDialog` for confirmation flows. The owner supplies the title, message, and confirmation label, then handles `DialogCancel` and `DialogConfirm`. While open, the modal owns pointer and keyboard input; Escape cancels and Enter confirms. Do not duplicate dialog geometry or action handling in an editor.

Use `ui.StatusBar` to show operation context, progress, result severity, unsaved state, and loaded-ROM state. Keep status presentation in the shared component and derive its fields from the owning workspace or editor state.

## Workspace composition

The workspace shell owns navigation, global actions, the secondary toolbar, status, and top-level focus and modal routing. Each panel owns its local state and interaction. Prefer the shared embedded-view contract for editors that can run both standalone and in a workspace. Keep undo/redo connected to the active editor's history and keep actions scoped to that editor.

When adding a workspace panel, use this sequence:

1. Add its tab value and visible label to the workspace navigation in `internal/smsengine/workspace.go`.
2. Create and initialize the editor in the workspace open path. Keep project loading, saving, and edit state in the owning editor package.
3. If the editor also has a standalone window, implement the `embeddedView` contract in `internal/smsengine/shell.go`: logical layout, scaled drawing, secondary-toolbar drawing and clicks, and pointer updates. Otherwise route its editor-specific draw and input functions in `internal/smsengine/draw.go` and `workspace.go`.
4. Add its toolbar and history layout in `internal/smsengine/editor_toolbar.go`. Use the shared history buttons and connect them to the editor's own undo/redo state when supported.
5. Route text focus, modal state, transient drag cleanup, and status through the workspace shell. Check that a modal or focused field captures shortcuts and pointer input before the canvas.
6. Add production button captures or controls to the Gallery when the panel introduces shared UI patterns. Update the frontend catalog with its canonical example.

Use `internal/smsengine/shell.go`, `draw.go`, and `editor_toolbar.go` together as the shell integration example. The Sound panel is a canonical `embeddedView`; Map and Sprites demonstrate workspace-owned canvases.

For a compact runnable example of the controls, button capture, and two independently collapsible/resizable shared panel instances, open the [Component Gallery](../CONTRIBUTING.md#component-gallery) or read `internal/frontend/gallery/gallery.go`. For Map, Tiles, Sprites, and Entities compositions, use their workspace code as canonical examples listed in the [catalog](frontend-catalog.md).

## Map configuration example

Use Map as the reference for a workspace that combines a specialized Go canvas with declarative controls. Edit the workspace definition to change the tool rail order and labels or enable the optional rail, secondary toolbar, and inspector. Use `empty_map` to set the message and creation button label for projects without a map. The application toolbar and status bar come from the shared shell. [Map workspace](../internal/smsengine/ui/workspaces/map.yaml)

The horizontal body stack defines the rail width, canvas constraints, and initial inspector width in logical pixels. The trailing inspector starts within the panel's configured width limits and can be resized during editing. The canvas gutter reserves room for scrollbars. [Map body layout](../internal/smsengine/ui/layouts/map-body.yaml)

The toolbar definition supplies the title and history and Grid controls. The inspector definition supplies section order, controls, and typed bindings. Regenerate and rebuild after editing any of these files. [Map toolbar](../internal/smsengine/ui/toolbars/map.yaml) · [Map inspector](../internal/smsengine/ui/panels/map-inspector.yaml)

## Tile Editor mode configuration

The workspace and standalone Tile Editor use the same mode definition. Set `default_mode` to `editor`, `generator`, or `library`. The ordered `modes` list gives each registered mode its rail position, label, icon, canvas, and inspector. Editor and Generator can reserve a bottom browser with a requested height in logical pixels. Library uses the available height for its preview and inspector. Set `transform_panel.visible` to enable the optional flip and rotate controls beside the palette previews. Regenerate with `go generate ./internal/romkit/tileeditor` and rebuild. [Tile Editor mode YAML](../internal/romkit/tileeditor/ui/modes.yaml)

## Verification

Use the repository's [frontend verification skill](../.agents/skills/verify-frontend/SKILL.md) for checks that open an Ebitengine window. Exercise the affected interaction at default and minimum supported sizes, including focus, modal routing, scrolling, drag capture, shortcuts, and clipping where relevant. Record the host, launch environment, behavior, and limits. Follow [Contributing](../CONTRIBUTING.md) for focused and integration checks.
