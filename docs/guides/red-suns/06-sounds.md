# 6. Hear the last light

[Course](README.md) · [5. Entities](05-entities.md) · [Sound controls](../smssound.md) · [Play from the checkpoint](#recover-the-finished-sounds)

You’re back at the hatch. Both cargo slots are full. Can you tell when you have five seconds left without looking at the lights?

[Listen to all five effects in order (WAV, 5 seconds)](audio/06-sounds/effects.wav). You’ll hear a ration crunch, an oxygen hiss, two warning pulses, a low thud on contact and a rising rocket roar. Listen for the little pause between the warning pulses. That pause is the first thing we’ll make.

![At the hatch the countdown drops to one light. Two pulses are labeled, then the light blinks silently. Button 1 stays down through liftoff and is released on Shoal.](images/06-sounds/escape.gif)

*The last light blinks several times. The warning sounds once. Holding Button 1 gives you one launch. The GIFs are silent and slow down short actions so you can read the controls.*

## Start from the saved entities

Use the [course terminal](README.md#set-up-your-own-copies) at the repository root. Save and close the **entities** project. If you skipped Lesson 5, [recover its checkpoint](05-entities.md#recover-the-finished-entities) first. Use the practice project with the three entity cards and nine placements. Leave the playable **flight/play** folder alone.

```sh
sounds=$(mktemp -d "$course/sounds.XXXXXX")
cp -R "$entities/cmd" "$entities/smsengine.json" "$sounds/"
echo "$sounds"
"$course/smsengine" project open --library-dir "$course/library" "$sounds"
```

Choose **Sound → Editor**. Look for **Effect 1** at the bottom and one blue block on **Tone 1**. Press **Space** once at a comfortable listening volume. The starter tone lasts about half a second. If you see several named effects, check the path you opened.

## Read the timeline

The Master System’s **programmable sound generator** (PSG) combines four channels. **Tone 1**, **Tone 2** and **Tone 3** make square waves. **Noise** makes a repeating or irregular signal. We’ll pair one tone with white noise for the landing hazards and the engine. The other two tone channels can stay silent throughout.

| Control | What you change |
|---|---|
| **Frames** | Each column is one **step**. It lasts this many video frames on every channel. At about 60 frames a second, 10 frames last about a sixth of a second. |
| **Period** | The time between tone changes. A smaller period gives a higher pitch. Period 1 produces a constant level. |
| **White** and **16**, **32**, **64** | The kind of noise and its clock. Compare the bright 16 setting with the coarser 64. |
| **Attenuation** | How much to turn the channel down. 0 is loudest. 15 silences it. |
| **Update** | Send the settings shown on this row when the step begins. |
| **Hold** | Carry the previous settings across the step. A channel that has never received an update is silent. |

Click a number to select its digits, type the replacement and press **Enter**. Click **Hold** to change it to **Update** and reveal its controls. Click **Update** to remove that step’s change. **Add step** copies the duration and sets all four channels to Hold. **Duplicate** also copies the updates.

All five effects play once. Keep **Loop preview** off for every card. In every table, **Tone 2** and **Tone 3** stay on **Hold**. A pair such as **127 / 5** means **Period 127** and **Attenuation 5**. On Noise, **White 64 / 4** means white noise, clock 64, attenuation 4.

## Make the warning

| Step | Frames | Tone 1 | Noise | Listen for |
|---|---:|---|---|---|
| 1 | 10 | 127 / 5 | Hold | First pulse |
| 2 | 6 | 127 / 15 | Hold | Silence |
| 3 | 10 | 106 / 5 | Hold | Higher pulse |

1. Click **Rename** in the field above the cards. Type `Warning` and press **Enter**. Use this spelling for the game.
2. Set **Frames** to **10**. In **Tone 1**, change **Period** to **127** and **Attenuation** to **5**. Press **Space** to hear the first pulse.

![Rename changes Effect 1 to Warning. Typing in Frames, Period and Attenuation sets the first step to 10, 127 and 5.](images/06-sounds/tone.gif)

*The original half-second tone becomes a short, higher beep. The waveform above the timeline shows just those ten frames.*

### Why is the gap still ringing?

1. Click **Add step**. Set **Frames** to **6**. Leave Tone 1 on **Hold** for a moment. Press **Space**. You’ll hear one longer beep. The striped block inherits the first step’s pitch **and volume**.
2. With step 2 selected, click **Hold** beside Tone 1. The editor brings forward period 127. Set **Attenuation** to **15**. The block darkens and the waveform goes flat for six frames.
3. Click **Add step** again. Set **Frames** to **10**. Switch Tone 1 to **Update** and set **106 / 5**. Check that you changed the inherited 15 back to **5**. Save with **Ctrl+S** (**Command+S** on macOS).

![A six-frame Hold extends the blue block. Click Hold and type 15 in Attenuation to turn it into six silent frames.](images/06-sounds/gap.gif)

*The first pulse now ends at frame 10. The second one starts at frame 16 once you add step 3.*

### Check the two pulses

Choose **Piano Roll** beside the step arrows and press **Space**. You should hear two separate beeps. Look for a lower bar, a gap, then a higher bar. Click either bar to see the actual PSG values. Switch back with **PSG Timeline** to edit.

![Clicking Piano Roll reveals two blue bars separated by six frames. Space previews the effect. PSG Timeline restores the editable steps.](images/06-sounds/roll.gif)

*The second beep climbs because its period is shorter. [Piano Roll](../smssound.md#see-the-melody-in-piano-roll) shows approximate pitches and leaves the saved periods intact.*

## Give each supply a different sound

For each remaining effect, click **Add effect** above the cards, type the exact name and press **Enter**. Each new effect starts with its own 30-frame tone. Edit that first step, then use **Add step** for each following row. Keep **Loop preview** off. Save after each table.

### Ration

1. Create `Ration`. Click the blue **Update** beside **Tone 1** so it reads **Hold**. With no previous tone in this effect, the blue block disappears.
2. Set **Frames** to **3**. Switch **Noise** to **Update**, keep **White**, click **64** and leave attenuation at **4**.
3. Add steps 2 and 3. Switch Noise to **Update** on each. The brief silence separates two different crunches.

| Step | Frames | Tone 1 | Noise |
|---|---:|---|---|
| 1 | 3 | Hold | White 64 / 4 |
| 2 | 2 | Hold | White 64 / 15 |
| 3 | 4 | Hold | White 32 / 7 |

![The default tone switches to Hold. The cursor sets three frames, enables Noise and chooses White at rate 64.](images/06-sounds/noise.gif)

*Press Space after step 3. The whole crunch takes about 0.15 seconds. If you hear a pitched beep underneath it, check Tone 1 in the first step.*

### Oxygen

Create `Oxygen`. Switch Tone 1 to **Hold** on the first step. Set Noise to **Update** on all three steps. Keep the noise clock fixed and increase attenuation as the cylinder empties into the hold.

| Step | Frames | Tone 1 | Noise |
|---|---:|---|---|
| 1 | 7 | Hold | White 16 / 5 |
| 2 | 9 | Hold | White 16 / 8 |
| 3 | 8 | Hold | White 16 / 12 |

Press **Space**. Listen for a continuous hiss fading in three stages. Switch between **Ration** and **Oxygen** and preview each without watching the map. Can you tell which supply just went aboard?

## Give the astronaut and rocket some weight

### Contact

Create `Contact`. Keep the first tone active. Update **both** Tone 1 and Noise on the second step. The noise cuts off while the falling tone continues.

| Step | Frames | Tone 1 | Noise |
|---|---:|---|---|
| 1 | 5 | 650 / 5 | White 64 / 6 |
| 2 | 9 | 960 / 8 | White 64 / 15 |

Press **Space**. The impact should start sharply and end in a low thud. If the tail still crackles, check Noise attenuation in step 2.

### Launch

Create `Launch`. Set **Frames** to **10** once. Each following **Add step** keeps that duration. Update both channels on every row.

| Step | Frames | Tone 1 | Noise |
|---|---:|---|---|
| 1 | 10 | 900 / 8 | White 64 / 7 |
| 2 | 10 | 640 / 6 | White 32 / 5 |
| 3 | 10 | 400 / 5 | White 16 / 7 |
| 4 | 10 | 260 / 10 | White 16 / 12 |

Save, close and reopen the project.

```sh
"$course/smsengine" project open --library-dir "$course/library" "$sounds"
```

1. In **Sound → Editor**, select each card and press **Space**. Check the totals in order. Warning has **26** frames, Ration **9**, Oxygen **24**, Contact **14** and Launch **40**.
2. On **Launch**, click the first blue block. Hover over the toolbar icons to find **Play selected step**. Click it to hear just ten frames of rumble.
3. Click the third orange block on **Noise**. Click **Play selected channel**. Listen to the noise across all four steps. Press **Space** for the whole mix. You should now hear the tone climb through the noise.

![The first blue block and Play selected step isolate the opening rumble. Selecting Noise and Play selected channel isolates the exhaust. Space restores the mix.](images/06-sounds/audition.gif)

*The exhaust grows brighter as the pitch rises. Both fade at the end. If a channel is missing from the full preview, clear any active M or S buttons.*

## Publish all five effects

1. Open **Sound → Library → Publish**. Under **Local effects**, select **Warning**. Check the publication name above the list. It starts with the name of the effect.
2. Click **Publish copy**. Choose **Browse** and find Warning under **Shared sounds**.
3. Go back to **Publish**. Select **Ration**, click **Publish copy** and repeat for **Oxygen**, **Contact** and **Launch**. Return to **Browse**. You should have five new entries in the private course library.

![Library opens the private catalog. Publish shows the local effects. Publishing Warning and switching to Browse shows the new shared copy.](images/06-sounds/publish.gif)

*Publishing is silent. Choose Preview on the shared Warning to hear the same two beeps. If the name already exists, give the publication a unique name such as Red Suns Warning. Keep the local effect named Warning.*

### Check an independent import

Close the window and open the **imports** project from [setup](README.md#set-up-your-own-copies) with the same library.

```sh
"$course/smsengine" project open --library-dir "$course/library" "$course/imports"
```

1. Open **Sound → Library → Browse**. Type `warn` into **Search library**. Choose your publication, click **Preview** and listen for the gap.
2. Click **Import and edit**. The editor opens a new local card in **PSG Timeline**. If a local Warning already exists, the new card gets a suffix such as **Warning 2**. Existing game bindings still point to their original effects.
3. Change the imported first step to **12** frames and save. Its total should now be **28**. Revisit the publication in **Browse** and check for **26**. Close the window. The **sounds** project still has the original ten-frame pulse.

![Typing warn finds Warning in the second project. Preview auditions the shared effect and Import and edit opens a separate card beside Effect 1.](images/06-sounds/import.gif)

*The imported sound starts with the original timing. Lengthening the first pulse affects only the local copy. [Publishing and importing sounds](../use-asset-library.md#reuse-a-sound) also works between unrelated games.*

## Connect the sounds to the game

Saving the five effects gives you editable data. The practice project still runs its color test. Use **-sounds** to create a fresh project with all three maps, the Lesson 5 rules and the five sound bindings.

```sh
journey=$(mktemp -d "$course/journey.XXXXXX")
go run ./romkit/examples/redsuns/maps -sounds "$sounds/smsengine.json" "$journey/play"
"$course/smsengine" project open --library-dir "$course/library" "$journey/play"
```

If the command names a missing effect, reopen **sounds** and compare the card names with the table below. Check spelling, capitalization and **Loop preview**. Save, close and run the three commands again. The order of the cards doesn’t matter.

### From a card to a game event

The [copy command](../../../romkit/examples/redsuns/maps/sound.go) adds five **psg** assets and a matching **effects** table in **play/smsengine.json**. Each row maps a Go identifier to a saved card. For example, `"Warning": "Warning"` tells the builder which steps to export for `sms.StartEffect(Warning)`. The builder writes the files under **play/build/assets/**.

| Saved card and Go identifier | File | When to listen |
|---|---|---|
| Ration | `ration.psg` | Food fills the left slot. |
| Oxygen | `oxygen.psg` | The cylinder fills the right slot. |
| Warning | `warning.psg` | The fifth light goes out, leaving one. |
| Contact | `contact.psg` | An alien touches the boots and **CAUGHT** appears. |
| Launch | `launch.psg` | The rocket lifts off after a successful escape. |

In [game.go](../../../romkit/examples/redsuns/maps/cmd/game.go), `collect` checks an empty cargo slot before starting its sound. `attempt` calls `lightSound` when the lamp count drops. The separate blink code only redraws the light. A fresh press at a loaded hatch starts [one escape](../../../romkit/examples/redsuns/maps/cmd/flight.go), even if you hold the button.

In [sound.go](../../../romkit/examples/redsuns/maps/cmd/sound.go), `nextFrame` waits for the next video frame and calls `sms.StepEffect()`. This keeps the sound advancing while you wait for a retry and while the ship climbs. A new cue replaces the previous one. If you launch immediately on the last light, the roar can cut the warning short.

## Test the escape by ear

Choose **Emulator → Build & Play**. Press **Z** for **Button 1** at **START**, then release. The flight from Earth is quiet. On Cinder, tap **Z** at the empty hatch. The outlines blink without the launch sound.

![Clicking Emulator and Build and Play builds the sound project. Button 1 or Z takes the rocket through the wormhole to Cinder.](images/06-sounds/build.gif)

*Listen for silence here. Launch belongs to a successful departure from a planet with both supplies.*

Walk **right 4** cells and **up 5**. Listen for the crunch and check for **GET AIR**. Head **right 17** along the gap, waiting for the alien to pass if necessary. Listen for the hiss as the prompt changes to **TO HATCH**.

![D-pad and arrow labels track the astronaut moving right and up to the ration, right to oxygen and down to begin the return. The cargo slots fill in turn.](images/06-sounds/supplies.gif)

*The first sound stops almost immediately. The second trails off as you turn down. Standing on a pickup cell should never repeat the effect.*

1. Walk **down 10** from the cylinder, **left 21** along row 19 and **up 5**. At **1 LAUNCH**, release the arrows. Let the clock run down. When you hear two beeps, look up. The single light should blink without restarting the beeps.
2. Hold **Z** through liftoff, then release. Listen for one rising roar that stops before Shoal. Take the [other two routes](05-entities.md#cross-the-other-two-planets) to reach **HOME**.
3. Press and release **Z** to begin again. On Cinder, walk into column 18 and wait in the patrol lane. Listen for the thud at **CAUGHT**. Tap **Z** to retry. Wait at the hatch through the final warning this time. You should see **TOO LATE** with no second alarm.

For another experiment, change the last **Launch** step from **10** to **20** frames in the playable copy. Save and rebuild. The soft tail should last longer while the rocket follows the same path. Restore **10** and rebuild. To share the finished game, copy **play/smsengine.json** and **play/cmd/** together. The private library and **build/** folder can stay behind.

## Follow your edits into the game

[How does Go know where you put the ration?](from-editor-to-go.md) follows the placement, sprite and sound into the cartridge. Try changing one rule in Go, then compare both versions with the same controller input.

## Recover the finished sounds

After [setup](README.md#set-up-your-own-copies), use the [Sounds checkpoint](../../../romkit/examples/redsuns/checkpoints/06-sounds.json) to open the five effects. It includes the maps and entities. Library publications live separately.

```sh
sounds=$(mktemp -d "$course/sounds.XXXXXX")
cp -R romkit/examples/redsuns/starter/cmd "$sounds/"
cp romkit/examples/redsuns/checkpoints/06-sounds.json "$sounds/smsengine.json"
echo "$sounds"
"$course/smsengine" project open --library-dir "$course/library" "$sounds"
```

Check the five cards in **Sound → Editor**. Close the window and [connect the sounds to the game](#connect-the-sounds-to-the-game). You can also [play directly from the checkpoint](../../../romkit/examples/redsuns/README.md#escape-all-three-planets) without the earlier lesson folders.

[Course](README.md) · [5. Entities](05-entities.md) · [Game design](../../games/red-suns/game-design.md) · [Full course replay](../../roadmaps/v1.24.0.md#161-follow-the-course-and-fly-home)
