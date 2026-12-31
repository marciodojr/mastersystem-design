# Lantern Garden

![Lanterns light a round gate between two pavilions. Koi swim near a red bridge under a flowering plum.](scene.png)

**[Download lantern-garden.png](lantern-garden.png)** · 128 × 128 pixels · 16 columns × 16 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Light the garden

1. Open a copy of your [Lantern Canal](../lantern-canal/README.md) map or start a new project. Use **Design review** in game **slot 0** for both sheets in the **Oriental village** theme. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `lantern-garden.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 16** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Place **Tiled pavilion** at (0, 0) and (24, 0). Make **Moon gate** from columns 0–7 and rows 0–7. Stamp it at (12, 0) to center the opening on the path.
4. Put **Garden lantern** on either side of both approaches to the bridge. Place **Floating lantern** on row 14 and **Koi** on row 16. Both water groups include the canal surface.
5. Plant **Flowering plum** beside the near bank at (0, 18). Set the tea table opposite it. Try the [left entrance](../lantern-canal/README.md#turn-the-path-toward-the-left-pavilion) in a copy.
6. Save and reopen the project. To use your groups again, [save a copy to the library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![A round moon gate, tiled pavilion, flowering plum, lanterns, bamboo, tea table, koi, bonsai and stones.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives positions on the [terrain map](../lantern-canal/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Moon gate | 0–7 | 0–7 | (12, 0) |
| Tiled pavilion | 8–15 | 0–7 | (0, 0), (24, 0) |
| Flowering plum | 0–5 | 8–13 | (0, 18) |
| Garden lantern | 6–7 | 8–11 | (8, 8), (22, 8), (8, 20), (22, 20) |
| Bamboo | 8–11 | 8–11 | (0, 8), (28, 8) |
| Tea table | 12–15 | 8–11 | (26, 20) |
| Koi | 8–11 | 12–13 | (6, 16), (22, 16) |
| Floating lantern | 12–13 | 12–13 | (6, 14), (26, 14) |
| Stone lamp | 14–15 | 12–15 | Spare |
| Bonsai | 8–11 | 14–15 | Spare |
| Peony | 12–13 | 14–15 | Spare |
| Rock garden | 0–5 | 14–15 | (24, 18) |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/186-three-gates.md)
