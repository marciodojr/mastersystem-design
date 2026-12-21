# Lady at the curtain

**Approved · Revision 01 · 2026-12-20** · [Characters](../README.md) · [Chamber scene](../../../../../milestones/128-lady-at-curtain.md)

| At the stairs | Possession | Possessed |
|---|---|---|
| ![Lady with a braid and a gold clasp](front.webp) | ![Shadow crossing her face as her hair lifts](animations/possession/turn.webp) | ![Angry woman with raised fists and a dark gown](animations/possession/possessed.webp) |

The [keeper](../keeper/README.md) guided the first study. The larger pose uses the same woman, and the turn bridges the two. Keep the long braid on the viewer’s left and the gold clasp high on the blue dress. The shadow reaches her eyes first. The raised fists, spread hair and wider hem make her anger visible from the stairs.

## In the game

All three poses use palette 1, Slate roofs. Anchor the center of the hem at (124, 120) in the [chamber](../../environments/chamber/README.md). Read the 8 × 8 parts left to right and top to bottom in each pose. The [game](../../../../../../romkit/examples/grimoires/cmd/main.go) switches the entire pose at once.

| Pose | Size | Project slots | Screen origin | Hold |
|---|---|---|---|---|
| [Lady](recipe.json) | 16 × 16 | 322–325 | (116, 104) | Throughout the conversation and through update 32 after the text clears |
| [Possession](animations/possession/turn.json) | 16 × 24 | 327–332 | (116, 96) | Updates 33–48 |
| [Possessed lady](animations/possession/possessed.json) | 24 × 32 | 333–344 | (112, 88) | Update 49 through the start of the fight |

Check the [lesser shadow](../../creatures/lesser-shadow/README.md) against the floor and the lady’s eyes against her hair. Her head must stay below the [moving hem](../../environments/curtain/README.md). After the rescue she steps to the right of the aisle and her feet occupy (18, 14) and (19, 14).

## Hair whips

**Approved · Revision 02 · 2026-12-21** · [Battle recording](../../../../../milestones/129-drive-out-the-demon.md)

| Warning | Full reach | Exhausted |
|---|---|---|
| ![Possessed pose](animations/possession/possessed.webp) | ![Pointed locks zigzag past the fists and snap down beyond the hem](animations/attack/whip-02.webp) | ![Smaller intermediate pose](animations/possession/turn.webp) |

The [revision 02 recipe](animations/attack/whip-02.json) isolates the two locks in six pairs of 8 × 8 patterns using Slate roofs. Read project slots 387–398 from top to bottom, left lock first. The game copies them to video slots 237–248. Each pair sits 15, 19, 24, 21, 20 or 24 pixels to either side of the center column, in that order. Check the notches against the floor and the long tips against the carpet. The braid, clasp, fists and feet stay fixed in the original 24 × 32 pose.

The locks extend one pair every two updates. The last pair reaches 16 pixels below the boots. Hold the full 56 × 48 pose for 12 updates and retract in reverse order. Only the full pose deals damage. The danger area extends three tiles left and right and two tiles above and below the center of the hem. After three strikes, the shorter pose returns for up to 120 updates beneath the Light star.

ImageGen used the [revision 01 study](animations/attack/whip.webp) as the reference for [revision 02](animations/attack/whip-02.webp). The approved PNG has SHA-256 `e9b4568a8e35c1e4b14f7d60a7552f042a79a856cf6c1839c21fc012b7c463dc`. The lossless WebP matches every pixel and has SHA-256 `26d6423443d8e78703b61dc7a8a9d676857da64dc18f0be95bbda58bfb77cea3`.

<details>
<summary>Revision 02 ImageGen prompt for the hair whips</summary>

> Edit this original Grimoires character study to show the full strike of a more dangerous spiky hair whip attack. Produce ONE standalone, complete front-view character drawing, nearly filling the frame, on the same empty pale warm parchment background. Keep the lady herself exactly the same, her face with yellow eyes, viewer-left long braid, golden star clasp, angry clenched fists, blue dress, boots and planted pose. Change ONLY the two large side locks and their reach. Replace the soft rounded S curves with two clearly connected jagged zigzag whips of glossy near-black and dark reddish chestnut hair. Each thick lock springs from her temple, bends sharply outward past the fist, and cracks down the outside of the skirt, taking a lightning-bolt path with several big, sharply tapering triangular spikes pointing OUT to the sides at staggered heights. Strong narrow notches of visible parchment between spikes. Finish each lock with an especially long spear-point of hair diagonally DOWN and OUT beyond the boots, well below the hem. The spikes are sharp swept pointed locks of her own hair, continuous from the head. No other effect or object. Strong readable silhouette, mirror-balanced, few large spikes, recognizable at tiny sprite scale. Target proportion 56 wide by 48 high for the whole attack with the unchanged 24 wide by 32 high central character anchored in the upper middle and the new pointed ends extending 16 units below her feet. Maintain the same hand-drawn fantasy style with clean confident ink outlines, strong flat shadows, and thin reddish glints along the bends. Keep all extremities fully in frame with margin around every tip. No text, border, grid, labels, additional characters, magic or debris.

</details>

### Previous study

The [revision 01 recipe](animations/attack/whip.json) used two rounded 8 × 32 locks. The built-in ImageGen tool produced [revision 01](animations/attack/whip.webp). The approved PNG has SHA-256 `7586e83b982f728489139b1a5f6db99af696b04cbd0ca6fa133b598222703aba`. The lossless WebP matches every pixel and has SHA-256 `fb365e31c057d31d9942bf975c28990bf9b15a0012f77e8b14c872411c98c46f`.

<details>
<summary>Revision 01 ImageGen prompt for the hair whips</summary>

> Use the supplied original character design as a reference for an alternate hair-whip attack animation frame in an original Master System game. Keep this angry possessed lady exactly as she is, straight on same stance facial expression slim braid golden star, same colors and dimensions for the existing body. Extend ONLY the hair at both temples into two long continuous black and deep reddish brown glossy S-shaped whips, one extending on each side. Each is a sharply curved, thick dark lock that unfurls down around the outside of her fist and dress, sharply reversing and snapping outward just at her feet with a flicked pointed tip. Clearly show the hair flowing from the head to these long locks on both sides, mirror balanced. Strong clean silhouette. Feet fixed at center bottom, no cropping. New proportion landscape 5 wide to 4 high with the same 3 wide by 4 tall pose in center, each new lock occupies one narrow column at far left and right. Center the full subject on plain pale warm parchment. Keep existing clean hand-drawn crisp fantasy character reference style. No other characters, no orbs, no text or border.

</details>

## Sources

ImageGen produced the approved studies. Each lossless WebP matches the corresponding approved PNG pixel for pixel.

| Study | Approved PNG SHA-256 | WebP SHA-256 |
|---|---|---|
| [lady/front-01.png](front.webp) | `e444c28c1dd31434a2f421d6d385e75df1cbadb33bcc12642621682436105c64` | `24e394140845d15d30a4dad51d5029c7e20e29760f9395dfd04f9d13d4a0cd6f` |
| [lady/turn-01.png](animations/possession/turn.webp) | `f9adcb4cd1885800430b182b7e492de09c888473349124696210bf11a9ea6bb3` | `c5c7a5a342ac152b14b6cdeeaca4f6a40665cb86ffcab5799431177ad440674e` |
| [lady/possessed-01.png](animations/possession/possessed.webp) | `5af8716750a3262aab70a000a98b13065f0843d83a943a9398511befb52ce3a3` | `4339a9820b959ed18a209a52b92595c2f884d31f7e3d75ba6dac522aa57306f2` |
