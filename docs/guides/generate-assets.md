# Generate tiles and sounds

Work from the repository root. Install the editor prerequisites first. For the meaning of **Tile**, **Audio role**, **Style**, **batch**, and **seed**, see the concept guide. [Tools and prerequisites](../user-manual.md#build-your-own-sms-rom) · [Asset library concepts](../concepts/19-the-asset-library.md)

## Generate a hazard tile

1. Open a project folder and select **Tiles**. If the editor hits the documented Wayland startup crash, uncomment the setting and retry. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

   ```sh
   # export EGL_PLATFORM=x11
   go run ./cmd/smsengine project open romkit/build/generated-assets
   ```

2. Choose **Generator** on the left. In **Tile**, select **Hazards**, then choose **Deep Water** under **Hazard**. In **Variations**, enter `42` in **Seed**, press Enter and choose **4** under **Count**. The dice generates another seed. Lock keeps the seed fixed.
3. Choose one variation at the bottom. Try **Preview → Repeat** to check the seams. In **Scene**, switch **Ground** between Grass and Stone. This changes the sample only. The area around an object uses ink 0 on the sheet.
4. Move over the center canvas to preview the stamp. Click once for a single tile or drag to repeat. Ctrl-click more variations (Command-click on macOS) to stamp a row. **Select all** uses the whole strip. For terrain, **All five tiles** gives you two edges, a wall and two ground tiles. Selecting several of those strips stacks them vertically.
5. Switch to **Pickups → Gem** and place a second stamp. Everything already on the canvas keeps its pixels and colors. Use **Pick tile** (`I`) to reuse an earlier piece, **Eraser** (`E`) to remove it and **Stamp** (`B`) to resume placement. Escape cancels a drag. **Undo** reverses a finished drag or **Clear** in a single step.
6. Press **F** to fit the draft. The gold outline encloses the result. The working area is 32 × 24 tiles, but a lone stamp can produce a 1 × 1 set. Empty spaces inside the outline become blank tiles. Scroll vertically with the wheel, horizontally with Shift-wheel and zoom with Ctrl-wheel.
7. Choose **Create tile set** to open one numbered sheet in Editor. If the tiles cannot share two artwork palettes exactly, the canvas marks a conflicting tile. Replace it or erase some tiles and retry. The project and draft stay intact on failure. Undo after creation returns to the draft. Redo restores the new sheet.
8. Edit pixels or define groups, then choose **Save**. The draft survives switching modes, but Save only writes created sets. Create the set before closing or opening another project. To use it in a room, open **Map → Brush** and [place a group or the whole set](smstile.md#place-tile-sets-and-groups-in-map). Map uses the game palettes. Creating a sheet leaves them unchanged.

![A mixed draft with terrain, props, hazards and pickups](../reviews/tiles/121-generator-design/desktop-1160.png)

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

Open the Grass PNG previews to compare floor repeats and wall caps in an assembled strip. The generated JSON files are batch outputs. To edit candidates interactively, open the project workspace and use **Tiles → Generator** or **Sound → Generator** with the corresponding settings. Choose **Create tile set** in Tiles or **Add to project** in Sound, then **Save**. [M27 pilot plan](../milestones/27-seeded-asset-batches.md)
