# 56. Compose the Tile module

[Roadmap and exit criteria](../roadmaps/v1.10.0.md#56-compose-the-tile-module) · [Prerequisite milestone 55](55-tile-commands.md)

## Ownership and transitions

The [Tile module](../../internal/smsengine/gui/editor/tiles/module.go) registers tool descriptions and factories for eight panel types. A host can reuse a module across projects. Each prepared view gets its own panel callbacks, command registry and interaction state. Tool descriptions supply selection commands and identify tools that accept drag updates. Generated definitions still control layout and ordering. Input enters through the active mode's inspector handler, which coordinates the existing canvas and browser interactions.

| Host action | Tile session behavior |
|---|---|
| Prepare a project | Bind handlers with input disabled. Reject invalid registrations and release constructed panels in reverse order on failure. |
| Activate | Enter the default mode on first use. Subsequent activations resume the previous mode, selection and view settings. |
| Leave Tiles | Roll back an unfinished stroke, dismiss pending removal, release pointer and text capture, and keep completed edits and any set name draft. |
| Cancel or fail a replacement | Retain the current view. Dispose any prepared replacement that never became the workspace view. |
| Accept a replacement or close | Dispose the outgoing view once, release the thumbnail sheet and detach callbacks. A disposed view cannot reactivate. |

The [workspace](../../internal/smsengine/gui/editor/workspace.go) prepares Tiles before constructing Sound and activates Tiles only after installing the new project. Playback restart closes playback independently. At this milestone, the standalone window also hosted a Tile view. The former Component Gallery used a separate in-memory session.

## Verification

Working tree based on `9d75d15`, including milestones 54 and 55 and the example library cleanup. On MARCIO-DIAS, window checks used isolated Xvfb displays with `EGL_PLATFORM=x11`.

- [Module tests](../../internal/smsengine/gui/editor/tiles/module_test.go) covered duplicate and missing registrations, construction rollback, inactive input, pending strokes, retained drafts and selection, and idempotent disposal. [Workspace tests](../../internal/smsengine/gui/editor/tile_lifecycle_test.go) covered navigation, failed and canceled replacement, successful replacement, playback cleanup and shutdown.
- In a temporary Pickup Room workspace, painted a pixel, switched to Log and returned, then canceled a replacement. Screenshots after both returns matched the edited window byte for byte. Confirming replacement opened Mode 4 starter. Standalone Tiles switched through Generator, Library and Editor. The Component Gallery rendered the Tile controls. All three windows exited cleanly on window close.
- All four binaries built. Vet and the full uncached Go suite passed with 27 tested packages. UI check mode, command and generator tests, CLI help, dependency inspection and the gofill build passed with display variables unset. The ROM matched the earlier baseline byte for byte.
- Mesa warned that DRI3 acceleration was unavailable. The desktop evidence covers virtual X11 input and rendering. Display-free validation of assembled module references belongs to [milestone 57](../roadmaps/v1.10.0.md#57-validate-assembled-workspaces).
