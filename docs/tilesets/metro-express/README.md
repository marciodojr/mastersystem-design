# Metro Express

![A red-striped train passes beneath the moon. Taxis, cars and a van pass streetlights at the intersection below.](scene.png)

**[Download metro-express.png](metro-express.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Send a train through the junction

1. Open a copy of your [Metro Junction](../metro-junction/README.md) map or start a new project. Both Metropolis sheets use **Design review** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `metro-express.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Build the skyline from **Beacon tower** and **Neon tower**. Leave columns 8–23 open beneath the moon.
4. Use **Express train** at (12, 6) with **Carriage** at (8, 6). Line up the wheels with the top of the rail. To shorten the train, restore the skyline blocks under the carriage from the [layout](../metro-junction/scene.txt).
5. Stand the lights on the sidewalk. Send blue cars and a van to the left on row 16 and taxis and a coupe to the right on row 20. Keep the striped crossings clear.
6. Save and reopen the project. To use your groups again, [save a copy to the library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![An express train, extra carriage, two towers, streetlight, traffic signal, taxi, cars, van and a clock.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives positions on the [terrain map](../metro-junction/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Express train | 0–11 | 0–3 | (12, 6) |
| Carriage | 12–15 | 0–3 | (8, 6) |
| Beacon tower | 0–3 | 4–11 | (0, 2), (24, 2) |
| Neon tower | 4–7 | 4–11 | (4, 2), (28, 2) |
| Streetlight | 8–9 | 4–7 | (4, 12), (26, 12) |
| Traffic light | 10–11 | 4–7 | (8, 12), (22, 12) |
| Yellow taxi | 12–15 | 4–5 | (2, 20), (18, 20) |
| Red coupe | 12–15 | 6–7 | (27, 20) |
| Blue sedan | 8–11 | 8–9 | (5, 16), (13, 16), (23, 16) |
| Delivery van | 8–11 | 10–11 | (0, 16) |
| Station clock | 12–15 | 8–11 | Spare |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/184-ocean-lava-metropolis.md)
