# Frontend guide

This guide describes how to compose the desktop frontend from the shared UI package and how to keep editor-specific behavior within its owning package. The [frontend catalog](frontend-catalog.md) lists the components, APIs, and canonical examples.

## Interaction standard

Give feedback on the next update. Decide separately when to perform expensive work and when to record an edit. The workspace owns the operation, cancellation and project data. The [interaction package](../internal/frontend/interaction/) handles input and timing without importing the workspace or a renderer. Host input timing never advances emulation.

| Interaction | Feedback and work | Commit and recovery |
|---|---|---|
| Text entry | Render each change immediately. Use `interaction.TextRun` to group typing and send each new entry to the owning workspace. | Group adjacent typing less than 500 ms apart even when the input adapter delivers multiple characters together. At 500 ms start a new step. Navigation, selection, replacement, deletion, recognized paste shortcuts, focus changes and history actions separate runs. Treat unmarked text as typing because the number of characters does not identify a paste. Restore text, caret and selection together. |
| Search | Show typed text immediately. Keep the previous results until 250 ms after the last edit. Clearing the field, Undo and Redo refresh results immediately. | Route search and asset edits through the same timeline regardless of focus. Search steps preserve the asset save point. On Enter resolve the latest query before acting. Clear pending work when clearing the field or switching data sources. |
| Artwork adjustments | Update the control immediately. If conversion is expensive, try 150–250 ms debounce for the preview. | Apply uses current settings even during the delay. Cancel drops pending work and rejects stale results. Keep draft edits separate from the final project edit. |
| Color sliders, drawing and region selection | Preview as the pointer moves. Capture the gesture once. Preserve intermediate stroke samples. | Release commits one changed gesture. Cancel rolls back the preview. A view-only selection adds no project step. |
| Panel resize, scroll and zoom | Track the pointer immediately. Combine deltas per update. Defer expensive layout work until release where possible. | Keep the final position even when skipping intermediate previews. View changes leave project history intact. |
| Save, import and export | Show progress for long operations. Ignore duplicate starts while the same operation is busy. | Release the guard on success, cancellation and error. Allow immediate retry. |
| Buttons, Undo and Redo | Handle each explicit activation immediately. Share availability between shortcut and button. | Each valid activation runs once. Unavailable commands leave data and history intact. |

### Choosing a mechanism

