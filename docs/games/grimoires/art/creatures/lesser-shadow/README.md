# Lesser shadow

**Approved · Revision 01 · 2026-12-20** · [Creatures](../README.md) · [Chamber scene](../../../../../milestones/128-lady-at-curtain.md)

![A curling dark shadow with two slanted gold eyes](concept.webp)

The [possessed lady](../../characters/lady/README.md) supplied the eyes and the swept silhouette. The demon must read as a separate creature against the blue stone before its eyes appear in her face.

The [recipe](recipe.json) makes one 8 × 8 sprite in Slate roofs, palette 1. The [game](../../../../../../romkit/examples/grimoires/cmd/main.go) loads project slot 326 into video slot 217. The shadow appears on its first page of dialogue and stays beside the lady through her final warning. On updates 8 through 32 after the text clears, it flies left from (172, 101) to (124, 101), two pixels per update. It disappears as the lady changes pose.

During each two-second opening the same sprite hovers to the right of the pulsing star. It rises four pixels and settles back over 64 updates. A hit or the end of the opening hides it. On the [third Light hit](../../../../../milestones/129-drive-out-the-demon.md), it flies out of her face toward the upper right for 56 updates. Check the tips and both eyes [during the threat](../../../../../images/grimoires-shadow.png).

## Source

ImageGen produced this study. The lossless WebP matches the approved PNG pixel for pixel.

| Study | Approved PNG SHA-256 | WebP SHA-256 |
|---|---|---|
| [demon/shadow-01.png](concept.webp) | `1320ad44a4b1e91590362029e1b61271f50fb9d29ed5e525fa66279802fbc20e` | `1c73b6f936d09b9e8272e6ca5416925f9e2869d04b97a44f1fb21da5afa7a3d1` |
