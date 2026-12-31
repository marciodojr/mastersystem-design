# Asylum Reception

**[Download asylum-reception.png](asylum-reception.png)** · 128 × 128 pixels · 16 columns × 16 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

| Exterior | Interior |
|---|---|
| ![Benches stand between the windows and iron railings with a gap opposite the doors.](scene.png) | ![A bell and register sit on a reception desk beneath signs pointing to wards A and B.](interior.png) |

## Place the objects

1. Open your [Asylum Courtyard](../asylum-courtyard/README.md) project or use a new one. Use **Village daylight** in game **slot 0** for both sheets. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. On GitHub, open the linked PNG and choose **Download raw file**. In **Tiles → Import**, open `asylum-reception.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 16** tiles and matching colors in **Original** and **Indexed**, then choose **Apply**.
3. Follow the [Asylum Courtyard](../asylum-courtyard/README.md) layouts first. Choose **Exterior** or **Interior** under **Project maps** and use the matching column below. Each stamp includes its background.
4. Join the iron fence sections edge to edge, leaving columns 12–19 open. Put the reception desk to the left of the green stripes and the waiting chairs to the right.
5. **Save**, close and reopen the project. Check the door stays in the same place when switching maps. You can also [save the grouped sheet to your library](../README.md#reuse-a-sheet-in-another-project).

## Pick a group

![Iron railings, slatted bench, reception counter with bell, waiting chairs and two direction signs.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map → Visual → Brush**, choose the group and stamp it on **Base**. Count from zero in 8 × 8 tiles. The last two columns give all placements as **(column, row)**.

| Group | Sheet columns | Sheet rows | Exterior | Interior |
|---|---|---|---|---|
| Iron fence | 0–3 | 0–5 | (0, 18), (4, 18), (8, 18), (20, 18), (24, 18), (28, 18) | — |
| Bench | 4–9 | 0–3 | (2, 12), (24, 12) | — |
| Reception desk | 0–9 | 8–13 | — | (0, 14) |
| Ward A | 10–15 | 0–3 | — | (4, 4) |
| Ward B | 10–15 | 4–7 | — | (22, 4) |
| Waiting chairs | 10–15 | 8–11 | — | (24, 16) |

Try [moving the groups](../asylum-courtyard/README.md#try-a-variation) after reopening the project.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/187-buildings.md)
