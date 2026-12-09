# Generate tiles and sounds

Work from the repository root. Install the editor prerequisites first. For the meaning of **Tile role**, **Audio role**, **Style**, **batch**, and **seed**, see the concept guide. [Tools and prerequisites](../user-manual.md#build-your-own-sms-rom) · [Asset library concepts](../concepts/19-the-asset-library.md)

## Generate a hazard tile

1. Open a working project in the tile editor. If the editor hits the documented Wayland startup crash, uncomment the setting and retry. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

   ```sh
   # export EGL_PLATFORM=x11
   ./scripts/go-desktop run ./cmd/smsengine tiles -project romkit/build/generated-tiles.json
   ```

2. Click **Generate**. Choose **Hazard** as the **Tile role**, **Deep Water** as the **Asset type**, and **Grass** as the **Room material**.
3. Select a few candidates to compare them in the room. Use **New batch** to vary Deep Water while keeping the same room. Switch **Room material** to Stone to check the same asset against a different floor.

   ![Tile generator with the Hazard role, Deep Water type, and Grass room selected](../images/generate-tiles.png)

4. Click **Use in new project**. The selected tile opens for editing in the new project's **Room** view. Paint a pixel, check the room, then click **Save** and **Export** when ready. Keep the adjacent `.layout.json` file to restore the room on reopening.

## Generate an Error cue

1. In a terminal, open a working project in the sound editor.

   ```sh
   ./scripts/go-desktop run ./cmd/smsengine sound -project romkit/build/generated-sound.json
   ```

2. Click **Generate** and select **Gameplay → Error → Falling Beep**. Select a candidate and click **Preview**. Switch to **Double Reject** to hear a different style for the same role.

   ![Sound generator showing eight Falling Beep candidates for the Error role](../images/generate-audio.png)

3. Click **Save batch** if you want to audition these candidates again. In a future session, open **Generate** and select the saved batch from the right panel.
4. Click **Add to project** to insert the current cue as an editable effect. Change a step or its duration, then click **Save**. Use **Export all PSG** to export the project effects.

[Browse and reuse approved assets](use-asset-library.md) · [Headless pilot generation](../../romkit/README.md#generate-pilot-asset-batches)

[Tile editor controls](smstile.md) · [Sound editor controls](smssound.md)
