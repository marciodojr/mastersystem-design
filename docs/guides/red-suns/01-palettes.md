# 1. Give the two suns their red

[Course and setup](README.md) · [Palette editor reference](../use-asset-library.md#edit-and-share-palettes) · [Recovery checkpoint](#recover-the-finished-project)

Look at the bright red bands on Cinder’s two suns. Every pixel in those bands points to the same ink, **A**. Change what A means and both suns change together. By the end of this lesson you’ll have two palettes you can use in the game, publish to a private library and try in another project.

![Sixteen inks in each game slot. Dusk runs from dark blues through sun reds to cyan. Suit starts with transparency and black, followed by visor blues, white and bright accents.](images/01-palettes/strips.svg)

*Read left to right from 0 to F. The checkerboard shows what a sprite does with ink 0. The editor stores black there.*

## See the finished colors on the astronaut

A **palette** is an ordered list of 16 colors. A tile stores a number at each pixel, called its **ink** or **index**. The numbers run from 0 to 9 and then A to F. Ink A is the eleventh entry. The same number can mean different colors in different palettes.

The Master System has four levels per red, green and blue channel, from 0 to 3. That makes 4 × 4 × 4 = **64 master colors**. You can save many named palettes in a project. Two **game slots** tell the running game which palettes to use. A background tile can use either slot. Sprites use slot 1 and let the scenery show through at ink 0.

1. [Set up the course folders](README.md#set-up-your-own-copies). Use fresh copies if you already painted over the practice swatches. Keep the same terminal open. Close each workspace before opening the next one.
2. Open the full game in your **cinder** copy from the repository root.

   ```sh
   "$course/smsengine" project open --library-dir "$course/library" "$course/cinder"
   ```

3. Choose **Palettes → Editor**. In **Project palettes** at the bottom, select **Suit**. Under **Preview**, look at **Tile**. In a fresh copy, **Tile 18 / 449** shows one piece of the helmet. The dark area beside it is ink 0.
4. Click **Sprite**. Look for the dark panel around the white helmet and between the boots. Ink 0 lets the panel show through. The solid black rim around the visor uses ink 1. Click the right arrow (`>`) below the preview to switch from **Stride A** to **Stride B**. Close the game without editing it.

![In Cinder the reader selects Suit, switches the Tile preview to Sprite, then clicks the next arrow to see Stride B.](images/01-palettes/preview.gif)

*The helmet stays level as the boots move. Both poses use the same Suit palette.*

## Make Dusk in the practice project

Open the practice sheet. It has sample colors and no saved characters. **No sprites** in this project’s preview is expected. Its little test program draws the samples when you run it.

```sh
"$course/smsengine" project open --library-dir "$course/library" "$course/practice"
```

1. Open **Palettes → Editor**. Find **Sample ground** in game slot 0 and **Sample suit** in slot 1.
2. Click **New palette** above the bottom cards. Leave **Blank** selected. Type `Dusk` in the name field and press **Enter**. The 16 new inks are black. **Unassigned** means the game still uses the sample colors.
3. Below **SMS master colors**, click **A** in the small two-row strip. It’s the third square in the second row. Check **Index A** under **Selected color**.
4. In the large eight-by-eight grid, click the fourth square of the top row. A turns red. Check **SMS $03**. If you changed a different ink, use **Undo**, select A and try again.

![New palette opens a blank form. Shift+D, U, S, K and Enter create Dusk. Click ink A and then the fourth master color in row one.](images/01-palettes/create.gif)

*Only A turns red. The two strips under Game palettes still show the original assignments.*

## Fill in both palettes

For each line, click the **ink below the grid** first, then the **master color in the grid**. Count rows from the top and columns from the left, starting at **1**. In the table, **1, 4** means row 1, column 4. The three RGB digits give red, green and blue in that order. For example, `310` is red 3, green 1 and blue 0.

1. Finish the **Dusk** columns. Skip 0 and the A you just set. The three reds at 8, 9 and A should get brighter from left to right.
2. Click **New palette → Blank**, type `Suit` and press **Enter**. Leave 0 and 1 black and fill in 2 through F using the **Suit** columns. Keep all the colors in order. The lagoon on Shoal uses the same blues as the astronaut’s visor.
3. Select each card in turn and compare it with the [finished strips](#1-give-the-two-suns-their-red). A card wraps after ink 7. To check an individual ink, select it and scroll down the right panel to **Selected color**.

| Ink | Dusk RGB | Row, col | Use in the world | Suit RGB | Row, col | Use on sprites |
|:---:|:---:|:---:|---|:---:|:---:|---|
| 0 | `000` | 1, 1 | Space | `000` | 1, 1 | Transparent edges |
| 1 | `001` | 1, 5 | Ground | `000` | 1, 1 | Visor rim |
| 2 | `101` | 1, 6 | Rock shadow | `001` | 1, 5 | Spare deep shadow |
| 3 | `112` | 6, 2 | Crater rim | `012` | 6, 1 | Boot soles |
| 4 | `212` | 6, 3 | Ridge face | `023` | 7, 5 | Visor blue |
| 5 | `223` | 7, 7 | Rocket shadow | `133` | 8, 6 | Visor reflection |
| 6 | `322` | 7, 4 | Planet name | `333` | 8, 8 | Helmet and gloves |
| 7 | `333` | 8, 8 | Rocket hull | `223` | 7, 7 | Suit shadow |
| 8 | `100` | 1, 2 | Outer halo | `330` | 4, 4 | Pack highlight |
| 9 | `200` | 1, 3 | Dark red band | `310` | 2, 4 | Orange trim |
| A | `300` | 1, 4 | Bright red band | `300` | 1, 4 | Ration pack |
| B | `310` | 2, 4 | Orange glow | `030` | 4, 1 | Alien body |
| C | `320` | 3, 4 | Hot sun center | `132` | 8, 2 | Alien highlight |
| D | `331` | 4, 8 | Countdown light | `021` | 3, 5 | Alien shadow |
| E | `133` | 8, 6 | Hatch marker | `303` | 5, 8 | Spare magenta accent |
| F | `012` | 6, 1 | Rocket window shade | `101` | 1, 6 | Spare violet shadow |

### How two palettes color three planets

A background can use **Suit** even though the palette takes its name from the astronaut. On Shoal, neighboring tiles use different slots. The sand stays gold while the lagoon turns blue.

| Planet | Find these inks in the strips |
|---|---|
| Cinder | **Dusk 8–D** take the lava from dark red to yellow. Look for the same colors in the suns. |
| Shoal | **Dusk C** colors the beach. **Suit 3, 4 and 5** make waves. **Suit B, C and D** give the palms three greens. |
| Shard | **Dusk 3 and 5** shade the ice. **Dusk E and 7** pick out the blue and white edges. |

**Predict the color.** Find ink 4 in both strips. A wave drawn with 4 looks purple in Dusk and blue in Suit. In [Lesson 2](02-tiles.md#color-the-lagoon) you’ll switch just eight tiles to Suit without changing any pixels.

## Put Dusk and Suit into the game

Editing changes one entry in a palette. Assigning replaces the entire list used by a game slot. Look at the **Before** and **After** strips before confirming. Both room previews are black because the practice sheet has no painted room.

1. Select **Dusk**. Under **Game palettes**, click **Assign here** beside **0 · Sample ground**. Check that **After** says **Dusk**, then click **Use in slot 0**.
2. Select **Suit**. Click **Assign here** beside **1 · Sample suit**. Check that **After** says **Suit**, then click **Use in slot 1**. If both slots would use Dusk, click **Cancel**, select Suit and repeat this step.
3. Click **Save** or press **Ctrl+S** (**Command+S** on macOS). Close the workspace and reopen **practice** with the same command. Check **0 · Dusk** and **1 · Suit** under **Game palettes**. Compare both strips with the table.

![The two comparisons replace Sample ground with Dusk in slot 0 and Sample suit with Suit in slot 1. Ctrl+S saves both.](images/01-palettes/assign.gif)

*The two new cards now show their slot numbers. The original cards still supply the Ink samples artwork.*

Choose **Emulator → Build & Play**. The long upper strip uses Dusk. Its first black square blends into the screen. The two shorter rows use Suit, inks 0–7 above 8–F. The first two positions look empty against black. One is transparent, the other is black. Look for the yellow, orange and red squares at the start of the last row.

**Still seeing the old colors in Tiles?** The **Ink samples** sheet keeps its own artwork palettes. Leave them in place. **Build & Play** shows the game slots. The next lesson uses this pair on World, Crew and Terrain.

## Publish both palettes

1. In **practice**, open **Palettes → Library** and select **Publish** above the gallery.
2. Click the **Dusk** card in the gallery. Under **Palette information** on the right, click **Publish**. Check the name in **Publish palette** and press **Enter** to confirm.
3. Select **Browse**. Check for **Dusk** and its red band. Go back to **Publish** and repeat for **Suit**. Check for both cards in **Browse** before closing the workspace.

![Library opens in Browse. In Publish the reader selects Dusk, clicks Publish on the right, confirms with Enter and finds Dusk in Browse.](images/01-palettes/publish.gif)

*The top Publish button shows project palettes. The button on the right opens the confirmation form.*

A publication stores a snapshot in the course library. Publishing the same 16 colors in the same order again can bring back the original name. The library reuses that entry, even if you typed a new name.

## Copy the colors into a second project

Open **imports** using the same library folder.

```sh
"$course/smsengine" project open --library-dir "$course/library" "$course/imports"
```

1. Choose **Palettes → Library → Browse**. Select **Dusk** and click **Copy to project** under **Palette information**.
2. Keep the name `Dusk` in **Import palette** and press **Enter**. The editor selects the new card. Check for **Unassigned**. If the name is taken, give the copy a unique name and use that card in the steps below.
3. Assign the copy to slot 0 with **Assign here → Use in slot 0**. Return to **Library → Browse** and copy **Suit**. Assign it to slot 1. **Save**, close and reopen **imports**.

![Browse lists Dusk and Suit in the second project. Copy to project and Enter create a local Dusk card while both game slots retain their sample names.](images/01-palettes/copy.gif)

*The new card appears at the bottom. You choose when to replace a game slot.*

### Prove that the copy is independent

1. In **imports**, select **Dusk** in **Editor**. Click ink **A**, then row 8, column 5 in **SMS master colors**. This is cyan, RGB `033`. Save.
2. Open **Library → Browse** and select **Dusk**. Compare A in the gallery with A in the project card below. The gallery still shows red. The project card shows cyan.
3. Reopen **practice** and check Dusk A there too. It should still read **SMS $03**. Keep **practice** for the Tiles lesson.

![A left click changes the imported ink A to cyan. After Ctrl+S the published Dusk card in Browse still has a red A.](images/01-palettes/change.gif)

*The published red and the local cyan appear in the same window.*

**Try it yourself.** In **imports**, change Suit 5 to yellow and rebuild. Predict which of the three strips will change. Check the sixth position of the first short row. Restore Suit 5 with row 8, column 6 and Dusk A with row 1, column 4. Save again.

## Recover the finished project

To pick up at the end of the lesson without overwriting any edits, use the [saved palette checkpoint](../../../romkit/examples/redsuns/checkpoints/01-palettes.json) with the starter program. Run this from the same terminal after [setup](README.md#set-up-your-own-copies).

```sh
recovered=$(mktemp -d "$course/palettes.XXXXXX")
cp -R romkit/examples/redsuns/starter/cmd "$recovered/"
cp romkit/examples/redsuns/checkpoints/01-palettes.json "$recovered/smsengine.json"
echo "$recovered"
"$course/smsengine" project open --library-dir "$course/library" "$recovered"
```

Use this folder in place of **practice**. It includes the four local cards and both slot assignments. If the private library is empty, [publish both palettes](#publish-both-palettes) from this copy.

[Back to the course](README.md) · [Next · Build a rocket from nine tiles](02-tiles.md)
