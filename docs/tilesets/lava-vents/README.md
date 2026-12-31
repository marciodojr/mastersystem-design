# Lava Vents

![Orange fire erupts between chains and a lava fall. Stalactites hang over both ends of the bridge.](scene.png)

**[Download lava-vents.png](lava-vents.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Mark the hot ends of the bridge

1. Open a copy of your [Lava Crossing](../lava-crossing/README.md) map or start a new project. Both Lava caves sheets use **Village daylight** in game **slot 0**. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `lava-vents.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Hang **Stalactites** at (4, 4) and (24, 4). Put **Sparks** beneath the points. Keep these groups in the dark space between the arch and the walls.
4. Drop **Iron chain** from each side of the arch. Set **Vent** at (10, 8) and (18, 8). The flames leave the center clear for the fall.
5. Place the **Lava bubble** groups inside the current. To try the larger **Steam vent**, replace the left chain and vent together with one stamp at (8, 8).
6. Save and reopen the project. To use your groups again, [save a copy to the library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![Stalactites, iron links and hook, two sizes of fire vent, a steam vent, hanging brazier, sparks and a lava bubble.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives positions on the [terrain map](../lava-crossing/scene.txt) as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Stalactites | 0–3 | 0–5 | (4, 4), (24, 4) |
| Iron chain | 4–5 | 0–5 | (8, 8), (22, 8) |
| Fire vent | 6–11 | 0–5 | Spare |
| Chain hook | 12–15 | 0–5 | Spare |
| Steam vent | 0–5 | 6–11 | Spare |
| Vent | 6–9 | 6–11 | (10, 8), (18, 8) |
| Hanging brazier | 10–13 | 6–11 | Spare |
| Sparks | 14–15 | 6–7 | (5, 11), (25, 11) |
| Chain link | 14–15 | 8–9 | Spare |
| Lava bubble | 14–15 | 10–11 | (13, 18), (8, 20) |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/184-ocean-lava-metropolis.md)
