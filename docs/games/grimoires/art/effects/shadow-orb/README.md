# Shadow orb

**Approved · Revision 01 · 2026-12-21** · [Effects](../README.md) · [Chamber battle](../../../../../milestones/129-drive-out-the-demon.md)

![Black orb with a white glint and a broken blue rim](concept.webp)

The [recipe](recipe.json) makes one 8 × 8 sprite in Slate roofs. Index 1 keeps the ball black. White pixels at the upper left and a broken blue rim at the lower right keep the edge visible on dark stone. Index 0 clears the paper.

The [game](../../../../../../romkit/examples/grimoires/cmd/main.go) copies project slot 386 to video slot 236. Three copies descend two pixels per update. Compare them against both the red curtain and the blue floor in the [battle recording](../../../../../images/grimoires-demon-battle.gif).

The built-in ImageGen tool produced [revision 01](concept.webp). The approved PNG has SHA-256 `16ff8df7464083b2bdb8018dd7fc8b7e7eae9ca0bc3c1aa0cbcd07148eba2a4b`. The lossless WebP matches every pixel and has SHA-256 `ea225b57a91a54d88b1c3274ddf21f6db86fa1177948eaac655a9f2857f9a453`.

<details>
<summary>Revision 01 ImageGen prompt for the orb</summary>

> Create an original concept study for one tiny 8 by 8 pixel sprite for an original fantasy Sega Master System game. A single round solid black falling magical orb, near-black interior, small angular cool white glint at top left, a thin broken periwinkle-blue rim toward the bottom right for contrast. Perfectly round and very simple, jet black silhouette, no face, no flame, no tail, no glow, no other objects. Glossy black, pixel art, faithfully evoke a chunky 8 by 8 grid greatly enlarged to fill a square image, few sharply defined flat pixel clusters. Plain pale warm parchment background, no shadow, no frame no gridlines no text.

</details>
