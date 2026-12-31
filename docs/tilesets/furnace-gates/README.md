# Furnace Gates

![Two braziers burn above a spiked fence. A horned skull crowns the iron gates at the foot of the stairs.](scene.png)

**[Download furnace-gates.png](furnace-gates.png)** · 128 × 128 pixels · 16 columns × 16 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Lock the furnace

1. Open a copy of your [Furnace Descent](../furnace-descent/README.md) map or start a new project. Use **Village daylight** in game **slot 0** for both sheets in the **Hell** theme. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `furnace-gates.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 16** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Select columns 0–11 and rows 0–9 for **Iron gates**. Stamp at (10, 14), directly below the two glowing markers. The horns, chains and lock are all part of the group.
4. Set **Brazier** at (2, 2) and (26, 2). Stamp **Spiked fence** on row 10 at columns 0 and 26, leaving the stairs open.
5. Add **Wall flames** on row 18 under the two flues. To change where the descent ends, [move the markers and the gates](../furnace-descent/README.md#move-the-markers-and-the-gates) in a copy.
6. Save and reopen the project. To use your groups again, [save a copy to the library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![Horned iron gates with a skull and padlock, brazier, chains, torch, spiked fence, flames, gargoyle and shackles.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives positions on the [terrain map](../furnace-descent/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Iron gates | 0–11 | 0–9 | (10, 14) |
| Brazier | 12–15 | 0–5 | (2, 2), (26, 2) |
| Hanging chain | 12–13 | 6–9 | Spare |
| Ember torch | 14–15 | 6–9 | Spare |
| Spiked fence | 0–5 | 10–13 | (0, 10), (26, 10) |
| Wall flames | 6–9 | 10–13 | (2, 18), (26, 18) |
| Gargoyle | 10–15 | 10–13 | Spare |
| Red hot links | 0–5 | 14–15 | Spare |
| Shackles | 6–9 | 14–15 | Spare |
| Iron spikes | 10–15 | 14–15 | Spare |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/186-three-gates.md)
