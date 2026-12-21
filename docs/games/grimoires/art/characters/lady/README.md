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

**Approved · Revision 01 · 2026-12-21** · [Battle recording](../../../../../milestones/129-drive-out-the-demon.md)

| Warning | Full reach | Exhausted |
|---|---|---|
| ![Possessed pose](animations/possession/possessed.webp) | ![Two long S-shaped locks curve around the original gown](animations/attack/whip.webp) | ![Smaller intermediate pose](animations/possession/turn.webp) |

The [attack recipe](animations/attack/whip.json) isolates two 8 × 32 locks. The angry pose stays centered between them. The clasp, braid, dress and feet stay fixed. Read project slots 387–394 in pairs from top to bottom, left lock first. The game copies them to video slots 237–244. The locks grow by one pair every four updates, hold at 40 × 32 for twelve updates and retract in reverse order. After three strikes, the shorter pose returns for up to 120 updates beneath the Light star.

The built-in ImageGen tool produced [revision 01](animations/attack/whip.webp). The approved PNG has SHA-256 `7586e83b982f728489139b1a5f6db99af696b04cbd0ca6fa133b598222703aba`. The lossless WebP matches every pixel and has SHA-256 `fb365e31c057d31d9942bf975c28990bf9b15a0012f77e8b14c872411c98c46f`.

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
