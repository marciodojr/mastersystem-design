# Generate tiles and sounds

Work from the repository root. Install the editor prerequisites first. For the meaning of **Tile role**, **Audio role**, **Style**, **batch**, and **seed**, see the concept guide. [Tools and prerequisites](../user-manual.md#build-your-own-sms-rom) · [Asset library concepts](../concepts/19-the-asset-library.md)

## Generate a hazard tile

1. Open a working project in the tile editor. If the editor hits the documented Wayland startup crash, uncomment the setting and retry. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

   ```sh
   # export EGL_PLATFORM=x11
   go run ./cmd/smsengine-gui tiles -project romkit/build/generated-tiles.json
   ```

2. Click **Generator** in the left rail. Choose **Hazard** as the **Tile role**, **Deep Water** as the **Asset type**, and **Grass** as the **Room material**.
3. Select a few candidates to compare them in the room. Use **New batch** to vary Deep Water while keeping the same room. Switch **Room material** to Stone to check the same asset against a different floor.

   Enter a seed and press **Enter**. **Lock** holds it for repeatable batches. Choose 2, 4 or 8 candidates. Switch between room, single tile, repeat and collection previews. Ctrl-click to select several candidates. **Add selected** and **Add all** append full candidates to the current project.

4. **Open in Editor** creates a separate project in the standalone editor. In the workspace it appends the active candidate. Choose **Room** to inspect the scene. Click a tile in the room to select it, then switch to **Pixels** to paint it. Return to **Room** to check the result, then click **Save** and **Export** when ready. Keep the adjacent `.layout.json` file to restore the room on reopening.

## Generate an Error cue

1. In a terminal, open a working project in the sound editor.

   ```sh
   go run ./cmd/smsengine-gui sound -project romkit/build/generated-sound.json
   ```

2. Choose **Generator** in the left rail. Set **Group** to **Gameplay**, **Audio role** to **Error** and **Style** to **Falling Beep** in the right inspector. Click a candidate in the bottom strip to inspect its waveform and read-only PSG tracks. Use the wheel or end arrows to see all eight candidates. Click a card’s play icon to select and audition it, or press **Space** to play or stop the selection. Switch to **Double Reject** to compare styles.

   ![Sound Generator with Falling Beep 01 selected and a green approval marker on Falling Beep 02](../images/generate-audio.png)

3. Click **Save batch**, then **New batch** to advance the seed. Select a saved batch in the inspector to restore its seed, settings and effects. **Approve** saves a cue in the shared library. A green stripe on the card identifies an approved cue. Approval leaves the current project unchanged.
4. Click **Add to project** to insert the current cue as an editable effect. Change a step or its duration, then click **Save**. Use **Export** to export the project effects.

[Browse and reuse approved assets](use-asset-library.md) · [Headless pilot generation](generate-assets.md#generate-batches-from-the-command-line)

[Tile editor controls](smstile.md) · [Sound editor controls](smssound.md)

## Generate batches from the command line

From the repository root, generate one batch of Grass terrain and one of Error sound cues.

```sh
grass=$(go run ./cmd/smsengine-cli assets generate -theme grass -seed 42 -count 8)
errors=$(go run ./cmd/smsengine-cli assets generate -theme error -seed 42 -count 8)
```

Each command prints a fresh directory under `romkit/build/assets`. Use `-out` to change the parent directory. The batch manifest records the recipe version, seed, candidate count, and project references. The same inputs reproduce the candidate files in a new directory.

Open the Grass PNG previews to compare floor repeats and wall caps in an assembled strip. For sound, open the copied library and use the bottom effect cards and **Preview** button to audition the named cues. Copy candidates into a working directory before editing to keep the saved batches available.

```sh
mkdir -p romkit/build/asset-review
cp -n "$grass/grass-01.json" romkit/build/asset-review/grass-01.json
cp -n "$errors/error-effects.json" romkit/build/asset-review/error-effects.json
go run ./cmd/smsengine-gui tiles -project romkit/build/asset-review/grass-01.json -preview-layout "$grass/batch.json"
go run ./cmd/smsengine-gui sound -project romkit/build/asset-review/error-effects.json
```

With `-preview-layout`, the tile editor starts in **Room** view and updates the assembly as you edit tiles or change the palette. Click a tile in the room to select it, or choose **Tile** to return to the isolated and repeated previews. The layout uses the exported tile order.

Run each editor command in its own terminal to keep both windows open. Save and export through the existing editor controls. Use the documented desktop settings for your host. [M27 pilot plan](../milestones/27-seeded-asset-batches.md)
