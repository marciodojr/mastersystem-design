# Viking Fjord

![Snowy peaks rise behind a green headland. A footpath leads to an L-shaped pier.](scene.png)

**[Download viking-fjord.png](viking-fjord.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Lead a path to the landing

1. Start a new project. Both Viking village sheets use **Design review** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `viking-fjord.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Repeat **Snow peaks** at (0, 2) and (16, 2). Start the **Turf path** at (6, 10) and repeat it one block lower, in front of the longhouse.
4. Run **Shoreline** along row 14 on either side of the dock entrance. Follow the [layout](scene.txt) for the posts and decking. Turn the pier east at row 18 and end it before column 18.
5. Save and reopen the project. Add the objects from [Viking Longship](../viking-longship/README.md) without changing palettes.
6. To move the ship toward the mountains, restore rows 18 and 20 from column 18. Alternate **Fjord water** and **Ripple** every two columns through 30, starting each row with **Fjord water**. Stamp **Longship** at (18, 8).

## Pick a group

![Pale sky, snow peaks, grass, a turf path, shoreline corners, fjord ripples and timber dock pieces.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Fjord water | 8–9 | 6–7 | (18, 10) |
| Ripple | 10–11 | 6–7 | (20, 10) |
| Snow peaks | 0–15 | 2–5 | (16, 2) |
| Turf path | 4–7 | 6–7 | (6, 10) |
| Shoreline | 0–1 | 8–9 | (0, 14) |
| East bank | 6–7 | 8–9 | (16, 10) |
| Dock entry | 0–1 | 10–11 | (6, 18) |
| Pier end | 14–15 | 10–11 | (16, 20) |
| Plank deck | 2–3 | 10–11 | (12, 18) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 room with 16 × 12 blocks. Each block is 2 × 2 tiles. Read the first digit as the **block row** and the second as the **block column** on the sheet. For example, `12` uses tile columns 4–5 and rows 2–3. Start at (0, 0) on the map and advance two tiles per code.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/185-villages.md)
