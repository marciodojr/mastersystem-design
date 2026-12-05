# Milestone 0: Hardware Scope and Core Interfaces

**Status:** Hardware profile approved; emulator support is not implemented. This records project decisions and guidance, not implementation or compatibility evidence.
**Scope:** Initial target and subsystem contracts for Milestone 0. This record does not indicate implementation or compatibility evidence.

## Selected Initial Profile

**User-approved choices:** The first machine target is a North American NTSC Sega Master System II profile, represented by the SMS II VDP (315-5246). The required initial display mode is Mode 4 at 256x192 active pixels. Use the standard SMS controller ports and PSG.

This is a deliberately bounded first target, not a claim that the emulator currently supports it. The model and region are consequential because VDP behavior and clock/video timing vary across hardware. The selected profile does not imply support for other models, regions, or display modes.

## Sourced Hardware Facts

These are hardware facts drawn from the references below, not project decisions:

- Sega's Master System service-manual material lists an NTSC oscillator at 10.738635 MHz and a 3.579545 MHz system/CPU clock. The manual page is OCR of original Sega documentation and warns that OCR may contain errors.
- SMS Power's clock reference gives approximately 3.579545 MHz for NTSC and 3.546893 MHz for PAL systems. The VDP reference describes 342 pixel positions per line, 262 scanlines per NTSC frame, and 313 per PAL frame; it describes nominal 60 Hz and 50 Hz frame rates respectively.
- Master System VDP output is 256 pixels wide. The usual active display is 192 lines. The 315-5246 VDP used broadly in SMS II systems supports Mode 4 224- and 240-line selections; the 315-5124 VDP found broadly in earlier Master Systems does not support those extra-height modes. There are model exceptions, so console labels alone do not prove the VDP revision.
- The VDP reference documents NTSC 256x240 as an unstable, continuously rolling display; PAL 240-line output is documented. Thus a register combination being selectable is not by itself evidence that it is a useful display mode in every region.
- The original SMS VDP and SMS II VDP differ in some legacy-register/addressing behavior. The SMS II is not simply an exact reproduction of every earlier VDP revision.
- The PSG receives the system clock and internally divides it. The standard SMS I/O map documents PSG writes, VDP data/control ports, and controller reads at the expected port ranges. SMS Power documents the YM2413 FM unit as an add-on for the Mark III and built into the Japanese Master System, rather than a universal SMS component.
- The standard NTSC Master System pixel aspect ratio is documented as 8:7. The host display's scaling should not be confused with the VDP's native pixel dimensions.

## Resolved Implementation Guidance

### Model, region, display, and exclusions

- Configure the machine explicitly as SMS II / NTSC rather than inferring a region from the host display. Keep profile data explicit so a later PAL profile can supply its own clock and frame geometry.
- Implement Mode 4 / 256x192 first. Keep 224-line SMS II mode deferred until a later VDP milestone has timing tests. Do not promise NTSC 240-line mode; the available VDP reference describes it as unstable. Preserve native frame dimensions and let the frontend choose scaling and aspect correction.
- Defer PAL timing, 315-5124-specific behavior, TMS9918-compatible graphics modes and Mark III/SG-1000 compatibility, YM2413/FM audio, light gun and other specialty peripherals, 3D glasses, and nonstandard cartridge mapper behavior. These are deferred scope, not permanent limitations, statements that the hardware lacks them, or claims that no software uses them.
- The ordinary two-button digital controllers and SMS PSG are the initial input/audio devices. Regional or optional hardware can be considered in a later scope change without making host APIs part of hardware packages.

### Emulated time ownership and unit

`internal/emulator` owns the machine timeline and coordinates reset, CPU execution, device advancement, interrupts, and frame completion. Rendering cadence, audio-device callbacks, and host sleep/pacing must never advance emulated hardware.

Use integer ticks at the NTSC 10.738635 MHz oscillator rate as the canonical machine time unit. On the cited clock relationship, one Z80 T-state is three of these ticks and one VDP pixel position is two ticks. This gives exact integer relationships for scheduling CPU and VDP work; PSG advancement can use its documented input clock and an integer divider/accumulator. Define PAL as a separate clock profile rather than changing the meaning of a tick. Advance device work to relevant CPU bus/timing boundaries as later milestones require. This is implementation guidance, not a claim that instruction-at-once execution already has cycle-level bus timing.

### Host-independent boundaries

- **Input:** The frontend submits logical controller button state or ordered logical button transitions to the machine. Do not pass host key codes or frontend types into `internal/input`; tests can set controller state directly. The machine/input device owns the emulated port representation and active-low behavior.
- **Video:** The VDP/machine exposes completed frames as native dimensions plus a documented, deterministic pixel format and clear buffer ownership/lifetime. Use a tightly packed, host-independent RGB frame for the initial 256x192 output, with display-aspect metadata separate from pixel storage. Frontends own scaling, windowing, and presentation.
- **Audio:** PSG/audio packages generate deterministic mono PCM batches at an explicitly configured sample rate, independent of any host audio API. The frontend consumes those samples and owns buffering, device negotiation, and playback pacing. Audio generation derives from emulated time, not callback timing.
- **Composition and tests:** Keep package contracts small and owned by the consuming boundary. A headless machine test can provide logical input, advance emulated time, inspect frames/samples, and use fakes where a device implementation is not yet present. Preserve machine/bus/device ownership as the dependency direction; no host frontend import belongs in hardware behavior.

## Consequences and Open Points

- The selected SMS II / NTSC profile fixes the initial timing target and permits 315-5246-only 224-line behavior to be considered later without requiring it in the first renderer.
- The 10.738635 MHz integer timebase is grounded in the cited NTSC service-manual clock and VDP timing relationship. PAL must use a distinct rate; exact PAL oscillator selection and any model-specific tolerances should be verified if PAL enters scope.
- Future nonblocking interface details include the exact audio sample rate and PCM representation, pixel storage/packing and buffer-lifetime contract, and device-advancement granularity as CPU bus timing is developed. These details do not block the selected profile or the host-independent boundaries above.
## References

### Hardware references

- [Sega Master System Service Manual (OCR and scans)](https://www.smspower.org/Development/SegaMasterSystemServiceManual) — reproduction of original Sega service documentation; the page warns that OCR may contain errors.
- [Sega Master System VDP documentation by Charles MacDonald](https://www.smspower.org/uploads/Development/msvdp-20021112.txt) — detailed reverse-engineering document covering VDP revisions, modes, frame timing, and limitations; it is not an official Sega specification.
- [SMS1/SMS2 VDP comparison](https://www.smspower.org/Development/SMS1SMS2VDPs) — VDP part numbers and documented differences.
- [Clock Rate](https://www.smspower.org/Development/ClockRate) — NTSC and PAL system clock references.
- [I/O Port Map - SMS](https://www.smspower.org/Development/IOPortMap) and [Joypad](https://www.smspower.org/Development/Joypad) — port map and controller signaling.
- [SN76489](https://www.smspower.org/Development/SN76489) and [YM2413](https://www.smspower.org/Development/YM2413) — PSG clock/divider behavior and optional FM hardware context.
- [Pixel Aspect Ratio](https://www.smspower.org/Development/PixelAspectRatio) — native output dimensions and NTSC/PAL display geometry.

### Project references reviewed

- [Roadmap](../roadmap.md) — milestone statuses and scope/exit criteria.
- [Architecture](../architecture.md) — machine-owned timing and host-independent package boundaries.
- [Milestone 0 plan](../milestones/00-hardware-scope-and-core-interfaces.md) — decisions and interface deliverables expected before implementation.