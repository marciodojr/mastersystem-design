# M25 release desktop validation

Repeat the editor-to-ROM walkthrough from the clean release candidate on Ubuntu 26.04.1 LTS amd64. Use the isolated Xvfb, Mesa software rendering, and PipeWire monitor workflow from [M23](23-go-pickup-validation.md). The editors and emulator use the candidate's pinned Ebitengine version. Keep the active desktop and default audio routing out of the test. No remote desktop is needed.

1. Build `smsbuild` with `CGO_ENABLED=0` and build the desktop commands using their normal Linux toolchain. Copy the candidate's original pickup gem and effects projects into temporary storage so the editors launch with the release inputs.
2. Open the gem in `smstile` and click **Export**. Open the pickup effects library in `smssound`, inspect the **Pickup** and **Restore** effects, and click **Export all PSG**. Keep hashes of the tile, palette, and both chime exports.
3. Copy the candidate's pickup Go source and manifest into a temporary build directory. Supply the actual editor exports and run `smsbuild` with an empty `PATH`. Record the ROM hash and compare two independent builds.
4. Launch that ROM in the desktop emulator. Capture initial cyan, movement, green after Z, and cyan after X. Hold each action key beyond the effect and verify the displayed color stays stable. Capture the test emulator's PipeWire sink monitor across both presses. Check for one chime per press and silence before, between, and after the effects. Exact frame and PSG assertions belong to the release candidate's headless integration tests.

Use only temporary build outputs and captures. Stop the isolated apps and unload the temporary sink after the run. This checks the release workflows and measured desktop output. Physical controllers, speaker audibility, and SMS console hardware require separate evidence.

## Release candidate results

Built the commands from a clean source copy with Go 1.27.4 on Ubuntu 26.04.1 LTS amd64. Used Ebitengine v2.9.8, Xvfb 21.1.22 with `-screen 0 1280x960x24 -nolisten tcp`, Mesa 26.2.4 software rendering, and PipeWire 1.6.2. Set `LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=x11` for the isolated desktop apps. Disabled Go VCS stamping for the source-copy command builds.

Opened the candidate projects in the editors and captured both **Pickup** and **Restore** selected in the sound editor. Clicked **Preview** for each effect, then used **Export** and **Export all PSG** to produce the actual release workflow inputs below. The preview check covered the editor controls. The audio capture below comes from the emulator.

| Export | SHA-256 |
|---|---|
| `tiles.bin` | `1c6df3def964c3ae25393102858b3372aa991913217a50d356c7e28658bceb32` |
| `palette.bin` | `bf0d1b835817b93c18173bd130e195852bf1e22efcfa44c32774cece9c990279` |
| `01-Pickup.psg` | `5629b57f597050ad6bdddd55c5752ab903c9b1e52ba96b7db7bd5b9d4dab250d` |
| `02-Restore.psg` | `f0a02a33779e27d71457f7dd22e492b6c844bfcaa68313d8dc8c137268cfe0b5` |

Built twice in fresh directories with `CGO_ENABLED=0 go build -buildvcs=false` for the builder and `env PATH=` for both builder invocations. Both 32 KiB ROMs matched byte for byte. SHA-256 was `d44221514f6ca6ac72cdec03bf4fac89ca1bd1824927e9fb7e20fc837c8b4b2e`.

In the 768×504 emulator window, holding Right moved the gem's center from x=299.5 to x=467.5, with y unchanged. Holding Z made the gem green. Releasing Z and pressing it again left the same green frame. Holding X restored a frame identical to the cyan frame after movement. The white highlight remained white throughout, and the frontend log observed both logical button states.

Used a per-process ALSA config and set `PIPEWIRE_NODE` to the numeric ID of a temporary stereo sink. Confirmed the emulator stream reached the sink before sending input. An 8.4-second, 48 kHz stereo signed 16-bit PCM recording of its monitor contained two nonzero bursts in 50 ms RMS windows. Peak RMS was 757.9 sample units for Z and 611.0 for X. Other complete windows had RMS 0.0, including during the repeated Z press. Positive crossings in steady portions of the bursts gave approximate pitches of 440, 552, and 658 Hz, then 658, 495, and 372 Hz. Host scheduling and buffering affect desktop timing. The headless integration checks exact PSG frames.

Stopped the editors and emulator, shut down the isolated Xvfb sessions, and unloaded the temporary sink. The screenshots, ROMs, and PCM capture stayed in local temporary storage.
