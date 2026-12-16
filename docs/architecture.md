# Architecture

The emulator is organized around a machine that owns the emulated devices and advances them using a shared clock. CPU instructions access hardware through the system bus; the bus decodes addresses and forwards reads and writes to the cartridge, memory, or memory-mapped devices.

## Initial hardware profile

The initial target is the North American NTSC Sega Master System II profile using the 315-5246 VDP. Mode 4 at 256x192 is the required initial display mode, with standard two-button controllers and the SMS PSG. PAL timing, 315-5124-specific behavior, extended display modes, optional peripherals, YM2413 FM audio, and nonstandard mapper behavior are deferred rather than permanently excluded. See [the hardware decision record](hardware-decisions/00-hardware-scope-and-core-interfaces.md) for supporting references and scope details, and the [roadmap](roadmap.md) and [known accuracy limits](compatibility/known-issues.md) for implemented and tested behavior.

The machine owns emulated time, using integer ticks at the NTSC 10.738635 MHz oscillator rate. The documented relationships are three machine ticks per Z80 T-state and two ticks per VDP pixel position. Host rendering, audio callbacks, and host pacing do not advance hardware. PAL, if added later, uses a separate clock profile.

The ROM-backed machine constructs the cartridge, system bus, CPU, VDP, input ports, and PSG as one owned unit. Each machine step executes one complete CPU instruction/interrupt/HALT step, then advances registered clocked devices by the exact ticks reported by the CPU, and finally updates the shared timeline. Logical device interrupt requests are sampled at instruction boundaries. This is deterministic instruction-stepped scheduling, not bus-cycle timing. The VDP produces completed frame snapshots as raster time advances; `NTSCFrameTicks` describes the duration of one raster.

## Responsibilities

- `internal/emulator`: machine configuration, device wiring, reset, and frame/tick coordination.
- `internal/cpu/z80`: CPU state, instruction decoding, interrupts, and cycle accounting.
- `internal/bus` and `internal/memory`: address decoding, RAM, and memory banking.
- `internal/cartridge`: ROM parsing and cartridge metadata or mapper behavior.
- `internal/vdp`: video registers, VRAM, scanline/frame timing, and rendering state.
- `internal/psg` and `internal/audio`: sound-chip behavior and host audio output boundary.
- `internal/input`: controller state and emulated input ports.
- [`internal/playback`](../internal/playback/session.go) coordinates controller state, frame pacing, video conversion, audio buffering, focus and pause without a graphical dependency.
- [`internal/frontend/ebiten`](../internal/frontend/ebiten) connects the playback session to the host window, graphics, keyboard, gamepads and audio device.

Keep the hardware packages independent from the frontend so they can be tested without a window or audio device. Prefer explicit device interfaces at the bus and frontend boundaries. Coordinate timing from the machine rather than letting host rendering determine emulated hardware progress.

Frontend boundaries use logical controller state, native-size caller-owned completed video frames, and deterministic audio batches. Host key codes, windowing, scaling, audio-device negotiation, and playback pacing remain outside emulated hardware packages. See the [contributor learning path](concepts/README.md) for the corresponding Go and Ebitengine concepts.

The bundled executable delegates command routing to [internal/smsengine](../internal/smsengine/app.go). The [CLI](../internal/smsengine/cli/cli.go) handles builds and assets. The standalone `smsengine-cli` imports this package directly so it can run without a display. The [GUI](../internal/smsengine/gui/gui.go) parses desktop options and starts the [editor](../internal/smsengine/gui/editor/workspace.go) for `project open` or the player for `rom play`.

`smsengine rom play` uses the playback handler in [gui/play.go](../internal/smsengine/gui/play.go). It loads the ROM and opens a [standalone window](../internal/frontend/ebiten/window.go). The [Emulator tab](../internal/smsengine/gui/editor/emulator/editor.go) embeds the same [playback adapter](../internal/frontend/ebiten/playback.go) in the editor window. Both use the same session lifecycle. The audio callback can flag a focus loss and return silence. Only the update loop steps the machine.

## SMS Engine editor architecture

