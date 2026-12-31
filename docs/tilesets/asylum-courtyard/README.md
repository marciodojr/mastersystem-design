# Asylum Courtyard

**[Download asylum-courtyard.png](asylum-courtyard.png)** · 128 × 128 pixels · 16 columns × 16 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

| Exterior | Interior |
|---|---|
| ![Blue courtyard paving leads to green doors below a cross in the brick façade.](scene.png) | ![Fluorescent lights and a green dado frame a doorway above a tiled floor.](interior.png) |

## Cross the courtyard

1. Start a new project. Use **Village daylight** in game **slot 0** for both sheets. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. On GitHub, open the linked PNG and choose **Download raw file**. In **Tiles → Import**, open `asylum-courtyard.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 16** tiles and matching colors in **Original** and **Indexed**, then choose **Apply**.
3. In **Map**, [create two 32 × 24 maps](../../user-manual.md#switch-or-create-rooms) named **Exterior** and **Interior**. Stamp **Doorway** at (12, 4) in both. It fills columns 12–19 and rows 4–11.
4. Fit two tall windows on either side of the entrance. Align the two green floor stripes with the sides of the doorway. Keep the center aisle clear for visitors.
5. **Save**, close and reopen the project. Add [Asylum Reception](../asylum-reception/README.md) to the same project.

## Pick a group

![Brickwork, barred window, green doors under a green cross, paving and corridor tiles.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map → Visual → Brush**, choose the group and stamp it on **Base**. Count from zero in 8 × 8 tiles. The last two columns give example positions as **(column, row)**.

| Group | Sheet columns | Sheet rows | Exterior | Interior |
|---|---|---|---|---|
| Doorway | 0–7 | 0–7 | (12, 4) | (12, 4) |
| Brick wall | 8–9 | 0–1 | (12, 2), (14, 2) | — |
| Barred window | 8–11 | 2–9 | (2, 2), (8, 2), (20, 2), (26, 2) | — |
| Courtyard paving | 14–15 | 0–1 | (8, 12) | — |
| Corridor wall | 0–1 | 8–15 | — | (0, 4), (2, 4) |
| Tiled floor | 8–9 | 10–11 | — | (0, 12), (2, 12) |
| Ceiling light | 4–7 | 8–9 | — | (4, 2), (14, 2), (24, 2) |

## Build the two maps

Read [scene.txt](scene.txt) for the exterior and [interior.txt](interior.txt) for the interior. Each file has 16 columns and 12 rows of 2 × 2 tile blocks. In a code such as `12`, the first digit selects block row 1 and the second selects block column 2. This gives tile columns 4–5 and rows 2–3 on the sheet. Start at (0, 0) and advance two tiles per code. Skip blocks you already covered with a group.

## Try a variation

Work on a copy of the completed project. Keep the same palette and select the groups by name.

- **Exterior**. Cover the first window with **Brick wall** at columns 2 and 4 on rows 2, 4, 6 and 8. Replace the left bench with **Courtyard paving** at columns 2, 4 and 6 on rows 12 and 14. Stamp **Bench** at (6, 12).
- **Interior**. Restore **Corridor wall** at columns 4, 6 and 8 on row 4. Move **Ward A** to (0, 4), directly over the left end of the desk.

Save and reopen both maps. Check the joins and the position of the doorway.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/187-buildings.md)
