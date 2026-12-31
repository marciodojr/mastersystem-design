# Import a Tile Set

![A timber bridge carries a woodland path across a winding stream.](woodland-crossing/scene.png)

Choose [From a PNG](#from-a-png) to build this bridge with a website download. Choose [From the library](#from-the-library) to copy artwork already in SMS Engine, including any saved groups. Both routes end with an editable copy in your project.

On **Welcome**, choose **New project**, enter a name and choose **Create project**. Use a fresh project for practice so palette changes leave your other maps alone.

## From a PNG

1. Open [Woodland Crossing](woodland-crossing/README.md) and choose **Download PNG**. On GitHub, open the PNG and choose **Download raw file**. If the image opens in a tab, save it at its original size. Find `woodland-crossing.png` in **Downloads**. The native sheet is **128 × 128 pixels**. The map above and the enlarged preview serve as references.
2. In **Palettes → Library → Browse**, find **Village daylight** and choose **Copy to project**. Confirm the copy’s name. In **Palettes → Editor**, select the copy and choose **Assign here** beside game **Slot 0**. Check the preview before confirming. In an existing project, cancel if the change recolors artwork you want to keep.
3. In **Tiles → Import**, open the downloaded file. Choose **Original size**, slot **0** and **Set only**. Check for **16 columns × 16 rows**, or 256 tiles. If the grid is larger, cancel and open the native download. If **Indexed** looks different from **Original**, check the palette and slot before continuing.
4. Choose **Apply** and **Save**. A PNG carries pixels. Give the bridge a name so you can paint it as one piece.

![Woodland Crossing sheet with the bridge on the left below the midpoint, above the bottom row of shrubs.](woodland-crossing/woodland-crossing.png)

In **Tiles → Editor**, press **Shift+M**. Count from zero at the upper left. Select columns **0–11** and rows **8–13** for a **12 × 6** rectangle. Choose **Create group**, type **Timber bridge** and press **Enter**. [Place the bridge in Map](#place-and-save).

## From the library

Try **Review · Furniture**, a bundled sheet with six named groups. You can follow this route without downloading a PNG. To use the bridge this way, first [save your Woodland sheet to the library](#reuse-a-sheet-in-another-project).

1. Open **Tiles → Library**. Under **Source**, choose **Browse**. In a course project, switch to **Bundled library** at the bottom right to find the example.
2. In **Library tile sets**, search for `Furniture` and select **Review · Furniture**. Check the preview for **24 × 16 tiles** and **6 groups**.

![The Furniture card selected in Library, with Browse under Source and the Import to project panel on the right.](../images/frontend/library-browse-848.png)

3. Expand **Preview colors** if needed. Compare **Artwork** with **Game 0** or **Game 1** to see how your project’s colors affect the tiles. Previewing leaves the drawing unchanged.
4. Under **Import to project**, keep the suggested name or enter a unique one. Choose **Import set and open in Editor**, then **Save**. The sheet keeps its artwork palettes and named groups. Your game slots, existing map and library original stay unchanged.

The **Chest** group is ready to use. If your own library entry has no groups, select a rectangle of whole tiles in **Editor** with **Shift+M** and choose **Create group**.

## Place and save

1. Open **Map**. If you have no room, choose **+** under **Create a 32 × 24 background** and confirm the map name with **✓**. In **Visual → Brush**, search for **Timber bridge** or **Chest** and click its picture.
2. If the brush says **Colors differ**, click the group preview. The bottom **✓** keeps the game colors. To match the original, choose **Assign artwork palettes** on the left and compare **Before** and **After**. **Use palettes** changes the colors for all rooms and sprites. Choose **Cancel** if you want to keep your current slots.

![The Chest preview compares the original artwork with the game colors and an adapted copy.](../images/frontend/group-colors-848.png)

3. Return to **Map** and stamp the group on **Base**. For the bridge, line up the top left of the brush with column **10**, row **10**. The other scenery in the example is built separately. To move a fresh stamp, undo the stroke and click a new location.
4. **Save**, close the project and reopen it. Check that the group is still visible in Map and that you can select it again by name.

For a second download, try [Woodland Pines](woodland-pines/README.md). Keep **Village daylight** in slot 0. Expect **16 × 8 tiles**. Select columns **8–11** and rows **0–3** for the sitting fox.

## Reuse a sheet in another project

After creating the bridge group, open **Tiles → Library → Source → Publish**. Select your sheet in **Project tile sets**. In a course project, switch back to **Course library** before publishing.

Under **Publish to library**, give the copy a unique name such as **My Woodland Crossing**. Choose **Review publication**, check the sheet and its groups, then **Confirm publication**. This saves a snapshot in the selected library. Undoing changes in the project leaves that copy in place.

In another project using the same library, follow [From the library](#from-the-library) and search for the name you chose. Select **Timber bridge** in Map without redrawing its rectangle.
