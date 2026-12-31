# Mine Carts

![A gold cart stands under a braced arch while two bats fly above the rails. Hanging lamps light the empty cart and crystal clusters.](scene.png)

**[Download mine-carts.png](mine-carts.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Roll the cart under the arch

1. Open a copy of your [Mine Rails](../mine-rails/README.md) map or start a new project. Both Underground sheets use **Village daylight** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `mine-carts.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Set **Timber lintel** at **(12, 6)**. Place **Left pit prop** at **(12, 10)** and **Right pit prop** at **(18, 10)**. Their bases sit on the silver rail.
4. Put **Gold cart** between the props at **(14, 10)**. Place **Empty cart** at **(3, 10)**. Swap the two by stamping over each cart with the other group.
5. Hang lamps at **(5, 6)** and **(23, 6)**. The crystals, bats and mining tools have dark backgrounds. Keep these rectangles inside the tunnel. The pickaxe, chain, crate, barrel and loose nuggets are extras for other layouts.
6. Save and reopen the project. To use your groups again, [save a copy to the library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![Timber lintel and supports, gold and empty carts, crystals, lamp, chain, arrow board, pickaxe, dynamite, bat, gold and barrel.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives the positions on the [terrain map](../mine-rails/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Timber lintel | 0–7 | 0–3 | (12, 6) |
| Left pit prop | 0–1 | 4–7 | (12, 10) |
| Right pit prop | 6–7 | 4–7 | (18, 10) |
| Gold cart | 2–5 | 4–7 | (14, 10) |
| Empty cart | 8–11 | 0–3 | (3, 10) |
| Crystal cluster | 12–15 | 0–3 | (8, 10), (26, 10) |
| Pit lamp | 8–9 | 4–7 | (5, 6), (23, 6) |
| Iron chain | 10–11 | 4–7 | Spare |
| Arrow board | 12–15 | 4–7 | (21, 10) |
| Pickaxe | 0–3 | 8–11 | Spare |
| Dynamite crate | 4–7 | 8–11 | Spare |
| Cave bat | 8–11 | 8–9 | (8, 7), (26, 7) |
| Gold nuggets | 8–11 | 10–11 | Spare |
| Supply barrel | 12–15 | 8–11 | Spare |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/183-contrasting-themes.md)
