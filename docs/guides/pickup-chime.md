# Make a pickup chime and build a PSG ROM

## Make and use a PSG sound effect

1. From the repository root, copy the [pickup chime project](../../romkit/examples/psg/pickup-chime.json) and open it in `smsengine sound`. The editor needs desktop graphics and a configured audio output. Enable the commented setting if the editor hits the documented Wayland startup crash. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

   ```sh
   mkdir -p romkit/build
   cp -i romkit/examples/psg/pickup-chime.json romkit/build/pickup-chime.json
   # export EGL_PLATFORM=x11
   ./scripts/go-desktop run ./cmd/smsengine sound -project romkit/build/pickup-chime.json
   ```

## Try a pickup chime

2. Press Space to preview the white-noise attack and three rising notes. Select the steps to view their settings. The chime lasts 25 frames, about 0.42 seconds. Tone 2 and Tone 3 stay on **Hold**.

   | Step | Frames | Tone 1 | Noise |
   |---|---:|---|---|
   | 1 | 3 | Hold | White, rate 16, attenuation 10 |
   | 2 | 6 | Period 254, attenuation 4 | Attenuation 15 |
   | 3 | 6 | Period 202, attenuation 5 | Hold |
   | 4 | 10 | Period 170, attenuation 8 | Hold |

   ![Sound editor showing the pickup chime steps and PSG controls](../images/pickup-smssound-chime.png)

3. In Step 2, switch Noise to **Hold** and preview to hear the noise continue under the notes. Switch it back to **Update** with attenuation **15** to mute it after the first step. To change a value, use its slider or click the number and press **Enter** to apply it. **Add step** copies the selected step. [PSG steps and frames](../concepts/17-steps-frames-and-the-smssound-editor.md)

4. Click **Save**, then **Export all PSG**. The editor prints the snapshot directory. It writes one numbered file per named effect, using the current effect order.

## Play your export in a ROM

5. Set `effect` to the exported `.psg` file inside the snapshot. Stage the sample with that export and build it.

   ```sh
   effect="romkit/build/effects-1234567890/01-Effect 1.psg"
   demo=$(mktemp -d romkit/build/psg-demo.XXXXXX)
   cp romkit/examples/psg/main.go romkit/examples/psg/project.json "$demo/"
   cp "$effect" "$demo/effect.psg"
   ./scripts/go-desktop run ./cmd/smsengine build -o "$demo/effect.sms" "$demo/project.json"
   ./scripts/go-desktop run ./cmd/smsengine play "$demo/effect.sms"
   ```

6. Keep the emulator focused. The screen stays black while the chime plays once and then goes silent. Restart the emulator to hear it again.

[More sound editor controls and practice exercises](smssound.md)
