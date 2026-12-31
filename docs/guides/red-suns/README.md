# Learn SMS Engine with Escape the Red Suns

You have thirty seconds, two empty cargo slots and one alien between you and the oxygen. Do you risk the gap in the ridge or take the long way around? Get back to the hatch with both supplies and watch Cinder explode beneath you.

A wormhole drops you into another galaxy. Two red suns are about to explode, and each planet you land on is next. Fly the game once, then build it yourself in six editor lessons. In Lesson 7 you’ll write the route home in Go.

## Play the finished game first

![Button 1 launches the ship through the wormhole. Arrow keys guide the astronaut past Cinder’s patrol, across a bridge on Shoal and through the ice on Shard.](images/00-getting-started/journey.gif)

*The yellow buttons show the controls. Watch the astronaut turn left below the ridge. The preview skips ahead from Shoal to Shard. Listen for two warning beeps when the last light starts blinking. [Hear all five effects](audio/06-sounds/effects.wav).*

**What do I need?** Lessons 1–6 use **SMS Engine** alone. In [Lesson 7](from-editor-to-go.md), you’ll save two lines of Go in **VS Code** or a plain-text editor you already have. To play the finished version first, get the **Red Suns project** too. You can skip straight to [Set up your own copies](#set-up-your-own-copies) after installing the app.

1. On the SMS Engine website, choose [**Install**](https://omg.xyz.br/install.html). Pick the package for your operating system and processor, extract it and launch the app. If you already have this version, keep it. The library, starter projects and Go compiler are included. VS Code is a separate app.
2. For this flight, get the [complete-game project](https://omg.xyz.br/install.html#play-first) from **Install → Play first**. Extract **red-suns-complete-game.zip** with your computer’s file manager into a writable location such as Documents. The same project works on every platform.
3. Choose **Open project** on Welcome or **Open folder** in v1.24.0. Select **complete-game**. On Welcome, keep the rocket or choose **Change icon → Use icon**, then confirm **Open project**. You should see Cinder, Shoal and Shard under **Map → Project maps**. If you see a blank project prompt, cancel and open the folder inside the extracted archive that contains **smsengine.json**.
4. Choose **Emulator → Build & Play**. Tap **Z** at Earth. Walk with the **arrow keys**. Collect food and oxygen, return to the cyan hatch and tap **Z** to launch. Get caught or run out of time? Release **Z** and tap it again to retry that planet.

**Seeing a list called Choose a project?** The recordings show the development build with a two-game selector. In v1.26.0, Red Suns is already selected. With the v1.24.0 download, choose **Practice** wherever a lesson says **Open Practice**. Choose **Imports** or **Recover a checkpoint** directly from the list and skip the **…** step.

The game includes all three worlds, the flight scenes, five sounds and editable Go source. Keep this project for comparison. Your lessons will use a separate project.

![Choose the extracted complete-game folder, confirm the project icon, open Emulator, build the game and launch with Z.](images/00-getting-started/open-and-play.gif)

[Escape from Cinder](#escape-from-cinder) · [Try a color change](#change-the-color-of-both-suns) · [Start Lesson 1](01-palettes.md)

## Course

| Lesson | What you make | Start here |
|---|---|---|
| 1 · [Palettes](01-palettes.md) | The two game palettes, Dusk and Suit, and private library copies | [Set up Practice and Imports](#set-up-your-own-copies) · [Recover the finished lesson](01-palettes.md#recover-the-finished-project) |
| 2 · [Tiles](02-tiles.md) | World, Crew and Terrain, with [420 tile grids](02-tile-grids.md) and 122 groups | [Lesson 1 checkpoint](01-palettes.md#recover-the-finished-project) · [Recover the finished sheets](02-tiles.md#recover-the-finished-sheets) |
| 3 · [Maps](03-maps.md) | [Three planet layouts](03-terrain.md), two bridges and a [playable route test](03-maps.md#fly-your-maps) | [Lesson 2 checkpoint](02-tiles.md#recover-the-finished-sheets) · [Recover the finished maps](03-maps.md#recover-the-finished-maps) |
| 4 · [Sprites and animations](04-sprites-and-animations.md) | Eight poses, two walking directions and a patrol loop | [Lesson 3 checkpoint](03-maps.md#recover-the-finished-maps) · [Recover the finished poses](04-sprites-and-animations.md#recover-the-finished-poses) |
| 5 · [Entities](05-entities.md) | Three reusable definitions, nine placements and a playable escape from all three planets | [Lesson 4 checkpoint](04-sprites-and-animations.md#recover-the-finished-poses) · [Recover the finished entities](05-entities.md#recover-the-finished-entities) |
| 6 · [Sounds](06-sounds.md) | [Five effects to hear](audio/06-sounds/effects.wav), private publications and a game with sound | [Lesson 5 checkpoint](05-entities.md#recover-the-finished-entities) · [Recover the finished sounds](06-sounds.md#recover-the-finished-sounds) |
| 7 · [Go code](from-editor-to-go.md) | A flight plan that visits all three planets, with your own artwork and effects | [Make a playable copy](from-editor-to-go.md#open-a-copy-you-can-experiment-with) from Lesson 6 or its checkpoint |

**How does your artwork become a game?** [Follow a ration from Map into Go](from-editor-to-go.md). Move it on Cinder, halve the countdown in code and compare the results with the recording. You can use your Lesson 6 project or the finished checkpoint.

## Set up your own copies

1. Start SMS Engine. If two games appear beside **Walkthroughs**, select **Red Suns**. Choose **Set up Red Suns**. If a game is open, pause it and choose **Open folder** to return to Welcome. Already see **Open Practice**? Choose it to continue, or choose **… → Set up Red Suns** for a separate course.
2. Keep the rocket or choose **Change icon → Use icon**. Choose **Browse** to select a writable parent folder, check the proposed **Red Suns** location and choose **Create course**. If that folder already has a course, choose **Resume** to keep going or pick a new location to start over.
3. Check that **Practice** is open. In **Tiles**, look for **Ink samples**. Choose **Emulator → Build & Play**. One long strip and two short rows of color mean you’re ready. Pause and [make your palettes](01-palettes.md).

![Set up Red Suns, choose the parent folder, create the course and run the starter in Practice.](images/00-getting-started/create-course.gif)

**Find the right button.** The **Open folder** button at the top right returns to Welcome. Choose **Open project** to browse the disk. Click the landscape above **Open Practice** to open the lesson list. The **…** button beside **Open Practice** opens the course options. In **Emulator**, look at the bottom right for **Red Suns**. In the library browsers the same corner switches between your own publications and the included artwork and effects.

| In SMS Engine | When to use it |
|---|---|
| **Open folder → Open Practice** | Make your game here. Save before switching projects. Each lesson continues from the previous one. |
| **Open folder → … → Imports** | Try a published palette, Tile Set or sound in a separate starter project. |
| **Course library** | Share your publications between Practice and Imports. Choose **Bundled library** to explore the supplied assets. Return to **Course library** for the lessons. |
| **Open folder → … → Recover a checkpoint** | Choose a completed lesson and **Open as new practice**. SMS Engine opens a fresh copy, keeps your previous work and uses the new copy for the Practice shortcut. Your private publications stay separate. |
| **Open folder → Save a project copy** | Choose a new folder and save the whole project, including artwork, sounds and source. The original stays open. Choose **Open folder** and select the copy under **Recent projects**. |

**Coming back tomorrow?** Choose **Open Practice** on Welcome or select the saved folder under **Recent projects**. Use **View all** if you have more than four projects. If you skipped a lesson, use its recovery step. All six checkpoints come with SMS Engine. No extra files, account or Go installation are required.

![Open a fresh Lesson 1 copy and return to it with the Practice shortcut on the next launch.](images/00-getting-started/recover.gif)

A recovered folder gets a name such as **Practice 01**. Throughout the course, **Practice** means the current shortcut, including a recovered copy. The bottom left shows the folder name when you open it and may show **Red Suns practice** after a save. Check the full path in the window title to tell copies apart. When testing again, SMS Engine suggests a free name such as **Map test (2)**.

## Escape from Cinder

Open the **complete-game** project from [Play first](#play-the-finished-game-first). Choose **Emulator → Build & Play**, then press and release **Z** at Earth. The six lights start counting down when you land. You can also use this route in your own game in Lessons 5–7.

1. From the hatch, go **right 4** cells and **up 5** to the ration. Listen for the crunch. The red pack moves to the first cargo slot. **GET AIR** means you still need oxygen.
2. Walk right through the gap. If the green alien is crossing your path, wait at the gap until it moves away. Keep going to the blue cylinder. Listen for the hiss and check for **TO HATCH**.
3. From the cylinder go **down 10**, **left 21**, then **up 5**. This route takes you below the end of the ridge. Tap **Z** at **1 LAUNCH**.
4. Watch Cinder break apart. On **Shoal** the cargo slots are empty again. Try the west bridge first. On **Shard**, look for gaps in the crystal walls. [Follow the routes](05-entities.md#cross-the-other-two-planets) if you get stuck. Launch from Shard to return to Earth. At **HOME**, tap **Z** for a new game.

A gamepad’s D-pad and Button 1 work too. **CAUGHT** or **TOO LATE** means you can release and press Button 1 to retry.

**Look closely.** The [visor turns left](images/00-getting-started/walk.gif) on the return trip. It stays left as you walk up to the hatch. Watch the stars and the spiral show through the space around the rocket’s fins. In **Tiles**, compare the parked **World → Rocket** with **Flight → Rocket** and **Flight → Exhaust**. The moving pieces use **Suit** ink **0** for clear space and ink **1** for solid black outlines.

### Change the color of both suns

1. Pause the finished game. Choose **Open folder → Save a project copy**, name it **Cyan suns** and open that copy. In **Palettes → Editor**, choose **Dusk** and click ink **A** under the master colors.
2. Choose bright cyan (red 0, green 3, blue 3). **Save**, then choose **Open folder → Recent projects → Cyan suns**.
3. Choose **Emulator → Build & Play** and tap **Z**. Look for cyan stripes on both suns and in the lava around Cinder. The astronaut keeps the same colors because he uses **Suit**.
4. Pause, restore red (3, 0, 0) on **A** and save. [Set up Practice](#set-up-your-own-copies) and make your own palettes.

## Recolor four tiles

Try a selection before Lesson 1. With **Practice** open, choose **Open folder → Save a project copy** and call it **Swatches**. Open **Swatches**. You can experiment here without changing Practice.

In **Tiles**, the **Ink samples** sheet contains a blank tile followed by sixteen solid swatches. The first swatch is black too. The first four blue tiles you will change are at columns 3–6, counting from zero.

1. Under **Painting**, left-click the bright red ink **D**. Check that the primary swatch reads **L D**.
2. Click **Select pixels** in the top toolbar. Hold **Shift** and drag the left mouse button from column 3 through column 6. Check the footer for **4 × 1 tiles**. Release the mouse, then Shift. If the width is wrong, press **Esc** and try again.
3. Press **Enter** to fill, **Esc** to deselect and **Ctrl+S** to save. On macOS use Command in place of Ctrl.
4. Close the window, reopen the same project and choose **Emulator → Build & Play**. Look for four red squares together in the top strip. The two shorter rows below use the same tiles with the sprite palette. Ink 0 is transparent there.

![The cursor chooses ink D, uses Shift and a left drag for four tiles, then presses Enter, Esc and Ctrl+S.](images/00-getting-started/first-edit.gif)

*Watch the labels below the canvas. Shift stays lit until the mouse button is released. The four squares then turn red together.*

Choose **Open folder → Open Practice**. The blue swatches should be unchanged. Continue to [Lesson 1 · Palettes](01-palettes.md).
