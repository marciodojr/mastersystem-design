# Snow Cabins

![Two cabins with wreaths and glowing windows overlook a snowy lane. A snowman stands by the pond and a robin sits by the fence.](scene.png)

**[Download snow-cabins.png](snow-cabins.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Light the way home

1. Open a copy of your [Snow Lane](../snow-lane/README.md) map or start a new project. Both Snow village sheets use **Design review** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `snow-cabins.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Set **Hearth cabin** at **(12, 2)** and **Green cabin** at **(3, 4)**. Each group includes its own snow and doorstep. Align the door with the narrow end of the paved path.
4. Place **Lit lantern** at **(10, 6)** and **(20, 6)** beside the large cabin. Repeat the lanterns down the lane at **(10, 18)** and **(16, 18)**.
5. Put the snowman on the bank west of the pond. Leave space between the sled and the nearest fir. These groups cover the snow beneath them.
6. Save and reopen the project. To use your groups again, [save a copy to the library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![Two gabled log cabins, a lantern, snowy firs, a robin, a fence, a postbox, a parcel, a snowman and a sled.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives the positions on the [terrain map](../snow-lane/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Hearth cabin | 0–7 | 0–7 | (12, 2) |
| Green cabin | 8–13 | 0–5 | (3, 4) |
| Snow fir | 8–11 | 6–11 | (26, 2), (0, 16) |
| Young fir | 0–3 | 8–11 | (22, 3), (4, 19), (28, 8) |
| Lit lantern | 14–15 | 0–3 | (10, 6), (20, 6), (10, 18), (16, 18) |
| Snow fence | 4–7 | 8–9 | (0, 14), (4, 14), (24, 12) |
| Snowman | 12–15 | 6–9 | (18, 10) |
| Parcel | 4–5 | 10–11 | (8, 16) |
| Postbox | 6–7 | 10–11 | (0, 8) |
| Robin | 14–15 | 4–5 | (8, 14) |
| Sled | 12–15 | 10–11 | (8, 22) |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/183-contrasting-themes.md)
