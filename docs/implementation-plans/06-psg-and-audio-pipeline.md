# Implementation Plan: Milestone 6 PSG and Audio Pipeline

## Repository Context and Hardware Decision References

Milestone 6 is defined by [hardware decision 06](../hardware-decisions/06-psg-and-audio-pipeline.md) and [milestone 06](../milestones/06-psg-and-audio-pipeline.md). The decision records the SMS II / NTSC digital policies used here: 10,738,635 machine ticks per second; one PSG input edge per three ticks and one internal PSG tick per 16 input edges; retained SN76489 latch/data protocol; constant-high tone periods 0 and 1; `$8000`-seeded 16-bit SMS LFSR; fixed-point 2 dB attenuation; bipolar mono PCM16; exact rational sample phase; and chip-transition-before-sample ties. Reset, noise-rate mode 3, instruction-step write timing, port direction, and unsupported behavior are also specified there. These are deterministic project policies, not claims of analog fidelity or exact sub-instruction hardware timing.

`internal/audio/batch.go` already defines `audio.Batch`, `SampleFormatSignedPCM16`, and `audio.BatchSource`; no audio-package change is expected. `internal/psg` is currently a package stub. `internal/emulator.Machine` owns `ClockedDevice` scheduling and ROM-backed port routing, with VDP and controller/system ports already routed by direction. `emulator.Tick` is a named type, so the PSG will use the integer `uint64` tick count in its hardware-independent package and a small emulator-owned adapter will bridge it to `ClockedDevice`; this avoids an import cycle. The machine will expose audio through the batch boundary without introducing host APIs.

The workspace already contains uncommitted Milestone 5 work in `internal/emulator/machine.go`, its controller tests, and related files. Implementation must preserve and extend that state. This plan owns only this document, `internal/psg`, and focused audio/machine changes; it does not modify roadmap, architecture, hardware decisions, milestone records, or process records.

## Ordered Implementation Sequence

1. **Implement PSG state and write protocol in `internal/psg/psg.go`.** Add a configured-rate PSG with resettable three 10-bit tone periods, four attenuation values, 3-bit noise control, retained latch, channel outputs/counters, `/3` input and `/16` internal divider phase, noise divider/LFSR state, exact sample remainder, and queued samples. Decode latch bytes and retained-latch data bytes, including partial tone writes and noise/volume writes. Reset to the decision's silent deterministic defaults.
2. **Implement chip transitions and sample generation in `internal/psg/psg.go`.** Advance in integer machine ticks, preserving divider and channel phases across calls. Implement tone periods 0/1 as constant high and 2..`$3FF` as divider-driven toggles. Implement fixed noise rates as internal PSG ticks; select the falling edge of the toggling noise-divider output as the LFSR clock. For mode 3, use tone channel 2's actual falling output transitions, preserving its current period and phase; switching into mode 3 waits for its next falling edge. A noise-register write reseeds the LFSR and resets fixed-rate divider phase, while mode 3 still waits for the next tone-2 falling edge. These edge/reload details are deterministic project policies, not claims about undocumented edge placement. Use periodic/white 16-bit right-shifting LFSR feedback, a compile-time fixed-point attenuation table, bipolar channel contributions capped at 8191 (high is positive, low is negative), four-channel headroom mixing, and final PCM16 clamp. Schedule transitions chronologically against exact rational sample positions and apply chip transitions before samples at ties. Retain the sample remainder across advances and drains.
3. **Expose the batch source from the PSG.** Implement `DrainAudio() audio.Batch` with configured rate and signed PCM16 format, transferring and clearing queued samples. Empty batches retain metadata; draining changes neither clock/channel/sample phase nor time. Leave `internal/audio/batch.go` unchanged unless implementation evidence requires a contract correction.
4. **Integrate the PSG with ROM-backed machine ownership and port routing in `internal/emulator/machine.go`.** Construct a PSG from `Config.AudioSampleRateHz`, add it to machine-owned reset/advance scheduling through the tick adapter, and expose its batch source via the machine. Route write-only `$40-$7F` transactions, including `$7E/$7F`, to the same PSG write method. Leave reads in this range unclaimed (`$FF`) and preserve VDP `$80-$BF` and input/controller routing. Preserve the existing CPU-step-then-device-advance rule and reset ordering.
5. **Add focused package tests in `internal/psg/psg_test.go`.** Cover protocol sequencing, exact clock/tone timing, volumes/mixing, LFSR behavior/rates, exact sample counts and transition ties, chunking invariance, drain behavior, and reset/replay using synthetic writes and ticks.
6. **Add machine integration tests in `internal/emulator/machine_psg_test.go` and extend only existing focused tests if needed.** Verify all mirrored writes update one PSG, PSG reads do not expose state, VDP/controller routing remains intact, a CPU-step write takes effect before its following device advancement, machine advancement generates audio, draining does not advance `Machine.Now`, and machine reset/replay generates identical batches. Use synthetic ROMs only.
7. **Run required verification in order.** Run focused `go test ./internal/psg ./internal/audio ./internal/emulator ./internal/bus`, then uncached `go test -count=1 ./...`, then `go vet ./...`. Fix only in-scope failures and report any gate that cannot be completed.

