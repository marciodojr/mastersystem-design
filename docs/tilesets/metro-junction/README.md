# Metro Junction

![A railway crosses a four-way junction above striped crossings. Lights dot the skyline beneath a full moon.](scene.png)

**[Download metro-junction.png](metro-junction.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Span a city intersection

1. Start a new project. Both Metropolis sheets use **Design review** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `metro-junction.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Place **Full moon** at (14, 0) and start the skyline with **Distant blocks** at (0, 6). Use the [layout](scene.txt) for the rest of the horizon.
4. Run **Elevated track** along row 10 with **Signal span** above each pier. Finish the right end with the striped platform. Put **Pier** at (10, 12) and (20, 12).
5. Save and reopen the project. Add the objects from [Metro Express](../metro-express/README.md) without changing palettes.
6. Connect **Zebra crossing** to **Side crossing** at each corner. After reopening the map, replace the platform at columns 26, 28 and 30 on row 10 with **Elevated track**. The truss now reaches the right edge.

## Pick a group

![A full moon, rooftops, steel spans, a station platform, support pier, sidewalk corners, lane markings and crossings.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Elevated track | 0–1 | 6–7 | (14, 10) |
| Signal span | 2–3 | 6–7 | (10, 10) |
| Platform | 4–5 | 6–7 | (26, 10) |
| Pier | 0–1 | 8–11 | (10, 12), (20, 12) |
| Sidewalk | 2–3 | 8–9 | (6, 14) |
| Zebra crossing | 6–7 | 10–11 | (12, 14) |
| Side crossing | 8–9 | 10–11 | (10, 16) |
| Center line | 2–3 | 10–11 | (6, 18) |
| Full moon | 8–13 | 0–5 | (14, 0) |
| Distant blocks | 0–7 | 2–5 | (0, 6) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 room with 16 × 12 blocks. Each block is 2 × 2 tiles. Read the first digit as the **block row** and the second as the **block column** on the sheet. For example, `12` uses tile columns 4–5 and rows 2–3. Start at (0, 0) on the map and advance two tiles per code.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/184-ocean-lava-metropolis.md)
