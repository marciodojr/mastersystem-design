# Desert Oasis

![Two pyramids look down on a palm-lined oasis with a striped tent and well. Red and blue scorpions stand on opposite banks near a pack camel.](scene.png)

**[Download desert-oasis.png](desert-oasis.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. Use the enlarged preview below to pick out the pieces.

## Set up camp by the water

1. Open a copy of your [Desert Canyon](../desert-canyon/README.md) project or start a new one. Both sheets use **Village daylight** in game **slot 0**. If needed, copy the palette from **Palettes → Library → Browse** and use **Assign here** in **Palettes → Editor**. A new assignment can recolor existing rooms.
2. In **Tiles → Import**, open `desert-oasis.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Select columns **0–3**, rows **0–5** for **Date palm**. Stamp it at **(4, 8)** and **(24, 8)**. Leave the pool clear. Both palms include a rectangle of sand.
4. Set **Striped tent** at **(8, 6)** and **Woven rug** at **(9, 10)**, just outside the entrance. Place **Covered well** to the right and **Pack camel** on the far bank.
5. Place **Great pyramid** at **(2, 0)** and **Small pyramid** at **(25, 0)**. Both include the golden ground above the cliffs. For a wider plateau, repeat block `47` from [Desert Canyon](../desert-canyon/README.md).
6. Put **Red scorpion** on the left bank at **(4, 18)** and **Blue scorpion** on the right at **(24, 14)**. The pincers face opposite directions. Keep both rectangles on orange sand. Save and reopen the map.

## Pick a group

![Two palms, a tent, covered well, flowering cactus, rug, camel, pots, pennant, two pyramid sizes and two scorpions with raised tails.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select a rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group in **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives the top-left positions on the [terrain map](../desert-canyon/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Date palm | 0–3 | 0–5 | (4, 8), (24, 8) |
| Young palm | 9–11 | 4–7 | (20, 6) |
| Striped tent | 4–9 | 0–3 | (8, 6) |
| Covered well | 10–13 | 0–3 | (16, 7) |
| Flowering cactus | 14–15 | 0–3 | (4, 14), (28, 11) |
| Woven rug | 0–3 | 6–7 | (9, 10) |
| Pack camel | 4–8 | 4–7 | (24, 16) |
| Water jar | 12–13 | 4–5 | (14, 8) |
| Clay pot | 12–13 | 6–7 | (13, 10) |
| Pennant | 14–15 | 4–7 | (2, 9) |
| Great pyramid | 0–6 | 8–11 | (2, 0) |
| Small pyramid | 7–11 | 8–11 | (25, 0) |
| Red scorpion | 12–15 | 8–9 | (4, 18) |
| Blue scorpion | 12–15 | 10–11 | (24, 14) |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay results](../../milestones/182-outdoor-themes.md)
