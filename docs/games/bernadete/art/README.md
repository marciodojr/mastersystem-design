# Bernadete's Adventures artwork

[Play the game](../../../../romkit/examples/bernadete/README.md) · [Game design](../game-design.md) · [Full-size cover](cover.png)

![Bernadete runs home with a bandaged German Shepherd puppy, a brown hen and two white kittens with orange and black patches.](cover.png)

Bernadete looks back at the four animals on the way home. Red ribbons tie back her dark blond hair. The puppy still wears his bandage, the hen has left her branch and the warehouse is behind both kittens. The cover was revised with the built-in image generator using this [illustration brief](cover-prompt.txt). It accompanies the example outside the cartridge.

## On the cartridge

![Animated pixel art of the puppy, hen and kittens with Bernadete](friends.gif)

The strip uses the project's own palette, patterns and animation sequences. The poses were drawn directly on the SMS pixel grid. In the **Friends** palette, peach and tan shade Bernadete's fair, lightly tanned skin. Black gives the puppy his saddle and muzzle and distinguishes the kittens' patches from their navy outlines.

Open a copy of the project and choose [Sprites → Animations](../../../guides/smsengine-workspace.md#create-sprites-and-entities). Choose a sequence in the right panel and use the play button above its timeline. Each pose lasts 16 ticks.

| Animation | First pattern | Alternate pattern | Movement |
|---|---:|---:|---|
| Puppy wag | 28 | 228 | The German Shepherd raises his head, swings his tail and lifts the bandaged paw. |
| Wing flap | 32 | 232 | The brown hen raises a wing and tucks her feet up. |
| Dock paw | 36 | 236 | The white kitten with an orange ear and a black flank patch lifts one paw. |
| Loft stretch | 40 | 240 | The white kitten with a black ear and an orange flank patch stretches forward and closes its eyes. |
| Caged puppy | 60 | 244 | The puppy moves behind stationary bars. |

The [workspace](../../../../romkit/examples/bernadete/smsengine.json) stores the sequences for editor previews. The [cartridge renderer](../../../../romkit/examples/bernadete/cmd/video.go) selects patterns directly. When changing the timing, update both the preview and the ROM. The reunion staggers the poses by four ticks so only one animal needs new sprite data in a given vertical blank.

Each starting number identifies a group of four consecutive 8 × 8 patterns in **Tiles → Strawberry Lane**. The complete sheet has 447 slots, including scratch space for the camera.

## Dot’s rescue

Open **Tiles → Strawberry Lane**. The new groups start below the warehouse roof artwork. Dot has a black coat and a red bow. A narrow white blaze leads down to her muzzle. Her chest, paws and tail tip are white. Her two poses swap every 16 frames. The tick’s dark shell, bent legs and fangs shrink into the **Tired tick** pose before a seated drop.

| Tile groups | Source patterns | Sprite slots in part 4 |
|---|---|---|
| Giant tick | 292–307 | 184–199 |
| Dot and Dot running | 308–315 | 200–207 |
| Tired tick | 316–319 | 208–211 |
| Pills, Blood ball and Heart collar | 320–323 | 212–215 |
| Vet sign | 324 | 71 |
| Aunt | 325–328 | 184–187 in the pharmacy |
| Tick stride | 329–330 | 71 and 212 in the clinic |

The [chapter renderer](../../../../romkit/examples/bernadete/cmd/clinic.go) loads the art into the lower sprite bank after each map change. Edit these groups in Tiles. The Sprites editor addresses only the first 256 patterns. On the clinic floor, the tick alternates its outside feet every four frames. The two foot patterns reuse the sign and pill slots. Slots 331–411 leave space for the scrolling header. Patterns 412–446 supply the pharmacy awnings and shelves, roadside trees and clinic monitors.

## Invisibility cloak

Select **Folded cloak** in **Sprites** to edit the reward that floats above the hill after the sorter falls. Patterns 88 and 89 form the 16 × 8 cloak and clasp in the **Friends** palette. Bernadete wears the translucent pose starting at pattern 24 when she passes the sensor.

## Warehouse roof

Patterns 256–291 add the metal stair treads, chimney masonry, steel roof, city skyline and sunset. The **Rooftop** and **Chimney** maps share the sunset colors. Pattern 86 uses a spare font slot to keep the moving plank within the 256 sprite patterns. Each platform uses three to six copies. The waving kitten at the summit uses **Dock paw**.

## Gramma

Select **Gramma** in **Sprites** to see her silver bun, glasses and pink dress. Her 16 × 16 pose uses patterns 82–85 in the **Friends** palette. These four slots sit in a gap in the font. Keep them reserved for her when adding punctuation. The game moves her down the loading dock ramp using the same walk as Grandpa and Uncle.

## Beetle patrol

Select **Beetle patrol** in **Sprites → Animations** to see the red shell and the wings in motion. **Beetle up** uses patterns 69–70 and **Beetle down** uses 73–74. Each pose joins two tiles side by side and lasts eight ticks. The beetle flies low enough for a running jump to clear it.

## Keeper walk

![The masked burglar swings his arms and strides with a gold sack over his shoulder.](keeper.gif)

The Cage Keeper wears a navy knit cap, black eye mask, striped shirt and gloves. His gold sack sits on the right so his head stays easy to spot during a seated attack.

Choose **Keeper walk** in **Sprites → Animations** to preview his approach. **Keeper** uses patterns 44–47. **Keeper step** keeps his hat and face and swaps the lower half for patterns 75–76. The game alternates the poses every 12 ticks and lifts him one pixel on the stride.

## Leaves and rope

In **Sprites → Animations**, select **Leaf volley**. **Leaves up** uses patterns 212–213 and **Leaves down** uses 214–215. Both poses pair a green leaf with a gold one. The animation changes every eight ticks as the pair travels across the orchard.

**Rope coil** uses patterns 210–211. The same two tiles float above the hill after the cloud falls and rise above Bernadete during the pickup.

## Spring boots

The **Spring boots** sprite uses two copies of pattern 79 in the **Friends** palette. Look beside the glint at pattern 78 on **Strawberry Lane**. The boots bob together in the center of the yard, then rise above Bernadete during the double jump instructions.

## Terrain

Patterns 140–143 form the grassy and metal slopes. **Boulder** joins patterns 147, 148, 149 and 151 in a square. The two **Ripples** tiles at 152–153 sit on top of shallow blue water at 154 and deep water at 144. The scrolling playfield adds these tiles when a phase starts. Each row of hazards repeats a sprite three times at Y 154, with the ground at Y 160. The garden uses pattern 65, the orchard uses 222 and the warehouse uses 223.

## Seated drop

The **Out of breath** sprite at patterns 248–251 bobs above a vulnerable boss. Blue drops trail the white puff. The splash reuses the bottom two tiles as Bernadete sinks. Press Button 2 during a jump to switch to **Seated drop** at patterns 252–255. Bernadete faces forward with arms out and boots raised. The pose stays visible through contact and the start of the bounce. The last two rows of the sheet show the drop between the two leap poses, reusing their existing patterns.
