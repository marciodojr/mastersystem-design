# Milestone 6: PSG and Audio Pipeline

**Status:** Recommended hardware and implementation decisions for Milestone 6; PSG behavior and audio generation are not implemented or verified by this record.
**Scope:** SMS II / NTSC SN76489-compatible PSG, mirrored CPU I/O writes, deterministic mono PCM generation, and a host-independent audio batch boundary.
**Roadmap status:** This record does not change the roadmap status.

## Decision Summary

Implement the Sega-integrated SN76489-compatible PSG as three tone channels plus one noise channel. Advance it from the approved integer machine-tick timeline, decode PSG writes from every port in `$40-$7F`, and emit deterministic mono signed PCM16 batches at the configured sample rate. Use the existing 44,100 Hz default. Preserve register-write order and chip phase across batches; neither draining audio nor host playback advances emulated time.

No additional decision blocks this milestone. Use a 16-bit SMS LFSR, SMS white-noise taps, deterministic silent reset defaults, fixed-point attenuation/mixing, and exact rational tick-to-sample accounting as specified below. Host device negotiation, buffering, and playback remain frontend responsibilities.

## Repository Contracts and Boundaries

- [Roadmap](../roadmap.md) requires PSG registers/channel state, deterministic host-independent samples, register/channel/timing tests, and documented unsupported behavior. This record changes no status.
- [Architecture](../architecture.md) assigns sound-chip behavior to `internal/psg`, audio batches to `internal/audio`, machine time/device advancement to `internal/emulator`, and playback to `internal/frontend`.
- [Approved profile](00-hardware-scope-and-core-interfaces.md) selects North American SMS II / NTSC, with a 10,738,635 Hz integer master-tick rate. The conventional system/PSG input clock is 3,579,545 Hz, exactly one input edge per three project ticks.
- [Machine timing decision](03-machine-lifecycle-and-shared-timing.md) schedules a complete CPU step before advancing devices by its reported ticks. Port writes occur during the CPU step, before that aggregate advancement; this is deterministic instruction-stepped behavior, not PSG bus-cycle timing.
- [Audio batch contract](../../internal/audio/batch.go) already defines deterministic mono `[]int16` batches, `SampleFormatSignedPCM16`, an explicit `SampleRateHz`, and a host-independent `BatchSource`.
- [Profile configuration](../../internal/emulator/profile.go) already sets `DefaultAudioSampleRate` to 44,100 Hz and rejects a zero sample rate. The value is configuration, not implemented playback.
- [Input/I/O decision](05-controller-input-and-io-ports.md) establishes direction-aware port dispatch. PSG owns writes in `$40-$7F`; reads in this range are not PSG reads. The [2026-12-06 counter addendum](2026-12-06-vh-counter-reads.md) now specifies VDP-owned even/odd reads in this range; this does not change PSG write ownership.
- [Current PSG package](../../internal/psg/doc.go) is only a package stub. [Current audio package](../../internal/audio/batch.go) defines the batch boundary but does not generate samples.

These are project contracts and present repository evidence, not proof that PSG behavior exists.

## Sourced Hardware Facts

The chip-level and SMS-specific details below are drawn primarily from SMS Power's SN76489 reverse-engineering notes, including hardware sampling credited there to Charles MacDonald. These are specialist technical references, not a Sega or Texas Instruments specification for the integrated SMS II implementation. The Sega service-manual reproduction is primary-source material for console clock measurements, but its hosted text is OCR and warns of possible errors.

### Clock and tone channels

- The Sega service manual gives a 10.738635 MHz NTSC oscillator and 3.579545 MHz system clock. SMS Power describes the PSG as receiving the system clock and internally dividing it by 16. For this approved profile, that is one PSG input edge per three machine ticks, then one PSG internal/divider clock per 16 input edges: one internal PSG clock per 48 machine ticks (nominal 223,721.5625 Hz).
- The SN76489 family has three 10-bit tone period registers and separate 4-bit attenuation registers for all three tones and noise. The register value reloads a divider; output toggles on divider expiration. For ordinary values, tone frequency is `inputClock / (32 * N)`, where `N` is the 10-bit period. SMS Power documents values 0 and 1 as a constant-high tone output for the Sega implementation, rather than a useful divided square wave.
- Tone channel 2 is also a selectable noise clock source. Do not mistake the system input clock, the internal `/16` clock, and a tone output frequency for the same rate.

