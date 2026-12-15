# 108. Editor references and code ownership

[v1.18.0 roadmap](../roadmaps/v1.18.0.md#108-identify-visual-references-and-code-owners) · [Shared components](../frontend-catalog.md) · [Editor architecture](../architecture.md#sms-engine-editor-architecture)

## Visual review

These are captures of the same Pickup Room project at two window sizes. Open a capture at full size to judge text and control size. The maintainer accepted these references after reviewing the Import toolbar and expandable sections. Use the [illustrated catalog](../frontend-catalog.md#workspace-references) to find the implementation for each pattern.

| 1160 × 820 | 848 × 620 |
|---|---|
| ![Tiles with the full tool row and browser](../images/frontend/tiles-1160.png) | ![Tiles with an overflow menu and shorter inspector](../images/frontend/tiles-848.png) |

**Tiles** is the reference for an artwork editor. Keep the workspace tabs, contextual toolbar, mode rail, central drawing area and inspector in place. Include a bottom browser when the task involves choosing among assets. Preserve tool size and use overflow when the toolbar fills. The abbreviated browser actions such as **C** and **V** need a discoverability check before reuse.

| 1160 × 820 | 848 × 620 |
|---|---|
| ![Import with the Tile set and Palette sections](../images/frontend/import-1160.png) | ![Import with the name focused, stacked options and fixed footer](../images/frontend/import-848.png) |

**Tiles → Import** keeps the workspace visible while reviewing one source. Let the inspector scroll above **Preview**, **Cancel** and **Apply**. Keep the draft when the artist visits another tab.

**Review decisions.** Follow the Tiles editor for the secondary toolbar after file selection and in [Crop](../images/tiles-import-crop.png). Use 36 × 36 `icon_only` buttons with names on hover. Keep the navigation and left rail labeled. Give expanded inspector sections a darker body with space between the title and the first control. Collapse removes the body and its spacing. See the [layout](../../internal/smsengine/gui/editor/import_layout.go), [drawing](../../internal/smsengine/gui/editor/import_draw.go) and [geometry tests](../../internal/smsengine/gui/editor/import_tools_test.go).

| 1160 × 820 | 848 × 620 |
|---|---|
| ![Map with the Visual tool and Brush picker](../images/frontend/map-1160.png) | ![Map with the same zoom and a smaller viewport](../images/frontend/map-848.png) |

**Map** is the reference for tool-specific inspectors. Keep room and palette selectors on the toolbar. Put the brush picker next to the other brush options. Retain the artist's zoom during resize and allow panning through the smaller viewport. Check the remaining drawing area before reusing Map's wide inspector elsewhere.

| 1160 × 820 | 848 × 620 |
|---|---|
| ![Palettes with master colors, preview and project palettes](../images/frontend/palettes-1160.png) | ![Palettes with smaller swatches and more channel controls below the fold](../images/frontend/palettes-848.png) |

**Palettes** shows a custom center region within the artwork layout. Keep the color grid paired with a live preview and the browser below. At minimum size the first channel row is partially visible. The [inspector](../../internal/smsengine/gui/editor/palettes/inspector.go) scrolls independently. A clearer scroll indicator would make the remaining controls easier to discover.

| 1160 × 820 | 848 × 620 |
|---|---|
| ![Sound with a timeline, step inspector and effect browser](../images/frontend/sound-1160.png) | ![Sound with the entire timeline area scaled down](../images/frontend/sound-848.png) |

**Sound** is the reference for separating actions by scope. Step actions sit under the timeline and effect actions sit with the browser. Its [fitted surface](../../internal/smsengine/gui/editor/sound/view.go) also shrinks labels and targets. Treat this as an exception for the existing timeline. Prefer reflow, scrolling and overflow for new panels.

## Which code should change?

Start with the change in behavior. A new button position, a new way to invoke an operation and a new asset rule have different owners. These three examples exercise the [ownership table](../roadmaps/v1.18.0.md#108-identify-visual-references-and-code-owners).

### Move Grid in the Map toolbar

Move the complete `grid` entry in [toolbar.yaml](../../internal/smsengine/gui/editor/maps/ui/toolbar.yaml), keeping `map.toggle_grid` with it. The [manifest](../../internal/smsengine/gui/editor/maps/ui/workspace.yaml) selects the toolbar. Regenerate the [Go definition](../../internal/smsengine/gui/editor/maps/map_toolbar_config_gen.go) with [uigen](../../CONTRIBUTING.md#generate-and-check-the-ui).

The [drawing code](../../internal/smsengine/gui/editor/maps/view.go) and [ToolbarActionAt](../../internal/smsengine/gui/editor/maps/room.go) use the same [control bounds](../../internal/smsengine/gui/editor/maps/config.go). Leave the [command binding](../../internal/smsengine/gui/editor/maps/bindings.go) alone. It changes the view's grid visibility. The room data, history and saved project should remain untouched.

**Evidence.** In a disposable copy of `581ed7b`, moving Grid before Undo and Redo changed only the YAML and generated Go. At 848 × 620, the click moved from (464, 102) to (384, 102). The 848 × 480 area below both toolbars matched the original pixel for pixel before toggling, after hiding the grid and after restoring it. The [order test](../../internal/smsengine/gui/editor/maps/ui_config_test.go) and [command routing test](../../internal/smsengine/gui/editor/map_module_test.go) passed with the new order. The latter checks that the room stays clean and that text focus or another tab prevents the action.

### Duplicate a Sound step

The [timeline](../../internal/smsengine/gui/editor/sound/ui/timeline.yaml) declares `duplicate`. The [module](../../internal/smsengine/gui/editor/sound/module.go) registers `sound.step.duplicate` for Editor mode. An open confirmation or active gesture disables it. A second control for the same operation should invoke that command.

The [editor](../../internal/smsengine/gui/editor/sound/editor.go) passes the selected index to [InsertStepAfter](../../internal/romkit/sound/library.go), advances selection on success and marks the view changed. ROMKit copies the duration and clones channel updates. Keep any change to those copy rules in ROMKit. The workspace owns undo, redo and save points.

**Evidence.** [Domain tests](../../internal/romkit/sound/library_test.go) verify independent copies and rejection of an invalid index. [Module tests](../../internal/smsengine/gui/editor/sound/module_test.go) verify selection, independent sessions, disabled execution in Generator and restoration of encoded sound. [Transaction tests](../../internal/smsengine/gui/editor/project_history_test.go) cover undo and redo across a save and a conflicting binding.

### Import artwork and place it in Map

The [import view](../../internal/smsengine/gui/editor/import_layout.go) owns field locations. The [workspace](../../internal/smsengine/gui/editor/import.go) holds the draft and [assembles unsaved assets](../../internal/smsengine/gui/editor/sheet.go). The [converter](../../internal/romkit/artwork/convert.go) produces indexed artwork. [PlanImport](../../internal/romkit/tileset/plan.go) validates a private project copy and reports placement changes and capacity. The [CLI](../../internal/smsengine/cli/tileset.go) uses the same conversion and planning code.

Apply reads the source again and checks the new recipe and plan against the preview. The workspace prepares the Tiles restore before changing the room and records one Tiles history entry for both changes. A preview alone must leave the project and history unchanged.

**Evidence.** [Import tests](../../internal/smsengine/gui/editor/import_test.go) cover rejected placement, a changed source, cancellation, combined undo and redo, save and reopen. [CLI tests](../../internal/smsengine/cli/tileset_test.go) cover stale review and replay. These tests exercise both entry points separately. The earlier [M105 comparison](105-workspace-import.md) records export parity.

[Milestone 110](110-editor-operations.md#coordinate-multiple-editors) separated project review from form fields and scene rendering, then compared the saved result with the CLI.

## Capture and verification

Linux Xvfb, X11 EGL, a 1280 × 960 display and a disposable [Pickup Room](../../romkit/examples/gopickuproom/) project. The following setup launches the workspace in a graphical session from the repository root.

```sh
work=$(mktemp -d)
mkdir "$work/project"
cp -R romkit/examples/gopickuproom/cmd romkit/examples/gopickuproom/smsengine.json "$work/project/"
SMS_TILESET_FIXTURE="$work/scene" go test -count=1 ./internal/romkit/rombuild -run '^TestOrientationROM$'
go build -o "$work/smsengine" ./cmd/smsengine
XDG_CONFIG_HOME="$work/config" "$work/smsengine" project open --library-dir "$work/library" "$work/project"
```

Follow the [desktop launch guidance](../../.agents/skills/verify-frontend/SKILL.md#desktop) for the host. Visit Tiles, Palettes, Map and Sound at 1160 × 820, then repeat at 848 × 620. In Tiles → Import choose `$work/scene/orientations.png`, leave the default 32 × 24 target and resize back to 1160 × 820. This uses Pickup Room's palette. The [M105 reference](../images/tiles-import.png) uses a different project and size.

The automated session used xdotool and the [test picker technique](../../internal/smsengine/gui/editor/import_picker_linux_test.go) to supply the PNG. It exercised the running desktop app without testing the system file chooser. At minimum size, the Tiles overflow menu exposed Pixel grid, Tile boundaries and Swap colors. Scrolling the Palettes inspector revealed all three channels. Editing the import name disabled Apply until a fresh preview. Switching to Map and back retained the edited name and refreshed the preview. The footer stayed visible during scrolling. Cancel returned to Tiles and the manifest matched the original byte for byte.

After the review changes, the 1160 × 820 capture shows all three destination buttons. At 848 × 620 the Palette heading stays above the footer. The Crop and Cancel hover hints appeared over the correct controls. The [illustrated guide](../guides/smstile.md#import-artwork) uses the updated four-column preview and 16 × 12 pixel crop.

The dependency audit, generated file check and the following tests passed. Xvfb verified drawing and input routing. Physical display readability and audio were outside this check.

```sh
python3 .agents/skills/verify-frontend/scripts/deps.py
go run ./internal/uigen -all -check
env -u DISPLAY -u WAYLAND_DISPLAY CGO_ENABLED=0 go test -count=1 ./internal/uigen ./internal/command ./internal/edit ./internal/frontend/interaction ./internal/romkit ./internal/romkit/sound ./internal/romkit/artwork ./internal/smsengine/cli ./internal/smsengine/history ./internal/smsengine/gui/editor/project
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./internal/frontend/ui ./internal/smsengine/...
go vet ./internal/smsengine/gui/editor/...
```
