# Objects, creatures and effects

[Art direction](../../art-direction.md) · [Drawing workflow](../README.md) · [Game code](../../../../../romkit/examples/grimoires/cmd/main.go)

![Grimoire, loose page, Light, fruit, moth, thorns, roots, health display, tablet, torch, bridge and passage](overview.webp)

Each entry identifies its row and column on this sheet, starting at one. Game cells use zero-based (column, row). Slots below refer to pattern indices in the game.

## Items and magic

| Sheet | Subject | Preserve at game size | Find it in play |
|---|---|---|---|
| 1, 1 | Grimoire | Gold corners around an open spread. Leave the scraped pages blank. | Keeper’s gift in the story |
| 1, 2 | [Loose page](../../../../images/grimoires-page.gif) | A single bright, tilted leaf floating above stone | Village (8, 12), sprite slot 2, pattern 82 |
| 1, 3 | [Light](../../../../images/grimoires-cast.gif) | A white four-point star with two smaller sparks | Six poses in `lightCore` and `lightSides`. Check the [gate reveal](../../../../images/grimoires-light.png). |
| 1, 4 | Healing fruit | Round red body and a green leaf against the clearing | Forest (24, 5), pattern 197. Compare the ground after pickup. |

## Moth and hazards

| Sheet | Subject | Preserve at game size | Find it in play |
|---|---|---|---|
| 2, 1 | Moth | Blue wing spots around a dark body. Keep flight and stun distinct. | `wing` selects 198–200 in the forest and for both dungeon patrols. Preview over trees, stone and the gap. |
| 2, 2 | Thorns | Sharp orange tips pointing into the road | Forest (6–7, 18), pattern 182 |
| 2, 3 | Roots | Tangled wood across the road. Leave the way visibly clear after Light. | Forest (12–13, 16), markers 138–139 |

## Ruins

| Sheet | Subject | Preserve at game size | Find it in play |
|---|---|---|---|
| 3, 1 | [Tablet](../../../../images/grimoires-tablet.png) | Rounded stone with cool, luminous marks | Dungeon (24, 9), read from (24, 10) |
| 3, 2 | [Torch](../../../../images/grimoires-torches.gif) | Tapered blue flame on a narrow bracket. Pairs frame places to inspect. | `flameFrames` and `animateTorches` in the dungeon and chamber |
| 3, 3 | [Bridge](../../../../images/grimoires-stones.png) | Four distinct stones across a black gap | Dungeon row 16, pattern 179 |
| 3, 4 | Passage | Carved star, bright lintel after reading, continuous opening after Light | Dungeon column 7, closed patterns 206–208, lit patterns 203–205 |

## Interface

Sheet (2, 4) shows three hearts above gold life diamonds. Keep the inside dark blue and the outer corners transparent. Inspect both layers in the upper left of **all four rooms**. Check `drawHealth` after damage, healing and losing a life. Patterns 180–181 supply the upper halves.

For dialogue, the alphabet starts after the space at pattern 97. Test the longest line, the centered loss message and the restored background after closing a panel.