### Write/latch protocol

- PSG data writes are 8-bit and write-only. A byte with bit 7 set is a latch/data byte, `%1 cc t dddd`: `cc` selects tone channels 0-2 or noise channel 3, `t` selects attenuation when set and tone/noise control when clear, and `dddd` updates the selected register's low bits.
- A byte with bit 7 clear is a data byte. For a tone register, its low six bits replace bits 4-9 while the previous low nibble remains. For attenuation, the low four bits replace the selected channel's attenuation. For noise, the low three bits replace mode/rate; unused high bits are discarded.
- The selected register remains latched across data bytes and is not cleared when other latch bytes are written. A tone latch immediately changes its low nibble; it does not wait for a later data byte. Noise/attenuation registers also accept data bytes, so data writes must not be discarded merely because the register is not a tone period.
- The noise register's low two bits select divider rates 16, 32, 64, or tone channel 2; bit 2 selects periodic versus white noise. The register is three meaningful bits wide.

### Attenuation, noise, and output

- The 4-bit volume fields encode attenuation, not linear amplitude: 0 is maximum and 15 is silence. SMS Power describes approximately 2 dB per step, with 15 hard-muted. The precise analog voltage response depends on the integrated chip and downstream circuitry.
- In SMS 1 and SMS II, the noise generator is described as a 16-bit LFSR. White-noise feedback uses bits 0 and 3 (mask `$0009`) and feeds bit 15; periodic mode feeds back bit 0. The output is taken from the shifted-out low bit in the documented right-shifting convention. The LFSR advances on one edge of the noise divider's toggle output, not on every input-clock edge.
- SMS Power reports the SMS noise sequence from hardware sampling and says writing the noise register seeds the shift register with only its highest bit set. Its notes also document family variants with 15-bit registers, different taps/feed locations, and inverted output conventions; those must not be silently applied to SMS II.
- SMS II's PSG output is mono. The Game Gear adds a PSG stereo mask at its separate port `$06`; it is not part of this SMS II profile. SMS Power also notes a measured SMS II output-stage clipping quirk at the loudest levels, but does not provide a complete calibrated transfer curve. YM2413/FM and other model/region features remain outside this milestone.
- SMS Power's SMS I/O map assigns SN76489 writes across `$40-$7F`, with `$7F` recommended in documentation and some software using `$7E`. Port reads are separate: the map assigns mirrored V/H counter reads by parity in this range. The earlier project deferral is superseded by the counter addendum; these reads must never be treated as PSG register reads.

## Project Policies and Recommended Defaults

These decisions provide repeatable digital behavior. They are not claims about analog fidelity, all Sega chip revisions, or physical power-on state.

### Clock integration and sampling

- Advance the PSG using the machine's 10,738,635 Hz integer tick domain. Model the PSG system input as one edge per three ticks and its internal divider as one edge per 16 input edges. Preserve both divider phase and channel counter phase across `Advance` calls. Do not use wall time, host callbacks, floating-point phase, or audio-device buffer size to move PSG state.
- Convert ticks to configured samples with an integer/rational phase accumulator: for elapsed `T` ticks and sample rate `R`, the sample count is the quotient of `(priorRemainder + T * R) / 10,738,635`; retain the remainder for the next advance. Emit each sample at its deterministic position within the interval while processing PSG transitions in chronological order. Define a stable tie rule for a chip transition and sample at the same emulated instant (recommended: apply the chip transition before sampling). Reset the sample remainder to zero. This yields exactly `R` samples per emulated second and makes chunking equivalent to one uninterrupted advance.
- Keep PSG and sample phase continuously running across audio drains. `DrainAudio` transfers already-generated samples and must not reset oscillator state, add silence based on host latency, or advance time. Empty drains return an empty batch with the configured rate and signed PCM16 format.
- The current machine executes I/O effects inside a CPU step, then advances the PSG by the whole step. Treat a PSG write as taking effect at the project-defined instruction-step boundary for now. Verify deterministic behavior at this boundary, but do not claim exact write-cycle placement, sub-instruction waveform timing, or CPU/PSG bus races. This limitation does not block the approved milestone.

### Registers, noise, and reset