The [workspace](../internal/smsengine/gui/editor/workspace.go) owns the window and active session. It connects the [shell](../internal/smsengine/gui/editor/shell) and [log](../internal/smsengine/gui/editor/logs) to the editors, delegates file operations to [project](../internal/smsengine/gui/editor/project) and coordinates cross-asset undo through [history](../internal/smsengine/history). Each tab follows the [editor lifecycle](../internal/smsengine/gui/editor/view/editor.go). The [adapter](../internal/smsengine/gui/editor/history.go) translates input into transaction boundaries and applies validated changes to the views. Switching tabs cancels any unfinished gesture, deactivates the outgoing view and activates the incoming one. Only the active view receives input and draws its content. Deactivation releases gestures and previews while preserving edits. A replacement project prepares its assets and views before the old session is detached.

Both `internal/romkit` and `romkit` must remain independent of Ebitengine, including indirect imports and test dependencies. The [dependency test](../internal/romkit/dependencies_test.go) checks both trees. Asset models, validation, encoding and compilation belong in the kit. Desktop interaction belongs under [gui/editor](../internal/smsengine/gui/editor) or the shared frontend. The [display-free CLI](frontend-decisions/31-smsengine-startup.md) uses the kit directly.

At build time, the [UI generator](../internal/uigen/catalog.go) resolves [workspace manifests](frontend-guide.md#workspace-manifests) into typed Go definitions. Each editor owns its YAML. Shared actor controls compile into `actorview`, session controls into `shell`, and shortcut modules into a single [validated registry](../internal/frontend/interaction/shortcuts_gen.go) in `frontend/interaction`.

The [shared UI](../internal/frontend/ui) owns the visual system, layout, controls and input primitives. [Tile previews](../internal/frontend/tilepreview) adapt artwork for display. Neither package imports the workspace or editor modules. The workspace and editors bind [commands](../internal/command) and [editing contracts](../internal/edit) to the controls. The [component catalog](frontend-catalog.md) points to live examples in those hosts.

Each [Tile view](../internal/smsengine/gui/editor/tiles/run.go) owns a [tileSession](../internal/smsengine/gui/editor/tiles/editor.go) for interaction state, including mode panels, selections and canvas navigation. Layout consumes a copy of the active mode definition. The editor retains the project, history and host callbacks. See [Tile session verification](milestones/54-tile-session.md).

Each Tile view binds [qualified commands](milestones/55-tile-commands.md) to its own [registry](../internal/command/registry.go). Clicks and shortcuts use the same availability checks and handlers. The workspace owns embedded project operations and history.

The [Tile capability descriptions](../internal/romkit/tileui/capabilities.go) are shared by the YAML generator and desktop registration. Generation resolves toolbar commands by mode and checks panel placement without a display. Desktop assembly verifies the corresponding factories and handlers before activation. See [workspace validation](milestones/57-workspace-validation.md).

The [Tile module](../internal/smsengine/gui/editor/tiles/module.go) binds panel factories and tool descriptions to each view. The host prepares the replacement before switching projects, deactivates Tiles on navigation and disposes the session on replacement or shutdown. Playback cleanup is independent. See [Tile lifecycle and verification](milestones/56-tile-module.md).

The [Map module](../internal/smsengine/gui/editor/maps/module.go) and Tiles share panel factories, command registration and [pointer capture](../internal/edit/gesture.go). Each editor converts pointer positions into its own coordinates and owns rollback. [Tool lifecycle and verification](milestones/59-map-tool-lifecycle.md) covers focus, cancellation and release.

For [artwork import](milestones/110-editor-operations.md#coordinate-multiple-editors), the workspace provides a snapshot of unsaved assets and the source bytes. The display-free [project review](../internal/smsengine/gui/editor/project/import.go) runs ROMKit conversion and placement for both Preview and Apply. Only the workspace renders the room or commits the combined Tiles and Map edit.

Tiles follows the [independent drawing rule](frontend-guide.md#independent-drawing-in-tiles). The canvas owns gesture state. ROMKit resolves edits by displayed position and gives new placements stable artwork references. The workspace saves these identities and the ROM builder alone assigns compact hardware slots. [Storage and export contract](rom-development/14-kit-tooling-and-asset-contracts.md#tile-set-sheets)

Each Tile session publishes [committed artwork changes](../internal/romkit/projectassets/changes.go) synchronously. The workspace and local Publish gallery invalidate dependent previews using project-local identities. Subscription lifetime, rollback and palette dependencies are documented in [Refresh dependent views](milestones/60-dependent-views.md).

Tiles and Map share [edit history](../internal/edit/history.go) for gesture grouping, branching and save points. The workspace checks cross-editor dependencies before restoring project transactions. [History ownership and verification](milestones/61-edit-history.md) covers slot changes and notification order.

The [Sound module](../internal/smsengine/gui/editor/sound/module.go) binds Editor, Generator and Library panels in the workspace. Its commands, gesture capture and history use the same contracts as Tiles and Map. PSG steps, waveform preparation, audition ranges and audio players stay with Sound. The [integration record](milestones/62-sound-contracts.md) compares ownership across editors.

The [v1.10.0 proposal](roadmaps/v1.10.0.md#proposed-ownership) describes how to introduce editor modules and share command routing, tool lifecycle and history incrementally.

## Sound authoring and playback

The [Sound Editor](guides/smssound.md) is a project view. Build-time [Sound YAML](../internal/smsengine/gui/editor/sound/ui/workspace.yaml) defines controls and layout settings. The [timeline](../internal/smsengine/gui/editor/sound/timeline.go) derives all four tracks from a single sequence of frame durations and channel updates. A channel without a write inherits its previous state. Generator and Library previews use the same timeline read-only. Import and Add to project create local copies. Only the [Publish tab](guides/use-asset-library.md#publish-a-sound) stores a named effect in the shared library. Browse and Publish use the same `sound-effects/` directory. The bundled sounds are snapshots of the example projects.

[Preview](../internal/romkit/sound/preview.go) snapshots encoded PSG writes. Mute and solo affect the preview mix while oscillator and noise state continue advancing. The [waveform cache](../internal/smsengine/gui/editor/sound/waveform.go) renders bounded peak data from independent step copies, prioritizing the selection over visible thumbnails. Player position drives the display cursor. Neither cursor position nor the preview mix enters the saved effect or cartridge. Gameplay uses the project's named effect binding and the machine's PSG clock.

## Room authoring and runtime data

- The **Visual** layer owns tile references, transformations, palettes, priority, and optional scenery. The ROM builder combines the artwork into one Mode 4 Name Table, using native flags and generating patterns when needed. The VDP renders that table. Its background priority bit covers sprite pixels only where the background color index is nonzero.
- The **Environment** layer owns a ROM-backed `uint16` property word per cell. The pickup game's movement checks Solid in that word. Compatible flags can coexist, and other properties have no gameplay effect until the game implements them.
- The **Entity** layer owns stable authored IDs, types, and positions. The ROM contains compact placement records. Game code instantiates those records and keeps mutable state in work RAM. Pickup Room tracks which coins remain and assigns their hardware sprite slots. Collection checks the player's cell, independently of sprite visibility.

The editor's visibility controls are session state. The compiler consumes the authored layers. Older map fields require [manual conversion](rom-development/project-format-migration.md) before loading. Projects with a combined binary export require [manual migration](rom-development/room-asset-migration.md) before opening. [Map controls and coin-tree scenarios](guides/smsengine-workspace.md#work-with-map-layers)

## Validation

Add unit tests beside each hardware package. Use synthetic ROM data for parser and execution tests; keep any locally sourced ROMs untracked. Add integration tests for machine behavior when the bus, CPU, and devices are connected.

### Reusable sprites and entity definitions

A [display-free removal plan](../internal/romkit/projectassets/removal.go) compacts the tile catalog and checks Map and sprite slots before applying changes. The workspace owns selection, history invalidation and persistence. See [asset ownership and future palette references](milestones/58-asset-references.md).

The workspace stores sprite parts as references to its shared tile patterns. Sprites have a pixel origin, animations reference ordered sprite frames with VBlank durations, and entity definitions reference a sprite or animation and a hitbox. Map placements store stable definition IDs alongside their cell coordinates. Display names can change without invalidating references. Collection state belongs to each runtime instance.

The builder resolves references into compact ROM records. Game code owns instantiation, hitbox checks, sprite slot assignment, animation playback, and collection effects. The Pickup Room sample uses the lower 256 pattern slots for sprites and shares those patterns with the background where possible. Mode 4 supplies the sprite palette and applies background priority per nonzero background pixel. The sample assigns SAT slots to the player first, then to pickups in placement order. Each animation reserves enough slots for its largest frame. A composition that does not fit is omitted from the SAT and retains its collision state. The VDP applies the eight-sprites-per-line limit. The map editor estimates reserved slots and first-frame scanline demand. [Workspace guide](guides/smsengine-workspace.md#create-sprites-and-entities)
