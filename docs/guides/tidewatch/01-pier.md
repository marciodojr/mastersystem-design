# 1 · Draw a route and defend it

[Tidewatch](README.md) · [Play the first wave](first-wave.md) · [Recover the finished pier](#recover-the-finished-pier)

![The new blue sky, lit beacon and black arrow on the planks. All four Skitters have fallen and both hearts remain.](images/01-pier/win.png)

Move the turn one plank to the left. The Skitters will climb at your new arrow, then step right to reach the lighthouse. You'll also learn to read a broken path directly from the game screen.

Start in the original [Practice folder](README.md#set-up-practice). Keep the supplied Bolt, Skitters and two build pads. Try the [first wave](first-wave.md) once before drawing. Pause playback to return to the editors. Use **Ctrl+S** to save on Windows or Linux and **Command+S** on Mac.

## Light the shore

A tile is an eight-by-eight square. Its pixels store ink numbers. A palette assigns a color to each number. One palette edit can change hundreds of pixels across the map.

1. Open **Palettes → Editor**. In **Project palettes**, select **Coast**, assigned to **Slot 0**.
2. In the small strip below the master colors, click ink **3**, fourth from the left on the top row.
3. In **SMS master colors**, click the sixth square of the sixth row, counting from one. Check **Index 3 · SMS $35** under **Selected color**. Save.

![In Palettes, select Coast ink 3, choose the sixth square of row six and save.](images/01-pier/coast.gif)

*The pale purple sky turns a deeper blue. Crew stays in slot 1 for the moving sprites.*

## Draw the turn

Open **Tiles → Editor** and choose **Pier details** in the bottom gallery. This 4 × 4 sheet holds three groups. The beacon fills the top half. The shore is at bottom left and the corner at bottom right.

1. Move the pointer to the center of the drawing. Press **F** to fit. Press **=** to zoom in until you can see individual pixels. The recording uses 8×.
2. Select **Pencil**, **1 px** and ink **1**, the black square in the first row. Use the **Background** palette.
3. Point inside the brown plank at the bottom right. The status line should read **Tile (3,3)**. Count pixels across the **whole sheet** from **(0,0)** at the top left. Click **(26,28)**, **(27,27)**, **(28,26)**, **(29,27)** and **(30,28)**. Check for a small upward arrow.

![Select Pier details, fit and zoom, then click five black pixels on the final plank.](images/01-pier/arrow.gif)

*The tile already appears on the map. Editing these five pixels changes the sign that players see.*

4. Choose ink **7**. Click **(3,27)**, **(2,28)**, **(4,28)** and **(3,29)** on the green shore. Choose ink **6** and click **(3,28)** for the flower center.
5. Choose ink **5**. Draw a vertical line from **(16,3)** to **(16,5)** for a glint in the lantern glass. Save and open **Map → Visual**.

![Paint four yellow petals, a white center and a three-pixel reflection in the lantern. Save the project.](images/01-pier/details.gif)

*Look for the flower on the right island and the glint above the lighthouse door.*

## Check the map

Map coordinates count **cells**, starting at **(0,0)** in the upper left. X goes right and Y goes down. The map has 32 columns and 24 rows. On **Visual**, the supplied groups already cover these cells. To repair the picture, choose a group in the brush gallery and align the top left of its outline with the listed cell before clicking. Keep priority at 0.

| Tile Set | Group | Top left | Size in cells |
|---|---|---|---|
| Pier details | Beacon | (23,4) | 4 × 2 |
| Pier details | Shore | (18,11) | 2 × 2 |
| Pier details | Corner | (23,13) | 2 × 2 |
| Bolt | Open pad | (8,10) and (21,10) | 2 × 2 each |

The supplied rules draw a Bolt over either open pad. Those two positions are fixed. Moving the picture of a pad alone won't move its build button.

## Break the road on purpose

Choose **Env.** on the left. Red hatching marks **Solid** cells. Tidewatch treats them as planks that can carry a walker. The game starts at **(2,14)** and reads a chain of neighboring cells leading right or up to **(25,8)**. Each step needs exactly one way forward. The route and the picture are saved separately.

1. Under **Environment brush**, choose **Erase**. Use **Cell** under **Brush settings**. Click the old elbow at **(25,14)**. Confirm X and Y under **Cell inspector**.
2. Save. Choose **Emulator → Build & Play**. The arrow marks the gap. **PAINT CELL X25 Y14** tells you how to restore the original corner.

![Erase the old elbow. Save, build and see the error arrow at X25 Y14.](images/01-pier/gap.gif)

*The plank is still visible. Its route marking is gone.*

## Move the bend

1. Pause the emulator. Return to **Map → Env.**. Select **Paint**. Leave **(25,14)** empty. Click **(24,13)**, one cell up and left from the gap. Check **X 24 Y 13** and **Solid**. Save.
2. If you see **ERASE CELL X25 Y14**, both corners are marked. Erase only **(25,14)**, save and build again. If you painted the wrong cell, use **Undo** before saving or erase that cell.

![Paint cell 24,13 and check Solid in the Environment inspector before saving.](images/01-pier/repair.gif)

*The last part of the route now visits (24,14), (24,13), (25,13) and (25,12), in order.*

3. Close and reopen **Practice**. Check the new bend in **Map → Env.** Choose **Emulator → Build & Play**. Press **Right** twice and **Z** to send the wave without a tower. Watch the leader climb at the new arrow.

![The first unopposed Skitter climbing one plank before the original corner.](images/01-pier/bend.png)

4. After **LIGHT OUT**, tap **Z** to retry. Tap **Right** once. Tap **Z** to build, **Z** to confirm and **Z** to send the wave. Release the key after each press. Check **WIN**, four coins and two hearts.

![Reopen the changed pier, check its route and build. Choose the right pad, confirm the Bolt and send the wave.](images/01-pier/play.gif)

*Controller players use the D-pad and Button 1. Button 2 cancels before the wave starts.*

Try a longer climb. From the finished route, erase **(25,13)** and paint **(24,12)**. Predict where the second right turn will happen. Save, rebuild, then undo the experiment by restoring those two marks.

## Keep a reusable copy

1. In **Practice**, open **Palettes → Library** and check **Course library**. Choose **Publish**, select **Coast** and click **Publish** on the right. Enter **Dusk coast** and confirm.
2. Select **Pier details** in **Tiles → Editor**. In **Library → Source → Publish** enter **Pier lights**. Choose **Review publication** and confirm the publication. Check for the 4 × 4 sheet and three groups.
3. Choose **Open folder → Tidewatch · Tower defense → Imports**. In **Palettes → Library → Browse**, select **Dusk coast** and choose **Copy to project**. Confirm the new name. In **Tiles → Library → Browse**, select **Pier lights**, then **Import set and open in Editor**.
4. Paint over the arrow on the imported sheet and save. Check the library preview again. The original arrow remains. Return to **Practice** through Tidewatch and check its arrow too.

The library stores reusable palettes and Tile Sets. To keep the map and game rules together, save and choose **Open folder → Save a project copy**. Use a fresh name. Open that copy separately and try **Build & Play**. See [library controls](../use-asset-library.md) and [map layers](../smsengine-workspace.md#work-with-map-layers).

## Recover the finished pier

Choose **Open folder → Tidewatch · Tower defense → Recover Tidewatch → Lantern Pier · First wave**. Choose **Open as new practice**. The new folder contains the edited sky, flower, beacon, arrow and bend. Your previous folder remains available through **Open project**.

[Return to Tidewatch](README.md). The next lesson will use these two pads to compare towers.