- **Debounce** when only the most recent result matters. **Throttle** when intermediate previews are useful. First check repeated work with a representative fixture. Count expensive calls during a burst and record the final result. For Tiles search, reuse the previous matches while typing and invalidate cached results when the catalog changes.
- Use the [timing helpers](../internal/frontend/interaction/timing.go) in the update loop. Call `Debounce.Schedule` on a change and poll `Due` on every update, including idle ones. Keep the latest value in the owner. For immediate Apply, cancel the deadline and process that value once. For asynchronous work, check the request and owner are still current before installing results.
- Use `Throttle.Allow` for preview samples only. Reset the throttle for a new gesture. Use [edit.Gesture](../internal/edit/gesture.go) for pointer capture, release and cancellation. For overlapping entry routes, use one `ExecutionGuard` per operation on the UI loop. A synchronous command that already serializes activation needs no extra timer.
- [TextRun](../internal/frontend/interaction/text_history.go) groups edits without owning a stack. [Tiles search](../internal/smsengine/gui/editor/tiles/search.go) sends a restore callback to [Session.RecordSearch](../internal/smsengine/history/history.go). The Tiles stack orders query and asset edits together. A new step clears the forward branch. Query restores preserve focus and leave the asset version unchanged. Test both orders with and without focus, including Save between steps. See the [two-size review](reviews/tiles/114-redo/review.md#scenarios).

Test timing with supplied timestamps just before and at the boundary. Check an idle update, rapid input, cancellation, retry and the final value. Record the interaction checks within the existing seven [Tiles checks](milestones/114-tiles-review.md#control-record). A delay is a starting point to verify with evidence, never a requirement for every control.

## Build-time configuration

Start with the editor’s `ui/workspace.yaml`. The [generator inventory](../internal/uigen/catalog.go) maps module roles to generated Go files. Edit the YAML and run `go run ./internal/uigen -all` from the repository root. Rebuild the application to apply the change. The package-level `go generate` directives also validate and regenerate the complete set. Typography and dimensions compile to Go constants. Colors, navigation, actions, regions and panels compile to typed Go values. The application does not read these YAML files at startup.

Run `go run ./internal/uigen -all -check` for display-free verification. It checks schemas and reports missing or stale outputs without writing. Unregistered YAML under `internal/frontend/ui` or `internal/smsengine/gui/editor` fails validation. Fix all input errors before regenerating. A failed validation leaves previously generated files intact.

### Workspace manifests

The [workspace schema](../internal/smsengine/gui/editor/workspace.schema.json) describes how an editor selects its files. Follow the references in the manifest to edit a control. Each editor declares only the roles it uses.

```yaml
version: 1
id: maps
canvas: {component: editor_canvas, content: map_canvas}
view: view.yaml
layout: layout.yaml
toolbar: toolbar.yaml
shortcuts: shortcuts.yaml
panels:
  inspector: inspector.yaml
```

| Manifest | Modules |
|---|---|
| [Shell](../internal/smsengine/gui/editor/shell/ui/workspace.yaml) | Navigation, application actions, dialogs and shared shortcuts |
| [Tiles](../internal/smsengine/gui/editor/tiles/ui/workspace.yaml) | Modes, toolbars, controls, inspector, browser, dialogs and shortcuts |
| [Palettes](../internal/smsengine/gui/editor/palettes/ui/workspace.yaml) | Palette browser height and modes |
| [Sprites](../internal/smsengine/gui/editor/sprites/ui/workspace.yaml), [Animations](../internal/smsengine/gui/editor/animations/ui/workspace.yaml), [Entities](../internal/smsengine/gui/editor/entities/ui/workspace.yaml) | Individual canvases and inspectors, shared library actions and applicable shortcuts |
| [Map](../internal/smsengine/gui/editor/maps/ui/workspace.yaml) | Canvas, view, layout, toolbar, inspector and shortcuts |
| [Sound](../internal/smsengine/gui/editor/sound/ui/workspace.yaml) | Layout, toolbars, timeline, inspector, browser, dialogs and shortcuts |
| [Emulator](../internal/smsengine/gui/editor/emulator/ui/workspace.yaml), [Log](../internal/smsengine/gui/editor/logs/ui/workspace.yaml) | Playback and its toolbar, log display and filtering, local shortcuts |

Use sibling YAML filenames. To rename a module, rename the file and update the reference together. Only the registered `@actorview/library.yaml` reference can share a file between packages. The shared canvas and theme are registered separately. The [resolver](../internal/uigen/workspace.go) checks the manifest ID, version, role names, filenames and allowed sections before the typed compilers run. To add a role, update the resolver, schema, generator inventory and tests together.

**Migration.** Replace combined shell and session files with the Shell, Palettes, Emulator and Log modules. Move each actor’s canvas to its manifest and its controls to its inspector. Move the Map center canvas to the Map manifest and keep region settings in `view.yaml`. Split the former Tile and Sound files by the roles above. Remove superseded files. Run `go run ./internal/uigen -all` to compile the complete set. Single-file generation remains available for independent components such as the Emulator toolbar.

### Common changes

For Tiles, the editor and Import use the same pixel and tile selection icons, [grid math](../internal/edit/grid.go) and [selection overlay](../internal/frontend/ui/selected_cell.go). Keep their command bindings and state local. Both canvases use **E** for freehand erasing and **Delete** for a selection. Erasing writes ink 0. Require an explicit selection for Delete, including after **Ctrl+A**. Keep these shortcuts out of text fields and the read-only Original view. In Import, each fill, eraser drag or selection deletion makes one draft edit. Editor constrains edits to the selected pixels. Selection and browser navigation stay outside asset history. The editor opens sheets exclusively. Use the same registered clipboard commands for keyboard and context menu actions. Keep hardware allocation and ordering in the [pattern planner](../internal/romkit/rombuild/patterns.go).

| Goal | Source | Change |
|---|---|---|
| Adjust a shared font | [Theme](../internal/frontend/ui/theme.yaml) | Edit `typography.button` and check the smallest window for clipping. |
| Change the Save shortcut | [Shortcuts](../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml) | Change `project.save: [Ctrl+S]` to `project.save: [Ctrl+K]`, regenerate and rebuild. |
| Dock playback controls on the left | [Emulator toolbar](../internal/smsengine/gui/editor/emulator/ui/toolbar.yaml) | Set `orientation: vertical`. Restore `horizontal` to place the controls above playback. |
| Reorder Play | [Emulator toolbar](../internal/smsengine/gui/editor/emulator/ui/toolbar.yaml) | Move the entire `play` entry within `core_actions.items`. |
| Change the inspector's starting width | [Map body](../internal/smsengine/gui/editor/maps/ui/layout.yaml) | Edit the inspector region's `fixed` width within its panel limits. |
| Change a default overlay control | [Map inspector](../internal/smsengine/gui/editor/maps/ui/inspector.yaml) | Reorder a complete checkbox entry and keep its binding with it. |

### Schemas and action dispatch

The [navigation schema](../internal/smsengine/gui/editor/shell/ui/navigation.schema.json), [action schema](../internal/smsengine/gui/editor/shell/ui/actions.schema.json), [palette schema](../internal/smsengine/gui/editor/palettes/ui/view.schema.json) and [Emulator toolbar schema](../internal/smsengine/gui/editor/emulator/ui/toolbar.schema.json) provide completion and structural checks in editors supporting YAML language server schema comments. The remaining inputs use typed Go definitions. Run the complete generator check for every edit. It resolves references, checks registered names and validates conflicts before the application is built.

#### Keyboard shortcuts and mouse gestures

Edit the owning editor’s `shortcuts.yaml` and run `go run ./internal/uigen -all` before rebuilding. The [generated bindings](../internal/frontend/interaction/shortcuts_gen.go) supply both input handling and shortcut labels. Changes take effect in a new build. The emulated controllers have their own [input mapping](../internal/frontend/ebiten/controller.go).

The [shell](../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml) owns Save, Undo, Redo, confirmation, text editing and shared canvas gestures. Each local file owns its editor’s actions, such as [Tile tools](../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) and [Map selection](../internal/smsengine/gui/editor/maps/ui/shortcuts.yaml). Generation merges the files and checks conflicts across all active scopes.

Each entry under `shortcuts` lists alternatives for one action. For example, `redo: [Ctrl+Shift+Z, Ctrl+Y]` accepts either combination. Use `[]` for an unbound command. Write modifiers in the order `Ctrl+`, then `Shift+`, followed by an uppercase letter, a digit, a function key from `F1` through `F12`, or a [supported key name](../internal/uigen/shortcuts.go) such as `Delete`, `Left` or `NumpadEnter`. Control and Command invoke the same binding. Inline help uses the first alternative. Full tooltips show all alternatives.

The generator rejects unknown or missing actions and conflicting bindings within an active context. Tiles and Sound can both use `F` for Fit because they are separate tabs. Project actions share their keys with every tab, so assigning `Ctrl+C` to Save would conflict with Copy. Focused text fields and modal dialogs take priority.

For interactive canvases, pass the local cursor and viewport to [Input.CanvasWheelAt](../internal/frontend/interaction/canvas.go). Apply the returned horizontal, vertical and zoom deltas to view state only. Anchor zoom at the pointer, clamp offsets and ignore unavailable axes. Keep wheels outside the viewport and during drags from changing the canvas. Test all three gestures on overflowing content and check that undo history stays unchanged.

Tiles reserves one button in the shared search row for Zoom to and Return. Keep the framed group ID in the sheet view and route Return through Fit canvas. Map pairs Find group with the tile set filter and reserves Find map for the bottom browser.

Under `gestures`, choose one held key per mouse action from `Ctrl`, `Shift`, `Alt` or `Space`. For example, `canvas.zoom: Ctrl` zooms with Ctrl and the mouse wheel. The generator checks for collisions between gestures that use the same mouse input.

When migrating older definitions, move the shell action’s `shortcut` and each Tile toolbar item’s `key` to the corresponding action list here. For example, Pencil uses `tile.editor.pencil: [B]`. Remove the old fields and any shortcut text embedded in button hints.

The Emulator toolbar aligns Undo, Redo and the four playback actions as one group. The YAML `spacing` and `alignment` apply to the entire group. Vertical placement reserves a left rail and displays hints to its right. Generation checks the space remaining for buttons, history, separators and spacers at 848×620 using the current theme.

The Emulator toolbar has four distinct actions. Only `emulator.play` accepts `parameters: {reset: true}`. With the default `false`, Play resumes an unchanged running ROM. With `true`, Play starts a new session from the built file. Restart uses the cartridge already loaded. Define reusable groups under `components` and insert them with a local `type: reference` and `ref`. Each sibling needs its own ID. The generator reserves `/` for expanded paths and checks unused groups as well as visible items.

### Register a Go capability

1. Check the [catalog](frontend-catalog.md) for an existing control and the [inventory](../internal/uigen/catalog.go) for its generator. Add a new inventory entry only for a new input file.
2. Declare the typed field and validate its allowed component, action or binding in the owning generator. Keep the relevant editor schema in sync. For a Map binding, match the path, kind, value type and access in `registeredMapBinding` with a [workspace adapter](../internal/smsengine/gui/editor/maps/config.go).
3. Generate a typed record and route clicks and shortcuts to the same Update handler, as in [shell actions](../internal/smsengine/gui/editor/shell.go). Share geometry between rendering and hit testing. Keep project mutation and emulation in the owning Go packages.
4. Add acceptance and rejection cases to the [generator tests](../internal/uigen/actions_test.go), exercise the production handler and link the production example in the component catalog. Follow the [generation workflow](../CONTRIBUTING.md#generate-and-check-the-ui).

Declare Tile panels, tools and scoped commands in the [display-free capability package](../internal/romkit/tileui/capabilities.go). Keep desktop callbacks in the editor. For Tile actions, keep the local YAML ID and register its handler in [Tile commands](../internal/smsengine/gui/editor/tiles/commands.go). Use the [scope of the owning toolbar](milestones/55-tile-commands.md#scope-and-ownership) so repeated IDs such as `fit` and `grid` resolve correctly. Extend the [command tests](../internal/smsengine/gui/editor/tiles/commands_test.go) for clicks, shortcuts and unavailable states.

For a new Tile panel or editing tool, extend the [Tile module](../internal/smsengine/gui/editor/tiles/module.go). Bind panel callbacks to the supplied editor and release owned resources in the panel cleanup function. Use [session lifecycle tests](../internal/smsengine/gui/editor/tiles/module_test.go) to verify activation and disposal. The [workspace lifecycle](milestones/56-tile-module.md) describes tab switches and replacement.

For a preview derived from local Tiles, subscribe with `View.OnTilesChanged` once when the host installs the view. Use the changed tile or set IDs to invalidate cached artwork. Keep edits in the owning command or tool. The view drops listeners on disposal. See [preview dependencies](milestones/60-dependent-views.md#preview-dependencies).

### Contribute an editor operation

Start with the smallest change. [Move an existing control](milestones/110-editor-operations.md#move-a-control) or [add a shortcut](milestones/110-editor-operations.md#bind-an-existing-command) in the owning YAML. Preserve the command ID and regenerate. For a new operation in one editor, follow **Duplicate** in Sound.

1. **Test the domain operation.** [InsertStepAfter](../internal/romkit/sound/library.go) copies the duration and clones channel updates for a duplicate. A blank step holds the preceding settings. [Domain tests](../internal/romkit/sound/library_test.go) check independent storage and rejection of an invalid index.
2. **Bind the operation to a view.** The [Sound module](../internal/smsengine/gui/editor/sound/module.go) binds update and draw callbacks for each mode with a panel factory. `NewEmbedded` assembles the module for each project. Register the step handler with its availability predicate. The qualified ID is `sound.step.duplicate`. The separate `sound.effect.add` and `sound.step.add` commands illustrate why the group matters.
3. **Connect the control.** Keep the local action in the [steps list](../internal/smsengine/gui/editor/sound/ui/timeline.yaml). For a new action extend the [generator’s expected group](../internal/uigen/sound.go) and [rejection tests](../internal/uigen/sound_test.go). Run the [generation checks](../CONTRIBUTING.md#generate-and-check-the-ui). Rendering and hit testing use the same step bounds. The module checks that every compiled control has a handler before returning the view.
4. **Keep edits reversible.** The domain handler marks the view changed. The workspace checkpoints an owned library snapshot together with its named effect bindings. A continuous adjustment uses [gesture capture](../internal/smsengine/gui/editor/sound/numbers.go) and records a single edit on release. Preview work belongs to the session and ends on navigation.
5. **Check the project workflow.** Run the [module tests](../internal/smsengine/gui/editor/sound/module_test.go) and [workspace transactions](../internal/smsengine/gui/editor/project_history_test.go). On a temporary project, duplicate the first step, undo, verify that the original sequence returns, redo, save and reopen the project. Leave Sound during loop preview and check that playback stops. See the [desktop evidence and exceptions](milestones/62-sound-contracts.md).

When an operation spans editors, follow [Tiles → Import](milestones/110-editor-operations.md#coordinate-multiple-editors). The workspace supplies unsaved assets and typed inputs to [ReviewArtwork](../internal/smsengine/gui/editor/project/import.go). It draws the returned preview, revalidates before committing and owns the combined undo entry. Keep reusable conversion and placement rules in ROMKit. Test the plan without a window and the transaction in the workspace.

### Workspace configuration

The Map toolbar owns its title, title inset, ordered Undo, Redo, Grid and Select controls, and allow-listed actions (`map.undo`, `map.redo`, `map.toggle_grid`, `map.tool.selection`). The [Map module](../internal/smsengine/gui/editor/maps/bindings.go) registers these actions and the generated tool rail commands. Add panel factories with the [shared contract](../internal/edit/panels.go). Route each pointer stroke through the [gesture lifecycle](milestones/59-map-tool-lifecycle.md) after converting the cursor to editor coordinates. The Map workspace sets the shared canvas and tile-picker grid color with an `#RRGGBBAA` value, configures canvas and tile-picker initial zooms from 1× to 8×, and declares workspace regions. Edit its ordered `tool_rail` entries to change Map mode labels or placement. The Emulator toolbar supports ordered buttons, separators, flexible spacers, reusable groups, inline groups, local references, alignment, spacing, padding, and the shared icon-only format. References resolve during generation, so runtime layout consumes a flat ordered item list. [Theme source](../internal/frontend/ui/theme.yaml) · [Toolbar sources](../internal/smsengine/gui/editor/emulator/ui/toolbar.yaml) · [Map toolbar](../internal/smsengine/gui/editor/maps/ui/toolbar.yaml) · [Shell source](../internal/smsengine/gui/editor/shell/ui/workspace.yaml) · [Map workspace source](../internal/smsengine/gui/editor/maps/ui/workspace.yaml) · [Map inspector source](../internal/smsengine/gui/editor/maps/ui/inspector.yaml) · [Visual verification skill](../.agents/skills/verify-toolbar-visual/SKILL.md)

Sprites, Animations and Entities reference the same [library actions](../internal/smsengine/gui/editor/actorview/ui/library.yaml). Reorder whole entries in `library` for the common asset actions. Sprites displays the library icons above the project cards. Animations pairs the shared Create icon with the `generate` control beside the sprite picker. The two targets share a one-pixel divider and use the same ordered sprite selection. Its centered toolbar starts with Undo, Redo and Grid, followed by the remaining library actions and the animation tools. Use `AnimationToolbarCount()` for shared bounds and supply an `icon` and `hint` for every tool. Entities keeps its labeled list. For Sprites and Animations, `inspector` and `sections` name the expansion headers (two for Sprites, three for Animations), `mode_hint` describes the rail action, `search` labels the browser field, `group_search` labels the group-name field in Sprites and `controls` determines order within each [control group](../internal/smsengine/gui/editor/actorview/layout.go). Sprites places Groups and Tiles in the inspector, Fit and Edit in the canvas header, Snap, Move pose and Select parts after Grid, and Save sprite beside the common browser actions. Keep header, browser and toolbar hit tests outside the inspector clip.

Animations uses the [card layout](../internal/smsengine/gui/editor/actor_browser.go) for the bottom sprite list. Both halves of Create require an explicit pose selection. Keep the arrow available for editing an existing sequence when no new animation slots remain. Keep source IDs and their ordering independent of the sprite document, sequence selection and explorer filter. The view title labels the searchable expansion above the three property sections. It shares their scroll position and clip. Reserve timeline space and expose frame controls only with an open sequence. Closing stops playback and changes view state only. In the [inspector YAML](../internal/smsengine/gui/editor/animations/ui/inspector.yaml), `controls` orders transport and property actions within their groups. The picker status, timeline preview and release use the same [drop targets](../internal/smsengine/gui/editor/animations/drop.go). Keep frame moves insertion-only. Use `tools`, `generator`, `collection` and `eventfields` for the toolbar and modal controls. Register each action once in its group. The [shortcuts](../internal/smsengine/gui/editor/animations/ui/shortcuts.yaml) belong to the animation view. Run the existing UI generator after changes.

The [timeline geometry](../internal/frontend/interaction/timeline.go) is shared by input and drawing. Keep transient selections, drags and playback in view state. The [animation editor](../internal/smsengine/gui/editor/animations/track.go) commits completed edits through actor history. See the [architecture and format notes](reviews/sprites/animation-workspace/review.md).

The [sprite board](../internal/smsengine/gui/editor/sprites/canvas.go) projects effective offsets for both input and display. [ROMKit](../internal/romkit/actor/stamp.go) checks whole footprints and rebases edited parts, not previewed assets. Entities uses a single ordered inspector. Each action must occur exactly once in its group. Animation timeline buttons use the shared `ui.IconOnly` format and require an `icon` and a `hint`. The `play` action switches to `active_icon` and uses `active_label` in its hover hint during playback. Set `scrollbars: false` inside a view’s `canvas` to override the shared default for that view. The signed coordinate system, frame timing, graphic choices, and reference checks remain in Go.

Tiles and Sprites share [document tabs](../internal/frontend/ui/document_tabs.go). Each editor owns stable asset IDs, cameras and dirty comparisons. The [sprite tabs](../internal/smsengine/gui/editor/sprite_tabs.go) follow creation, deletion and history restores. [Save sprite](../internal/smsengine/gui/editor/project/sprite.go) merges one sprite into the disk manifest. A partial save can combine edits from different history positions, so compare the actor library with the saved contents until the next project save.

## Package boundaries

- [`internal/frontend/interaction`](../internal/frontend/interaction/input.go) handles shortcut matching, text editing, wheel gestures and pan capture without Ebitengine. Test behavior by supplying an `interaction.Input` value. Use window coordinates for the cursor and convert to local coordinates in each view.
- `internal/frontend/ui` owns shared visual tokens, layout helpers, controls, drawing and [desktop input sampling](../internal/frontend/ui/input.go). The workspace calls `ui.ReadInput()` once per focused update and passes the snapshot to the active editor. Use the snapshot for input handling and the generated bindings for labels. It depends on Ebitengine and Go image/text types; it does not own SMS hardware, project data, or editor workflows.
- [`internal/playback`](../internal/playback/session.go) owns the shared session lifecycle, frame pacing, controller composition and audio queue. Run its tests without a display. The machine owns emulated time.
- [`internal/frontend/ebiten`](../internal/frontend/ebiten) implements the playback host. It samples physical controls and focus, uploads frames, and manages the audio device. Its window loop is used only by the standalone player.
- `internal/frontend/tilepreview` draws tile and sprite artwork for Tiles, Map and actor views. It reads ROM kit graphics data and leaves edit decisions to the requesting editor.
- `internal/command` and `internal/edit` supply display-free command registration, panel factories, gestures and history. Each editor binds these contracts to its own session.
- [The editor host](../internal/smsengine/gui/editor/editor.go) routes project actions, history, input and drawing. Its [view contract](../internal/smsengine/gui/editor/view/editor.go) defines activation, deactivation, update and drawing. Use the supplied window coordinates and content bounds to convert input to local coordinates.
- [Tiles](../internal/smsengine/gui/editor/tiles), [Sound](../internal/smsengine/gui/editor/sound) and [Palettes](../internal/smsengine/gui/editor/palettes) own their controls and interaction state. The host coordinates changes that affect multiple assets.
- [Sprites](../internal/smsengine/gui/editor/sprites), [Animations](../internal/smsengine/gui/editor/animations) and [Entities](../internal/smsengine/gui/editor/entities) share [actor state](../internal/smsengine/gui/editor/actorview) and one set of library controls. Animations is a mode of Sprites. The [sprite canvas](../internal/smsengine/gui/editor/sprites/editor.go) uses the same part hit test for selection and read-only hover coordinates in the canvas status strip. Both tabs use the same lifecycle adapter.
- [Map](../internal/smsengine/gui/editor/maps) owns rooms, layers, selection, scene preview, [panels and tools](../internal/smsengine/gui/editor/maps/bindings.go) and room history.
- [Shell](../internal/smsengine/gui/editor/shell) owns navigation, shared geometry, dialogs and toolbar presentation. [Log](../internal/smsengine/gui/editor/logs) handles diagnostics, filtering, text selection and clipboard actions.
- [Project](../internal/smsengine/gui/editor/project) handles project files and builds without a display. The [host](../internal/smsengine/gui/editor/assets.go) prepares replacement views and coordinates saves. [History](../internal/smsengine/history) coordinates undo and redo across assets without a display. The [GUI adapter](../internal/smsengine/gui/editor/history.go) maps tabs to documents, captures snapshots and prepares restores. Keep keyboard, mouse and text focus checks in the host. For a drag, call `Begin` once before the first edit and `Finish` after release. Call `Cancel` when the editor discards an unfinished gesture.
- The [Emulator tab](../internal/smsengine/gui/editor/emulator) pauses the current player when leaving the tab. The project retains the built ROM and player. The [standalone player](../internal/smsengine/gui/play.go) has its own window lifecycle.

Read [Architecture](architecture.md) before changing the boundary between host frontend services and emulated hardware. Follow [ROM provenance](../testdata/roms/README.md) when a verification task uses ROM data.

## Tokens and typography

Use `ui.DefaultTheme()` for application chrome and semantic theme colors for controls. Use the dimensions in `ui/draw.go`, `ui/panels.go`, and `ui/toolbar.go` for buttons, margins, panels, and toolbars. Use the named font roles in `ui/typography.go`; do not introduce local font sources or sizes for standard workspace controls. Hardware palettes and authored asset colors remain editor or emulator data, not frontend theme tokens.

Use the shared button drawing functions for text buttons and both toolbar button formats. Keep labels and icons in the button's supplied bounds. Check the rendered button, its hover state and its hit region in the owning editor.

Every button and control needs a floating label. Give icons an action name and explain the effect of labeled controls. Set `hint` alongside `label` in shell navigation and actions, actor controls, Sound actions, Tiles modes and supported Tiles control groups. For custom controls, call `ui.Hint` after drawing the control with the same clipped image and hit bounds. Use `ui.SectionHint` for collapsible headers. The workspace draws one hint after the active surface and dialogs. Check disabled controls, overlapping menus and both window sizes.

## Layout and surfaces

Build a workspace from `ui.LayoutFrame`, `ui.WorkspaceBody`, and shared layout helpers. Use `ui.LayoutStack` for ordered fixed or flexible children, `ui.LayoutSplit` for two panes, and `ui.LayoutGrid` for row-major cells. Flexible stack children share the remaining space up to their maximum; when the parent is too small to honor every minimum, regions shrink to stay inside its bounds. Build-time layout YAML accepts `stack` and `split` definitions with horizontal or vertical axes and fixed/flexible region constraints, or `grid` definitions with row and column counts. Definitions may set a gap, scrollbar gutter, and whether the region is scrollable; generated records can be passed to shared geometry helpers without parsing YAML at runtime. The Map workspace uses its generated body stack to order the optional rail, flexible canvas, and resizable inspector, and its gutter reserves space for the canvas scrollbars. Other workspaces can use `ui.LayoutColumns` or `ui.LayoutWorkspaceRegions` while they migrate. Shared rail, asset-list, inspector, and gap dimensions are generated from the theme YAML at build time. Use `ui.LayoutEditorToolbar` for the secondary toolbar. `ui.EditorToolbar` positions standard buttons, centered groups, fields, Zoom, and Grid. Vertical rails center their controls across the width; horizontal bars center them across the height.

### Shared editor canvas

The [canvas component](../internal/frontend/ui/canvas.yaml) defines the frame, padding, header, status line and optional scrollbars. [Tiles](../internal/smsengine/gui/editor/tiles/ui/modes.yaml) and [Map](../internal/smsengine/gui/editor/maps/ui/workspace.yaml) reference `editor_canvas` and supply their own content. Both compile to `ui.EditorCanvas`. Generator uses this frame for the 32 × 24 draft. Its [inspector](../internal/smsengine/gui/editor/tiles/generation_inspector.go) uses shared expansion panels for Tile, Variations and Preview. Keep sample ground separate from the [stored artwork](../internal/romkit/assetgen/sheet.go).

```yaml
canvas:
  component: editor_canvas
  content: tile_canvas
```

Use `map_canvas` for Map content. Set `scrollbars: false` in the component definition to disable scrollbars by default. To override one instance, place `scrollbars` beside `content` in its canvas block. Disabled bars reserve no space. Panning remains available. The component resolves its dimensions from the [theme](../internal/frontend/ui/theme.yaml). Its `scrollbar_gutter` reserves up to 128 logical pixels on the right and bottom. Only overflowing axes show a thumb.

Use `CanvasDefinition.Layout` for panel geometry, `CanvasPanel.Viewport` for hit testing and the clipped surface from `Theme.DrawCanvas` for artwork. Use `CanvasPanel.Content` to calculate the artwork position, limits and bars. Pass the bars to `CanvasScroll.Update` before painting and draw them with `Theme.DrawCanvasScrollbars`. Keep separate `ui.CanvasPan` and `ui.CanvasScroll` state per editor.

For overlays such as [transparency and padding](../internal/smsengine/gui/editor/import_origins.go), keep source coverage in the review and the toggle in the view. Equal palette indices can come from different sources. Reuse the indexed viewport and preserve the underlying grid for picking and saving.

When two views show the same crop, follow [Original and Indexed](milestones/113-artwork-comparison.md#one-canvas-at-both-sizes). Reserve space in `CanvasPanel.Header` for the view buttons and leave the viewport intact. Share pan and zoom. Draw from the reviewed images and keep view selection out of the recipe. Disable editing in the read-only view for clicks and keyboard input alike.

For an embedded editor with a fixed logical canvas, use `ui.FitSurface` to calculate its destination and `Surface.Local` to map pointer input back to editor coordinates. Draw and input should use the same surface transform. Clip content to its viewport before drawing scrollable content.

## Controls and input

Use `ui.Dropdown` for shared selection menus. The editor owns its option values and selection state; use `Trigger`, `Row`, and `RowAt` for geometry and `Theme.DrawDropdown`, `DrawDropdownOption`, or `DrawDropdownCheckbox` for rendering. Use `ui.NewDropdown` to center the trigger in its slot. Reserve `ui.DropdownTriggerHeight` for the trigger, which matches the square toolbar buttons. Options use `ui.DropdownRowHeight`.

Use `Theme.DrawCheckbox` and `Theme.DrawStepSlider` for standard controls. Sliders map pointer positions with `StepSlider.StepAt`. `interaction.Input.CanvasWheel` separates vertical and horizontal scrolling from Ctrl/Command zoom, while `CanvasPanel.Content` and `CanvasScroll` provide scrollbar geometry and drag capture. Use the shared `Scrollbar` for panels and text views.

Use one `ui.PanelState` per configured panel instance. `Layout` supplies header, body, resize, and scrollbar bounds; `Update` captures collapse, resize, scrollbar drag, and wheel scrolling before child controls. `Theme.DrawPanelSurface` draws the shared header and body using configured colors. Keep the panel state in its owning workspace so reused definitions remain independent.

For expandable inspector sections, use the [shared expansion component](../internal/frontend/ui/expansion.go) based on [Tiles → Import](images/frontend/import-1160.png). Compute the scroll extent with `ui.ExpansionHeight`, use `ui.LayoutExpansion` for both drawing and input, and call `theme.DrawExpansion` before drawing controls in `Content`. The workspace owns the open state and handles clicks inside `Header`. Give the header a `theme.Control` fill and the expanded body a darker `theme.Background` fill against the surrounding `theme.Panel`. The component reserves `ui.PanelPadding` above and below the content. Pass only the content height and leave `ui.PanelButtonGap` between sections. Collapse removes the body and its padding from both drawing and scroll extent. Keep the footer outside the scrollable area. Check the [narrow view](images/frontend/import-848.png) and [section geometry](../internal/smsengine/gui/editor/import_layout.go).

Declarative panel children refer to typed binding IDs. Binding field paths are validated identifiers, never expressions; the workspace registers explicit Go adapters for values that can be read or edited. A checkbox requires an editable boolean value binding; a dynamic label can use a read-only string or numeric value. `visible_when`, `enabled_when`, and `selected_when` reference read-only boolean predicate bindings. Integer collection bindings expose available Map tiles, and an editable integer selection references such a collection with `options`. Clicking a tile in the Map picker writes the selection through its typed adapter. The Map adapters expose selected tile/transform values and whether tile data is available.

Use `type: text_input` for a single-line editable field. Give it a `label`, an editable string value `binding`, and a `max_length` in characters. Set `placeholder` for the hint displayed when the field is empty and unfocused. Define visibility and enabled conditions with `visible_when` and `enabled_when`. Use [ui.EditTextInput](../internal/frontend/ui/text_input.go) with the same bounds as DrawTextInput. Ctrl+A selects the existing value. Use TextInputPointer before custom text grouping, as in Tiles search. The shared `interaction.TextInput` handles focus, typing, navigation, and the blinking caret. The owning workspace supplies the value and any domain-specific character validation.

Use `checkbox_group` when several checkboxes share a section title. Put the title in the group’s `label`, choose a generated typography token with `title_font_size`, and set `title_bottom_margin` in logical pixels. Define the checkboxes in its ordered `children`; the group owns both the heading and its controls.

Use the [shared group browser](../internal/smsengine/gui/editor/groupgrid/grid.go) for thumbnails in Tiles, Map and Sprites. The [sprite source](../internal/smsengine/gui/editor/sprites/groups.go) clips the shared grid to whole visible rows and includes pose-only groups. Resolve parts in [ROMKit](../internal/romkit/actor/stamp.go), never in thumbnail code. The default is seven columns in all three workspaces, including both Sprites sources. Use `groupgrid.PreferredHeight` once when reserving space for the grid. It distributes two thirds of the spare width across the columns, leaving the scrollbar clear. Zoom changes the column count; clipping only changes visible rows. Set the default columns and rows with `group_grid_columns` and `group_grid_rows` in [theme.yaml](../internal/frontend/ui/theme.yaml). Use [PreviewBounds and SearchBounds](../internal/smsengine/gui/editor/groupgrid/controls.go) for the split picture and details, followed by the workspace actions and the Find group row with its icon-only Grid toggle. The browser owns filtering, visible rows, scrolling, pointer-anchored zoom, cached pictures and borders. Each workspace supplies its group list and selection action. Both sprite sources use Map’s [tile-set dropdown](../internal/smsengine/gui/editor/view/filter.go) with separate selections. Only Groups has a text field, which matches group names. Tiles uses project slots in catalog order, not sheet coordinates. Mark the pictures dirty after changes to artwork or group membership.

Use [Sprite.Place](../internal/romkit/actor/stamp.go) for both the preview and commit. The editor snaps the anchor first. Only identical top-left offsets replace a part. A partial overlap adds a separate part. A press on a part waits for release so dragging can move it safely. After a successful group creation or stamp, [editPlaced](../internal/smsengine/gui/editor/sprites/selection.go) consumes the source and selects the added and replaced indices. Keep selection membership in editor history and out of the project file. Share the dashed selection icon and Shift+M convention with Tiles. [MoveParts](../internal/romkit/actor/stamp.go) validates all moved footprints before release commits the pose. [Preview colors](../internal/smsengine/gui/editor/sprite_palette.go) default to Map slot 1. Clear temporary palette IDs on mode and tab changes.

The Map inspector declares section order and default collapse state in `sections`. Brush and Visibility accept `collapsed: true`. Collapsing Brush hides its preview, palette choices and picture browser. Split the preview evenly between artwork and group details. Keep the Visual paint target, priority and transforms on the top toolbar while painting. Use the palette row for Placement colors, the Palettes shortcut and Skip blanks. Pair the set filter with Find group and wrap the row in narrow inspectors. Palette assignments belong to the Palettes workspace. Use `ui.EditorToolbar.CenteredButton` with `ui.IconOnly` for shared sizing and hit bounds. Use `paint_targets` for the layer icon order. Each target supplies a descriptive `label` for the Brush tooltip and a `selection_label` for Select. Use `brush_attributes` for the two attribute headings, values and corresponding hover hints. Each `brush_controls` entry uses its action ID as the icon name and supplies a tooltip. The `tileset_controls` list defines Grid beside Find group and Skip blanks beside the palette shortcut. Use `priority_filters` for Priority art choices. The `tool_inspectors` entries for `environment`, `entities` and `select` order sections by ID. Set `height` for the expanded body, `collapsed` for the default state and `controls` for ordered action IDs, labels and supported icons. The generator checks the registered IDs, minimum heights and input bindings in [map_tools.go](../internal/uigen/map_tools.go). Select uses the same `brush_controls` and `brush_attributes` as Visual. The two tools remember their own targets. Search fields and position drafts use the panel's bound `text_input` children. Group search, scrolling, brush values, and changes to section state stay in Go. The Visibility expansion preference is stored in the user's application settings.

Process interaction in the editor's Update path and render the resulting state in Draw. Route input in a clear order: modal first, focused text entry next, toolbar and panel controls before the canvas. While a dropdown, scrollbar thumb, slider, or drag operation owns the pointer, prevent the same event from editing content underneath it. Workspace shortcuts must yield to text fields and modal dialogs.

## Dialogs and status

Use `ui.ConfirmDialog` for confirmation flows. The owner supplies the title, message, and confirmation label, then handles `DialogCancel` and `DialogConfirm`. While open, the modal owns pointer and keyboard input; Escape cancels and Enter confirms. Do not duplicate dialog geometry or action handling in an editor.

Use `ui.StatusBar` to show operation context, progress, result severity, unsaved state, and loaded-ROM state. Keep status presentation in the shared component and derive its fields from the owning workspace or editor state.

## Workspace composition

The workspace shell owns navigation, global actions, the secondary toolbar, status, and top-level focus and modal routing. Each panel owns its local state and interaction. Keep project loading and saving in the shell. Keep undo/redo connected to the active editor's history and keep actions scoped to that editor.

When adding a workspace panel, use this sequence:

1. Add its tab value and visible label to the workspace navigation in `internal/smsengine/gui/editor/workspace.go`.
2. Create and initialize the editor in the workspace open path. Keep project loading, saving, and edit state in the owning editor package.
3. For fitted surfaces such as Sound, implement the `embeddedView` contract in `internal/smsengine/gui/editor/shell.go`: logical layout, scaled drawing, secondary-toolbar drawing and clicks, and pointer updates. Otherwise route its editor-specific draw and input functions in `internal/smsengine/gui/editor/draw.go` and `workspace.go`.
4. Add its toolbar and history layout in `internal/smsengine/gui/editor/editor_toolbar.go`. Use the shared history buttons and connect them to the editor's own undo/redo state when supported.
5. Route text focus, modal state, transient drag cleanup, and status through the workspace shell. Check that a modal or focused field captures shortcuts and pointer input before the canvas.
6. Link the panel in the [component catalog](frontend-catalog.md) when it introduces a shared pattern. Verify it in the workspace.

Use `internal/smsengine/gui/editor/shell.go`, `draw.go`, and `editor_toolbar.go` together as the shell integration example. The Sound panel is a canonical `embeddedView`; Map and Sprites demonstrate workspace-owned canvases.

The [panel tests](../internal/frontend/ui/panels_test.go) demonstrate independent collapse, resize and scroll state. Use the [workspace checks](../CONTRIBUTING.md#verify-shared-controls) to test the production layout.

## Map configuration example

Use Map as the reference for a workspace that combines a specialized Go canvas with declarative controls. Edit the [Map view](../internal/smsengine/gui/editor/maps/ui/view.yaml) to change the tool rail order and labels or enable the rail, secondary toolbar, inspector and bottom panel. Use `empty_map` to set the message and creation button label for projects without a map. The application toolbar and status bar come from the shared shell. [Map workspace](../internal/smsengine/gui/editor/maps/ui/workspace.yaml)

The horizontal body stack defines the rail width, canvas constraints, and initial inspector width in logical pixels. The trailing inspector starts within the panel's configured width limits and can be resized during editing. The shared canvas component handles scrollbar spacing. [Map body layout](../internal/smsengine/gui/editor/maps/ui/layout.yaml)

The toolbar definition supplies the title, history, Grid and contextual Select controls. **Shift+M** invokes the same selection command as the toolbar icon. The [Project maps browser](../internal/smsengine/gui/editor/maps/browser.go) uses stable room IDs for [open views](../internal/smsengine/gui/editor/maps/tabs.go). Closing a view keeps the room and history. The inspector definition supplies section order, controls, and typed bindings. Regenerate and rebuild after editing any of these files. [Map toolbar](../internal/smsengine/gui/editor/maps/ui/toolbar.yaml) · [Map inspector](../internal/smsengine/gui/editor/maps/ui/inspector.yaml)

## Toolbar button formats

Use `ui.LayoutWorkspaceToolbar` for the secondary bar below application navigation. Every workspace button in this bar uses `icon_only`, including Undo and Redo. Use the same bounds for clicks and drawing. Provide the action name on hover. Application navigation, global actions and labeled side rails retain `icon_name`. Titles, dropdowns and overflow menu rows retain their text.

Keep the same format when entering a temporary tool such as [Import](images/frontend/import-1160.png) or [Crop](images/tiles-import-crop.png). Pass the toolbar's format to [the renderer](../internal/smsengine/gui/editor/tiles/toolbar.go) so the drawn icon and hit target agree.

Use `icon_name` for the default icon above a visible name (76 × 50 logical pixels). Use `icon_only` for a centered icon in a square (36 × 36). Both formats use the same 18-pixel icon area, button states and tooltip descriptions. The [theme](../internal/frontend/ui/theme.yaml) sets `button_width`, `button_height` and `icon_only_button_size`. Use `ButtonFormat.Size` for layout and `Theme.DrawToolbarButton` for drawing. The existing `Theme.DrawIconButton` uses `icon_name`.

## Independent drawing in Tiles

Keep one shared Brush size for Pencil, Line and Eraser in the editor session. Use the same square bounds for hover and every interpolated point. Apply the selection mask to each covered pixel and commit the complete stroke on release. A size change must leave project history and saved assets untouched.

Pass the image and drawing settings to ROMKit’s [ImportSheet](../internal/romkit/artwork/convert.go). ROMKit owns pattern matching and reuse. Tiles displays the returned artwork and usage estimates without choosing an optimization strategy.

Resolve artwork by set and cell in Tiles, including group pictures, browser cards and resize previews. Keep both ink banks independent of hover. Show the occupied slots in Painting. Use the same BrushInk decision for hover and drawing. **Tile colors** owns set and selected-cell assignments, usage counts and the optional overlay. **Selection** reports the selection. Keep the Library comparison view-only and count changed cells at their actual pixel indices. Import and publication use the same [portable pair](rom-development/14-kit-tooling-and-asset-contracts.md#tile-set-sheets). Map renders game slots and can preview an explicit copy. Keep conversions in ROMKit and commit the reviewed copy through workspace history.

The **Background** and **Sprite** buttons in the sheet header select a per-tab preview. Use the assigned slot and all 16 inks in Background. In Sprite use palette 1 and show ink 0 as a checkerboard everywhere, including the inspector. Keep assignments intact, including while drawing. A preview change never marks a project dirty or enters Undo history. Only the explicit **Sprite artwork** import option reserves index 0 during conversion. Keep that rule in [ROMKit](../internal/romkit/artwork/convert.go).

**A drawing operation changes only the pixels it targets.** Identical, flipped, rotated or blank cells remain independently editable. Rendering optimizations must never change what the artist can edit. This rule applies to every tool, clipboard operation, import, library round trip and future control.

- Keep one displayed 8 × 8 block per sheet position during a gesture. Commit its final pixels once through [ROMKit](../internal/romkit/tile/sheet_edit.go). A cancelled gesture changes nothing. The user never needs to identify a pattern, detach a cell or approve a shared write.
- Tiles owns drawing and group definitions. Map owns placement of saved artwork. Use the [Map brush](../internal/smsengine/gui/editor/maps/placement.go) for whole sets and named groups. Import keeps its own destination preview.
- A named group describes a rectangle. Two groups overlapping the same position see the same artwork. Two positions with matching pixels stay independent. Repeated Map placements follow their source position.
- Save preserves artwork and references. Report potential reuse separately from project-wide costs. Compute hardware slots in the [export view](../internal/romkit/rombuild/sheet_export.go). Keep capacity warnings out of the gesture path.
- For each editing control, test a repeated, transformed pattern with an untouched neighbor. Compare the complete displayed pixel matrix against the intended edit, then check one-step Undo, Redo, Save, reopen and discard. Test placement and exported rendering when references change. See the [decision and evidence](milestones/115-independent-drawing.md).

## Tile Editor mode configuration

Use [controls.yaml](../internal/smsengine/gui/editor/tiles/ui/controls.yaml) to change the tool format, gap, separator spacing, control captions and ordered button groups. The default `icon_only` format keeps tools compact. Mode toolbar items can give a short `name` for display under the icon. The full `label` remains available on hover. Tiles uses `CompactToolbar.Rows` to wrap before a group marked by a separator. Keep each group within the minimum workspace width. Measure the additional height before laying out the canvas and reuse the same row positions for drawing and input. Move complete entries within a group. Keep each registered ID exactly once. The [browser toolbar](../internal/smsengine/gui/editor/tiles/ui/browser.yaml) and tile context menu have independent orders. The history group supplies labels and positions for workspace Undo and Redo. The generator rejects unsupported actions and matches each view to its registered components.

For example, move the entire `lock` entry above `random` in `groups.seed` to put Lock first. Regenerate and rebuild to apply the change. Numeric pixel values, available asset types, selection state, shortcut dispatch and editing behavior come from Go.

Set `default_mode` to `editor`, `generator`, or `library`. The ordered `modes` list gives each registered mode its rail position, label, icon, canvas, and inspector. Each mode can reserve a bottom browser. Use the [toolbar lists](../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) for action IDs, compact icons, tooltip labels, separators and optional `hidden: true`. The [inspector](../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) `sections` list controls palette inspector labels and initial collapsed states. Set `transform_panel.visible` to show companion controls at the end of the inspector. Regenerate with `go generate ./internal/smsengine/gui/editor/tiles` and rebuild. [Tile Editor mode YAML](../internal/smsengine/gui/editor/tiles/ui/modes.yaml)

Use the shared `editor_canvas` frame for all three Tiles modes. Editor and Library both mount `tile_browser`. They share Fit, Grid and Edges through [toolbar YAML aliases](../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) and a [common guide renderer](../internal/smsengine/gui/editor/tiles/canvas.go). Keep the commands and visibility settings scoped to each mode. Add sources through [sheetSource](../internal/smsengine/gui/editor/tiles/sheet_browser.go) so card layout, search, hit testing, arrow navigation, wheel behavior and resize limits stay together. Keep separate browser state per source. Editor opens tabs. Library selection updates a read-only preview, and only an accepted import opens a project sheet.

Generator and Library share [preview navigation and expansion layout](../internal/smsengine/gui/editor/tiles/preview_controls.go). Keep preview fitting, inspector content and copy operations in their owning mode. The [Library canvas](../internal/smsengine/gui/editor/tiles/library_preview.go) resolves clicks by sheet position, then uses the referenced pattern for the selected tile’s color warning. Only the small card texture can be downsampled. The selected sheet keeps native pixels for zoom.

## Emulator, Log and dialogs

Edit the [Emulator view](../internal/smsengine/gui/editor/emulator/ui/view.yaml) or [Log view](../internal/smsengine/gui/editor/logs/ui/view.yaml) and run `go generate ./internal/smsengine/gui/editor` before rebuilding. The Emulator uses the existing `emulator_actions` toolbar and `playback` view. Its padding and empty message are configurable. The Log view binds a dropdown to `log.severity`. Set `log.filter.multi_select` to `true` for independent checkboxes or `false` for a single choice that closes the menu. Keep one option for each of `trace`, `debug`, `info`, `warning` and `error`. The options can be reordered and relabeled. Set `default` to one of those IDs or `all`. The separate `all_label` controls the first row, which toggles all levels in multiple-selection mode and restores all levels in single-selection mode. Each selected ID matches exactly one severity.

For other dropdowns, set `ui.Dropdown.MultiSelect` to render checkbox rows with `DrawDropdownOption`. The owning view manages selection state and when to close the menu.

The [shared browser](../internal/smsengine/gui/editor/file_browser.go) handles directory traversal and file filtering for Open folder and Import when the desktop chooser is unavailable. Keep project replacement and image conversion in the callers. The folder dialog binds a shared `text_input` to `workspace.folder`. The [shell dialogs](../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) also define the discard prompts. Tiles and Sound define their own removal prompts in [Tile dialogs](../internal/smsengine/gui/editor/tiles/ui/dialogs.yaml) and [Sound dialogs](../internal/smsengine/gui/editor/sound/ui/dialogs.yaml). Include exactly one `{selection}` in the Tiles removal message or one `{effect}` in Sound. Run `go generate ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor/sound` after editing those prompts. Verify generated files with `go run ./internal/uigen -all -check`.

## Sound Editor configuration

The generator compiles [Sound workspace](../internal/smsengine/gui/editor/sound/ui/workspace.yaml) into the shared Sound view. In [layout.yaml](../internal/smsengine/gui/editor/sound/ui/layout.yaml), set `inspector_width` (320–400) and `browser_height` (100–150) in logical pixels. Reorder complete entries under `modes`, `editor.toolbar`, `generator.toolbar`, `effects`, `steps` or `candidates`. Keep each action exactly once in its group. The Generator toolbar supports preview, zoom, fit and Back. Its `candidates` group orders `batch`, `save_batch` and `insert` in the inspector. The [candidate view](../internal/smsengine/gui/editor/sound/cue_view.go) keeps the preview selection and zoom separate from the local editor. It reuses the editor’s timeline and bottom cards. Inserting a candidate changes only the local project. The workspace owns project storage and history.

The timeline uses `tone_1`, `tone_2`, `tone_3` and `noise` from [theme.yaml](../internal/frontend/ui/theme.yaml). Regenerate with `go generate ./internal/frontend/ui` after palette edits. Each step supplies one time interval for all four tracks. The editor caches effective channel state until an edit or effect switch.

The [Sound library inspector](../internal/smsengine/gui/editor/sound/library_view.go) uses `library.tabs` for Browse and Publish and `library.actions` for preview, import and publication. Its two `text_input` bindings are `sound.search` and `sound.publication`. The shared [asset library](../internal/romkit/assetlibrary/library.go) writes immutable snapshots using the same name conflict handling as Tile Sets. Only the Publish tab writes shared effects. Browse filters the published effects in `sound-effects/` by name.

The editor toolbar registers `preview`, `restart`, `loop`, `step`, `from` and `channel`. The track headers use the `mute` and `solo` labels. [PreviewMix](../internal/romkit/sound/preview.go) applies an atomic output mask after PSG state advances. [Audition](../internal/smsengine/gui/editor/sound/audition.go) uses the player position and cumulative sample boundaries. It advances a private stream off the UI thread for selected ranges. The [waveform cache](../internal/smsengine/gui/editor/sound/waveform.go) keeps up to 16,384 peak pairs per visible or selected effect and renders from immutable steps. Zoom and scrolling reuse the same samples.

The removal prompt uses one literal `{effect}` placeholder for the selected name. Sound preview, PSG channel values, generated roles and styles, numeric input and responsive layout calculations remain in Go. Run `go generate ./internal/smsengine/gui/editor/sound` after edits and rebuild.

## Verification

Use the [frontend verification skill](../.agents/skills/verify-frontend/SKILL.md) to select focused headless tests, [import checks](../CONTRIBUTING.md#check-ebitengine-dependencies) and desktop probes. Exercise the affected interaction at default and minimum supported sizes, including focus, modal routing, scrolling, drag capture, shortcuts, and clipping where relevant. Record the host, launch environment, behavior, and limits. Follow [Contributing](../CONTRIBUTING.md) for focused and integration checks.

The [workspace probe](../.agents/skills/verify-frontend/SKILL.md#tiles-and-import-references) compares Tiles and Import with the catalog. For an intentional change, explain which region changed and why, inspect the differences at both sizes and replace only the affected frames. See [reviewing a difference](milestones/112-frontend-checks.md#review-a-difference).
