# Tidewatch

**Game design for the [v1.27.0 tutorial](../../roadmaps/v1.27.0.md).** The fleet is coming home through fog. Every ship needs the lighthouse to find the harbor. As the tide recedes, creatures march along exposed causeways to put out the light. Hold each shore for ten waves.

[Play the first wave](../../../romkit/examples/tidewatch/README.md) or check its [measured limits](../../milestones/168-lantern-pier.md). The [campaign lesson](../../guides/tidewatch/06-fleet.md) includes the full wave chart, boss cues and two builds per shore.

## Play one wave

See the next group and its route before spending coins. Move between marked pads and the shop with the D-pad. Button 1 opens a menu or confirms a choice. Button 2 backs out or undoes a placement. From **START** in refit, press **Right** to open the pack. Leave with Button 2 and press Button 1 to send the wave. Keyboard players use the arrows, **Z** and **X**.

Towers fire automatically. During a wave, Buttons 1 and 2 use the corresponding supply slots. Kills pay coins. A leak costs beacon health. If the light goes out, retry from the planning phase before that wave. Restore the health, coins, towers, items and shop offers from before the purchases so the player can try a different plan. A shore starts with a fresh budget. Finishing a shore lights the next beacon on the fleet's chart.

**First experiment.** Place a Bolt beside a straight stretch. Watch the last Skitter leave its range. Retry with the same money and place the Bolt inside a bend where it can fire on both legs. The extra shot saves the light. Later, face a choice between piercing a packed line and breaking a single crab's shell.

## Towers and upgrades

Each tower has two exclusive branches. Buying the first upgrade commits that tower to a branch and unlocks its second upgrade. Six towers × two branches × two purchases gives **24 upgrades**, excluding the base towers. A sale frees the pad and displays the refund before confirmation.

| Base tower | First branch, in purchase order | Second branch, in purchase order |
|---|---|---|
| Bolt fires at the leader | **Pierce** hits a second target in line. **Skewer** carries the shot through the whole line. | **Chisel** strips armor. **Breach** makes a stripped enemy vulnerable to allies. |
| Mortar bursts over a cluster | **Wide shell** expands the blast. **Aftershock** repeats it after a delay. | **Ember** scorches a cell. **Fire trail** spreads the burn down the path. |
| Frost slows one walker | **Deep chill** strengthens the slow. **Freeze** briefly stops a chilled walker. | **Mist** slows neighbors. **Cold front** leaves a slowing patch behind. |
| Coil arcs between two enemies | **Relay** adds a jump. **Fork** sends the final arc to two targets. | **Charge** stores power while idle. **Surge** spends it to interrupt a healer. |
| Flare reveals hidden enemies and hits fliers | **Searchlight** widens detection. **Mark** keeps targets visible after they leave. | **Sky shot** bursts among fliers. **Grounding** lets ground towers hit survivors. |
| Drum speeds nearby towers | **Cadence** shortens the beat. **Double time** grants an extra shot on every fourth beat. | **Ward** blocks one jam. **Echo** passes protection to the next pad. |

Show a distinct badge for each branch and a second pip for its final purchase. Preview the price and the resulting change together. A player should be able to tell which Bolt they bought with the sound off.

## Items

Offer **18 items** in a fixed shop rotation. Show the next offer so a reader can plan a second attempt. Each map introduces two items from each row and keeps earlier items available. Teach one of each kind with a small inventory.

| Kind | Six choices and their effects |
|---|---|
| Supplies · two pack slots, one use each | **Oil** restores beacon health. **Net** holds a group. **Flare pot** reveals a lane. **Mine** blasts the next walker. **Horn** interrupts a cast. **Spare fuse** clears a jam. |
| Fittings · one per tower, movable between waves | **Lens** extends range. **Spring** shortens reload. **Compass** targets the strongest enemy. **Hook** pulls the first walker back one cell per wave. **Copper wire** adds a chain hit. **Salt tip** prevents healing. |
| Charms · one active for the shore | **Purse** pays interest on saved coins. **Anchor** forgives the first leak. **Shell** reduces boss damage to the beacon. **Medal** raises sale refunds. **Chart** reveals the next two waves. **Lantern** boosts towers near the beacon. |

For the shop exercise, offer a Net and a Lens at the same price. The Net can stop a swarm immediately. A Lens on the bend may earn an extra shot every wave. Have the reader replay the encounter and compare health and coins. In the [practice shop](../../guides/tidewatch/05-items.md), each offer costs two coins. Moving a fitting is free. Replacing an item or selling its tower discards it. A tower carried into a new wave sells for one coin less unless you wear the Medal. Selling and rebuying must never create coins or refill a used effect.

## Enemies and campaign

Each shore introduces four regular enemies and one boss. Preview new enemies alone before mixing them with earlier groups. Waves 1–4 teach the four threats, 5–8 combine them, 9 rehearses the counter and 10 brings the boss. A mixed wave sends its two groups in sequence with no break for shopping. The second group appears under **THEN** during planning. That gives **12 regular enemy types and three bosses across 30 waves**.

| Shore | Four new threats and counters | Wave 10 |
|---|---|---|
| Lantern Pier · one winding path | **Skitter** sprints past short ranges. Cover the bend. **Barnacle** packs into groups vulnerable to splash. **Shellback** shrugs off light hits until Chisel cracks it. **Broodpod** splits on defeat, so leave a second line of fire. | **Harbor Crab** raises a claw before shielding its front. Use the bend to catch its flank or strip the shell. |
| Twin Locks · two routes merge | **Ray** flies over the bend. Aim a Flare at its shortcut. **Inkling** hides until revealed. **Mender** heals the leader until interrupted. **Courier** accelerates on an empty lane, so cover both approaches. | **Ink Queen** darkens one lock before sending a hidden escort. Follow the ripple and reveal that lane. |
| Storm Steps · the tide switches routes between waves | **Jammer** silences a nearby tower after a windup. Use Ward or a fuse. **Burrower** resurfaces at a marked exit. Cover the exit. **Leech** steals coins on a leak. Hold it with a Net. **Conductor** links nearby shields. Break the group with Frost. | **Storm Eel** lights the pads it will jam, then calls fliers. Protect the marked Flare or save a fuse for the attack. |

## Change the opening

In [Lesson 7](../../guides/tidewatch/07-opening.md), the player controls the time between entries by choosing how far the lead Skitter walks before the next one can follow. Compare a gap of 20 pixels with 40 on PIER 01. Leave the rest of the route and the three bosses unchanged. Raise Pierce from one coin to two and use the same price for buying and reselling it, including when the player adds Skewer. [The two settings](../../../romkit/examples/tidewatch/starter/cmd/opening.go) live in a project copy so the player can switch between designs.

## Fit the busiest wave

Keep the full catalog available over a campaign. Measure the simultaneous load separately. Use the [32 × 24 background](../../concepts/16-tiles-palettes.md) for roads, pads, towers and the HUD. Reuse tile groups for item icons, branch badges and damage states. Give moving threats priority over decorative impact effects.

The prototype must test a full row of enemies together with the cursor, a boss and projectiles. Count every sprite part against [64 slots and eight per scanline](../../concepts/00-mastersystem-overview.md). Fit active patterns within the kit's 448 slots and check the sprite pattern range. Stagger spawns and draw effects on background cells if necessary. Reserve space for splits before spawning a Broodpod.

Record ROM layout, free bytes, RAM, stack, peak pattern use, sprite counts, frame timing and video writes. Compare identical input routes with effects enabled and suppressed. The same creatures must take damage and the same coins must be awarded. Keep combat state separate from what gets drawn, following the [game and emulator boundaries](../../architecture.md).
