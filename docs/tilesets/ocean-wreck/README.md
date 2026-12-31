# Ocean Wreck

![A wooden ship lies beneath two coral shelves. Fish swim above its broken mast and kelp grows along the hull.](scene.png)

**[Download ocean-wreck.png](ocean-wreck.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Hide a wreck under the reef

1. Open a copy of your [Ocean Reef](../ocean-reef/README.md) map or start a new project. Both Deep ocean sheets use **Design review** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `ocean-wreck.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Use columns **0–11** and rows **0–7** for **Shipwreck**. Place it at (10, 10). The mast fits below the shelf and the hull touches the sand.
4. Plant **Giant kelp** on either side of the ship. Set the coral fans above the reef on row 4. The blue water is part of each group, so leave the rock edges clear.
5. Set **Reef fish** above the mast and use **Sea star** on the green seabed. The **Anchor** is a spare. To try it, replace the right-hand coral fan at (26, 4).
6. Save and reopen the project. To use your groups again, [save a copy to the library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![A shipwreck with a broken mast, tall kelp, two coral fans, an anchor, fish, bubbles and a sea star.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives positions on the [terrain map](../ocean-reef/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Shipwreck | 0–11 | 0–7 | (10, 10) |
| Giant kelp | 12–15 | 0–7 | (4, 10), (24, 10) |
| Coral fan | 0–3 | 8–11 | (1, 4), (26, 4) |
| Gold coral | 4–7 | 8–11 | (21, 4) |
| Anchor | 8–11 | 8–11 | Spare |
| Reef fish | 12–15 | 8–9 | (12, 4), (16, 6), (8, 5) |
| Bubble trail | 12–13 | 10–11 | (6, 6), (17, 4) |
| Sea star | 14–15 | 10–11 | (14, 20), (18, 21) |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/184-ocean-lava-metropolis.md)
