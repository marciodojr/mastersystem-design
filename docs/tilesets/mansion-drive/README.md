# Mansion Drive

**[Download mansion-drive.png](mansion-drive.png)** · 128 × 128 pixels · 16 columns × 16 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

| Exterior | Interior |
|---|---|
| ![Gravel between two lawns leads to the arched doors of a stone mansion.](scene.png) | ![A red runner crosses the parquet floor between walnut panels to the same arched doors.](interior.png) |

## Follow the gravel drive

1. Start a new project. Use **Design review** in game **slot 0** for both sheets. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. On GitHub, open the linked PNG and choose **Download raw file**. In **Tiles → Import**, open `mansion-drive.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 16** tiles and matching colors in **Original** and **Indexed**, then choose **Apply**.
3. In **Map**, [create two 32 × 24 maps](../../user-manual.md#switch-or-create-rooms) named **Exterior** and **Interior**. Stamp **Doorway** at (12, 4) in both. It fills columns 12–19 and rows 4–11.
4. Repeat the stonework around the two windows. Keep the gravel between the two lawn edges. Inside, flank the runner with parquet and hang the portraits over full walnut panels.
5. **Save**, close and reopen the project. Add [Mansion Hall](../mansion-hall/README.md) to the same project.

## Pick a group

![Stone arch, sash window, lawn edging, walnut panels, parquet blocks and a red runner.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map → Visual → Brush**, choose the group and stamp it on **Base**. Count from zero in 8 × 8 tiles. The last two columns give example positions as **(column, row)**.

| Group | Sheet columns | Sheet rows | Exterior | Interior |
|---|---|---|---|---|
| Doorway | 0–7 | 0–7 | (12, 4) | (12, 4) |
| Stone wall | 8–9 | 0–1 | (0, 4) | — |
| Fanlight window | 8–11 | 2–7 | (4, 4), (24, 4) | — |
| Lower wall | 14–15 | 0–1 | (0, 10) | — |
| Gravel | 14–15 | 4–5 | (14, 14) | — |
| Lawn | 14–15 | 2–3 | (0, 14) | — |
| Walnut panels | 0–3 | 8–15 | — | (0, 4), (24, 4) |
| Parquet | 8–9 | 8–9 | — | (0, 12) |
| Runner | 12–13 | 8–9 | — | (12, 12) |

## Build the two maps

Read [scene.txt](scene.txt) for the exterior and [interior.txt](interior.txt) for the interior. Each file has 16 columns and 12 rows of 2 × 2 tile blocks. In a code such as `12`, the first digit selects block row 1 and the second selects block column 2. This gives tile columns 4–5 and rows 2–3 on the sheet. Start at (0, 0) and advance two tiles per code. Skip blocks you already covered with a group.

## Try a variation

Work on a copy of the completed project. Keep the same palette and select the groups by name.

- **Exterior**. Cover the left window with **Stone wall** at columns 4 and 6 on rows 4, 6 and 8. Swap the **Gatepost** at (6, 18) and the **Topiary** at (2, 18). The gold finials now mark a wider gate.
- **Interior**. Stamp **Walnut panels** at (4, 4) to remove the left portrait. Hang **Count** at (0, 4). Check that the horizontal molding runs behind the frame.

Save and reopen both maps. Check the joins and the position of the doorway.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/187-buildings.md)
