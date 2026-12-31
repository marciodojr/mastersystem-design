# Medieval Square

![A cobbled square faces a double gate. A bridge crosses the channel on the right.](scene.png)

**[Download medieval-square.png](medieval-square.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Connect the square to the mill

1. Start a new project. Both Medieval village sheets use **Village daylight** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `medieval-square.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Place **Town gate** at (12, 0). Start the cobbled lane below it, in columns 14–17. Use the four corners in the [layout](scene.txt) to widen the lane into the square on row 12.
4. Stamp **Millrace** at column 24 every two rows from 0 to 18. Use **Footbridge** at (24, 20), then one more **Millrace** at (24, 22). The water and both stone banks fit in a single group.
5. Save and reopen the project. Add the objects from [Medieval Mill](../medieval-mill/README.md) without changing palettes.
6. To move the wheel upstream, restore **Millrace** at (24, 12) and stamp **Waterwheel** at (24, 6). This keeps the wheel against the side of the mill.

## Pick a group

![Cobbles, grass, a double gate, walls with ivy, millrace banks, a short footbridge and fences.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Millrace | 8–13 | 4–5 | (24, 6) |
| Footbridge | 8–13 | 6–7 | (24, 20) |
| Town gate | 0–7 | 4–7 | (12, 0) |
| Stone wall | 0–1 | 2–3 | (0, 0) |
| Cobbles | 8–9 | 0–1 | (12, 16) |
| Fence | 8–9 | 8–9 | (6, 22) |
| Square corner | 0–1 | 10–11 | (2, 12) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 room with 16 × 12 blocks. Each block is 2 × 2 tiles. Read the first digit as the **block row** and the second as the **block column** on the sheet. For example, `12` uses tile columns 4–5 and rows 2–3. Start at (0, 0) on the map and advance two tiles per code.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/185-villages.md)
