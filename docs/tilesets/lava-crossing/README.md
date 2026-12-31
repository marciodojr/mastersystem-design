# Lava Crossing

![Lava falls from an arch into a river that bends below a stone crossing.](scene.png)

**[Download lava-crossing.png](lava-crossing.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Turn a river under the bridge

1. Start a new project. Both Lava caves sheets use **Village daylight** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `lava-crossing.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Set **Left arch** at (8, 2), **Right arch** at (18, 2) and **Keystone** at (14, 0). Repeat **Lava fall** down column 14 every two rows from 2 to 10. End with **Splash** at (14, 12).
4. Build the bridge on row 14 using the [layout](scene.txt). Place **Crossing** at columns 12, 14, 16 and 18, between the supports. The lava below turns left at (4, 18).
5. Save and reopen the project. Add the objects from [Lava Vents](../lava-vents/README.md) without changing palettes.
6. To widen the bend after reopening, place **Left turn** at (2, 18) and **Upper bank** at (4, 18). On rows 20 and 22, set **Left bank** at column 2 and **Molten current** at column 4.

## Pick a group

![A split stone arch, keystone, cracked basalt, ledges, lava falls and glowing river bends.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Left bank | 4–5 | 10–11 | (4, 20) |
| Molten current | 0–1 | 10–11 | (12, 16) |
| Right bank | 6–7 | 10–11 | (16, 22) |
| Left turn | 8–9 | 10–11 | (4, 18) |
| Upper bank | 8–9 | 8–9 | (6, 18) |
| Basalt ledge | 0–1 | 8–9 | (4, 14) |
| Left arch | 0–5 | 2–7 | (8, 2) |
| Right arch | 6–11 | 2–7 | (18, 2) |
| Keystone | 12–15 | 2–3 | (14, 0) |
| Lava fall | 12–15 | 6–7 | (14, 2) |
| Splash | 12–15 | 8–9 | (14, 12) |
| Crossing | 6–7 | 8–9 | (12, 14) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 room with 16 × 12 blocks. Each block is 2 × 2 tiles. Read the first digit as the **block row** and the second as the **block column** on the sheet. For example, `12` uses tile columns 4–5 and rows 2–3. Start at (0, 0) on the map and advance two tiles per code.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/184-ocean-lava-metropolis.md)
