# Closed curtain

**Approved · Revision 01 · 2026-12-20** · [Environments](../README.md) · [Chamber scene](../../../../../milestones/128-lady-at-curtain.md)

![Heavy red folds with a gold rod, star and scalloped trim](concept.webp)

The [Velis mural](../velis-mural/README.md) sets the proportions. Keep the heavy vertical folds and the small gold star at the center seam. From the stairs the red cloth should stand apart from the blue wall. Even the space under the moving trim must hide the lettering and the figures.

The [recipe](recipe.json) maps the 128 × 64 study to Slate roofs, palette 1. The [project](../../../../../../romkit/examples/grimoires/smsengine.json) places the 16 × 8 sheet on chamber scenery at (8, 3), directly over the frame. Its mirrored folds use 41 patterns in slots 345–385. Index zero would let the painting show through, so the darkest folds use opaque black.

The [game](../../../../../../romkit/examples/grimoires/cmd/main.go) replaces pattern 385 with 382 at phase 16 and restores it at phase 28 of the 64-update cycle. The two mirrored cells at (15, 10) and (16, 10) rise together. Compare the [covered wall](../../../../../images/grimoires-curtain.png) with the underlying mural in the editor. After the rescue the [opening animation](../../../../../milestones/130-wind-mural.md#opening-the-curtain) reuses the gold trim and uncovers the painting from the center outward.

## Source

ImageGen produced this study. The lossless WebP matches the approved PNG pixel for pixel.

| Study | Approved PNG SHA-256 | WebP SHA-256 |
|---|---|---|
| [curtain/closed-01.png](concept.webp) | `80a59d9600f3697bb7411cfa0d7371d523bbe52620ea24f2ec51f0f33d7584e2` | `909a497303f5d4f0b63eb45c9489b2158d97888f2c861c9660e50de58b8aa0b2` |
