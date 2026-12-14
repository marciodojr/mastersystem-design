# PSG and Audio

The **programmable sound generator** (PSG) is the sound chip. Games write register values to control three tone channels and one noise channel; the chip combines their output. See the [sound overview](00-mastersystem-overview.md#sound-input-and-timing) and [PSG hardware decision](../hardware-decisions/06-psg-and-audio-pipeline.md) for the selected SMS II profile and sources.

## From Emulated Sound to Speakers

In this emulator, [`internal/psg`](../../internal/psg/psg.go) advances from machine ticks and generates deterministic mono signed PCM16 samples. **PCM** is a sequence of numeric sample values; the configured sample rate says how many samples represent one second. The default is 44,100 samples per second, as defined in [`profile.go`](../../internal/emulator/profile.go). The machine's `DrainAudio` returns generated samples without advancing emulated time.

The [playback queue](../../internal/playback/audio_queue.go) converts and queues samples for host playback. A host audio reader consumes the queue; an empty queue returns silence. It does not step the CPU or drive hardware timing. See [Ebitengine and the frontend](12-ebitengine-frontend.md) for the host boundary.

Synthetic samples and queue reads do not prove that a speaker produced sound. The emulator does not claim analog output-stage fidelity, FM sound, or cycle-timed PSG writes. Audible output depends on the host's audio backend; the [user manual](../user-manual.md#video-audio-and-focus) describes the observed host behavior and its limits.

## Try a ROM-Free Test

```sh
go test -count=1 ./internal/psg -run '^TestOneSecondSampleCountDrainAndResetReplay$' -v
```

Run this from the repository root; it should report `PASS`. In [`psg_test.go`](../../internal/psg/psg_test.go), trace how one second of machine ticks produces 44,100 samples at the configured rate, how a second drain is empty without advancing phase, and how reset/replay yields the same batch. This checks deterministic digital behavior without a ROM, window, or audio device; it is not an acoustic or hardware-fidelity test.