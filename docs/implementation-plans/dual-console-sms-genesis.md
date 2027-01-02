# Proposal: one engine, two real Sega consoles

**Status:** discussion draft, not implementation or a release commitment.
**Reviewed baseline:** v1.29.0 annotated release tag, resolved to
4e7743b47b03e3138d8fd15283434a4a44927ab66c36c5af607d586b8e1d50c2
(the main merge of PR #32).

## 1. Recommendation

Add Sega Genesis / Mega Drive as a second explicit target, not a larger
Master System. Keep one integrated creation experience: select a console,
edit its assets, write game logic, Build & Play its native cartridge.
The standalone player should also open a Genesis ROM without a project.

Three separate contracts determine implementation:

- **Machine**: CPU(s), bus, clocks, video, sound, cartridge, controllers.
- **Authoring**: editable assets, target validation and hardware budgets.
- **Build**: language, hardware API, encodings, startup, memory layout,
  cartridge image and artifact identity.

Share the existing workspace, history, editing primitives, UI generator,
file management and host playback. Specialize the hardware, compiler and
binary outputs. Preserve SMS projects, original hardware behavior, existing
Go source, signed packaging workflow, course checkpoints and deterministic
ROM outputs. Do not promise that one game automatically runs on both
consoles. Artwork may be portable while native code and cartridge are not.
A Genesis target must eventually run on real hardware, not just in the
engine. Emulation support alone is not game-development support.

## 2. v1.29.0 source review

| Boundary | Current implementation inspected | Required change |
| --- | --- | --- |
| Hardware profile | [profile.go](../../internal/emulator/profile.go) accepts only SMSIINTSCProfile: SMS II, NTSC, 315-5246, Mode 4, 256×192, 10,738,635 Hz with Z80/VDP divisors. | An explicit target/profile registry and different machine factory, not just a profile constant. |
| Machine | [machine.go](../../internal/emulator/machine.go) constructs concrete Z80, SMS system bus, VDP, PSG and advances clocked devices after each CPU step. | Independent Genesis machine with multiple CPU domains. |
| Address space and cartridge | [system.go](../../internal/bus/system.go) exposes 16-bit byte addresses, separate 8-bit I/O ports; [cartridge.go](../../internal/cartridge/cartridge.go) maps the SMS three 16 KiB slots and limits raw ROMs to 1 MiB. | Big-endian memory-mapped Genesis bus, cartridge and mapper. |
| Video/audio/input | [vdp.go](../../internal/vdp/vdp.go) has 16 KiB VRAM, 32 CRAM bytes, eleven registers. [psg.go](../../internal/psg/psg.go) fixes SMS clock; [controller.go](../../internal/input/controller.go) stores six logical buttons in an 8-bit mask. | Mode 5 VDP, synchronized YM2612 + PSG stereo mix, three/six-button pad protocol. |
| Host playback | [session.go](../../internal/playback/session.go) accepts concrete emulator.Machine; [orchestrator.go](../../internal/playback/orchestrator.go) interface returns z80.StepResult and vdp.Frame with hardcoded SMS pacing. [video.go](../../internal/playback/video.go) validates 256×192 and 8:7 pixel aspect; [audio_queue.go](../../internal/playback/audio_queue.go) duplicates mono samples into stereo. | Good existing seam, but needs target-neutral frame, timing, input and PCM contracts. |
| Launch/build | [gui/play.go](../../internal/smsengine/gui/play.go) constructs NewROMMachine(DefaultConfig, rom); [workspace.go](../../internal/smsengine/gui/editor/workspace.go) builds, reads the output and starts the same SMS machine; [project/project.go](../../internal/smsengine/gui/editor/project/project.go) fixes build/game.sms; [CLI](../../internal/smsengine/cli/cli.go) defaults to SMS. | One target-aware factory and build result that carries actual target and artifact identity. |
| Project | [rombuild/project.go](../../internal/romkit/rombuild/project.go) v3 strictly decodes the manifest, validates SMS cartridge, requires Go sources and resolves graphics. [palettes.go](../../internal/romkit/projectassets/palettes.go) accepts 16 byte colors 0–63 and exactly two game slots. | Versioned target-aware schema and validation. Four-slot palettes require more than a larger array. |
| Tiles/maps | [tile/project.go](../../internal/romkit/tile/project.go) stores indexed 8×8 artwork and two-bank CRAM; [tilemap.go](../../internal/romkit/tilemap/tilemap.go) encodes 32×24, 448 patterns and SMS name-table flags; [layers.go](../../internal/romkit/tilemap/layers.go) hardcodes grid dimensions. | Share logical IDs, transforms, editing; separate Mode 5 packing and plane layout. |
| Actors | [budget.go](../../internal/romkit/actor/budget.go) assumes 64 parts, eight per line and 256 sprite slots; [encode.go](../../internal/romkit/actor/encode.go) uses byte pattern indexes and compact little-endian records. | Reuse poses, alignment, hitboxes, animation, not SAT limits or encoding. |
| Sound | [sound/project.go](../../internal/romkit/sound/project.go) has four PSG channels, periods/noise, attenuation and frame holds; [preview.go](../../internal/romkit/sound/preview.go) and [tracks.go](../../internal/romkit/rombuild/gocompile/tracks.go) define preview and concurrent driver behavior. | PSG starting subset; FM instruments, stereo, DAC, clock-dependent pitch, Z80 audio driver. |
| Compiler | [build.go](../../internal/romkit/rombuild/build.go) requires .sms, invokes Go-to-Z80 and packages ROM; [compiler.go](../../internal/romkit/rombuild/gocompile/compiler.go) type-checks restricted Go and accepts only romkit/sms as import; [cartridge.go](../../internal/romkit/rombuild/cartridge.go) writes TMR SEGA at $7FF0. | A 68000 backend is a real compiler/runtime effort, not a file-extension change. |
| UI | [Architecture](../architecture.md) documents workspace lifecycle, shared edit contracts, command registry and YAML generation; [uigen/catalog.go](../../internal/uigen/catalog.go) validates capabilities. | Reuse generated components; choose factories, labels, tools and validation by target. Avoid an entire second editor fork. |

This is a static source/documentation review of the tagged version.
Couplings are not identified bugs. No Genesis build, replay, hardware
verification or runtime changes are part of this proposal.

## 3. Initial hardware profile

Keep SMS II NTSC unchanged. Start cartridge-only with a Genesis/Mega Drive
Model 1-class NTSC profile; choose a specific VDP / sound revision and
reset/TMSS behavior in a hardware decision before implementation.
H40 320×224 non-interlaced and three-button controllers are a reasonable
first homebrew milestone; H32 and six-button support follow. Do not bundle
copyrighted firmware or commercial ROMs.

| Resource | Current SMS | Initial Genesis |
| --- | --- | --- |
| CPU | Z80 ~3.58 MHz | 68000 ~7.67 MHz, Z80 ~3.58 MHz |
| Work RAM | 8 KiB mirrored | 64 KiB main + 8 KiB Z80 RAM |
| Timing | 10.738635 MHz oscillator; 3 ticks per Z80 T-state | ~53.693175 MHz NTSC master clock; CPU divisors 7 and 15; VDP events profile-specific |
| Video | Mode 4, 16 KiB VRAM, 32 6-bit CRAM colors | Mode 5, 64 KiB VRAM, 64 9-bit colors, 4×16 banks, VSRAM |
| Pattern | 8×8, 4-bit inks, 32 bytes in planar ordering | 8×8, 4-bit inks, same byte count but packed nibbles |
| Background | One native name table | Planes A/B, Window replacing part of A, scroll and priority |
| Sprites | 64 total, 8/line for normal parts | H40 80 total/20 per line/320 sprite dots; H32 64/16/256. 1–4 tiles wide/high, linked SAT, palette and priority |
| Audio | 3 PSG tones + noise | PSG + 6 YM2612 FM channels (CH6 supports DAC), stereo pan, timers |
| Cartridge | Fixed 32 KiB or Sega mapper banks to 1 MiB | Ordinary linear ROM window to 4 MiB; larger carts, SRAM and unusual hardware later |
| Input | D-pad, two buttons, console Pause | D-pad, A/B/C/Start, TH multiplexing; later six-button timing |

VRAM has 2,048 pattern-sized 32-byte units, not 2,048 freely usable tiles:
plane tables, SAT, scroll tables compete for space. Defer PAL, interlace,
shadow/highlight, SVP, Sega CD, 32X, unusual cart mappers and Genesis's SMS
backward-compatibility mode as separate scopes. The standalone SMS
implementation remains authoritative.

## 4. Emulation: share the host boundary, not the machine

### 4.1 Playback adapter

    ROM identity + target + profile
                   |
             machine factory
                   |
       bounded next-frame / reset / video / PCM / input
                   |
        existing playback.Session + Ebitengine
              /                      \
       standalone player          Emulator tab

Extract a narrow presentation contract first, with SMS the only backend.
Keep SMS instruction stepping and CPU diagnostics in its implementation.
A neutral next-frame operation must terminate or return a clear error,
not loop forever on unsupported operations. Move video presentation DTOs
out of the SMS VDP (or use adapters initially); expose actual dimensions,
pixel aspect, format and safe buffer lengths. Allocate/recreate the host
image when geometry changes. Preserve SMS aspect/scaling exactly. Pacing
takes the selected frame cadence as a rational rate, not a fixed 60 Hz
console clock; host updates and audio callbacks must never tick the machine.

Extend the PCM batch contract with sample format, rate, channel count and
interleaved frame semantics. Keep SMS's samples bit-identical and mono
duplication as before. Preserve Genesis stereo channels; do not count
samples as stereo frames. Pause/focus/restart must clear input and bounded
audio queues, stop the player and discard old machine state appropriately.
Expose target-specific diagnostics (68000 PC/registers, Z80, VDP, DMA,
audio) without forcing the existing SMS diagnostic snapshot to fit both.

### 4.2 Genesis machine

Illustrative package structure: internal/genesis/{machine,bus,cartridge,
vdp,ym2612,input}, internal/cpu/m68k. Leave existing emulator, bus and vdp
packages as the SMS implementation initially. Share low-level utility code
only when semantics are proven identical. A universal byte-oriented bus
would obscure important hardware differences.

- **68000**: instruction decoding, addressing modes, big-endian byte/word/long
  transfers, correct byte lanes, sign extension, flags, stack/supervisor
  state, reset vectors, exceptions (including address errors), STOP,
  interrupts and cycle accounting. Unit test arithmetic, flags, transfers,
  branch/call, stack, IRQ/exception entry and return. Clearly distinguish
  valid-but-unimplemented instructions from illegal ones.
- **Z80**: reuse the existing CPU core provided tests confirm Genesis
  sound-memory behavior; create its Genesis-specific memory bus, Z80 bank
  window and serial bank register. Model reset, bus request/grant and
  arbitration with the 68000. SMS I/O ports cannot be reused as-is.
- **Bus and cartridge**: decode 24-bit physical addresses, RAM mirrors,
  VDP data/control, I/O, Z80 RAM, YM/PSG and system control registers,
  cartridge and unmapped/open bus. Test byte lanes and aligned words,
  constraints on odd addresses, region/version bits and reset.
  Detect native raw .md/.gen/.bin images by metadata and vectors, failing
  closed for ambiguous .bin instead of guessing by size. Allow explicit
  target selection; normalize interleaved SMD only if tested. Distinguish
  ordinary linear carts from mapper/save-RAM profiles; isolate persistent
  SRAM by ROM identity if supported. Genesis ROM header at $100 and
  big-endian reset vectors replace the SMS header/layout.
- **Scheduler**: Genesis machine owns integer master-clock time. Interleave
  68000, Z80, raster, DMA, IRQs and audio events at correct ratios;
  do not execute an entire frame on one CPU then the other. An
  instruction-boundary scheduler is acceptable for initial probes, with
  defined approximations; later bus-cycle accuracy is needed for stalls,
  DMA, FIFO/raster effects and contention. Preserve separate SMS timebase.
- **VDP**: command/address latch, auto-increment, VRAM/CRAM/VSRAM,
  FIFO and DMA modes/stalls, H/V counters and interrupts, A/B/Window,
  scrolling, transparency, linked sprites, overflow/order and priority.
  H32/H40 differences change timing and geometry. Do not treat larger
  screen resolution as sufficient implementation.
- **Audio**: verify clock and feedback differences before reusing PSG.
  Implement or bind YM2612 envelope/operator/algorithm, DAC, timers,
  busy state and pan; clock-derived sample mixing with deterministic
  left/right output. Host synthesis is not hardware emulation.
- **Controllers**: distinguish host mapping from TH-level hardware
  multiplexing, handshake timeout and reset; support A/B/C/Start before
  the six-button extension. Preserve SMS button bindings and Pause.

Compare original native Go components versus licensed, tested upstream
cores. Preserve deterministic stepping, portable builds and no dependency
on Ebitengine in core. Existing Genesis Plus GX replays are valuable
independent references ([compatibility audit](../rom-development/compatibility-audit.md)),
not proof of an internal Genesis backend. Genesis Plus GX's core uses
non-commercial terms unlike this project's MIT license. Keep it external
unless licensing/redistribution are explicitly resolved. Review any CPU,
FM or other third-party code at a pinned revision including notices,
dependencies and platform implications.

## 5. Authoring and game development

### 5.1 Project target and artifact contract

Add stable console IDs (sms, genesis) separate from host operating system.
New project declares the target and hardware/build profile; an old v3
manifest without a target remains SMS, with existing reader/writer and
no rewrite just to open it. Introduce a versioned decoder for new Genesis
projects; reject unknown incompatible schemas. Decide exact JSON fields
during implementation. Target stays immutable while project is loaded.
A future Convert a copy operation may translate assets with a warning
report; not an in-place toggle or a promise to port game logic.

Resolve target once in project preparation, dispatch through a small
ROMKit registry for capabilities, validation, import/export and encoders.
Capabilities must be typed and profile-specific, not mutable project state.
Do not put Go hardware rules in UI YAML. Reuse shared Ebitengine
components and generated command/toolbar registration; capabilities
control which views and tools appear and which commands are enabled.
Keep ROMKit and the CLI display-free.

    Welcome -> project descriptor -> target services
                         |
       editable artwork / rooms / actor / sound model
                         |
       validation + VRAM allocation + target encoders
                /                       \
     SMS backend + Go->Z80       Genesis backend + Go->68000
                |                       |
               .sms                   .md/.bin
                \                       /
             build result (target, hash, path, usage)
                         |
                   machine factory -> Play

Keep existing CLI commands and default SMS behaviors. Select build
target from the validated manifest, explicit target for ambiguous
standalone ROMs. Artifact descriptor carries target/profile, output path,
image hash, usage and build-input identity. Separate build/cache outputs
by target; publish only on success and play the actual returned
artifact. Failed builds retain previous running cartridge; restart must
retain the bytes AND target/profile; standalone and embedded use the same
factory. Log cartridge/VRAM costs without inventing SMS bank fields for
Genesis. Keep project replacement transactional and validate before
detaching previous views.

### 5.2 Workspace-by-workspace impact

| Workspace | Reuse | Target-specific work |
| --- | --- | --- |
| Welcome, projects, VS Code | Recent, icons, unsaved changes, recovery copies, history, file safety, library publishing | Choose target, badge, starter source/hardware API, target-aware paths and project validation. Existing courses stay SMS. |
| Tiles / Palettes | 8×8 ink data, stable IDs, independent drawing, sheets/groups, transforms, dedup, undo | 4 game slots and 9-bit colors; CRAM word layout 0000BBB0GGG0RRR0, packed-nibble export. Preview palette and game slots distinct; color 0 semantics target-specific. |
| Map | Visual cell identities, selection, stamps, environment flags, entity placement | A/B/Window, plane dimensions, scrolling origin, 2-bit palette, priority and Mode 5 attributes. Do not flatten planes like SMS scenery. Keep collision and entity layers independent of visual rendering. |
| Sprites / Animations / Entities | Poses, origins, alignment, hitboxes, ordered animation, timeline and stable IDs | Sprite sizes, contiguous pattern order, palette, flips, priority, SAT links; count AND sprite-dot budgets, residency and transfer costs. Target-specific actor record width/endian contract. |
| Sound | Timeline interaction, Piano Roll, library, generator, preview/history, named cue binding | PSG vs FM/DAC types, instruments (operators, algorithm, envelope, feedback, pan), event model and target preview; Z80 driver/command protocol and music/cue arbitration. Extend read-only Piano Roll for note events, not raw FM register editing. |
| Emulator / Log | Playback host, focus and controls, Build & Play, diagnostics | Dynamic geometry/aspect/stereo, target controls, cartridge detection, per-profile diagnostics, usage and errors. |

Import existing SMS tile sheets as a copy with unchanged indices. An
explicit SMS color conversion can expand each two-bit component to the
nearest three-bit level (round 7*c/3) and show a preview. Check ordered
swatches at used indices, not simply sets of colors. Never recolor
existing game palette slots, change indices, or mutate library publications
on import. Tag library formats and supported targets, filter compatible
assets and let the user explicitly choose conversion. A reverse conversion
may lose colors, planes, sprite attributes and audio: report loss rather
than promise a round trip. No duplication of all 36 public sheets merely
to label them Genesis.

A Genesis VRAM allocator must produce a validated non-overlapping plan
for patterns, plane A/B/Window tables, SAT, scroll tables and reservations.
Show byte and per-frame transfer budgets. A draft can be edited beyond
hardware limits, but invalid exports must fail with precise diagnostics.
Keep logical asset identity independent from hardware allocation, just
as current SMS drawing and export do.

### 5.3 Compiler and game API: the largest game-development decision

The current compiler uses Go AST/go/types, but storage, emitter, bank
placement, startup/runtime and hardware calls are SMS/Z80-specific.
The ordinary Go toolchain is not a Mega Drive ROM compiler; setting a CPU
architecture does not turn this backend into a 68000 system.

| Strategy | Benefits | Costs and restrictions |
| --- | --- | --- |
| A. Native restricted Go-to-68000 backend | Preserves user's Go creative workflow, integrated offline build, reproducibility and native hardware | Highest effort: typed semantic lowering, instruction encoding, alignment, calling convention, register/stack/RAM layout, relocations and runtime |
| B. External SGDK (C/assembly) exporter | Mature independent toolchain, quick reference ROMs/asset prototypes | Different language and build dependencies, SDK/resource tool installation, platform packaging and redistribution review; not native Go support |
| C. Lower restricted Go to C/assembly then external compiler | Can accelerate bring-up and independently compare generated behavior | Still requires Go semantics, asset API and runtime; toolchain pinning, diagnostics, portability and reproducibility are harder |

**Recommendation:** use B or small handwritten assembly probes as an
independent reference, aim for A as the integrated product if the
maintainer accepts the investment. Do not silently change the Go-only
build contract to require GCC or Java. Any SDK exporter is an explicit
optional path with an approved license/toolchain decision.

Extract parser/type-check/shared semantic analysis only after golden SMS
outputs prove the seam. An intermediate representation should express
typed arithmetic, control flow, calls and memory/assets, not Z80 registers
or ports. Implement separate 68000 lowering and ABI. Test Go subset
semantics: signed/unsigned sizes, overflow, evaluation order, alignment,
arrays, short circuit and calls; no implication of full Go runtime,
goroutines, GC or arbitrary stdlib. Define separate romkit/genesis
hardware API with shared gameplay vocabulary only where semantics agree.
Existing sources still import romkit/sms. Build target-specific declaration
generation and resource handles, then 68000 reset vectors, header/checksum,
initialization, stack, data/BSS, interrupts, VBlank, VDP transfers, controller
reads, and Z80 audio communication. Preserve bounded reads, atomic output,
deterministic ordering, source-location diagnostics and ROM provenance.
A native Genesis developer must be able to inspect memory/transfer budgets.

## 6. Proposed roadmap and verification gates

Milestones are reviewable deliverables, not promised dates or releases.
Emulation and authoring lanes can develop in parallel once their contract
is agreed, then converge on the same native cartridge.

| Phase | Deliverable | Measurable exit |
| --- | --- | --- |
| P0: protect SMS | Pin baseline hashes and input replays; refactor narrow playback/build seam with SMS only | Existing projects open/save/build, byte-identical ROMs where already contracted; current headless, CPU/VDP/PSG, editor and UI tests pass. Focus, pause, restart and failed build preserve current behavior. |
| P1: Genesis machine shell | Explicit target, 68000 reset, bus, cartridge, RAM and Z80 bus control | Original minimal boot/IRQ ROM, endian/exception/flags tests, clock trace, ambiguous ROM rejection; no full-game claims. |
| P2: video/control | Mode 5, planes/window, SAT, scrolling, DMA/FIFO/IRQ, three-button input, both players | Original tile/scroll/priority/sprite/input probes matched against independent emulator at pinned inputs; H40 20/21 sprites and dot-limit boundaries, correct frame/aspect; H32 acceptance separately. |
| P3: audio | PSG clock/noise, YM2612/DAC, stereo, Z80 scheduling | Register/state tests, exact sample count and channel-pan probe, contention and cue handoff; independently compare documented tolerances and audition separately. |
| P4: authoring/export | Genesis project, four-slot palette, packed tiles, one plane map and sprite/entity | Real editor capture, exact encoded fixture, save/reopen, library indices and original project unchanged, overflow rejected. Reference ROM consumes emitted bytes. |
| P5: native Build & Play | Approved compiler route, startup, API, generated asset bindings, small playable pickup room | Fresh project produces exact native ROM, integrated and independent emulator run same bytes; movement, collection, edit, animation and cue; failed build/restart retains intended artifact. |
| P6: integrated release | A/B/Window editing, actors/scroll, FM authoring, library and docs, supported target matrix | Portable packages and interactive platform smoke checks; original ROM on physical console separately; unaided creator walkthrough and reproducible evidence. |

Avoid waiting for perfect emulation before validating asset exports;
also avoid making every editor Genesis-capable before a native cartridge
consumes the data. The first acceptance game should be a new small Genesis
Pickup Room (not an automatic Bernadete/Tidewatch port): two scrolling
planes, one collectible sprite, collision independent of transparency
and visual priority, saved tile/palette edit and a short original PSG cue.
Add FM after chip/driver are verified. This connects the current workflow
to the hardware differences and gives a demonstration for a future lesson.

## 7. Evidence and risk

- Preserve [ROM provenance](../../testdata/roms/README.md). Use original
  or appropriately licensed test/homebrew ROMs; keep binaries out of Git.
  Bind every run to commit, ROM SHA256, target/profile, input schedule,
  emulator revision and exact sample/frame checkpoints.
- Reuse [machine contract tests](../../internal/emulator/contracts_test.go),
  [playback tests](../../internal/playback/session_test.go),
  [ROMKit dependency guard](../../internal/romkit/dependencies_test.go),
  [project tests](../../internal/smsengine/gui/editor/project/project_test.go)
  and [romtest helpers](../../romkit/romtest/) as patterns. Add dedicated
  Genesis machine, encoder and compiler tests, not mocks of a whole backend.
  Keep current SMS suites and release golden outputs.
- Verify memory/register traces, DMA/IRQ ordering, game inputs, pixels and
  PCM. Distinguish sampling phase/analog audio differences from defects;
  choose exact or tolerated equality before running an independent replay.
  Physical console tests, listening tests, installed native platform
  launches and unaided reader evidence are distinct from passing CI.
- Extend existing [UI](../../.github/workflows/ui.yml) and
  [desktop](../../.github/workflows/desktop.yml) workflows; verify
  generated YAML, headless CLI boundaries, OS packaging and Build & Play.
  Do not require display/Cgo for ROM builds or introduce external tools
  without approval and a reproducible clean install plan.
- Major risks: 68000 engineering scope; multi-clock timing that appears to
  work until a scrolling/audio path; FM fidelity/licenses; shared model
  overgeneralization breaking SMS; Genesis VRAM and per-line dot capacity;
  external tool packaging. Mitigate by target-specific contracts and
  small native ROM probes, staged compatibility matrix, pinned evidence
  and independent checks. Treat support as verified feature/profile
  combinations, not "Genesis works" after a ROM boots.

## 8. Decisions for maintainers

1. H40 only at the first milestone, or H32 as well? Which exact hardware
   revision and reset/TMSS policy?
2. Is engine-owned Go-to-68000 the intended end state, SGDK only an external
   reference? If SDK exporter is accepted, optional or bundled?
3. Keep SMS Engine name/CLI initially (recommended for continuity) and
   expose console choices in UI rather than rename package/module paths?
4. Which explicit asset conversions should the first release provide?
   Recommend copied assets, unchanged indices and game slot ownership.
5. What is the published meaning of "Genesis support": ROM player,
   editor assets/export, integrated native builds, specific clock/video/
   sound target, physical hardware verification? Report these separately.

**Suggested first implementation PR:** introduce the narrow playback
adapter, console selection/artifact descriptor with SMS as the only
registered target and prove unchanged SMS behavior. No Genesis editor or
compiler changes yet. Next, isolated reset/CPU probe. Do not merge this
discussion as a commitment to implement every proposed feature.

## References

- [Sega Genesis Software Manual (1990)](https://nemesis.hacking-cult.org/MegaDrive/Documentation/GenesisSoftwareManual.pdf), hardware overview; pin exact revision/timing references in the hardware decision.
- [Existing SMS scope](../hardware-decisions/00-hardware-scope-and-core-interfaces.md) and [clock model](../hardware-decisions/03-machine-lifecycle-and-shared-timing.md).
- [Current Go ROM contract](../rom-development/20-go-rom-contract.md) and [asset/tooling contracts](../rom-development/14-kit-tooling-and-asset-contracts.md).
- [SGDK upstream](https://github.com/Stephane-D/SGDK), tools, resource compiler and license; independent reference, not a dependency added here.
- [Genesis Plus GX upstream](https://github.com/ekeeke/Genesis-Plus-GX) and [license](https://github.com/ekeeke/Genesis-Plus-GX/blob/master/LICENSE.txt); external reference, not an unreviewed MIT-compatible embed.
