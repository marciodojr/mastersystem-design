# Skyscraper Lobby

**[Download tower-lobby.png](tower-lobby.png)** · 128 × 128 pixels · 16 columns × 16 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

| Exterior | Interior |
|---|---|
| ![Two globe lamps light the steps to a green canopy above glass doors.](scene.png) | ![Gold turnstiles face the elevator doors on each side of the marble lobby.](interior.png) |

## Place the objects

1. Open your [Skyscraper Plaza](../tower-plaza/README.md) project or use a new one. Use **Design review** in game **slot 0** for both sheets. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. On GitHub, open the linked PNG and choose **Download raw file**. In **Tiles → Import**, open `tower-lobby.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 16** tiles and matching colors in **Original** and **Indexed**, then choose **Apply**.
3. Follow the [Skyscraper Plaza](../tower-plaza/README.md) layouts first. Choose **Exterior** or **Interior** under **Project maps** and use the matching column below. Each stamp includes its background.
4. Set the canopy flush with the top of the entrance. Keep each lamp on blue paving. In the lobby align the elevators and turnstiles by their left edges.
5. **Save**, close and reopen the project. Check the door stays in the same place when switching maps. You can also [save the grouped sheet to your library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![Twin-globe streetlight, striped canopy, turnstile and stainless steel elevator doors.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map → Visual → Brush**, choose the group and stamp it on **Base**. Count from zero in 8 × 8 tiles. The last two columns give all placements as **(column, row)**.

| Group | Sheet columns | Sheet rows | Exterior | Interior |
|---|---|---|---|---|
| Streetlight | 0–3 | 0–7 | (2, 16), (26, 16) | — |
| Entrance canopy | 4–15 | 0–3 | (10, 0) | — |
| Turnstile | 4–9 | 4–7 | — | (2, 16), (24, 16) |
| Elevator doors | 0–5 | 8–15 | — | (2, 4), (24, 4) |

Try [moving the groups](../tower-plaza/README.md#try-a-variation) after reopening the project.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/187-buildings.md)
