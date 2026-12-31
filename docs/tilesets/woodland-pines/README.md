# Woodland Pines

![A red fox sits below two pines on the left bank. Berry bushes, a stump and a wooden sign mark the other side of the bridge.](scene.png)

**[Download woodland-pines.png](woodland-pines.png)** · 128 × 64 pixels · 16 columns × 8 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

Open the PNG on GitHub and choose **Download raw file**. Import the native PNG. The enlarged preview below is for picking out the groups.

## Put the fox under the pines

1. Open a copy of your [Woodland Crossing](../woodland-crossing/README.md) project or start a new one. Both sheets use **Village daylight** in game palette **slot 0**. If needed, [copy it from the library and assign it](../woodland-crossing/README.md#put-the-bridge-in-a-new-project). In an existing project, changing the palette can recolor other tiles.
2. Open **Tiles → Import** and select `woodland-pines.png`. Choose **Original size**, **slot 0** and **Set only**. Check for **16 × 8** tiles and matching colors in **Original** and **Indexed**. Choose **Apply**.
3. In **Tiles → Editor**, press **Shift+M**. Select columns **8–11** and rows **0–3**, counting from zero. Choose **Create group**, enter **Sitting fox** and press **Enter**. Repeat for the two pines and the low bush using the table.
4. In **Map**, choose **Create map** if needed. In **Visual → Brush**, find each group and stamp it on **Base**. Match the top left of the brush to the map positions below. These are opaque grass tiles. Place them away from the path and water so the green corners blend in.
5. Save and reopen. To change the pose, make a **Walking fox** group and stamp it directly over the sitting fox. The two poses are static background tiles.

## Pick a group

![The top row contains two pines and two fox poses. A low bush, stump, signpost and berry bush fit below them.](preview.png)

All coordinates count from zero in 8 × 8 tiles. The last column gives the top-left **(column, row)** on the [crossing map](../woodland-crossing/scene.txt).

| Group | Sheet columns | Sheet rows | Map position |
|---|---|---|---|
| Tall pine | 0–3 | 0–5 | (0, 0) and (28, 16) |
| Young pine | 4–7 | 0–4 | (4, 1) |
| Sitting fox | 8–11 | 0–3 | (4, 6) |
| Walking fox | 12–15 | 0–3 | Alternate at (4, 6) |
| Low bush | 0–3 | 6–7 | (0, 6) and (28, 2) |
| Stump | 4–7 | 5–7 | (22, 21) |
| Signpost | 8–11 | 4–7 | (24, 16) |
| Berry bush | 12–15 | 4–7 | (24, 0) |

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Palette, groups and placements](tileset.json) · [Import and replay results](../../milestones/182-outdoor-themes.md)
