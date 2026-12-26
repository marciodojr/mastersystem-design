# Bernadete's Adventures artwork

[Play the game](../../../../romkit/examples/bernadete/README.md) · [Game design](../game-design.md) · [Full-size cover](cover.png)

![Bernadete and four rescued animals on the lane between the orchard and the warehouse.](cover.png)

The cover shows the walk home. The puppy wears a bandage, the hen has left her branch, and the warehouse is behind both kittens. The cover was made with the built-in image generator using this [illustration brief](cover-prompt.txt). It accompanies the example outside the cartridge.

## On the cartridge

![Animated pixel art of the puppy, hen and kittens with Bernadete](friends.gif)

The strip uses the project's own palette, patterns and animation sequences. The poses were drawn directly on the SMS pixel grid. Open a copy of the project and choose [Sprites → Animations](../../../guides/smsengine-workspace.md#create-sprites-and-entities). Choose a sequence in the right panel and use the play button above its timeline. Each pose lasts 16 ticks.

| Animation | First pattern | Alternate pattern | Movement |
|---|---:|---:|---|
| Puppy wag | 28 | 228 | The dog raises his head, swings his tail and lifts the bandaged paw. |
| Wing flap | 32 | 232 | The hen raises a wing and tucks her feet up. |
| Ginger paw | 36 | 236 | The ginger kitten lifts one paw. |
| Grey stretch | 40 | 240 | The grey kitten stretches forward and closes its eyes. |
| Caged puppy | 60 | 244 | The puppy moves behind stationary bars. |

Each starting number identifies a group of four consecutive 8 × 8 patterns in **Tiles → Strawberry Lane**. The last group, starting at 248, is the bouncing Button 2 sign that marks an opening during a boss fight. The complete sheet has 252 patterns in 28 named groups and loose tiles.

The [workspace](../../../../romkit/examples/bernadete/smsengine.json) stores the sequences for editor previews. The [cartridge renderer](../../../../romkit/examples/bernadete/cmd/video.go) selects patterns directly. When changing the timing, update both the preview and the ROM. The reunion staggers the poses by four ticks so only one animal needs new sprite data in a given vertical blank.
