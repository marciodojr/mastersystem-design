# Station Cargo

![A shuttle flies toward a ringed planet above the bay. A small robot stands between stacks of freight below the radar screen and pipes.](scene.png)

**[Download station-cargo.png](station-cargo.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Bring the shuttle into view

1. Open a copy of your [Station Airlock](../station-airlock/README.md) map or start a new project. Both Space station sheets use **Classic** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `station-cargo.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Place **Ringed planet** in the upper left at **(2, 0)** and **Orbital shuttle** opposite it at **(22, 2)**. Both groups include a black sky. Leave the center clear for the numbered door.
4. Mount **Radar console** at **(2, 8)** and **Valve pipes** at **(24, 8)**. Each rectangle includes matching wall panels. Line up the lower edge with the deck.
5. Park **Service robot** at **(10, 16)** and stack the two case designs on the outer deck plates. Put the **Caution strip** below the two arrows at **(13, 20)**.
6. Save and reopen the project. To use your groups again, [save a copy to the library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![A ringed planet and shuttle, two freight cases, a radar console, pipes with a red valve, a robot, oxygen tank and a warning stripe.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives the positions on the [terrain map](../station-airlock/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Ringed planet | 0–7 | 0–5 | (2, 0) |
| Orbital shuttle | 8–15 | 0–3 | (22, 2) |
| Radar console | 0–5 | 6–11 | (2, 8) |
| Valve pipes | 6–9 | 6–11 | (24, 8) |
| Service robot | 10–13 | 6–9 | (10, 16) |
| Oxygen tank | 14–15 | 6–9 | (22, 16) |
| Freight case | 8–11 | 4–5 | (2, 18), (26, 16) |
| Hazard case | 12–15 | 4–5 | (2, 16), (26, 18) |
| Caution strip | 10–15 | 10–11 | (13, 20) |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/183-contrasting-themes.md)
