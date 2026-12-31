# Greek Fountain

![Water pours from a marble fountain between olive trees. A blue dome and a flower-covered house overlook the sea.](scene.png)

**[Download greek-fountain.png](greek-fountain.png)** · 128 × 128 pixels · 16 columns × 16 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Bring water to the courtyard

1. Open a copy of your [Greek Terraces](../greek-terraces/README.md) map or start a new project. Both Greek village sheets use **Design review** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `greek-fountain.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 16** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Set **Blue dome** at (0, 4) and **Terrace house** at (24, 4) above the steps in the [terrain layout](../greek-terraces/scene.txt). Stand a **Cypress** on each side of the sea view.
4. Use columns 0–5 and rows 8–13 for **Marble fountain**. Stamp it at (14, 14). Frame it with the two **Olive tree** groups and an **Amphora** on each side.
5. Set the **Stone bench** on row 20, to the right of the lower steps. Add **Doves** and **Flowerpots** along the mosaic. After reopening, try the [second fountain position](../greek-terraces/README.md).
6. Save and reopen the project. To use your groups again, [save a copy to the library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![Blue dome with bell tower, whitewashed house, fountain, olive tree, amphora, cypress, flowers, bench, doves and dinghy.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives positions on the [terrain map](../greek-terraces/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Blue dome | 0–7 | 0–7 | (0, 4) |
| Terrace house | 8–15 | 0–7 | (24, 4) |
| Marble fountain | 0–5 | 8–13 | (14, 14) |
| Olive tree | 6–11 | 8–13 | (2, 14), (24, 14) |
| Amphora | 12–13 | 8–11 | (8, 16), (22, 16) |
| Cypress | 14–15 | 8–11 | (10, 8), (20, 8) |
| Flowerpots | 0–3 | 14–15 | (2, 20), (26, 20) |
| Stone bench | 4–9 | 14–15 | (18, 20) |
| Doves | 10–13 | 14–15 | (6, 20) |
| Fishing dinghy | 12–15 | 12–13 | (18, 6) |
| Basket | 14–15 | 14–15 | Spare |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/185-villages.md)
