# Characters

[Art direction](../../art-direction.md) · [Drawing workflow](../README.md) · [Velis mural](../places/velis-mural/README.md)

![Front and profile views of the traveler and keeper with color studies](overview.webp)

## Traveler

Keep the spiky silver hair, turquoise scarf, short navy cape and dark boots. Leave a gap between the bangs and the scarf. Simplify the belt buckle, folds and individual locks first.

![Three poses in each of four directions](../../../../images/grimoires-traveler.png)

The sheet reads south, north, west and east across each row. The [project](../../../../../romkit/examples/grimoires/smsengine.json) stores the twelve sprites **by direction**. Each group has a standing pose and two strides, for example `south0`, `south1` and `south2`. Keep the two 8 × 8 parts aligned at (0, −8) and (0, 0) relative to the feet tile.

[Game code](../../../../../romkit/examples/grimoires/cmd/main.go) reads those first twelve entries in order in `loadTraveler`. The [cape](../../../../images/grimoires-cape.gif) is a separate sprite. Check its overlap on turns and at rest, including the offset switch when facing west. The [walk across the village](../../../../images/grimoires-walk.gif) shows the scale against scenery.

## Keeper

Keep the swept white hair, beard below the face and long pale robe with gold down the center. Give him a taller and wider silhouette in illustrations. Simplify sleeve seams, fingers and the shading on the beard first.

![Keeper at the hall](../../../../images/grimoires-keeper.png)

In the village, inspect the **scenery** over the hall door at (16, 9) and (16, 10). Check against the wall and threshold. The keeper is drawn into the room, so editing the traveler’s sprite library will leave him unchanged.
