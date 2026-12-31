# Viking Longship

![A red and white sail rises over the fjord. A timber hall and net shed stand on the bank above the dock.](scene.png)

**[Download viking-longship.png](viking-longship.png)** · 128 × 128 pixels · 16 columns × 16 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Moor the ship at the landing

1. Open a copy of your [Viking Fjord](../viking-fjord/README.md) map or start a new project. Both Viking village sheets use **Design review** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `viking-longship.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 16** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Set **Longhouse** at (2, 4) and **Net shed** immediately to its right at (12, 4). The groups include the bottom of the mountain range. Match their tops to the [terrain layout](../viking-fjord/scene.txt).
4. Use columns 0–13 and rows 6–15 for **Longship**. Set the top left at (18, 12). The hull and oars sit beside the end of the pier.
5. Put the two **Round shield** groups beside the path and **Oars** at (12, 18) on the planks. After reopening, try the [second mooring](../viking-fjord/README.md).
6. Save and reopen the project. To use your groups again, [save a copy to the library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![A longhouse with crossed beams, net shed, striped sail, dragon prow, shields, torch, oars and sea bird.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives positions on the [terrain map](../viking-fjord/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Longhouse | 0–9 | 0–5 | (2, 4) |
| Net shed | 10–15 | 0–5 | (12, 4) |
| Longship | 0–13 | 6–15 | (18, 12) |
| Round shield | 14–15 | 6–7 | (2, 11), (12, 11) |
| Torch post | 14–15 | 8–11 | (0, 10), (14, 10) |
| Oars | 14–15 | 12–13 | (12, 18) |
| Sea bird | 14–15 | 14–15 | (2, 18) |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/185-villages.md)
