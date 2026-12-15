# Make a pickup chime and build a PSG ROM

## Make and use a PSG sound effect

1. Copy the [PSG project](../../romkit/examples/psg/) to a writable directory and open it with `smsengine project open <folder>`. Open **Sound** and select the pickup chime. The editor uses the configured audio output. [Copy and open an example](smsengine-workspace.md#open-a-working-copy-of-an-example)

## Try a pickup chime

2. Press Space to preview the white-noise attack and three rising notes. Select the steps to view their settings. The chime lasts 25 frames, about 0.42 seconds. Tone 2 and Tone 3 stay on **Hold**.

   | Step | Frames | Tone 1 | Noise |
   |---|---:|---|---|
   | 1 | 3 | Hold | White, rate 16, attenuation 10 |
   | 2 | 6 | Period 254, attenuation 4 | Attenuation 15 |
   | 3 | 6 | Period 202, attenuation 5 | Hold |
   | 4 | 10 | Period 170, attenuation 8 | Hold |

   ![Sound editor showing the pickup chime steps and PSG controls](../images/pickup-smssound-chime.png)

3. In Step 2, switch Noise to **Hold** and preview to hear the noise continue under the notes. Switch it back to **Update** with attenuation **15** to mute it after the first step. To change a value, use its slider or click the number and press **Enter** to apply it. **Duplicate** copies the selected step. [PSG steps and frames](../concepts/17-steps-frames.md)

## Play your chime in a ROM

4. Choose **Save**, then open **Emulator** and choose **Build & Play**.
5. Keep the emulator focused. The screen stays black while the chime plays once and then goes silent. Choose **Restart** to hear it again.

[More sound editor controls and practice exercises](smssound.md)
