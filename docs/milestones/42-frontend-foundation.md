# Milestone 42 — Extract the UI foundation from Map

[v1.8.0 roadmap and exit criteria](../roadmaps/v1.8.0.md#42-extract-the-ui-foundation-from-map) · [Shared playback](../frontend-decisions/32-shared-emulator-playback.md) · [Workspace lifecycle](../frontend-decisions/34-workspace.md)

Milestone 41 supplies the Pickup Room sample and the Map workflow used for comparison. Begin by extracting the existing visual primitives so the remaining input and layout work can be compared against a stable reference. Keep workspace actions and engine asset rendering in their existing owners during this first change.

## Existing code to reuse

| Area | Current implementation | Extraction |
|---|---|---|
| Color, text, and buttons | Workspace drawing and Map use a shared palette and several local drawing helpers. Tiles and Sound draw their own controls. | The first change moves the shared palette, label, rectangle, and text button into [the generic UI package](../../internal/frontend/ui/). Extend the same package as concrete use cases arise. |
| Shell and editor bounds | Workspace drawing computes navigation and action rectangles and scales the embedded Tiles and Sound surfaces. Map computes a separate viewport and panel layout. | Keep the existing shell as the integration point. Extract shared region sizing and preserve canvas-specific coordinates and scaling. |
| Input routing | The workspace first checks navigation and actions, then routes to the active view. Map owns menus, painting, and viewport drag state. | Share capture and focus where needed, keeping domain actions in the workspace and its editors. Verify keyboard and pointer routing through Update. |
| Scrollable content | The Map viewport and tile picker share scrollbar geometry. Log owns separate scroll position and visible-row calculations. | Reuse the Map scrollbar geometry where clipping and pointer behavior match. |
| Asset rendering | Map and Sprites both draw tile artwork and interpret SMS palettes. | Share the engine-specific rendering separately from generic controls when migrating those views. |

## Shell layout and input

The shell uses one top bar, content region, and bottom bar for rendering and hit testing. Toolbar geometry and actions use named identifiers. Map and actor input use content-relative coordinates. An open Map menu receives pointer input before the canvas. Shell presses cannot turn into paint strokes when held over Map or Tiles. The workspace save shortcut respects focused folder, actor, and Sound text fields. Map, Sprites, and Entities compose a shared side-panel layout with each editor’s existing canvas insets. The Map viewport and tile picker use the same scrollbar for drawing, hit testing, and drag-to-offset conversion.

## Embedded editor surfaces

The shell hosts Tiles and Sound through the same view contract for sizing, drawing, and pointer updates. Both paths use the same surface transform. It preserves native size when possible, fits the editor at smaller window sizes, and maps pointer coordinates back to the logical canvas. Map and actor previews still use content-relative coordinates at scale 1. The shell continues to draw Log directly and uses the existing playback surface for Play.

## Map controls

The Map zoom control uses the shared discrete slider for drawing and pointer-to-step mapping. The Visibility options and the Priority artwork menu use the same checkbox indicator. The Artwork Layer and Priority Artwork dropdowns share trigger rendering, option bounds, and hit testing. Map owns zoom, overlay state, menu actions, and pointer capture.

## Verification

Use the same Pickup Room project and host for comparisons at the default 1160 × 820 and minimum 780 × 620 layouts. Record the visual comparison for the first extraction. Retain the reported desktop results alongside the automated comparisons while the layout and interaction migration continues.

- Focused frontend, workspace, and command tests passed. The existing `TestWorkspaceRoomPaintSaveAndBuild` covers paint, save, reopen, and the built room.
- The full ROM-free suite passed with `DISPLAY` and `WAYLAND_DISPLAY` unset. Repository-wide vet and both desktop command builds passed. The built `smsengine` compiled a temporary Pickup Room copy with `DISPLAY` and `WAYLAND_DISPLAY` unset. The generated cartridge stayed in the temporary directory.
- Visual comparison remains pending. On Ubuntu 26.04.1 (Linux x86-64, Go 1.27.4), the baseline and changed Ebitengine render probes both segfaulted in GLFW window creation before drawing. This reproduced on the desktop display and in isolated Xvfb with software rendering. The changed executable also reproduced it through the regular workspace command.
- The user reported that the first extraction worked on their desktop. The report did not specify window sizes or a pixel comparison.
- After extracting the shell and side-panel layouts and the shared scrollbar, the full ROM-free suite and vet passed. Both desktop binaries built, and `smsengine build` compiled a fresh Pickup Room copy with display variables unset. Workspace regression tests covered window geometry, viewport and picker scrolling, menu protection against painting, and Map save, reopen, and build.
- The user reported that the shell layout, scrollbar, and input changes worked in their desktop testing. The report did not include measured performance or a pixel comparison.
- The shared surface test passed for native size, width-limited and height-limited scaling, and pointer positions outside the canvas. The full ROM-free suite, vet, both executable builds, and a fresh headless Pickup Room build passed after the shell change.
- A later retry on the desktop display produced identical Map frame hashes at 1160 × 820 and 780 × 620 for the baseline and first theme extraction, with `EGL_PLATFORM` unset. The first-extraction workspace also stayed open during three-second startup checks with the variable unset and set to `x11`. The original crash did not recur during these checks. These binaries predate the later shell and surface changes.
- The latest shell and surface changes passed desktop interaction checks on Ubuntu 26.04.1 x86-64 using isolated Xvfb and `EGL_PLATFORM=x11`. At 1160 × 820 and 780 × 620, pointer clicks painted the expected pixel in Tiles and added one step in Sound. Saving confirmed exactly those edits in a temporary Pickup Room manifest. Mesa reported that accelerated rendering was unavailable through DRI3. The fallback launch, audio output, native desktop interaction, and frame timing were outside this check.
- The user confirmed audio worked in their desktop testing. The isolated Xvfb interaction check did not exercise audio output.
- After extracting the Map controls, the full ROM-free suite, vet, and both executable builds passed. An isolated Xvfb check with `EGL_PLATFORM=x11` clicked the zoom slider at both ends and toggled Artwork off and back on. Before and after captures were pixel-identical for each tested state at 1160 × 820 and 780 × 620. The Priority artwork menu continues to have automated workspace coverage.
- The user reported that performance, frame timing, and allocations were satisfactory on their desktop. This is user-reported acceptance. Numeric measurements remain unrecorded.
- The dropdown extraction passed the full ROM-free suite, vet, and both executable builds. An isolated Xvfb run with `EGL_PLATFORM=x11` opened both Map menus, toggled Priority 0 artwork, and switched between base tiles and scenery at 1160 × 820 and 780 × 620. Each captured state was pixel-identical before and after the extraction.

## Completion

The user accepted the remaining milestone 42 validations and directed work to milestone 43. This records owner acceptance alongside the observed checks above. Remaining workspace-specific composition and input migration continue with the workspace migrations.
