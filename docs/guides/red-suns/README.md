# Learn SMS Engine with Escape the Red Suns

A wormhole has dropped your rocket into a galaxy with two dying red suns. On Cinder the next blast is about thirty seconds away. Can you get back to the hatch with a ration and an oxygen cylinder?

[Lesson 1 · Palettes](01-palettes.md) · [Lesson 2 · Tiles](02-tiles.md) · [Lesson 3 · Maps](03-maps.md) · [Lesson 4 · Sprites and animations](04-sprites-and-animations.md) · [Lesson 5 · Entities](05-entities.md) · [Lesson 6 · Sounds](06-sounds.md) · [Play Cinder](#escape-from-cinder) · [Try a first edit](#recolor-four-tiles) · [Project files](../../../romkit/examples/redsuns/README.md) · [Course roadmap](../../roadmaps/v1.24.0.md)

[Set up your copies](#set-up-your-own-copies) once. Start with the first lesson, try the silent Cinder prototype or [play all three planets](../../../romkit/examples/redsuns/README.md#escape-all-three-planets). The optional tile exercise at the end changes the sample strip, so use a separate copy for it.

## Course

| Lesson | What you make | Start here |
|---|---|---|
| 1 · [Palettes](01-palettes.md) | The two game palettes, Dusk and Suit, and private library copies | Fresh **practice** and **imports** folders · [Recover the finished lesson](01-palettes.md#recover-the-finished-project) |
| 2 · [Tiles](02-tiles.md) | World, Crew and Terrain, with [420 tile grids](02-tile-grids.md) and 122 groups | [Lesson 1 checkpoint](01-palettes.md#recover-the-finished-project) · [Recover the finished sheets](02-tiles.md#recover-the-finished-sheets) |
| 3 · [Maps](03-maps.md) | [Three planet layouts](03-terrain.md), two bridges and a [playable route test](03-maps.md#fly-your-maps) | [Lesson 2 checkpoint](02-tiles.md#recover-the-finished-sheets) · [Recover the finished maps](03-maps.md#recover-the-finished-maps) |
| 4 · [Sprites and animations](04-sprites-and-animations.md) | Eight poses, two walking directions and a patrol loop | [Lesson 3 checkpoint](03-maps.md#recover-the-finished-maps) · [Recover the finished poses](04-sprites-and-animations.md#recover-the-finished-poses) |
| 5 · [Entities](05-entities.md) | Three reusable definitions, nine placements and a playable escape from all three planets | [Lesson 4 checkpoint](04-sprites-and-animations.md#recover-the-finished-poses) · [Recover the finished entities](05-entities.md#recover-the-finished-entities) |
| 6 · [Sounds](06-sounds.md) | [Five effects to hear](audio/06-sounds/effects.wav), private publications and a game with sound | [Lesson 5 checkpoint](05-entities.md#recover-the-finished-entities) · [Recover the finished sounds](06-sounds.md#recover-the-finished-sounds) |

**How does your artwork become a game?** [Follow a ration from Map into Go](from-editor-to-go.md). Move it on Cinder, halve the countdown in code and compare the two games side by side. You can use your Lesson 6 project or the finished checkpoint.

## Set up your own copies

Check the [desktop prerequisites](../../user-manual.md#prerequisites). From the repository root, run these commands in one terminal. Keep the terminal open for the rest of the guide.

```sh
mkdir -p romkit/build
course=$(mktemp -d romkit/build/red-suns.XXXXXX)
mkdir "$course/library" "$course/practice" "$course/imports" "$course/cinder"
cp -R romkit/examples/redsuns/starter/cmd romkit/examples/redsuns/starter/smsengine.json "$course/practice/"
cp -R romkit/examples/redsuns/starter/cmd romkit/examples/redsuns/starter/smsengine.json "$course/imports/"
cp -R romkit/examples/redsuns/cinder/cmd romkit/examples/redsuns/cinder/smsengine.json "$course/cinder/"
go build -o "$course/smsengine" ./cmd/smsengine
echo "$course"
```

Keep the path printed by the last command. To resume in a new terminal, set `course` to that path from the repository root. To start over, run the setup again. You get a fresh folder and keep your previous work.

| Folder | What to do there |
|---|---|
| `practice` | Edit a strip of sample tiles and compare the two game palettes. |
| `imports` | Try importing published assets without changing your practice project. |
| `cinder` | Try the standalone first-planet prototype. [Play all three planets](../../../romkit/examples/redsuns/README.md#escape-all-three-planets) from the final checkpoint. |
| `library` | Share publications between these copies. The catalog starts empty. |

Continue to [Lesson 1 · Palettes](01-palettes.md) or explore the game below.

## Escape from Cinder

```sh
"$course/smsengine" project open --library-dir "$course/library" "$course/cinder"
```

1. Open **Emulator** and choose **Build & Play**. Look for the button marked **1** beside **START**. Press **Z** and release it. The six lights under **CINDER** start counting down.
2. Use the arrow keys to walk right of the rocket, then up to the red ration pack. It moves to the first cargo outline. **GET AIR** means you still need oxygen.
3. Watch the green alien. Cross the gap when it moves away, then walk right to the blue cylinder. If the crossing feels tight, walk around the bottom of the ridge instead.
4. When **TO HATCH** appears, go down past the end of the ridge, left until you are below the rocket, then up to the cyan diamond. Press **Z** when **LAUNCH** appears. Look for **ESCAPED**.
5. If you see **CAUGHT** or **TOO LATE**, release **Z** and press it again to retry. Both supplies return and all six lights come back on. A gamepad's D-pad and Button 1 work too.

![The astronaut crosses Cinder’s volcanic island, collects food and oxygen, returns below the ridge and launches. Labels show the controls.](images/00-getting-started/cinder.gif)

*The yellow label shows the active control and its keyboard equivalent. Watch the [cyan visor turn left](images/00-getting-started/walk.gif). In the escape above, it stays pointed left on the walk up to the hatch. The [four glowing calderas and the lava](03-terrain.md#cinder) block his boots. The narrow red cracks are safe to cross.*

**Watch the fins at liftoff.** You can see the shoreline between the rocket and its flame. In **Tiles**, compare the parked **World → Rocket** with **Flight → Rocket** and **Flight → Exhaust**. The moving pieces use **Suit** ink **0** for clear space and ink **1** for solid black outlines.

**Try the reverse route.** Head down from the hatch and go around the southern tip of the ridge. Collect the cylinder first. The display should read **GET FOOD**. Wait for the alien to pass before crossing the gap on the way back.

**Try a color change.** Pause playback. Open **Palettes → Editor**, choose **Dusk** and click ink **A** under the master colors. Choose bright cyan (red 0, green 3, blue 3). **Save**, close the workspace and reopen the same folder. Choose **Emulator → Build & Play** again. Look for cyan stripes on both suns and in the lava around the island. Restore red (3, 0, 0) on **A** and save again. The sprites use **Suit** and keep their colors.

## Recolor four tiles

Close the workspace, then open your practice project.

```sh
"$course/smsengine" project open --library-dir "$course/library" "$course/practice"
```

In **Tiles**, the **Ink samples** sheet contains a blank tile followed by sixteen solid swatches. The first swatch is black too. The first four blue tiles you will change are at columns 3–6, counting from zero.

1. Under **Painting**, left-click the bright red ink **D**. Check that the primary swatch reads **L D**.
2. Click **Select pixels** in the top toolbar. Hold **Shift** and drag the left mouse button from column 3 through column 6. Check the footer for **4 × 1 tiles**. Release the mouse, then Shift. If the width is wrong, press **Esc** and try again.
3. Press **Enter** to fill, **Esc** to deselect and **Ctrl+S** to save. On macOS use Command in place of Ctrl.
4. Close the window, reopen the same project and choose **Emulator → Build & Play**. Look for four red squares together in the top strip. The two shorter rows below use the same tiles with the sprite palette. Ink 0 is transparent there.

![The cursor chooses ink D, uses Shift and a left drag for four tiles, then presses Enter, Esc and Ctrl+S.](images/00-getting-started/first-edit.gif)

*Watch the labels below the canvas. Shift stays lit until the mouse button is released. The four squares then turn red together.*

To open the independent copy, close the workspace and run the following command. Check that its blue swatches are unchanged. Later you can use this copy to [test a publication](../use-asset-library.md).

```sh
"$course/smsengine" project open --library-dir "$course/library" "$course/imports"
```
