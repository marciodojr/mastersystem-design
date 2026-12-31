# Woodland Crossing

![A timber bridge carries a winding path across a stream with lilies, a fish and grassy banks.](scene.png)

**[Get woodland-crossing.png](woodland-crossing.png)** · 128 × 128 pixels · 16 columns × 16 rows of 8 × 8 tiles · [MIT license](../../../LICENSE)

On GitHub, open the file and choose **Download raw file**. Use the 128 × 128 PNG for import. The [enlarged sheet](preview.png) shows the details at 4× and the picture above shows one finished map.

Add [Woodland Pines](../woodland-pines/README.md) to put pine trees, bushes and a red fox beside this bridge. Both sheets use the same palette.

## Put the bridge in a new project

1. Choose **New project** in SMS Engine. In **Palettes → Library → Browse**, find **Village daylight** and choose **Copy to project**. In **Palettes → Editor**, select the copy. Under **Game palettes**, choose **Assign here** beside **Slot 0** and confirm. Leave **Slot 1** on **Primary**. Assigning a slot affects existing artwork, so try this in a fresh project first.
2. In **Tiles → Import**, open `woodland-crossing.png`. Choose **Original size**, slot 0 and **Set only**. Check for **16 × 16** tiles. Compare **Original** with **Indexed**. If the colors differ, check the [palette assignment](../../guides/use-asset-library.md#edit-and-share-palettes) before you choose **Apply**.
3. In **Tiles → Editor**, press **Shift+M**. Starting at the left edge halfway down the sheet, select the **12 × 6** tile rectangle containing the bridge. Count from zero, columns 0–11 and rows 8–13. Choose **Create group**, type **Timber bridge** and press **Enter**.
4. In **Map**, choose **Create map** if the project has no room. In **Visual → Brush**, find **Timber bridge**. Select it and stamp it on **Base**. The sample starts at column 10, row 10. Choose **Save**, close and reopen. Check that you can still pick the bridge by name and place another copy.

For a narrower stream, create two groups from rows 8–13. Take columns 0–3 for the left end and 8–11 for the right end. Stamp them side by side to make an **8 × 6** bridge.

## Build the banks and path

![Enlarged sheet with bank and path bends at the top, the bridge below and terrain details along the right and bottom.](preview.png)

| Piece | Tile columns | Tile rows |
|---|---|---|
| Stream edges, outside corners and open water | 0–5 | 0–5 |
| Path edges, outside corners and dirt | 6–11 | 0–5 |
| Grass, flowers, mushrooms and shrubs | 12–15 | 0–5 |
| Inside corners for water, then path | 0–7, then 8–15 | 6–7 |
| Timber bridge | 0–11 | 8–13 |
| Ripples, lilies, rock and fish | 12–15 | 8–13 |
| Shrubs, stones, wildflowers, reeds and worn earth | 0–15 | 14–15 |

Use **2 × 2** tile blocks for the bends. The [sample layout](scene.txt) gives one code per block. The first digit is the block row and the second is its column, both starting at zero. For example, `11` is open water and `14` is dirt. Each line fills two tile rows in Map.

**Village daylight** uses these SMS color numbers in ink order 0 through F, written in hexadecimal.

```text
10 14 18 1D 2E 01 06 1B 2F 02 07 0B 25 35 3E 3F
```

Original artwork by SMS Engine contributors. Keep the [copyright and permission notice](../../../LICENSE) with redistributed copies. [Editable ink grid](sheet.txt) · [Catalog record](tileset.json) · [Import and replay results](../../milestones/179-woodland-crossing.md)
