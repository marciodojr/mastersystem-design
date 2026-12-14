# Traveler

[Characters](../README.md) · [Drawing workflow](../../README.md) · [Velis mural](../../environments/velis-mural/README.md)

| Front | Side |
|---|---|
| ![Traveler facing forward](front.webp) | ![Traveler in profile](side.webp) |

![Traveler color study](palette.webp)

Keep the spiky silver hair, turquoise scarf, short navy cape and dark boots. Leave a gap between the bangs and scarf. Simplify the belt buckle, folds and individual locks first.

## In the game

![Three poses in each of four directions](../../../../../images/grimoires-traveler.png)

The preview reads south, north, west and east across each row. The [project](../../../../../../romkit/examples/grimoires/smsengine.json) stores the first twelve sprites **by direction**. Each group has a standing pose and two strides, for example `south0`, `south1` and `south2`. Keep the head at (0, −8) and body at (0, 0). Both parts are 8 × 8.

[Game code](../../../../../../romkit/examples/grimoires/cmd/main.go) reads those entries in order in `loadTraveler`. The [cape](../../../../../images/grimoires-cape.gif) is a separate sprite. Check its overlap on turns and at rest, including the offset switch when facing west. The [walk across the village](../../../../../images/grimoires-walk.gif) shows the scale against scenery.
