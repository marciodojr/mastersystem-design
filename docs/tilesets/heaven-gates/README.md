# Heaven Gates

![White wings spread from the golden gates. A pair of harps and pillars stand above the sky bridge.](scene.png)

**[Download heaven-gates.png](heaven-gates.png)** · 128 × 128 pixels · 16 columns × 16 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Frame the upper landing

1. Open a copy of your [Heaven Ascent](../heaven-ascent/README.md) map or start a new project. Use **Design review** in game **slot 0** for both sheets in the **Heaven** theme. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `heaven-gates.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 16** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Select columns 0–11 and rows 0–7 for **Winged gates**. The tips of both wings fit inside the rectangle. Stamp it at (10, 0) with the round seal on the gold stripe.
4. Raise **Fluted pillar** at (2, 0) and (26, 0). Set the two **Golden harp** groups on row 10. Keep the landing and central flight clear.
5. Place **Feather** and **Star cluster** on row 18 below the bridge. To shift the upper stairway and doorway together, follow the [second approach](../heaven-ascent/README.md#turn-right-at-the-sky-bridge).
6. Save and reopen the project. To use your groups again, [save a copy to the library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![A gold arch framed by feathered wings, fluted pillar, harp, sun, feather, bell, dove, stars and trumpet.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives positions on the [terrain map](../heaven-ascent/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Winged gates | 0–11 | 0–7 | (10, 0) |
| Fluted pillar | 12–15 | 0–7 | (2, 0), (26, 0) |
| Golden harp | 0–3 | 8–11 | (4, 10), (24, 10) |
| Sun medallion | 4–7 | 8–11 | Spare |
| Feather | 8–11 | 8–11 | (4, 18), (24, 18) |
| Angel bell | 12–15 | 8–11 | Spare |
| White dove | 0–5 | 12–15 | Spare |
| Star cluster | 6–9 | 12–15 | (8, 18), (20, 18) |
| Trumpet | 10–15 | 12–15 | Spare |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/186-three-gates.md)
