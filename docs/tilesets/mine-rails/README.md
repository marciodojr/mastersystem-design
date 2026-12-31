# Mine Rails

![Rails span an underground pool on a timber trestle between red rock walls flecked with gold and blue ore.](scene.png)

**[Download mine-rails.png](mine-rails.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Carry the railway over water

1. Start a new project. Both Underground sheets use **Village daylight** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `mine-rails.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Start **Rail bed** at **(0, 14)**. Its four columns cover two adjacent stretches of track. Repeat it along solid rock. Use **Bridge rail** across the open center of the tunnel.
4. Place **Left support** at **(12, 16)** and **Right support** at **(18, 16)**. Join them with the two braced corners `52` and `53` at row 18 and two **Crossbeam** stamps between them.
5. Follow the [layout](scene.txt) to complete the ceiling, ore seams and reflections. The silver running surface is on row 14, ready for cart wheels.
6. Save and reopen the project. Add the objects from [Mine Carts](../mine-carts/README.md) without changing palettes.

## Pick a group

![Rock walls, ceiling edges, mineral seams, rail sections, trestle posts and water reflections.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Rail bed | 0–3 | 6–7 | (0, 14) |
| Bridge rail | 14–15 | 6–7 | (14, 14) |
| Gold seam | 8–9 | 0–1 | (2, 16) |
| Left support | 0–1 | 10–11 | (12, 16) |
| Right support | 2–3 | 10–11 | (18, 16) |
| Crossbeam | 12–13 | 8–9 | (14, 18) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 room with 16 × 12 blocks. Each block is 2 × 2 tiles. Read the first digit as the **block row** and the second as the **block column** on the sheet. For example, `12` uses tile columns 4–5 and rows 2–3. Start at (0, 0) on the map and advance two tiles per code.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/183-contrasting-themes.md)
