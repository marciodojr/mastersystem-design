# Seaside Shore

![Stone steps lead down from grassy cliffs to a beach with white surf and rocks in the shallows.](scene.png)

**[Download seaside-shore.png](seaside-shore.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. Use the enlarged preview below to pick out the pieces.

## Cut steps into the cliff

1. Start a new project. In **Palettes → Library → Browse**, copy **Design review** to the project. In **Palettes → Editor**, select the copy and choose **Assign here** for game **slot 0**.
2. In **Tiles → Import**, open `seaside-shore.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Make a **Straight surf** group from columns **8–9**, rows **2–3**. Repeat it across the beach at row **10**, starting at column **12** and moving two tiles at a time through column **18**. Keep the sand above the water.
4. Place **Upper steps** at **(14, 0)** and **Lower steps** immediately below at **(14, 2)**. Repeat **Sea cliff** to either side of the lower section. Fill in the rest from the layout below.
5. Save and reopen the map. Add a jetty and boats with [Seaside Pier](../seaside-pier/README.md). Keep the same palette.

## Pick a group

![Beach and surf corners, ripples, shells, grassy cliff edges and two halves of a stone staircase.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select a rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group in **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Straight surf | 8–9 | 2–3 | (14, 10) |
| Sea cliff | 6–7 | 6–7 | (10, 2) |
| Upper steps | 0–3 | 10–11 | (14, 0) |
| Lower steps | 8–11 | 10–11 | (14, 2) |
| Starfish | 6–7 | 4–5 | (10, 6) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 map with 16 × 12 blocks. Each block covers **2 × 2 tiles**. Read each two-digit code as **block row, then block column** on the sheet. For example, `14` selects block row 1, column 4, which covers tile columns 8–9 and rows 2–3. Start the map at (0, 0) and advance two tiles per code.

Use `00` for plain sand and `17` for open water. Pair `50 51` above `54 55` for the staircase.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay results](../../milestones/182-outdoor-themes.md)
