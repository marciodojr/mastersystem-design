# Milestone 6: PSG and Audio Pipeline

**Status:** Complete, as recorded by the [roadmap](../roadmap.md).
**Hardware decision record:** [PSG and audio pipeline decisions](../hardware-decisions/06-psg-and-audio-pipeline.md)
**Scope:** SMS II / NTSC digital PSG behavior, deterministic mono PCM16 batches, and machine-owned integer-tick advancement. This milestone does not implement host playback.

## Outcome

The PSG and audio batch pipeline are implemented and verified headlessly. The machine owns PSG reset and clock advancement; audio drains transfer generated samples without affecting emulated time or device phase. Existing VDP and controller routing remains intact.

## Verified Behavior

- **Protocol and channels:** [`internal/psg`](../../internal/psg/psg.go) implements three 10-bit tone periods, four attenuation registers, the 3-bit noise control, retained latch selection, partial tone writes, and latch/data writes for noise and attenuation. Tests cover each tone and volume channel, retained selection, noise writes, and deterministic reset state in [PSG tests](../../internal/psg/psg_test.go).
- **Clocking and noise:** PSG advancement uses the 10,738,635 Hz machine tick domain, one input edge per three ticks, and an internal `/16` divider. Tests verify the 48-tick internal edge, tone divider timing including periods 0/1 policy, fixed noise rates, tone-channel-2 noise clocking, and periodic/white LFSR sequences from the selected `$8000` seed. These are the recorded SMS II project conventions, not claims about every related chip.
- **PCM batches:** Samples are deterministic mono signed PCM16 at the configured rate. Integer sample-phase accounting produces exactly 44,100 samples over one emulated second at the default rate; fixed attenuation, bipolar mixing, headroom, and PCM16 clamping are covered by PSG tests. Transition/sample ties follow the documented transition-first rule, and split advances produce the same samples and final state as a combined advance.
- **Drain invariance:** `DrainAudio` returns the configured sample rate and signed PCM16 format, transfers and clears pending samples, and preserves PSG phase. Tests cover empty drains and verify that draining does not advance PSG state. Machine tests additionally verify that drains do not advance `Machine.Now()`.
- **Machine and port integration:** The ROM-backed machine resets and advances the PSG through its device lifecycle. Writes to every port in `$40-$7F`, including `$7E/$7F`, remain PSG-owned. Reads in that range are VDP-owned: even addresses return the V counter and odd addresses return the H latch, including their mirrored aliases. Tests verify instruction-step write timing, read parity and ownership, machine audio generation, reset/replay determinism, and preservation of VDP/controller routes. This direction-aware read behavior does not change M6's audio scope or completed status.

## Verification

The focused PSG, audio, emulator, bus, and CPU test command passed, followed by uncached repository tests and vet:

```sh
go test -count=1 ./internal/psg ./internal/audio ./internal/emulator ./internal/bus ./internal/cpu/z80
go test -count=1 ./...
go vet ./...
```

The roadmap records these gates as passed. Relevant evidence is in [PSG unit tests](../../internal/psg/psg_test.go), [machine PSG integration tests](../../internal/emulator/machine_psg_test.go), and the [audio batch contract](../../internal/audio/batch.go).

## Limits and Non-Goals

- PCM is a deterministic digital project policy, including its fixed attenuation and mixing; it is not calibrated analog output fidelity.
- PSG writes take effect at the existing instruction-step boundary, after the CPU step completes and before devices advance by that step's ticks. Exact intra-instruction or bus-cycle timing is not implemented or claimed.
- Host audio playback, callbacks, device negotiation, buffering, pacing, frontend integration, and wall-clock timing are not implemented.
- Stereo/Game Gear PSG behavior, YM2413/FM, and other PSG variants are outside this milestone. No variant equivalence is claimed.
- Analog filtering, dither, gain, measured voltage response, and SMS II analog clipping behavior are not modeled.
- Tests establish synthetic deterministic behavior only; they do not establish commercial-ROM compatibility or exact physical startup and analog behavior.

## Completion Criteria

The roadmap exit criterion is met: deterministic audio samples can be generated and tested headlessly, while host playback remains outside the emulated hardware boundary. Protocol, clocking/noise, PCM accounting, drain invariance, machine integration, and reset/replay behavior have focused test coverage; repository test and vet gates passed.