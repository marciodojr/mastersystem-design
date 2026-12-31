# Station Airlock

![A double door marked 07 opens onto a tiled docking bay under a star field. Bright arrows point to the door.](scene.png)

**[Download station-airlock.png](station-airlock.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Assemble docking bay 07

1. Start a new project. Both Space station sheets use **Classic** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `station-airlock.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Select columns **0–7** and rows **4–11** for **Airlock 07**. Stamp it at **(12, 6)**. The eight-tile-wide door fills the gap between the wall columns at **(10, 8)** and **(20, 8)**.
4. Run **Guide light** across row **14** below the threshold. Set two **Floor arrow** groups at **(14, 18)** and **(16, 18)** so they point back toward the door.
5. Use the [layout](scene.txt) for the strips of windows and steel grilles. Keep four block rows of star field above the windows on the left and right.
6. Save and reopen the project. Add the objects from [Station Cargo](../station-cargo/README.md) without changing palettes.

## Pick a group

![Stars, comets, deck plates, a large sliding airlock, lit wall panels, steel columns, grilles and guide lights.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Airlock 07 | 0–7 | 4–11 | (12, 6) |
| Deck plate | 0–1 | 2–3 | (4, 16) |
| Guide light | 6–7 | 2–3 | (12, 14) |
| Wall column | 10–11 | 4–9 | (10, 8) |
| Window | 12–13 | 6–7 | (6, 10) |
| Floor arrow | 10–11 | 2–3 | (14, 18) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 room with 16 × 12 blocks. Each block is 2 × 2 tiles. Read the first digit as the **block row** and the second as the **block column** on the sheet. For example, `12` uses tile columns 4–5 and rows 2–3. Start at (0, 0) on the map and advance two tiles per code.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/183-contrasting-themes.md)
