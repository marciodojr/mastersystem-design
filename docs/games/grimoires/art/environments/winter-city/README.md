# Winter City

**Approved · Revision 02 · 2026-12-21** · [Environments](../README.md) · [Homeward journey](../../../../../milestones/132-homeward-journey.md)

![The castle stands left of a ruined cottage. A broken street winds between snow-covered walls.](concept.webp)

The [mural](../velis-mural/README.md) remembers three towers. In the city, the left tower has lost its roof. Only the two red peaks and the pennant rise above the wall. Follow the broken paving from the south gate to the steps. A gap in the wall leads the eye to the bell on the right.

![The city at 256 × 192 with the bell and bellringer beside the castle](map.png)

## Building the map

The [SMS Engine recipe](recipe.json) uses the approved 1448 × 1086 study and Slate roofs in slot 1. The first 32 × 24 conversion needed 472 slots. Local corrections reduce the masonry, pines and snow to 51 distinct tiles, including mirrored views. Flip matching saves 23 patterns (736 bytes). The [project](../../../../../../romkit/examples/grimoires/smsengine.json) keeps 28 patterns in slots 399–426 and 740 independently editable repeats. The native view simplifies the cracks, fallen stones and snow shadows. The pennant clears the spell label.

Place **Winter City** on the base of room **city** at (0, 0). The map uses Village daylight for the red roof courses and the original heart bar in the top left. Put the [bell](../../objects/signal-bell/README.md) and [bellringer](../../characters/bellringer/README.md) on scenery. The dark stones on row 9 make the two white stars visible. The base export restores the snow when the bellringer steps away.

## Source

ImageGen produced the approved second study. The lossless WebP matches the PNG pixel for pixel. The native map shows the playable scene in SMS Engine.

| Source | SHA-256 |
|---|---|
| winter-city-02.png | `06e921eb779a0a06b875e5154bf9415b58ac495bef50eec9e20b9ba34ed4002ba` |
| [concept.webp](concept.webp) | `40d98f36275a46093aff72aa40b35ce5bdba138842927cf9011d096faf79759e` |
