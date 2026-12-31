# Desert Canyon

![Curved sandstone ledges frame a blue pool with lily pads, dunes and a trail of footprints.](scene.png)

**[Download desert-canyon.png](desert-canyon.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. Use the enlarged preview below to pick out the pieces.

## Bend the cliffs around a pool

1. Start a new project. In **Palettes → Library → Browse**, copy **Village daylight** to the project. In **Palettes → Editor**, select the copy and choose **Assign here** for game **slot 0**.
2. In **Tiles → Import**, open `desert-canyon.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Make a **Pool bank** group from columns **8–9**, rows **2–3**. Stamp it across row **12** at columns **12, 14, 16 and 18**. Add block **10** on the left at **(10, 12)** and **04** on the right at **(20, 12)** to turn both corners.
4. Follow the layout below to close the pool. Add the **Canyon ledge** across the top of the room. For a complete **Sand dune**, select all four columns together.
5. Save and reopen the map. Add a tent, palms and a camel with [Desert Oasis](../desert-oasis/README.md).

## Pick a group

![Pool corners, banks, water lilies, ledges, a dune, sandstone, a skull and a cactus.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select a rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group in **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Pool bank | 8–9 | 2–3 | (14, 12) |
| Canyon ledge | 6–7 | 6–7 | (14, 2) |
| Sand dune | 0–3 | 10–11 | (4, 6) |
| Lily pads | 14–15 | 4–5 | (12, 14) |
| Footprints | 6–7 | 4–5 | (8, 12) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 map with 16 × 12 blocks. Each block covers **2 × 2 tiles**. Read each two-digit code as **block row, then block column** on the sheet. For example, `14` selects block row 1, column 4, which covers tile columns 8–9 and rows 2–3. Start the map at (0, 0) and advance two tiles per code.

Use `00` for plain sand and `17` for open water. Pair `50 51` for the dune and repeat `33` for a straight ledge.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay results](../../milestones/182-outdoor-themes.md)