## Unit/Integration Test Matrix and Verification Commands

| Area | Cases | Location |
| --- | --- | --- |
| Latch/data protocol | All channel/type selectors; immediate low-nibble tone update; high-six-bit data replacement preserving low nibble; latch retention; volume and noise data writes; reserved noise bits ignored | `internal/psg/psg_test.go` |
| Clock and tone | One internal edge per 48 machine ticks; exact period-2 and representative-period toggle spacing; periods 0/1 constant high; retained phase over uneven advances | `internal/psg/psg_test.go` |
| Noise | Periodic and white feedback golden sequences from `$8000`; all four rates; mode 3 follows tone-2 period/phase under the documented policy; writes reseed and reload; rate changes/replay deterministic | `internal/psg/psg_test.go` |
| Attenuation and mixing | Codes 0/15 maximum/silence; intermediate fixed table monotonicity and values; bipolar channel signs; four-channel headroom; deterministic clamp | `internal/psg/psg_test.go` |
| Sample timeline | Exactly configured samples per second (including 44,100 Hz); rational quotient/remainder at another rate; transition-before-sample tie; one combined advance equals split advances and final state | `internal/psg/psg_test.go` |
| Batch/reset | Correct rate/format and mono ordering; drain transfers then empties; empty drain metadata; drain preserves phase; reset clears queue/phase and replay reproduces samples | `internal/psg/psg_test.go`, `internal/emulator/machine_psg_test.go` |
| Machine integration | Every `$40-$7F` write mirror reaches PSG; `$7E/$7F` reads remain `$FF`; VDP and controller routes unchanged; CPU instruction-step boundary; device advancement generates batches; drain leaves machine time unchanged; reset/replay matches | `internal/emulator/machine_psg_test.go` |

Required commands:

```sh
go test ./internal/psg ./internal/audio ./internal/emulator ./internal/bus
go test -count=1 ./...
go vet ./...
```

## Acceptance Criteria

- `internal/psg` implements deterministic SMS II / NTSC latch/data writes, three tone channels, one noise channel, divider timing, reset behavior, and the decision's documented LFSR convention.
- Tone and noise timing uses integer machine ticks only, with the selected `/3` and `/16` domains and no wall-clock or floating-point phase.
- Samples are deterministic mono signed PCM16 at the configured sample rate, use the fixed-point attenuation/headroom/clamp policy, and have exact rational long-run sample counts and segmentation-invariant output.
- PSG transitions and sample instants are processed chronologically with chip transitions applied first at ties. Noise mode 3 follows tone channel 2 by an explicit deterministic phase/reload policy.
- Draining returns the configured batch metadata and queued samples without advancing emulated time, divider phase, channel state, or sample phase.
- The ROM-backed machine owns, resets, and advances its PSG. Writes to all `$40-$7F` aliases share one PSG path; reads there remain deterministic unclaimed reads; VDP and controller/system behavior remains unchanged.
- Synthetic headless tests cover the specified protocol, tone/noise timing, mixing, sample accounting, drains, reset/replay, and machine routing without commercial ROMs, frontend imports, or audio hardware.
- No host audio APIs, playback, stereo, YM2413/FM, analog clipping model, exact bus-cycle timing, or unsupported reads are added or claimed. Roadmap status remains unchanged.

## Open Questions and Risks

- No hardware or milestone scope decision is unresolved in the referenced records. The decision leaves one noise-divider edge and the tone-2 phase when selecting noise rate 3 to deterministic implementation policy; this plan selects falling edges, preserves tone-2 phase, and documents that these are project conventions rather than hardware facts. Sample/transition ties are explicitly prescribed.
- The `ClockedDevice` tick type creates a package boundary: use an emulator adapter rather than importing `internal/emulator` from `internal/psg` or changing the established tick type.
- Sample generation must preserve exact rational positions while processing high-frequency chip transitions chronologically. Tests should include coincident and adjacent sample/transition events so a rounding shortcut cannot silently violate the tie rule.
- The currently dirty machine router and tests contain Milestone 5 behavior. Extend them without discarding controller state, direction filtering, VDP aliases, or existing user changes.
- Golden LFSR sequences establish only the selected SMS II project convention, not equivalence across SN76489-family variants. Fixed-point attenuation is likewise a deterministic PCM policy, not a measured analog response.
- Device reset and CPU port-write scheduling remain instruction-stepped; no test or documentation should imply sub-instruction PSG bus timing.