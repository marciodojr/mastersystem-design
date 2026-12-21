# Wind

**Approved · Revision 02 · 2026-12-20** · [Effects](../README.md) · [Wind page](../../../../../milestones/126-wind-page.md)

![A leaf-green curl of wind with a white highlight and a short trailing stroke](concept.webp)

Revision 02 changes the first study’s blue to leaf green. Keep the open curl, short separate stroke and narrow white highlight. The dark wash belongs to the illustration. In play, the ground shows through the center.

ImageGen produced this study using [Light](../light/README.md) as a style reference. The approved PNG had SHA-256 `8670438cee7b95eebc87caaf6c7295e65aaa3dded5abd4b7ab67ea557a3f0d18`. The lossless WebP matched every pixel and has SHA-256 `eac71114f7afbd8056248a1489d1122743cd31243365f8be9ebc0a24efc0cf4e`.

## In the game

The [recipe](recipe.json) crops the painted curl to a single 8 × 8 pattern in palette 1, Slate roofs. Its 56 local corrections clear the paper, open the center and preserve the trail. Index 12 gives Wind its green, 15 the highlight, 1 the shadow and 0 transparency.

In the [project](../../../../../../romkit/examples/grimoires/smsengine.json), **Wind** is tile ID 322 at slot 321. Once both loose pages are gone, [the game](../../../../../../romkit/examples/grimoires/cmd/main.go) copies that drawing to the page’s old slot 82 in video memory. This keeps both sprites in range without moving any project tiles.

Two copies sweep out from the shoulders over six four-update steps. Each starts six pixels from the traveler, rises and travels 48 pixels to the side. The curls disappear at the screen edge. Compare [the cast in the ruins](../../../../../images/grimoires-wind.png) with Light’s central star. At most eight sprite slots are in use, including the two moths and cape. No additional pose drawings are needed.