- Maintain one selected latch plus 3 tone periods, 4 attenuation values, and the 3-bit noise control. Decode writes exactly by bit 7 and register type; retain latch selection for following data bytes and update partial register fields immediately.
- Use a 16-bit right-shifting noise register with initial/reset seed `$8000`. For white noise, compute feedback as parity of `state & $0009` and insert it at bit 15. For periodic noise, feed back the outgoing bit 0. Use the resulting bit 0 as the noise output following each shift, and document this phase convention in tests. A write to the noise register (including a data byte targeting it) resets the LFSR to `$8000` and reloads its noise-divider phase.
- Reset tone periods and noise control to zero, all four attenuation values to `$F` (silent), channel outputs/counters and divider phases to deterministic zero, latch selection to tone 0, noise LFSR to `$8000`, sample remainder to zero, and queued samples to empty. Sega-integrated devices are reported to initialize tone/noise registers to zero and volumes to one, but exact physical startup state is not guaranteed across hardware; the documented reset is the emulator's repeatable policy.
- Interpret tone periods 0 and 1 as constant-high output for this SMS Sega-integrated target. For period values 2 through `$3FF`, toggle at the documented divider expiration. In noise-rate mode 3, derive noise divider timing from tone channel 2, including its current period and phase according to a documented deterministic rule; do not substitute a fixed noise frequency.

### Mono mixing and batch contract

- Produce mono signed PCM16, matching `audio.Batch`. Use fixed-point attenuation ratios corresponding to 2 dB steps for values 0-14 and exact zero for 15. Store deterministic integer constants; do not calculate the table with runtime floating point. Treat each digital channel output as a zero-centered bipolar contribution, sum all four channels in a sufficiently wide signed accumulator, and divide by four for fixed headroom. Clamp to `[-32768, 32767]` as a final safety bound. Thus four aligned full-scale channels do not overflow under the selected scaling.
- Use a per-channel peak contribution no greater than 8191 before attenuation, so the four-channel sum remains within signed PCM16 after scaling. This normalization and bipolar representation are project choices; they are not a measured SMS II voltage model. Do not emulate the SMS II analog clipping quirk in this milestone because its transfer curve is not established. Do not add host-dependent gain, dither, resampling, filtering, or stereo panning to the PSG package. A frontend may duplicate mono samples to a stereo device.
- Preserve the configured sample rate on every batch and report `SampleFormatSignedPCM16`. Keep host audio APIs, device negotiation, playback pacing, and buffering outside `internal/psg`, `internal/audio`, and machine time advancement.

### I/O routing and unsupported behavior

- Route every CPU write to `$40-$7F` to the same PSG data-write path, including aliases `$7E` and `$7F`. This follows the documented mirror range; `$7F` remains the conventional address. Decode by access direction: PSG has no readable register. Preserve the existing VDP route at `$80-$BF` and controller/system routes at their already-defined addresses.
- Do not consume reads from `$40-$7F` as PSG state. V/H counter reads belong to the video/timing boundary under the counter addendum; until that behavior is implemented, the existing deterministic fallback may remain temporarily, but it is no longer the approved target behavior. YM2413/FM ports, Game Gear stereo control, analog output, and undocumented open-bus behavior remain unsupported.
- Reset PSG state through machine-owned device reset alongside other clocked devices. Reset must clear queued samples and phase so reset/replay from the same configuration, ROM, and input sequence yields identical batches.

## Variants and Evidence Limits

- “SN76489” covers related chips whose input divider, LFSR width/taps, output polarity, startup state, and analog response can differ. The SMS target uses Sega's integrated PSG implementation, not an arbitrary discrete SN76489 variant. The `/16` input divider and 16-bit SMS LFSR are selected from SMS-specific references; do not generalize them to future non-SMS profiles.
- SMS Power's LFSR bit order is a convention for describing the same sequence, and its own notes warn that opposite shift/output polarity or alternative feedback masks can produce inverted or different patterns. The `$0009`, `$8000`, right-shift convention is the selected deterministic SMS II default; retain the source and uncertainty in any future compatibility claim.
- The reported SMS II high-volume clipping is qualitative/empirical. Exact board, VDP revision, output stage, load, and measurement affect analog results. The fixed-point linear attenuation table and headroom policy intentionally target stable PCM, not analog waveform capture.
- The integer sample phase gives exact long-run sample counts. The current instruction-stepped CPU path still limits PSG register writes to instruction boundaries. Better CPU bus-cycle scheduling would be a later architectural change, not a prerequisite for this milestone.

## Synthetic Verification Guidance

Tests should use direct PSG writes and exact tick advancement where possible, plus a small machine integration test. They must not require a commercial ROM, frontend, host audio device, or wall clock.

