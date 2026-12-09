# Use the SMS Sound Editor

Use `smsengine sound` to edit named PSG effects and music. From the repository root, open an existing project or pass a new path to start a blank library. Audio preview uses the host’s configured sound output. [Desktop prerequisites](../user-manual.md#prerequisites) · [PSG steps and timing](../concepts/17-steps-frames-and-the-smssound-editor.md)

```sh
# export EGL_PLATFORM=x11
./scripts/go-desktop run ./cmd/smsengine sound -project romkit/build/sound-project.json
```

Uncomment the setting if the editor hits the documented Wayland startup crash. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

![Sound editor showing the pickup chime timeline and PSG channel controls](../images/pickup-smssound-chime.png)

## Edit a multi-effect project

Use the **Effects** arrows to switch between named effects. Click **Rename** and press **Enter** to apply the new name, or press **Escape** to keep the old one. Names are unique and can use up to 24 letters, digits, spaces, hyphens, or underscores. **Add effect** creates a separate sequence. **Move left** and **Move right** change the order, and **Remove effect** requires a second click to confirm.

Each **Steps** page shows eight steps. Use **Move up** and **Move down** to reorder the selected step, then preview again because channels on **Hold** inherit their preceding state. Valid ranges are 1–65,535 frames, 1–1,023 for tone period, and 0–15 for attenuation. Higher tone periods lower the pitch. Lower attenuation makes the channel louder.

**Reopen** reloads the saved project. Single-effect projects open as one named effect in the editor. Use `-export-dir` to choose a parent directory for export snapshots. If preview is silent, check the audio output and whether at least one step sets a channel's attenuation below 15.

## Edit, preview, and export

1. Click a step to see its channels. Use **Add step** to duplicate the selected step and insert the copy after it. Set the duration in **Frames**. The sliders let you explore settings. Click a number and type to set it precisely. Press **Enter** or click away to apply, or press **Escape** to cancel.
2. Switch a channel to **Update** to change its settings or to **Hold** to preserve the prior settings. For noise, choose **White** or **Periodic** and one of **16**, **32**, **64**, or **Tone 3**.
3. Press **Space** or click **Preview** to start or stop playback. With **Loop preview** enabled, the editor repeats the piece. Click **Save** to keep the named effects and the loop setting.
4. Click **Export all PSG** to produce an ordered snapshot with one `.psg` file per effect. Each file contains one pass of its piece. Reordering effects changes the filename prefixes, so use the names to identify the exports you want. [Generate sound candidates](generate-assets.md#generate-an-error-cue) · [Reuse a library sound](use-asset-library.md#reuse-a-sound)

## Build and preview three effects

Create a named effect for each exercise with **Add effect**. Switch between them with the **Effects** arrows and press **Space** to preview the selected effect from the start. Drag the sliders to explore settings, or click a number to type the exact frame count, tone period, or attenuation. Press **Enter** to apply it or **Escape** to cancel. The frame slider gives smaller values more room, which makes short effects easier to adjust. A duplicated step starts with the previous step’s settings. Set any channel omitted from the new step to **Hold**.

```sh
./scripts/go-desktop run ./cmd/smsengine sound -project romkit/build/sound-exercises.json
```

### Menu confirmation

Use one channel to make a short rising two-note sound. Give the second note a softer ending by increasing attenuation.

| Step | Frames | Tone 1 update |
|---|---:|---|
| 1 | 4 | Period 254, attenuation 5 |
| 2 | 6 | Period 170, attenuation 8 |

Listen for the rise in pitch. Swap the steps to make a lower-pitched ending, then restore their order.

### Landing puff

Start with noise and a low tone together. On the next step, turn off the tone and leave a quieter noise tail.

| Step | Frames | Tone 1 | Noise |
|---|---:|---|---|
| 1 | 3 | Update to period 380, attenuation 7 | Update to White, rate 16, attenuation 5 |
| 2 | 5 | Update to period 380, attenuation 15 | Update to White, rate 16, attenuation 11 |

Try setting Tone 1 to **Hold** in step 2 and compare the two endings. The sustained tone makes it easy to hear the difference between holding and muting a channel.

### Two-pulse alert

Use a pair of tones for the first pulse, mute both for a gap, then repeat at a higher pitch.

| Step | Frames | Tone 1 update | Tone 2 update |
|---|---:|---|---|
| 1 | 5 | Period 254, attenuation 6 | Period 202, attenuation 8 |
| 2 | 5 | Period 254, attenuation 15 | Period 202, attenuation 15 |
| 3 | 5 | Period 202, attenuation 6 | Period 170, attenuation 8 |

Lengthen the middle step to hear how timing makes the two pulses easier to distinguish. For a descending example, open the [restore chime project](../../romkit/examples/psg/pickup-restore.json).

For a complete edit, export, and ROM walkthrough, start with the [pickup chime](pickup-chime.md).
