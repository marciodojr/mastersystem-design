# Drawing Grimoires of the Fallen Kingdom

[Game design](game-design.md) · [Playable example](../../../romkit/examples/grimoires/README.md) · [Editable art](../../../romkit/examples/grimoires/smsengine.json)

Use these three concept sheets to plan shapes, poses and composition. Use the project’s actual tiles and palettes for pixel placement and color. The illustrations include shading and details that disappear at game size.

## Traveler and keeper

![Front and profile views of the traveler and keeper with color studies](art/characters.webp)

| Character | Keep at every scale | Simplify first |
|---|---|---|
| Traveler | Spiky silver hair, turquoise scarf, short navy cape and dark boots. Keep a clear gap between the bangs and scarf. | Belt buckle, folds and individual locks of hair. |
| Keeper | Swept white hair, beard below the face, long pale robe with gold down the center. Give him a taller and wider silhouette. | Sleeve seams, fingers and shading on the beard. |

In motion, keep the traveler’s head and body aligned across the three poses in each direction. Let the cape trail behind the turn. The keeper stands against the hall, so check the pale outline against its door.

![Traveler in the village](../../images/grimoires-traveler.png)
![Keeper at the hall](../../images/grimoires-keeper.png)

## Props, enemies and interface

![Grimoire, loose page, Light, fruit, moth, thorns, roots, life display, tablet, torch, bridge and passage](art/objects.webp)

Read the sheet left to right. Coordinates are zero-based (column, row). Pattern numbers below are the zero-based indices used in [game code](../../../romkit/examples/grimoires/cmd/main.go).

| Element | How it reads in play | Reference |
|---|---|---|
| Grimoire | Gold corners around an open spread. Leave the scraped pages blank. | Keeper’s gift in the story |
| Loose page | One bright, tilted leaf floating above stone. | Village (8, 12), pattern 82 |
| Light | A white four-point star with two smaller sparks. Repeat the star on surfaces that respond. | Six poses in `lightCore` |
| Healing fruit | A round red body and a green leaf against the clearing. | Forest (24, 5) |
| Moth | Blue wing spots flank a dark body. Keep both wings readable against trees and stone. | Forest patrol and both dungeon patrols |
| Thorns | Sharp orange tips pointing into the road. | Forest damage tiles |
| Roots | Tangled wood across the road. After Light, leave the way visibly clear. | Forest (12–13, 16), markers 138–139 |
| Health and lives | Three hearts above life diamonds. Keep the inside dark blue and the outer corners transparent. | Upper left in every room, hearts 180–181 |
| Tablet | Rounded stone with cool, luminous marks. | Dungeon (24, 9), read from (24, 10) |
| Torch | A tapered blue flame on a narrow bracket. Pairs frame places to inspect. | Dungeon and chamber walls |
| Bridge | Four distinct stones across a black gap. | Dungeon row 16, pattern 179 |
| Passage | A carved star, then a bright lintel after reading, then a continuous opening after Light. | Dungeon column 7, patterns 203–205 |

Keep dialogue legible over each room. The alphabet starts after the space at pattern 97. Test the longest line and the centered loss message at native size.

## Places and storytelling

![Village, forest, ruins and chamber composition studies](art/places.webp)

- **Village** — frame the warm central hall with blue roofs. The fountain anchors the crossroads. Keep the pedestal and eastern arch distinct from the houses.
- **Forest** — use overlapping crowns for solid edges and leave clear ground around the fruit. Carry the village road into the trees and turn it north at the stone arch.
- **Ruins** — break the cold floor with a black gap. Keep the bridge star separate from the carving between the western torches.
- **Chamber** — lead the eye from the stair along the patterned aisle to a gold frame. Reserve the strongest contrast for the figures and their joined hands.

### The mural in tiles

![Chamber map with the silver-haired child and white-bearded keeper leaving Velis](art/chamber.png)

Read the scene from Velis on the left toward the gate on the right. The child looks up at the keeper. Preserve the turquoise scarf and the keeper’s pale robe even when reducing the figures to a few tiles. Use the character sheet for costumes wherever the small environment sketch differs.

## Before adding a tile or sprite

1. Pick the nearest example above. Sketch the silhouette and identify the two details a player should recognize without dialogue.
2. Work on an 8 × 8 grid with the project’s two 16-color palettes. Sprite color zero is transparent. Check the traveler as two stacked tiles plus the separate cape.
3. Inspect the result at 256 × 192 in **Build & Play**. Compare a standing pose, a moving pose and any depiction in scenery. Check the outline against both light and dark ground.
4. For a new recurring element, add its reference and location here. Update the bundled Tile Set with shared pattern changes and check the build’s pattern and bank usage.
