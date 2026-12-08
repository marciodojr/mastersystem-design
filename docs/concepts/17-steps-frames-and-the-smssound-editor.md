# Steps, frames, and the SMS Sound Editor

The SMS Sound Editor builds effects for the Master System’s programmable sound generator (PSG). The chip mixes three tone channels and one noise channel. A project tells those channels how to change over time, so you can make a short menu sound, a pickup chime, or a layered impact. The ROM can start the effect in response to a game event. [PSG and audio](09-psg-and-audio.md) · [Editor commands in the user manual](../user-manual.md#make-and-use-a-psg-sound-effect)

![SMS Sound Editor showing the four steps of the pickup chime with the noise settings visible in the first step](../images/pickup-smssound-chime.png)

The [pickup sound project](../../romkit/examples/psg/pickup-effects.json) contains two named effects. The **Effects** arrows switch effects, and the **Steps** arrows browse pages of up to eight steps within the selected effect. Each effect has its own step list and preview. Use **Move left** and **Move right** to reorder effects. When you export, the filename prefixes follow that order.

## A step changes settings and holds them for a duration

A **step** says which channels to update at its start and how long to wait before the next step. A **frame** is one video frame. At the kit’s NTSC timing, one frame takes about 16.7 ms, so 6 frames are about a tenth of a second, and 60 frames are about a second. Add the frame counts to get the effect duration. For example, the included pickup chime lasts `3 + 6 + 6 + 10 = 25` frames, or about 0.42 seconds. [NTSC machine timing](10-machine-timing-and-interrupts.md) · [Editable pickup chime](../../romkit/examples/psg/pickup-chime.json)

- **Update** sets that channel’s period or noise mode and its attenuation at the start of the step.
- **Hold** keeps the channel’s last settings. If a sound was active, it keeps playing. At the start of an effect all channels are muted, so an untouched channel stays silent.
- To end one layer while the effect continues, use **Update** and set that channel’s attenuation to **15**. A step with all channels on **Hold** makes a silent pause only if the channels are already muted.
- **Add step** duplicates the selected step and inserts the copy after it. Its duration and **Update**/**Hold** choices carry over, so you can change just the settings you need.
- **Move up** and **Move down** change the playback order. Preview afterward because a step on **Hold** may inherit different settings in its new position.

A project needs at least **one step**. Each step can last **1–65,535 frames**. The editor and project format impose no fixed maximum number of steps. The step list is paged, and the exported effect still has to fit in the cartridge alongside code and other assets. Internally, each export record carries up to 255 frames. Longer steps become additional wait records that keep the channel settings. [Project validation and encoder](../../internal/romkit/sound/project.go)

## How many combinations are possible?

Each tone has a period from **1 through 1,023** and **16 attenuation settings**. A larger period gives a lower pitch in the ordinary audible range. Attenuation runs from **0** (loudest) to **15** (mute). The noise channel has two waveforms, **White** and **Periodic**, and four rate choices, **16**, **32**, **64**, and **Tone 3**. The last choice clocks the noise from Tone 3, so the tone’s period affects the noise even if its own output is muted. [Editor controls](../../internal/romkit/soundeditor/draw.go) · [PSG preview implementation](../../internal/romkit/sound/preview.go)

| Choice at the start of one step | Number of settings |
|---|---:|
| Each tone channel | `1,023 × 16` Updates plus Hold = **16,369** |
| Noise channel | `2 × 4 × 16` Updates plus Hold = **129** |
| All four channels combined | `16,369³ × 129` = **565,791,158,311,761** |

That is a count of editor settings for **one step**, before choosing its duration. Many choices sound alike. For example, changing the period of a muted tone usually makes no audible difference, and **Hold** depends on earlier steps. Combining steps introduces rhythm and changes in pitch and volume. The exercises below show three ways to use those changes.

## Build and preview three effects

Create a named effect for each exercise with **Add effect**. Switch between them with the **Effects** arrows and press **Space** to preview the selected effect from the start. Drag the sliders to explore settings, or click a number to type the exact frame count, tone period, or attenuation. Press **Enter** to apply it or **Escape** to cancel. The frame slider gives smaller values more room, which makes short effects easier to adjust. A duplicated step starts with the previous step’s settings. Set any channel omitted from the new step to **Hold**.

```sh
go run ./cmd/smssound -project romkit/build/sound-exercises.json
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

## Use a sound in game logic

**Save** writes the entire editable project. **Export all PSG** writes one file per named effect in a snapshot directory, in project order. In a version 2 project, declare the export as a `psg` asset in the manifest. The pickup demo calls `sms.StartEffect(Chime)` when Button 1 changes the gem to green. Its frame loop calls `sms.StepEffect()` once per VBlank so the current effect keeps advancing even if the player takes no further action. The player mutes at the end. Starting another effect replaces the current one in this kit, so game logic decides when to start or interrupt a sound. [Pickup demo code walkthrough](14-developing-the-go-pickup-demo.md#change-form-on-a-new-button-press) · [Build an export into a ROM](../user-manual.md#play-your-export-in-a-rom)
