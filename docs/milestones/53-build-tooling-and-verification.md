# Milestone 53 — Complete build tooling and verification

[v1.9.0 roadmap and exit criteria](../roadmaps/v1.9.0.md#53-complete-build-tooling-and-verification) · [Component catalog](../frontend-catalog.md)

M53 builds on the completed [workspace migrations](52-workspaces-and-dialogs.md). The [roadmap](../roadmaps/v1.9.0.md#53-complete-build-tooling-and-verification) records the exit criteria and release acceptance items.

## Generation and validation

The [inventory](../../internal/uigen/catalog.go) maps [workspace modules](../frontend-guide.md#workspace-manifests) to the functions that compile them. Package generation, the GUI validation command and repository tests use the same inventory. The generator compiles every definition in memory and checks the shared UI and editor trees for unregistered YAML before updating changed outputs. Validation errors preserve the previous files. Filesystem failures during writing are outside this guarantee.

The [contribution guide](../../CONTRIBUTING.md#generate-and-check-the-ui) and scoped guidance for [frontend](../../internal/frontend/AGENTS.md), [workspace](../../internal/smsengine/gui/editor/AGENTS.md) and [editor](../../internal/romkit/AGENTS.md) changes describe the workflow. The single-file generator remains available for isolated toolbar variants.

## Recorded checks

- With DISPLAY and WAYLAND_DISPLAY unset, the generator tests, package regeneration and `go run ./internal/uigen -all -check` passed. Running the GUI wrapper without a display failed during GLFW initialization. It passed under Xvfb.
- [Regression tests](../../internal/uigen/catalog_test.go) cover stale output, invalid Sound bindings, unregistered files, corrected regeneration, duplicate shell IDs, repeated tabs and actions, and unknown shell icons.
- On MARCIO-DIAS with `EGL_PLATFORM=x11`, Xvfb and xdotool at 1160×820, a temporary checkout built the combined app and clicked Play in its original position. Reordering the Emulator toolbar YAML made check mode flag `ui_config_gen.go`. After regeneration and rebuild, clicking Play in its new position produced the expected missing-ROM diagnostic. A further spacing change and invalid `sound.unknown` binding failed generation. All generated files remained byte-identical. The previous executable reopened and Play still worked at its relocated position.
- The full suite passed under Xvfb (26 packages with tests), along with vet and builds of all four commands. The interaction check used a virtual display and an empty workspace.

## Actions, shortcuts and schemas

[Shortcut tests](../../internal/uigen/shortcuts_test.go) check binding conflicts and [action tests](../../internal/uigen/actions_test.go) check invalid parameters, unused groups and repeated actions. The shell routes keyboard and pointer input through the same handler. Modal dialogs and focused fields take priority, including the Map tile search. [Panel tests](../../internal/uigen/main_test.go) check Map adapter paths, types, access and references. Tile tool keys are scoped to the visible actions of each mode.

The [frontend guide](../frontend-guide.md#schemas-and-action-dispatch) describes the supported shortcuts, Play reset parameter and registration workflow. The shell and Emulator toolbar include draft-07 JSON schemas. Ajv 8.17.1 accepted both YAML sources and rejected an unsupported shortcut and a reset parameter attached to Build. The Go validator checks references and scope for every module. The [workspace schema](../../internal/smsengine/gui/editor/workspace.schema.json) now covers each editor manifest.

On MARCIO-DIAS under Xvfb and xdotool, Ctrl+S updated a temporary project's manifest. A rebuild with Ctrl+K assigned to Save left the modification time unchanged on Ctrl+S and updated it on Ctrl+K. The [toolbar probe](../../.agents/skills/verify-toolbar-visual/SKILL.md) passed baseline, label, icon, variant, order and spacing checks at 1160×820 and 848×620. The [playback test](../../internal/smsengine/gui/editor/workspace_test.go) verified both resuming an unchanged ROM and starting a new session with `reset: true`.

## Same-host workspace measurements

A temporary Go test overlay ran the same idle workspace sequence on the v1.8.0 tag (`fb33f2a`) and the v1.9.0 working tree. Each opened a separate copy of the baseline Pickup Room at 1160×820. The probe used Xvfb on MARCIO-DIAS with `EGL_PLATFORM=x11`, VSync off and updates synchronized to draws. For each tab it skipped 20 warmup frames and measured 60 frames. Each pair lists baseline → working tree. Draw measures CPU time inside the workspace draw call. Frame time covers the loop and presentation. Allocation deltas use process-wide Go memory counters.

| Workspace | Median Draw (ms) | Mean frame (ms) | kB/frame | Allocations/frame |
|---|---:|---:|---:|---:|
| Tiles | 3.92 → 6.33 | 42.07 → 66.80 | 106.6 → 208.6 | 3397 → 4536 |
| Sprites | 5.48 → 5.34 | 46.07 → 47.23 | 94.2 → 90.7 | 3737 → 3636 |
| Entities | 2.00 → 2.27 | 35.56 → 46.85 | 83.2 → 80.0 | 1694 → 1598 |
| Sound | 3.31 → 5.93 | 48.15 → 60.80 | 88.2 → 145.1 | 1709 → 3792 |
| Map | 4.99 → 4.55 | 54.47 → 53.83 | 156.2 → 149.9 | 2960 → 2767 |
| Emulator (idle) | 2.25 → 1.93 | 31.34 → 30.43 | 85.5 → 85.0 | 1567 → 1562 |
| Log | 2.26 → 2.05 | 31.87 → 29.69 | 71.1 → 71.0 | 1329 → 1327 |

Tiles and Sound showed the largest increases in Draw time and allocated bytes. Entities also had higher mean frame time. The two versions display different controls. This single virtual-display run cannot isolate the cost of configuration or predict accelerated hardware performance. Xvfb reported unavailable DRI3 acceleration. Physical display behavior, speaker output and audio latency remain unverified.

## Final checks

Display-free generation and verification, focused generator and CLI checks, `go vet ./...`, builds of all four commands and the GUI validation wrapper under Xvfb passed. The uncached full Go suite passed under Xvfb with 26 tested packages. Earlier editing, export and gameplay evidence is in [Map](50-map-editor.md), [Tiles](51-tile-editor.md) and [remaining workspaces](52-workspaces-and-dialogs.md).

## Toolbar orientation

The [Emulator configuration](../../internal/smsengine/gui/editor/emulator/ui/toolbar.yaml) defaults to a horizontal toolbar. A YAML-only variant placed the controls in a vertical left rail. The generator checked its length against the current theme and rejected an oversized rail in the [generation tests](../../internal/uigen/catalog_test.go). [Geometry tests](../../internal/smsengine/gui/editor/ui_config_test.go) checked playback bounds, history clearance and Build routing.

The automated probe passed all seven cases at 1160×820 and 848×620 under Xvfb. For the vertical rail it sampled Play before and during hover, confirmed the tooltip appeared beside the rail and clicked the new target to trigger the missing-ROM diagnostic.

## Map inspector validation

After the [tile picker moved into Brush](50-map-editor.md#visual-mode-and-tile-selection), the Map panel generator still accepted an absent or empty `sections` list. This bypassed the checks for required controls. The [generator](../../internal/uigen/main.go) now requires Brush, Painting and Visibility and always validates their controls, bound inputs and contextual inspectors. The [regression tests](../../internal/uigen/map_tools_test.go) cover missing, empty and incomplete section lists.

A display-free check generated all 13 outputs in a temporary directory. Removing `sections` from the Map panel caused generation to fail with the YAML path and the three required section IDs. SHA-256 checks confirmed that all outputs were unchanged. Restoring the panel passed `-all -check` without regeneration.

The repository passed display-free generation and freshness checks, `go vet ./...`, all four command builds, the GUI `validate-ui` wrapper and the uncached Go suite with 26 tested packages. The GUI wrapper and suite ran under Xvfb with `EGL_PLATFORM=x11`.
