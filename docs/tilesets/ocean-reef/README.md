# Ocean Reef

![Two reefs reach over a trench. Shafts of blue light fall on a raised patch of sand.](scene.png)

**[Download ocean-reef.png](ocean-reef.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Join the reef shelves

1. Start a new project. Both Deep ocean sheets use **Design review** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `ocean-reef.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Set **Sunbeams** at (0, 2). Repeat at columns 8, 16 and 24. Leave open water beneath the light.
4. Follow the [layout](scene.txt) across row 8. End the left shelf with **Right lip** at (10, 8). Face it with **Left lip** at (22, 8). Put the sand at row 18, above the trench.
5. Save and reopen the project. Add the objects from [Ocean Wreck](../ocean-wreck/README.md) without changing palettes.
6. To join the two sides after reopening the room, stamp **Reef shelf** every two columns from (10, 8) through (22, 8). Cover both lips. The algae should form one band over the wreck.

## Pick a group

![Sunbeams, bubbles, algae, rocky reef edges, shelf ends, sand and dark trench tiles.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Reef shelf | 0–1 | 6–7 | (8, 8) |
| Right lip | 2–3 | 6–7 | (10, 8) |
| Left lip | 4–5 | 6–7 | (22, 8) |
| Reef face | 10–11 | 4–5 | (2, 10) |
| Seabed | 0–1 | 8–9 | (12, 18) |
| Trench | 6–7 | 10–11 | (8, 22) |
| Sunbeams | 8–15 | 0–1 | (0, 2) |
| Bubbles | 2–3 | 2–3 | (2, 4) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 room with 16 × 12 blocks. Each block is 2 × 2 tiles. Read the first digit as the **block row** and the second as the **block column** on the sheet. For example, `12` uses tile columns 4–5 and rows 2–3. Start at (0, 0) on the map and advance two tiles per code.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/184-ocean-lava-metropolis.md)
