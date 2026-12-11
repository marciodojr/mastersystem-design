# Frontend guide

This guide describes how to compose the desktop frontend from the shared UI package and how to keep editor-specific behavior within its owning package. The [frontend catalog](frontend-catalog.md) lists the components, APIs, and canonical examples.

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

Build a workspace from `ui.LayoutFrame`, `ui.WorkspaceBody`, and `ui.LayoutColumns`. Use `ui.LayoutEditorToolbar` for the secondary toolbar and the shared rail and inspector widths for side panels. `ui.EditorToolbar` positions standard buttons, centered groups, fields, Zoom, and Grid. Vertical rails center their controls across the width; horizontal bars center them across the height.

For an embedded editor with a fixed logical canvas, use `ui.FitSurface` to calculate its destination and `Surface.Local` to map pointer input back to editor coordinates. Draw and input should use the same surface transform. Clip content to its viewport before drawing scrollable content.

## Controls and input

Use `ui.Dropdown` for shared selection menus. The editor owns its option values and selection state; use `Trigger`, `Row`, and `RowAt` for geometry and `Theme.DrawDropdown`, `DrawDropdownOption`, or `DrawDropdownCheckbox` for rendering. The shared trigger and row sizes come from `ui/dropdown.go`.

Use `Theme.DrawCheckbox` and `Theme.DrawStepSlider` for standard controls. Sliders map pointer positions with `StepSlider.StepAt`. `ui.CanvasWheel` separates vertical and horizontal scrolling from Ctrl/Command zoom, while `CanvasScroll` and `CanvasBars` provide scrollbar geometry and drag capture. Use the shared `Scrollbar` for panels and text views.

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

For a compact runnable example of the controls and button capture, open the [Component Gallery](../CONTRIBUTING.md#component-gallery) or read `internal/frontend/gallery/gallery.go`. For Map, Tiles, Sprites, and Entities compositions, use their workspace code as canonical examples listed in the [catalog](frontend-catalog.md).

## Verification

Use the repository's [frontend verification skill](../.agents/skills/verify-frontend/SKILL.md) for checks that open an Ebitengine window. Exercise the affected interaction at default and minimum supported sizes, including focus, modal routing, scrolling, drag capture, shortcuts, and clipping where relevant. Record the host, launch environment, behavior, and limits. Follow [Contributing](../CONTRIBUTING.md) for focused and integration checks.