- **Latch/data protocol:** verify latch channel/type decode; low-nibble tone replacement; high-six-bit data replacement without changing the low nibble; immediate partial tone update; data-byte updates for volume and noise; latch retention across data bytes; and noise channel selection. Include writes to noise/volume followed by data to catch dropped data bytes.
- **Tone timing:** verify the 48-machine-tick internal PSG edge relationship; exact toggle intervals for periods 2 and a representative nontrivial value; period 0/1 constant-high policy; frequency relation `inputClock / (32 * N)` for `N >= 2`; retained phase across uneven advances; and representative period `$FE` near 440.4 Hz.
- **Attenuation/mix:** verify codes 0 and 15 are maximum and silence, respectively; intermediate levels are monotonic and match the fixed table; channel signs are centered as selected; four-channel aligned peaks remain in range; and saturation is deterministic for defensive extreme values.
- **Noise:** verify all four rate selectors, including tone-2 clock selection; white and periodic feedback independently; seed `$8000`; expected first output bits and an agreed golden sequence; noise-register writes reseed/reload; deterministic replay; and the chosen phase when switching noise rate or changing tone 2. Avoid claiming all SN76489-family LFSRs are identical.
- **Tick/sample integration:** at 44,100 Hz, one emulated second yields exactly 44,100 samples; arbitrary elapsed intervals produce the quotient/remainder expected from integer phase; split advances and one combined advance yield identical samples and final oscillator state; sample positions around PSG transitions follow the documented tie rule; reset restores sample phase and empties pending audio.
- **Batches and host independence:** assert configured `SampleRateHz`, `SampleFormatSignedPCM16`, mono sample order, stable batch drain ownership/clearing, empty-drain behavior, and that draining does not advance PSG or machine time. No audio backend or frontend import is required.
- **Bus and machine integration:** verify all writes `$40-$7F` reach the same PSG state, including `$7E/$7F`; reads in that range are routed to VDP counters by parity rather than PSG state; existing VDP/controller routing is preserved; machine advancement, not audio drains, advances PSG; CPU-step writes have deterministic instruction-boundary semantics; and machine reset/replay reproduces identical audio batches.

These checks establish synthetic behavior and reproducibility. They do not prove commercial-game compatibility, analog SMS II output fidelity, exact intra-instruction bus timing, or behavior of unselected PSG variants.

## References

### Hardware references

- [SMS Power: SN76489](https://www.smspower.org/Development/SN76489) — specialist reverse-engineering reference for register/latch protocol, tone/noise divider behavior, volume attenuation, SMS-specific LFSR taps/seed, family variants, and Game Gear stereo extension. Hardware-sampling attributions and uncertainty are noted on the page.
- [SMS Power: I/O Port Map](https://www.smspower.org/Development/IOPortMap) — SMS port-direction map, PSG write aliases, and mirrored V/H-counter reads.
- [SMS Power: Clock Rate](https://www.smspower.org/Development/ClockRate) — NTSC system-clock relation and the conventional 3.579545 MHz value.
- [Sega Master System Service Manual (OCR and scans)](https://www.smspower.org/Development/SegaMasterSystemServiceManual) — primary-source service data for 10.738635 MHz oscillator and 3.579545 MHz system clock; hosted OCR may contain errors.
- [SMS Power: Master System](https://www.smspower.org/Hardware/MasterSystem) and [Game Gear](https://www.smspower.org/Hardware/GameGear) — console hardware context; Game Gear hardware description identifies true stereo as a distinction from SMS, while SN76489 notes its PSG stereo mask at port `$06`.

### Project references reviewed

- [Roadmap](../roadmap.md), [architecture](../architecture.md), and [Milestone 0 hardware decision](00-hardware-scope-and-core-interfaces.md) — approved SMS II / NTSC profile, timing ownership, audio boundary, and milestone requirements.
- [Machine lifecycle decision](03-machine-lifecycle-and-shared-timing.md) and [Milestone 5 I/O decision](05-controller-input-and-io-ports.md) — instruction-step device advancement and direction-aware port composition.
- [Audio batch contract](../../internal/audio/batch.go), [PSG package stub](../../internal/psg/doc.go), [machine implementation](../../internal/emulator/machine.go), and [profile/sample-rate configuration](../../internal/emulator/profile.go) — current package boundaries and configuration, not implemented PSG/audio behavior.
