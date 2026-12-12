# Use the SMS Sound Editor

Use `smsengine sound` to edit named PSG effects and music. From the repository root, open an existing project or pass a new path to start a blank library. Audio preview uses the host’s configured sound output. [Desktop prerequisites](../user-manual.md#prerequisites) · [PSG steps and timing](../concepts/17-steps-frames.md)

```sh
# export EGL_PLATFORM=x11
go run ./cmd/smsengine-gui sound -project romkit/build/sound-project.json
```

Uncomment the setting if the editor hits the documented Wayland startup crash. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

![Sound editor showing the pickup chime steps and PSG channel controls](../images/sound-workspace.png)

## Edit a multi-effect project

Choose **Editor** in the left rail. Select a card in the bottom browser to switch effects. Scroll the row with the mouse wheel or the end arrows. Click **Rename** and press **Enter** to apply the new name, or press **Escape** to keep the old one. Names are unique and can use up to 24 letters, digits, spaces, hyphens, or underscores. **Add effect** creates a separate sequence. **Move left** and **Move right** change the order, and **Remove effect** opens a confirmation dialog.

## Edit the PSG timeline

Each column spans one step across all four channels. Width shows duration in frames. Solid channel colors show new settings. A striped top edge means **Hold**. Dark blocks are silent, including held silence before the first update or after attenuation 15. The inspector shows inherited settings until you switch to **Update**. The header gives total duration using the preview clock.

Click a block to select its step and channel. Use **Left** and **Right** or the two header arrows to reach very short steps. Press **+** or **−** to zoom, scroll horizontally with the wheel or scrollbar, and press **F** to fit the entire effect.

Drag the right edge of a numbered step above the tracks to change its duration across all four channels. Use **Undo** or **Redo** to reverse or reapply a complete drag. Use **Move left** and **Move right** below the tracks to reorder the selected step. Preview again after reordering because held settings depend on earlier steps.

Valid ranges are 1–65,535 frames, 1–1,023 for tone period, and 0–15 for attenuation. The inspector shows the frequency and approximate note produced by the stored tone period. Period 1 produces a constant level. Attenuation is nonlinear, with 0 the loudest and 15 silent.

## Audition an effect

Hover over a toolbar icon to see its action. **Space** starts or stops the full preview. **Restart preview** starts again at the beginning. **Loop preview** repeats the full effect and is saved with it.

- **Play selected step** plays the selected interval once. **Play from step** continues from that point to the end. Both preserve the earlier channel settings and noise sequence.
- **Play selected channel** isolates the highlighted track across the effect. Select a channel by clicking a block or its track name.
- **M** mutes a track and **S** solos it. You can solo multiple tracks. Mute takes precedence. Changing either control during a channel audition switches back to the monitored mix. Muting Tone 3 leaves its clock available to Noise.
- The amber cursor follows player time. **Peak fit** scales the waveform to its own peak for readability. Compare levels within one waveform. Separate thumbnails can use different scales.

Mute, solo and channel isolation are temporary and leave the exported bytes unchanged. Editing stops the current preview. Waveforms refresh after a drag ends.

**Reopen** or **Ctrl+O** reloads the saved project. With unsaved changes, choose **Cancel** to keep editing or **Discard** to reload. Closing the standalone window also asks before discarding edits, including while Generator is open. Single-effect projects open as one named effect in the editor. Use `-export-dir` to choose a parent directory for export snapshots. If preview is silent, check the audio output and whether at least one step sets a channel's attenuation below 15.

## Compare generated sounds

Open **Generator** and use the right inspector to select a group, role and available style. Select a card in the bottom strip to see its read-only timeline. Its play icon auditions the cue directly. Zoom, scroll and step navigation work as in Editor. **Back** returns to your edits. **Add to project** opens an independent copy in Editor. [Generate and save a batch](generate-assets.md#generate-an-error-cue)

## Share an effect

Open **Library → Browse** and search by example name to audition [bundled Go example sounds](../../romkit/library/README.md#go-example-sounds). Try `Interactive pickup` for the rising and falling chimes.

Use **Library → Publish** to save a named copy of a local effect. In another project, use **Library → Browse** to search and preview it, then select **Import and edit**. [Library instructions](use-asset-library.md#reuse-a-sound)

## Edit, preview, and export

1. Click a step to see its channels. Use **Add step** to insert a step of the same duration with all channels on Hold. Use **Duplicate** to copy the selected step with its updates. Set the duration in **Frames**. Frames, Period, and Attenuation use the same layout. Drag the slider or click the value to its right and type a precise number. Press **Enter** or click away to apply, or press **Escape** to cancel.
2. Switch a channel to **Update** to change its settings or to **Hold** to preserve the prior settings. For noise, choose **White** or **Periodic** and one of **16**, **32**, **64**, or **Tone 3**.
3. Press **Space** or click **Preview** to start or stop playback. With **Loop preview** enabled in the top toolbar, the editor repeats the piece. Click **Save** to keep the named effects and the loop setting.
4. Click **Export** to produce an ordered snapshot with one `.psg` file per effect. Each file contains one pass of its piece. Reordering effects changes the filename prefixes, so use the names to identify the exports you want. [Generate sound candidates](generate-assets.md#generate-an-error-cue) · [Reuse a library sound](use-asset-library.md#reuse-a-sound)

## Build and preview three effects

Create a named effect for each exercise with **Add effect**. Switch between them with the bottom effect cards and press **Space** to preview the selected effect from the start. Drag the sliders to explore settings, or click a number to type the exact frame count, tone period, or attenuation. Press **Enter** to apply it or **Escape** to cancel. The frame slider gives smaller values more room, which makes short effects easier to adjust. A duplicated step starts with the previous step’s settings. Set any channel omitted from the new step to **Hold**.

```sh
go run ./cmd/smsengine-gui sound -project romkit/build/sound-exercises.json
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

Lengthen the middle step to hear how timing makes the two pulses easier to distinguish. For a descending example, open the [pickup workspace](interactive-pickup-demo.md) and select **Restore** in **Sound**.

For a complete edit, export, and ROM walkthrough, start with the [pickup chime](pickup-chime.md).
