# 59. Share tool lifecycle with Map

[Roadmap and exit criteria](../roadmaps/v1.10.0.md#59-share-tool-lifecycle-with-map) · [Prerequisite milestone 58](58-asset-references.md)

## Registration and focus

The [Map module](../../internal/smsengine/gui/editor/maps/bindings.go) binds the workspace toolbar, canvas, tool rail and inspector through the same [panel factory contract](../../internal/edit/panels.go) as Tiles. Callbacks read the host's current room after project replacement. Layout, inspector bindings and hit testing remain in the existing Map code.

The [Map capabilities](../../internal/romkit/mapui/capabilities.go) keep the existing toolbar action names. The generator derives each rail command from its YAML ID, so changing labels or ordering leaves the action stable. Buttons and history shortcuts share the [command registry](../../internal/command/registry.go). The active tab, dialog, text input, dropdown and ongoing placement determine availability.

## Pointer capture

The [shared gesture](../../internal/edit/gesture.go) receives coordinates from the editor that accepted the press. Release ends the edit even outside the canvas. Escape, a tool switch, a workspace dialog or tab deactivation cancels the unfinished stroke. A held button cannot start another stroke without a new press. Save finishes the current stroke before taking the snapshot.

- [Tile pencil](../../internal/smsengine/gui/editor/tiles/pixels.go) keeps its pixel mapping and line interpolation. Cancellation restores the original pixels, selection, revision and dirty state.
- [Map placement](../../internal/smsengine/gui/editor/maps/placement.go) captures the base or scenery brush and uses Map cell coordinates. It snapshots on the first change and records one undo entry on release. Cancellation restores the layers and leaves undo, redo and saved revisions intact. Environment, entity and region tools retain their own editing behavior.

## Verification

- [Gesture tests](../../internal/edit/gesture_test.go), [Tile tests](../../internal/smsengine/gui/editor/tiles/commands_test.go) and [Map tests](../../internal/smsengine/gui/editor/map_module_test.go) cover capture, drag, release outside, tool switching, modal capture, text focus, tab changes, inactive commands and redo after cancellation. [Map layout tests](../../internal/smsengine/gui/editor/room_view_test.go) exercise toolbar geometry, inspector bindings, selection and canvas boundaries.
- Compared the milestone 58 binary with the new build on MARCIO-DIAS using a Pickup Room copy, isolated Xvfb and `EGL_PLATFORM=x11`. Eight full-window comparisons had zero differing pixels. At 1160×820 the checks covered Map entry, Grid, a two-cell drag, Ctrl+Z, Ctrl+Y, toolbar Undo and the Environment rail button. The final comparison covered resizing to 1024×720.
- Switching to Eraser with E during a pencil drag restored the original canvas pixels. Pressing Escape during a second Map drag restored the prior window exactly, including the first completed stroke. Mesa reported unavailable DRI3 acceleration. These checks cover virtual X11.
- All four commands built. Vet and the full uncached Go suite passed with 30 tested packages. UI check mode, display-free tests, dependency inspection, CLI help and the gofill build passed with CGO disabled and display variables unset. The ROM matched the previous baseline. The [workflow](../../.github/workflows/ui.yml) passed actionlint and both local test stages. GitHub-hosted execution remains unverified.
