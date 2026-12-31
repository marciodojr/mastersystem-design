# Heaven Ascent

![A golden path climbs through clouds over an arched white bridge.](scene.png)

**[Download heaven-ascent.png](heaven-ascent.png)** · 128 × 96 pixels · 16 columns × 12 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the PNG and choose **Download raw file**. The enlarged preview below helps you find the groups.

## Climb through the clouds

1. Start a new project. Use **Design review** in game **slot 0** for both sheets in the **Heaven** theme. If needed, copy it from **Palettes → Library → Browse** and choose **Assign here** in **Palettes → Editor**. Reassigning a slot can recolor existing rooms.
2. In **Tiles → Import**, open `heaven-ascent.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 12** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. Use **Gold landing** at (12, 8) and (12, 14). Run **Marble steps** down column 12 on rows 10, 12, 16, 18, 20 and 22. The golden stripe connects the two diamonds.
4. Use the [layout](scene.txt) to fill the bridge on either side of the lower landing. Start **Cloud bank** at (0, 10) and keep columns 10–21 clear above the upper landing.
5. Save and reopen the project. Add the objects from [Heaven Gates](../heaven-gates/README.md) without changing palettes.

## Turn right at the sky bridge

1. In a copy of the reopened scene, stamp **Clear sky** in column 10 on rows 0, 2, 4 and 6. This clears the tip of the old wing.
2. Place **Marble ledge** at (12, 8) and **Gold landing** at (14, 8).
3. On rows 10 and 12, stamp **Clear sky** at column 12 and **Marble steps** at column 14. Leave the lower bridge and steps in place.
4. Set **Winged gates** at (12, 0). Save and reopen to check the upper flight meets the center of the doorway.

## Pick a group

![Blue sky, stars, white cloud banks, marble ledges, steps and gold-inlaid bridge spans.](preview.png)

In **Tiles → Editor**, press **Shift+M**, select the rectangle and choose **Create group**. Enter its name and press **Enter**. In **Map**, [create a room if needed](../README.md#place-and-save). Choose the group under **Visual → Brush** and stamp it on **Base**.

Count from zero in 8 × 8 tiles. The last column gives one example position per group as **(column, row)**.

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Marble steps | 8–15 | 6–7 | (12, 10) |
| Gold landing | 8–15 | 8–9 | (12, 8) |
| Marble ledge | 0–1 | 6–7 | (10, 8) |
| Sky bridge | 0–3 | 8–11 | (4, 14) |
| Cloud bank | 0–7 | 2–5 | (0, 10) |
| Clear sky | 0–1 | 0–1 | (10, 0) |
| Morning star | 2–3 | 0–1 | (8, 0) |
| Wisps | 4–5 | 0–1 | (0, 2) |

## Read the layout

The [sample layout](scene.txt) fills a 32 × 24 room with 16 × 12 blocks. Each block is 2 × 2 tiles. Read the first digit as the **block row** and the second as the **block column** on the sheet. For example, `12` uses tile columns 4–5 and rows 2–3. Start at (0, 0) on the map and advance two tiles per code.

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay checks](../../milestones/186-three-gates.md)
