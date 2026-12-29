# Learn SMS Engine with Escape the Red Suns

You have thirty seconds, two empty cargo slots and one alien between you and the oxygen. Do you risk the gap in the ridge or take the long way around? Get back to the hatch with both supplies and watch Cinder explode beneath you.

A wormhole drops you into another galaxy. Two red suns are about to explode, and each planet you land on is next. Fly the game once, then build it yourself in six editor lessons. In Lesson 7 you’ll write the route home in Go.

## Play the finished game first

![Button 1 launches the ship through the wormhole. Arrow keys guide the astronaut past Cinder’s patrol, across a bridge on Shoal and through the ice on Shard.](images/00-getting-started/journey.gif)

*The yellow buttons show the controls. Watch the astronaut turn left below the ridge. The preview skips ahead from Shoal to Shard. Listen for two warning beeps when the last light starts blinking. [Hear all five effects](audio/06-sounds/effects.wav).*

Open **`romkit/examples/redsuns/cinder`** in SMS Engine. The folder takes its name from the first planet and contains **the whole game**, from Earth through the wormhole to Cinder, Shoal and Shard. All five sounds and the Go source are included.

With the [desktop prerequisites](../../user-manual.md#prerequisites) installed, run this from the repository root.

```sh
go run ./cmd/smsengine project open romkit/examples/redsuns/cinder
```

The project opens in **Tiles**. Choose **Emulator → Build & Play** at the top. Tap **Z** to leave Earth. Use the **arrow keys** to find food and oxygen. Return to the cyan hatch and tap **Z** to launch. If you’re caught or run out of time, tap **Z** to retry that planet.

**Try one change.** What if both suns had cyan stripes? [Make a working copy](#set-up-your-own-copies), then [change one ink](#change-the-color-of-both-suns) and fly back to Cinder. In the six editor lessons you’ll draw the rocket, build the crossings, animate the astronaut and give each pickup a sound. By the last launch, the game will be using your own artwork and effects.

[Start Lesson 1](01-palettes.md) · [Escape from Cinder](#escape-from-cinder) · [How Go uses your edits](from-editor-to-go.md) · [Project files](../../../romkit/examples/redsuns/README.md)

## Course

| Lesson | What you make | Start here |
|---|---|---|
| 1 · [Palettes](01-palettes.md) | The two game palettes, Dusk and Suit, and private library copies | Fresh **practice** and **imports** folders · [Recover the finished lesson](01-palettes.md#recover-the-finished-project) |
| 2 · [Tiles](02-tiles.md) | World, Crew and Terrain, with [420 tile grids](02-tile-grids.md) and 122 groups | [Lesson 1 checkpoint](01-palettes.md#recover-the-finished-project) · [Recover the finished sheets](02-tiles.md#recover-the-finished-sheets) |
| 3 · [Maps](03-maps.md) | [Three planet layouts](03-terrain.md), two bridges and a [playable route test](03-maps.md#fly-your-maps) | [Lesson 2 checkpoint](02-tiles.md#recover-the-finished-sheets) · [Recover the finished maps](03-maps.md#recover-the-finished-maps) |
| 4 · [Sprites and animations](04-sprites-and-animations.md) | Eight poses, two walking directions and a patrol loop | [Lesson 3 checkpoint](03-maps.md#recover-the-finished-maps) · [Recover the finished poses](04-sprites-and-animations.md#recover-the-finished-poses) |
| 5 · [Entities](05-entities.md) | Three reusable definitions, nine placements and a playable escape from all three planets | [Lesson 4 checkpoint](04-sprites-and-animations.md#recover-the-finished-poses) · [Recover the finished entities](05-entities.md#recover-the-finished-entities) |
| 6 · [Sounds](06-sounds.md) | [Five effects to hear](audio/06-sounds/effects.wav), private publications and a game with sound | [Lesson 5 checkpoint](05-entities.md#recover-the-finished-entities) · [Recover the finished sounds](06-sounds.md#recover-the-finished-sounds) |
| 7 · [Go code](from-editor-to-go.md) | A flight plan that visits all three planets, with your own artwork and effects | [Make a playable copy](from-editor-to-go.md#open-a-copy-you-can-experiment-with) from Lesson 6 or its checkpoint |

**How does your artwork become a game?** [Follow a ration from Map into Go](from-editor-to-go.md). Move it on Cinder, halve the countdown in code and compare the two games side by side. You can use your Lesson 6 project or the finished checkpoint.

## Set up your own copies

Close the game. Run these commands from the repository root in one terminal. Keep the terminal open for the rest of the guide. Use these copies for edits so the original project stays intact.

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
| `cinder` | Play or edit the finished three-planet game, including sounds. |
| `library` | Share publications between these copies. The catalog starts empty. |

Continue to [Lesson 1 · Palettes](01-palettes.md) or try the finished game in your copy below. If an older copy opens on Cinder instead of Earth, repeat setup to get the full game in a new folder.

## Escape from Cinder

Open the **cinder** copy from setup. Choose **Emulator → Build & Play**, then press and release **Z** at Earth. The six lights start counting down when you land.

```sh
"$course/smsengine" project open --library-dir "$course/library" "$course/cinder"
```

1. From the hatch, go **right 4** cells and **up 5** to the ration. Listen for the crunch. The red pack moves to the first cargo slot. **GET AIR** means you still need oxygen.
2. Walk right through the gap. If the green alien is crossing your path, wait at the gap until it moves away. Keep going to the blue cylinder. Listen for the hiss and check for **TO HATCH**.
3. From the cylinder go **down 10**, **left 21**, then **up 5**. This route takes you below the end of the ridge. Tap **Z** at **1 LAUNCH**.
4. Watch Cinder break apart. On **Shoal** the cargo slots are empty again. Try the west bridge first. On **Shard**, look for gaps in the crystal walls. [Follow the routes](05-entities.md#cross-the-other-two-planets) if you get stuck. Launch from Shard to return to Earth. At **HOME**, tap **Z** for a new game.

A gamepad’s D-pad and Button 1 work too. **CAUGHT** or **TOO LATE** means you can release and press Button 1 to retry.

**Look closely.** The [visor turns left](images/00-getting-started/walk.gif) on the return trip. It stays left as you walk up to the hatch. Watch the stars and the spiral show through the space around the rocket’s fins. In **Tiles**, compare the parked **World → Rocket** with **Flight → Rocket** and **Flight → Exhaust**. The moving pieces use **Suit** ink **0** for clear space and ink **1** for solid black outlines.

### Change the color of both suns

1. In your **cinder** copy, choose **Pause** if the emulator is running. Open **Palettes → Editor**, choose **Dusk** and click ink **A** under the master colors.
2. Choose bright cyan (red 0, green 3, blue 3). **Save**, close the workspace and reopen the same folder with the command above.
3. Choose **Emulator → Build & Play** and tap **Z**. Look for cyan stripes on both suns and in the lava around Cinder. The astronaut keeps the same colors because he uses **Suit**.
4. Pause, restore red (3, 0, 0) on **A** and save. Close the workspace and [make your own palettes](01-palettes.md).

## Recolor four tiles

This optional exercise changes the sample strip. Use a separate [setup](#set-up-your-own-copies) if you’ve already started the lessons. Close the workspace, then open the practice project.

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
