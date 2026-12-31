# Greek Terraces

![A sailboat passes a terraced hillside. Two stairways meet a pale courtyard overlooking the water.](scene.png)

**[Download greek-terraces.png](greek-terraces.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Join two stairways

1. Start a new project. Both Greek village sheets use **Design review** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `greek-terraces.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Make **Marble steps** from columns 8–15 and rows 6–7. Place the group at (12, 12) and (12, 22). Fill the upper ledge with **Terrace wall** and use **Balustrade** on the lower edge.
4. Follow the [layout](scene.txt) to fill the courtyard with **Courtyard paving**. Place **Blue mosaic** on row 20, leaving the center clear for the steps.
5. Save and reopen the project. Add the objects from [Greek Fountain](../greek-fountain/README.md) without changing palettes.
6. To open up the center of the courtyard, restore **Courtyard paving** at columns 16 and 18 on rows 14, 16 and 18. Stamp **Marble fountain** at (10, 14), four tiles left of the original.

## Pick a group

![Sky, islands, sailboat, sea, paving, mosaic, terrace walls, steps and railings.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Courtyard paving | 0–1 | 4–5 | (10, 16) |
| Marble steps | 8–15 | 6–7 | (12, 12), (12, 22) |
| Terrace wall | 0–1 | 6–7 | (6, 12) |
| Blue mosaic | 4–5 | 4–5 | (4, 20) |
| Balustrade | 0–1 | 8–9 | (6, 22) |
| Sailboat | 8–11 | 2–3 | (12, 4) |
| Sea | 0–1 | 2–3 | (10, 4) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 room with 16 × 12 blocks. Each block is 2 × 2 tiles. Read the first digit as the **block row** and the second as the **block column** on the sheet. For example, `12` uses tile columns 4–5 and rows 2–3. Start at (0, 0) on the map and advance two tiles per code.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/185-villages.md)
