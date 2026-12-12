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
- `internal/frontend`: host windowing, presentation, input collection, and audio-device integration.

Keep the hardware packages independent from the frontend so they can be tested without a window or audio device. Prefer explicit device interfaces at the bus and frontend boundaries. Coordinate timing from the machine rather than letting host rendering determine emulated hardware progress.

Frontend boundaries use logical controller state, native-size caller-owned completed video frames, and deterministic audio batches. Host key codes, windowing, scaling, audio-device negotiation, and playback pacing remain outside emulated hardware packages. See the [contributor learning path](concepts/README.md) for the corresponding Go and Ebitengine concepts.

Both `mastersystem` and `smsengine play` use the frontend's shared ROM loader and playback surface. Each command owns its desktop window. The surface uses the same coordinator, frame presentation, input mapping, and audio queue in either command.

## Sound authoring and playback

The standalone and embedded [Sound Editor](guides/smssound.md) share one view. Build-time [Sound YAML](../internal/romkit/soundeditor/ui/sound.yaml) defines controls and layout settings. The [timeline](../internal/romkit/soundeditor/timeline.go) derives all four tracks from a single sequence of frame durations and channel updates. A channel without a write inherits its previous state. Generator and Library previews use the same timeline read-only. Import creates a local copy.

[Preview](../internal/romkit/sound/preview.go) snapshots encoded PSG writes. Mute and solo affect the preview mix while oscillator and noise state continue advancing. The [waveform cache](../internal/romkit/soundeditor/waveform.go) renders bounded peak data from independent step copies, prioritizing the selection over visible thumbnails. Player position drives the display cursor. Neither cursor position nor the preview mix enters the saved effect or cartridge. Gameplay uses the project's named effect binding and the machine's PSG clock.

## Room authoring and runtime data

- The **Visual** layer owns tile references, transformations, palettes, priority, and optional scenery. The ROM builder combines the artwork into one Mode 4 Name Table, using native flags and generating patterns when needed. The VDP renders that table. Its background priority bit covers sprite pixels only where the background color index is nonzero.
- The **Environment** layer owns a ROM-backed `uint16` property word per cell. The pickup game's movement checks Solid in that word. Compatible flags can coexist, and other properties have no gameplay effect until the game implements them.
- The **Entity** layer owns stable authored IDs, types, and positions. The ROM contains compact placement records. Game code instantiates those records and keeps mutable state in work RAM. Pickup Room tracks which coins remain and assigns their hardware sprite slots. Collection checks the player's cell, independently of sprite visibility.

The editor's visibility controls are session state. The compiler consumes the authored layers. Older workspace data migrates when saved. [Map controls and coin-tree scenarios](guides/smsengine-workspace.md#work-with-map-layers)

## Validation

Add unit tests beside each hardware package. Use synthetic ROM data for parser and execution tests; keep any locally sourced ROMs untracked. Add integration tests for machine behavior when the bus, CPU, and devices are connected.

### Reusable sprites and entity definitions

The workspace stores sprite parts as references to its shared tile patterns. Sprites have a pixel origin, animations reference ordered sprite frames with VBlank durations, and entity definitions reference a sprite or animation and a hitbox. Map placements store stable definition IDs alongside their cell coordinates. Display names can change without invalidating references. Collection state belongs to each runtime instance.

The builder resolves references into compact ROM records. Game code owns instantiation, hitbox checks, sprite slot assignment, animation playback, and collection effects. The Pickup Room sample uses the lower 256 pattern slots for sprites and shares those patterns with the background where possible. Mode 4 supplies the sprite palette and applies background priority per nonzero background pixel. The sample assigns SAT slots to the player first, then to pickups in placement order. Each animation reserves enough slots for its largest frame. A composition that does not fit is omitted from the SAT and retains its collision state. The VDP applies the eight-sprites-per-line limit. The map editor estimates reserved slots and first-frame scanline demand. [Workspace guide](guides/smsengine-workspace.md#create-sprites-and-entities)
