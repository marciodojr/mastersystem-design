# Medieval Mill

![A red-roofed house faces a timber mill and waterwheel. Striped awnings shade the market below.](scene.png)

**[Download medieval-mill.png](medieval-mill.png)** · 128 × 128 pixels · 16 columns × 16 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Set up market day

1. Open a copy of your [Medieval Square](../medieval-square/README.md) map or start a new project. Both Medieval village sheets use **Village daylight** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `medieval-mill.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 16** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Use the [terrain layout](../medieval-square/scene.txt). Stamp **Timber house** at (2, 4) and **Mill house** at (16, 4). Leave the lane beneath the gate clear.
4. Make a **Waterwheel** group from columns 8–13 and rows 0–5. Stamp it at (24, 8) between the mill and the outer wall. The group includes both banks of the channel.
5. Place the red **Produce stall** and blue **Bread stall** on row 16. Put the **Handcart** below the casks at (18, 18). After reopening, try the [upstream position](../medieval-square/README.md).
6. Save and reopen the project. To use your groups again, [save a copy to the library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![Two timber buildings, a wooden waterwheel, pennant, market stalls, sacks, cask, handcart, hay and crate.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives positions on the [terrain map](../medieval-square/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Timber house | 0–7 | 0–7 | (2, 4) |
| Mill house | 0–7 | 8–15 | (16, 4) |
| Waterwheel | 8–13 | 0–5 | (24, 8) |
| Pennant | 14–15 | 0–5 | (12, 5) |
| Produce stall | 8–13 | 6–9 | (2, 16) |
| Bread stall | 8–13 | 10–13 | (10, 16) |
| Flour sacks | 14–15 | 6–9 | (10, 8) |
| Cask | 14–15 | 10–11 | (20, 16), (22, 16) |
| Handcart | 8–11 | 14–15 | (18, 18) |
| Hay bales | 12–15 | 14–15 | Spare |
| Wooden crate | 14–15 | 12–13 | (18, 16) |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/185-villages.md)
