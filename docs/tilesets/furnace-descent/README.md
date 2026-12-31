# Furnace Descent

![Two molten channels flank a staircase marked with orange chevrons. The steps end at a brick wall.](scene.png)

**[Download furnace-descent.png](furnace-descent.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Descend between the ash pits

1. Start a new project. Use **Village daylight** in game **slot 0** for both sheets in the **Hell** theme. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `furnace-descent.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Start **Jagged stairs** at (12, 2). Alternate with **Broken stairs** every two rows down to row 10. Use the [layout](scene.txt) for the rims and molten channels on either side.
4. Build the threshold on row 12. Set **Ember marker** at columns 14 and 16. Continue the **Furnace wall** across row 14 between the two outer piers.
5. Save and reopen the project. Add the objects from [Furnace Gates](../furnace-gates/README.md) without changing palettes.

## Move the markers and the gates

1. In the reopened scene, restore the exposed strip at column 10 with **Furnace wall** on row 14, **Embers** on row 20 and **Cracked stone** on row 22.
2. Replace the left marker with **Threshold** at (14, 12). Add **Ember marker** at (18, 12). The pair now points to the new lock position.
3. Stamp **Iron gates** at (12, 14). Save and reopen the copy to check both markers line up with the doors.

## Pick a group

![Cracked basalt, ash, two flights of jagged steps, molten channels, scorched brick, grilles and embers.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Jagged stairs | 0–7 | 2–3 | (12, 2) |
| Broken stairs | 8–15 | 2–3 | (12, 4) |
| Ash pit | 12–13 | 0–1 | (2, 4) |
| Cracked stone | 2–3 | 0–1 | (2, 0) |
| Molten channel | 4–7 | 4–5 | (6, 4) |
| Furnace wall | 0–1 | 6–11 | (10, 14) |
| Wall pier | 2–3 | 6–11 | (8, 14) |
| Grated flue | 6–7 | 6–11 | (4, 14) |
| Embers | 10–11 | 10–11 | (10, 20) |
| Threshold | 8–9 | 8–9 | (12, 12) |
| Ember marker | 14–15 | 8–9 | (14, 12) |
| West rim | 8–9 | 4–5 | (10, 6) |
| East rim | 10–11 | 4–5 | (20, 6) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 room with 16 × 12 blocks. Each block is 2 × 2 tiles. Read the first digit as the **block row** and the second as the **block column** on the sheet. For example, `12` uses tile columns 4–5 and rows 2–3. Start at (0, 0) on the map and advance two tiles per code.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/186-three-gates.md)
