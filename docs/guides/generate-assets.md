# Generate tiles and sounds

Work from the repository root. Install the editor prerequisites first. For the meaning of **Tile role**, **Audio role**, **Style**, **batch**, and **seed**, see the concept guide. [Tools and prerequisites](../user-manual.md#build-your-own-sms-rom) · [Asset library concepts](../concepts/19-the-asset-library.md)

## Generate a hazard tile

1. Open a project folder and select **Tiles**. If the editor hits the documented Wayland startup crash, uncomment the setting and retry. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

   ```sh
   # export EGL_PLATFORM=x11
   go run ./cmd/smsengine project open romkit/build/generated-assets
   ```

2. Click **Generator** in the left rail. Choose **Hazard** as the **Tile role**, **Deep Water** as the **Asset type**, and **Grass** as the **Room material**.
3. Select a few candidates to compare them in the room. Use **New batch** to vary Deep Water while keeping the same room. Switch **Room material** to Stone to check the same asset against a different floor.

   Enter a seed and press **Enter**. **Lock** holds it for repeatable batches. Choose 2, 4 or 8 candidates. Switch between room, single tile, repeat and collection previews. Ctrl-click to select several candidates. **Add selected** and **Add all** append full candidates to the current project.

4. **Open in Editor** appends the active candidate to the project. The **Sheet** and **Room** buttons appear in the canvas header when the project has a preview layout. Choose **Room** to inspect the scene. Click a tile in the room to select it, then switch to **Sheet** to paint it. Return to **Room** to check the result, then choose **Save** to keep the tiles and room preview in the project.

## Generate an Error cue

1. Select **Sound** in the same workspace. To open the project again, run this command.

   ```sh
   go run ./cmd/smsengine project open romkit/build/generated-assets
   ```

2. Choose **Generator** in the left rail. Set **Group** to **Gameplay**, **Audio role** to **Error** and **Style** to **Falling Beep** in the right inspector. Click a candidate in the bottom strip to inspect its waveform and read-only PSG tracks. Use the wheel or end arrows to see all eight candidates. Click a card’s play icon to select and audition it, or press **Space** to play or stop the selection. Switch to **Double Reject** to compare styles.

   ![Sound Generator with Falling Beep 01 selected and Add to project below the batch controls](../images/generate-audio.png)

3. Click **Save batch**, then **New batch** to advance the seed. Select a saved batch in the inspector to restore its seed, settings and effects.
4. Click **Add to project** to insert the current cue as an editable effect. Change a step or its duration, then click **Save**.
5. To share the effect, choose **Library → Publish**, select the local effect and choose **Publish copy**. [Publish a sound](use-asset-library.md#publish-a-sound)

[Browse and reuse library assets](use-asset-library.md) · [Headless pilot generation](generate-assets.md#generate-batches-from-the-command-line)

[Tile editor controls](smstile.md) · [Sound editor controls](smssound.md)

## Generate batches from the command line

From the repository root, generate one batch of Grass terrain and one of Error sound cues.

```sh
grass=$(go run ./cmd/smsengine-cli tilesets generate --seed 42 --count 8)
errors=$(go run ./cmd/smsengine-cli sounds generate --seed 42 --count 8)
```

Each command prints a fresh directory under `romkit/build/assets`. Use `--out` to change the parent directory. The batch manifest records the recipe version, seed, candidate count, and project references. The same inputs reproduce the candidate files in a new directory.

Open the Grass PNG previews to compare floor repeats and wall caps in an assembled strip. The generated JSON files are batch outputs. To edit candidates interactively, open the project workspace and use **Tiles → Generator** or **Sound → Generator** with the corresponding settings. Add candidates to the project and choose **Save**. [M27 pilot plan](../milestones/27-seeded-asset-batches.md)
