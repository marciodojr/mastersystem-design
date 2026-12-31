# Skyscraper Plaza

**[Download tower-plaza.png](tower-plaza.png)** · 128 × 128 pixels · 16 columns × 16 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

| Exterior | Interior |
|---|---|
| ![A blue glass façade rises above the central steps and plaza.](scene.png) | ![A gold border crosses pale marble to the glass doors of the lobby.](interior.png) |

## Climb the plaza steps

1. Start a new project. Use **Design review** in game **slot 0** for both sheets. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. On GitHub, open the linked PNG and choose **Download raw file**. In **Tiles → Import**, open `tower-plaza.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 16** tiles and matching colors in **Original** and **Indexed**, then choose **Apply**.
3. In **Map**, [create two 32 × 24 maps](../../user-manual.md#switch-or-create-rooms) named **Exterior** and **Interior**. Stamp **Doorway** at (12, 4) in both. It fills columns 12–19 and rows 4–11.
4. Stack the reflective windows above the steps. The long brass handles mark the double doors in both rooms. Run the two strips of gold inlay down the lobby floor.
5. **Save**, close and reopen the project. Add [Skyscraper Lobby](../tower-lobby/README.md) to the same project.

## Pick a group

![Glass panels, brass-framed doors, blue steps, lobby panels and marble tiles.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map → Visual → Brush**, choose the group and stamp it on **Base**. Count from zero in 8 × 8 tiles. The last two columns give example positions as **(column, row)**.

| Group | Sheet columns | Sheet rows | Exterior | Interior |
|---|---|---|---|---|
| Doorway | 0–7 | 0–7 | (12, 4) | (12, 4) |
| Glass wall | 8–11 | 0–3 | (0, 0), (4, 0), (8, 0), (12, 0), (16, 0), (20, 0), (24, 0), (28, 0) | — |
| Mullion | 12–13 | 0–1 | (0, 4) | — |
| Plaza steps | 14–15 | 2–3 | (14, 16) | — |
| Paving | 12–13 | 2–3 | (0, 20) | — |
| Lobby wall | 0–1 | 8–15 | — | (0, 4) |
| Marble floor | 6–7 | 8–9 | — | (0, 12) |
| Gold inlay | 8–9 | 8–9 | — | (10, 12) |

## Build the two maps

Read [scene.txt](scene.txt) for the exterior and [interior.txt](interior.txt) for the interior. Each file has 16 columns and 12 rows of 2 × 2 tile blocks. In a code such as `12`, the first digit selects block row 1 and the second selects block column 2. This gives tile columns 4–5 and rows 2–3 on the sheet. Start at (0, 0) and advance two tiles per code. Skip blocks you already covered with a group.

## Try a variation

Work on a copy of the completed project. Keep the same palette and select the groups by name.

- **Exterior**. Stamp **Glass wall** at (0, 4) and (0, 8) to continue the row of panes. Restore **Paving** at columns 2 and 4 on rows 16, 18, 20 and 22. Move **Streetlight** to (4, 16).
- **Interior**. Fill columns 2, 4 and 6 on row 4 with **Lobby wall**. Set **Elevator doors** at (4, 4). Restore **Marble floor** at columns 2, 4 and 6 on rows 16 and 18, then stamp **Turnstile** at (4, 16).

Save and reopen both maps. Check the joins and the position of the doorway.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/187-buildings.md)
