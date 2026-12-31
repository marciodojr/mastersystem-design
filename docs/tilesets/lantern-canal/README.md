# Lantern Canal

![A red bridge crosses a canal between two stone paths leading to a garden wall.](scene.png)

**[Download lantern-canal.png](lantern-canal.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Cross the canal

1. Start a new project. Use **Design review** in game **slot 0** for both sheets in the **Oriental village** theme. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `lantern-canal.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Follow the [layout](scene.txt). Stamp **North bank** on row 12 and **South bank** on row 18. Leave columns 12–19 clear on both banks.
4. Stamp **Arched bridge** at (12, 12) and **South span** at (12, 16). Align **Garden path** at column 14 on rows 8, 10, 20 and 22. The two red rails should meet at row 16.
5. Save and reopen the project. Add the objects from [Lantern Garden](../lantern-garden/README.md) without changing palettes.

## Turn the path toward the left pavilion

1. In the reopened garden, restore **Garden wall** at (16, 0) and (18, 0).
2. Stamp **Paver** at columns 10, 12, 14 and 16 on row 8. This links the new entrance to the original bridge approach.
3. Switch to **Moon gate** and stamp it at (8, 0). Save and reopen the copy. The path now turns left after the bridge.

## Pick a group

![A tiled wall, garden paving, bamboo fences, lotus pads, canal banks and two halves of a red bridge.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Arched bridge | 0–7 | 8–11 | (12, 12) |
| South span | 8–15 | 8–11 | (12, 16) |
| Garden wall | 0–1 | 0–7 | (10, 0) |
| Garden path | 4–7 | 2–3 | (14, 8) |
| Paver | 2–3 | 2–3 | Spare |
| North bank | 8–11 | 4–5 | (0, 12) |
| South bank | 12–15 | 4–5 | (0, 18) |
| Lotus | 10–11 | 6–7 | (6, 16) |
| Fence | 2–7 | 6–7 | (8, 22) |
| Lawn | 8–9 | 0–1 | (12, 8) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 room with 16 × 12 blocks. Each block is 2 × 2 tiles. Read the first digit as the **block row** and the second as the **block column** on the sheet. For example, `12` uses tile columns 4–5 and rows 2–3. Start at (0, 0) on the map and advance two tiles per code.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/186-three-gates.md)
