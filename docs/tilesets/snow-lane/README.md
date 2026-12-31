# Snow Lane

![A winding brick path forks in a snowfield beside a blue frozen pond and a bank of icicles.](scene.png)

**[Download snow-lane.png](snow-lane.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Pave the lane

1. Start a new project. Both Snow village sheets use **Design review** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `snow-lane.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Stamp **Straight path** at **(2, 10)**. Place block `03` at **(2, 12)** underneath it to finish the opposite edge. Repeat the two halves to the left, then use the [layout](scene.txt) for the two forks and the bend.
4. Put **Pond edge** at **(24, 14)** and **Fishing hole** at **(26, 18)**. For a larger pond, extend the straight banks in two-tile steps and use `47` to fill in the ice.
5. Follow the two spurs to the cabins. Leave the last two rows above each entrance clear for the snowy doorsteps.
6. Save and reopen the project. Add the objects from [Snow Cabins](../snow-cabins/README.md) without changing palettes.

## Pick a group

![Cobblestone corners and junctions, snowy ground, berries, tracks, ice edges, a fishing hole and snowbanks.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Straight path | 8–9 | 2–3 | (2, 10) |
| Path bend | 0–1 | 2–3 | (12, 14) |
| Pond edge | 8–9 | 8–9 | (24, 14) |
| Fishing hole | 6–7 | 10–11 | (26, 18) |
| Icicles | 10–11 | 10–11 | (4, 0) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 room with 16 × 12 blocks. Each block is 2 × 2 tiles. Read the first digit as the **block row** and the second as the **block column** on the sheet. For example, `12` uses tile columns 4–5 and rows 2–3. Start at (0, 0) on the map and advance two tiles per code.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/183-contrasting-themes.md)
