# Seaside Pier

![A gull perches on a rock beside a wooden pier. Another flies between the sailboat and pier. A fishing net, crabs, a parasol and boulders line the beach.](scene.png)

**[Download seaside-pier.png](seaside-pier.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. Use the enlarged preview below to pick out the pieces.

## Build a fishing pier

1. Open a copy of your [Seaside Shore](../seaside-shore/README.md) project or start a new one. Both sheets use **Design review** in game **slot 0**. If needed, copy the palette from **Palettes → Library → Browse** and use **Assign here** in **Palettes → Editor**. A new assignment can recolor existing rooms.
2. In **Tiles → Import**, open `seaside-pier.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Select columns **0–3**, rows **0–3** for **Jetty entrance**. Stamp it at **(14, 8)** on the shore. The upper half sits on sand. The lower half crosses two straight surf blocks.
4. Stamp **Pier span** below it at **(14, 12)**, then repeat two rows down at **(14, 14)** and **(14, 16)**. Center **Landing** at **(12, 18)**. To shorten the pier, omit the last span and move the landing up two rows.
5. Set the boats, **Sea stacks** and **Reef rocks** on open water. Place **Beach rocks** on sand near the crabs. Each rectangle includes its background.
6. Choose **Perched seagull** for the bird on its own rock at **(28, 18)**. Place **Flying seagull** over the water at **(9, 12)**. Use the little **Gull** for birds in the distance. Save and reopen the map to check the placements.

## Pick a group

![Pier sections, two boats, buoy, distant gull, crab, fish, wake, fishing net, parasol, perched and flying seagulls, sea stacks, beach rocks and reef rocks.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select a rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group in **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives the top-left positions on the [terrain map](../seaside-shore/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Jetty entrance | 0–3 | 0–3 | (14, 8) |
| Pier span | 0–3 | 4–5 | (14, 12), (14, 14), (14, 16) |
| Landing | 0–7 | 6–7 | (12, 18) |
| Coral sailboat | 4–7 | 0–5 | (4, 14) |
| Rowboat | 8–13 | 0–2 | (20, 16) |
| Channel buoy | 14–15 | 0–2 | (29, 12) |
| Gull | 8–9 | 3 | (17, 21), (21, 14) |
| Sand crab | 10–11 | 3 | (8, 7), (24, 8) |
| Fish | 12–13 | 3 | (13, 22) |
| Wake | 14–15 | 3 | (22, 19) |
| Fishing net | 8–11 | 4–7 | (2, 6) |
| Parasol | 12–15 | 4–7 | (18, 5) |
| Perched seagull | 0–3 | 8–11 | (28, 18) |
| Sea stacks | 4–7 | 8–11 | (0, 17) |
| Flying seagull | 8–11 | 8–11 | (9, 12) |
| Beach rocks | 12–15 | 8–9 | (24, 6) |
| Reef rocks | 12–15 | 10–11 | (25, 13) |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay results](../../milestones/182-outdoor-themes.md)
