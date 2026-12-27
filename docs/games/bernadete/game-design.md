# Bernadete's Adventures

[Play or edit the example](../../../romkit/examples/bernadete/README.md) · [Release roadmap](../../roadmaps/v1.23.0.md) · [Engine roadmaps](../../roadmap.md)

A side-scrolling rescue game for one player on the Master System. Bernadete follows a trail of strawberries through the town where she was born. Each adventure starts with a different question. How do you get an injured dog out of a locked cage? How do you get a frightened chicken down from a tree? Who is still inside the warehouse after the first meow? Can you get Aunt’s stray dog to the vet?

## The opening and the ending

Bernadete's mother escapes the big city by bus. In a small town she finds a home, and Bernadete is born. Years later Grandpa needs help. A man has locked an injured dog in a cage.

The opening panels show Mother with the bus, then with a cradle. The garden then appears with Bernadete at the entrance and Grandpa on the first hill. Grandpa explains that an injured dog is locked in a cage and asks for bandages. Release Button 2 and press it again. Grandpa walks down the hill, passes behind Bernadete and exits to the left. Movement and hazards start when he leaves. Retrying the garden skips this greeting.

After the last rescue the family gathers outside the house. The puppy wags his tail, the hen flaps and Dot trots beside Bernadete. Mother and the kittens watch from the windows. The final score stays visible until the player chooses to play again. [Cover and animated poses](art/README.md)

## Twelve phases

Each part has three scrolling phases. The third ends in a boss encounter and a hands-on rescue. Each boss unlocks equipment for the rescue. Finishing the rescue earns the phase points. A boss is never the animal in trouble.

| Phase | Place | What Bernadete does |
|---|---|---|
| 1–1 | Grandpa's garden | Follow Grandpa's directions and fetch the bandages. The first low obstacle teaches jumping. |
| 1–2 | The back lane | Follow the barking past the yard gates and recover the cage key. |
| 1–3 | The locked yard | Get past the man holding the injured dog in a cage. Open the cage with Grandpa and dress the dog's wound. |
| 2–1 | Uncle's farm | Meet Uncle on the farm. After he walks away, double jump to reach a sack of grain. |
| 2–2 | The orchard | Climb to the marker at the fork. Reaching it awards 500 points, plays the goal chime and starts 2–3 automatically. |
| 2–3 | The treetop | Jump the leaves, collect the rope and feed the chicken. Lower her safely to Uncle. |
| 3–1 | The loading dock | Meet Gramma on the ramp. Use the rope to reach the high platform. Take the stairs to the roof. |
| 3–2 | The warehouse roof | Jump over the chimneys and gaps. Climb ten platforms to rescue the first cat at the top of the tall chimney. |
| 3–3 | The sorting floor | Stop the machine, slip past the last sensor and carry the second cat out. Both cats must be safe before Bernadete can help Aunt. |
| 4–1 | The pharmacy | Aunt has taken in a black stray with white markings. Her name is Dot. Collect three pills beyond the last water crossing. Jump from the hill for the high one. |
| 4–2 | The road to the vet | Dot follows Bernadete through the trees. Cross the water, dodge beetles and jump over the rocks together. Press Button 2 at the clinic sign. |
| 4–3 | The clinic | Defeat the giant tick. Collect the heart collar, then take Dot home to the family. |

## Terrain

The view stays level on single jumps, low double jumps and hit reactions. On a high double jump, the camera starts moving 56 pixels above takeoff. It rises in two-pixel steps, up to six pixels in total, and settles as Bernadete comes down. The landing area stays visible. The score, hearts and objective stay in place. Climbing to the next section of the chimney still moves the view after landing.

The eleven ground-level phases each have two water crossings with a low and a high platform on the approach. Bernadete can walk beneath a platform, jump through it and land on it from above. A running jump from the bank clears the water, so the platform route is optional. The boss rooms stay dry and walkable from edge to edge.

Bernadete follows the slopes as she walks. Grassy hills give way to metal ramps inside the warehouse. In phases 1–2, 2–2 and 4–2 a boulder blocks the top of each slope. Jump onto it or clear it in one leap.

The road to the vet leaves room for Dot to run beside Bernadete. The other ground-level phases have two short rows of hazards. Three yellow spikes rise from the turf in the garden. The orchard has red brambles and the warehouse has gears. The lower two pixels sit below the surface. Jump over the whole row or use the platforms above it.

Two red beetles patrol each phase. On the rooftop, one waits beyond each gap. Each flies back and forth over 20 pixels in 80 frames. Jump over a beetle or use a seated drop to pass through a platform and hit it from above. One hit sends Bernadete bouncing up and clears the beetle until the phase restarts. Other contact costs a heart. Beetles stay out of the boss rooms.

### Warehouse roof

Button 2 attaches the rope to the hook at the end of 3–1. A separate press on the platform sends Bernadete up the stairs and awards the phase goal. The first cat waits on the roof in 3–2.

The brick chimneys have solid sides and walkable tops. The first gap spans 40 pixels. A running jump covers 64 pixels, so the 80-pixel gap needs a double jump. A fall costs one life and a retry starts at the beginning of the roof.

At the tall chimney the view follows the climb. Ten platforms alternate between rises of 32 and 56 pixels. The widths range from 24 to 48 pixels. Two successive rises total 88 pixels, higher than the maximum double jump. A missed landing can drop Bernadete onto an earlier platform. The counter tracks her position. At the top, Button 2 rescues the waving kitten. The message about the second cat appears over the chimney.

## Bosses and rewards

The end of each third phase doubles as the arena. The camera settles after the last water crossing. As soon as Bernadete lands on the far bank and reaches the entrance, a bridge covers the gap. The hill or ramp stays underfoot.

Bernadete walks right as the keeper steps left, the wind floats closer, the sorter rolls forward or the tick crawls toward her. Each moves two tiles over 48 frames. They stop to speak. Their lines appear above them while the boss theme plays. Release Button 2 and press it again to start combat. The first attack waits until the text clears.

Each boss needs **three hits**. Both edges of the arena stay in view, even during a high double jump. Bernadete can walk from edge to edge in every arena. After the attack, a puff of breath with blue droplets bobs above the vulnerable target for 150 frames.

Press Button 2 in midair to stop rising and drop in a seated pose. A hit counts when Bernadete descends across the top edge of a vulnerable target, with her center within nine pixels of its center. The keeper and switch are 16 pixels tall. The keeper rises one pixel as he breathes. The resting cloud floats with its top 34 pixels above the ground. An ordinary landing, side contact or a grounded press leaves the counter unchanged.

A hit closes the opening immediately. Bernadete bounces as the counter advances and sparks fly for 18 frames. An expired opening repeats the attack and keeps earlier hits. Losing a life clears the current fight's hits. Equipment survives retries.

- **The cage keeper** guards a yard with two low platforms and a higher one between the trees. Jump up through them or run underneath. He blinks when hit. On the third hit he leaps toward the center, drops through the floor and leaves his spring boots behind. The boots float between the low platforms until Bernadete touches them. Keep the yard in view while the boots rise above her and the double jump instructions appear over the trees. After the five-second fanfare, double jump onto the ledge under the cage.
- **The North Wind** flies from right to left and back three times. It dips at each edge and throws a pair of leaves horizontally. Each pass takes 112 frames and the leaves cross in 56. Touching the attacking cloud or the leaves costs one heart. When the sixth volley clears, the cloud rests on the right. Drop onto it once, then dodge three more round trips for another opening. On the third hit the cloud leaps toward the center and falls through the floor. Walk into the floating rope on the hill. The fanfare plays in the orchard. When the branches appear, the brown hen flaps on the upper one while Bernadete climbs. Use the rope to lower her and later to climb at warehouse hooks.
- **The runaway sorter** sends crates down the belt in pairs. Jump over both, then drop onto the exposed switch on the right. On the third hit the machine jumps to the center, drops through the floor and leaves a floating cloak on the hill. Walk into the cloak to collect it. The second cat waits in view beyond the sensor. Press Button 2 on the ground to turn invisible, cross the beam and press Button 2 beside the cat. Bernadete takes off the cloak and stands beside the cat. Keep the thank-you above them until a fresh press brings Bernadete to the pharmacy.
- **The giant tick** fires from the right, walks over the hill to fire from the left, then returns to the right for a third volley. Each volley sends five blood balls out from the tick. Two travel horizontally at four pixels per frame, two travel diagonally up at two pixels per axis and one rises straight up. Jump the low shots and double jump over the tick as it crosses the room. The tick itself hurts on contact while attacking. After each set, it shrinks from 32 × 32 to 16 × 16 and shows the puff. Land a seated drop on top. The third hit sends the tick through the floor and leaves Dot's collar on the hill. Collect it and press Button 2 beside Dot. Her recovery message stays over the clinic until a fresh press opens the reunion.

### The keeper’s pattern

The keeper moves two pixels per frame during charges and jumps. A full crossing takes 112 frames.

1. Charge from the right side to the left.
2. Jump right and jump again in midair.
3. Charge back to the center and jump left.
4. Charge right.
5. Jump left and jump again in midair.
6. Charge right again.
7. Stop on the right to catch his breath. Drop onto his head while the puff is visible.

## Two-button controls

| Input | Use |
|---|---|
| Left and Right | Walk, turn back for a berry or line up a jump. The camera follows Bernadete and stops at each end of the phase. |
| Button 1 (Z) | Press to jump. With spring boots, press again in midair to double jump. |
| Button 2 (X) | Advance dialogue with each press. Press in midair for a seated drop. On a surface, follow the hint at a person, goal, hook or sensor. |

A jump rises 40 pixels and takes 32 frames to return to the same level. Bernadete eases into the peak and stays there for three frames. Tapping and holding give the same jump. Jumping again at the crest reaches 80 pixels from the ground. Landing restores the double jump. Holding the button never starts another jump.

Frame every dialogue with the same beige lines above and below the text. Story panels have three centered lines. On the map, fit the borders to the number of lines and keep the score and current objective visible above them. Use the same borders for the spring boots and rope messages. Conversations and the reunion wait for a fresh press of Button 2 without showing a continue prompt.

After the dog leaves the cage, keep the camera on the yard. Bernadete stays on the ledge and the dog wags his tail beside Grandpa. The rescue message replaces the cage hint. Grandpa reassures Bernadete that the dog is safe. The next press takes her to the farm.

Uncle waits on the first hill in phase 2–1. He tells Bernadete that his hen is up a tree. Release Button 2 and press it again to finish the exchange. Uncle walks down the hill, passes behind Bernadete and leaves through the left edge. Movement and hazards start once he is offscreen. A retry starts directly on the farm without repeating the conversation.

Keep the camera on the orchard when Bernadete feeds the hen. The feeding message appears below the upper branch while the hen flaps. Dismiss it with Button 2, then press again to lower the basket. Bernadete stays on the branch as Uncle catches the hen. His thank-you appears over the same trees. A fresh press takes Bernadete to the loading dock in phase 3–1.

Gramma introduces the cats on the loading dock. She asks for help and explains that someone left two cats alone inside the warehouse. A fresh press of Button 2 ends the conversation. Gramma walks down the ramp and off the left edge before the patrol starts. Retrying the dock skips her greeting.

Use a different pose for jumping, hanging and hiding. Keep Bernadete's outline visible to the player while she is invisible to the sensor. Show the phase, hearts, score and remaining lives above the moving scenery. Use shape and motion as well as color to signal danger.

## Score and retries

Strawberries, bandages, the cage key and grain float two tiles (16 pixels) above their original positions. They rise and fall three pixels on either side over a 128-frame cycle. The strawberry collision check follows the sprite. Stand by the other items and use Button 2 to take them at any point in the cycle.

For the bandages, key and grain, award the goal points immediately. Show the item rising over Bernadete with two glints and play **Found it** once. Keep the map visible for all 300 frames, ignore input and start the next phase automatically. Touch the three floating pills in any order. The first two chime and advance the counter. The third completes the goal and plays the fanfare. The boots, rope, cloak and collar play the same fanfare and show their instructions over the current map. After each pickup, leave Bernadete in control so she can reach the animal. Losing a life after a pickup keeps the reward and skips the defeated boss.

Every **1,000 points** earns one extra-life item. The example starts with three lives, three optional strawberries per phase worth 100 points each, and 500 points for completing each phase goal. Apply the item immediately and show the life count increase. No separate pickup can fall offscreen.

Keep the running score. Award the difference in whole thousands before and after each increase. Going from 500 to 1,000 awards one life. Going from 1,900 to 2,400 awards another and leaves 400 toward the next. The twelve goals alone total 6,000 points. All 36 berries bring the total to 9,600 and nine extra lives.

Each life starts with three hearts. Spikes, brambles, gears, enemy hits and the sensor alarm each take one heart. Bernadete hops back against her direction of travel and blinks. The blink protects her against another hit. With hearts left, she stays in the fight and keeps her hits on the boss.

Water costs a whole life, even during recovery. Walking off a bank, landing short or falling from a platform all trigger the same splash. Bernadete sinks below the foam.

After a splash, a fall through the roof or the loss of the third heart, spend one life. Update the life count and freeze the current playfield at the end of the recoil, fall or splash. Ignore input for two seconds. Play **Life lost** during the first second and mute the music during the second. With lives left, replace the hint in the status bar with **PRESS 1 OR 2 TO RESTART**. Keep the playfield frozen and the music muted until a fresh press of either button. Return Bernadete to the start of the current phase with three hearts. The restart press must not trigger a jump or action. Keep the score, collected berries, completed goals, rescued animals and earned abilities. Reset the active obstacle. A repeated action, a held button or a retry cannot pay twice. After the final life, show Game Over only when the pause ends. A fresh press of either button starts a new game and clears the whole run.

## Music

**Berry Lane** carries the opening into Grandpa's garden. The chicken's **Branch Hop** groups notes in threes for the climb. In the warehouse, **Soft Paws** alternates long and short steps, with gaps in the melody for the cats' quiet hiding places. **Stand Fast** takes over when a boss appears. The area tune returns when the boss falls or the player retries. **Berry Lane** returns when Bernadete meets Aunt. **Home Again** recasts the opening melody as a slower waltz when Dot is safe.

Strawberries, the first two pills and eight story goals share a short rising chime. The bandages, key, spring boots, grain, rope, cloak, third pill and collar share the discovery fanfare. A falling tone signals damage to Bernadete. A low impact followed by a rising tone confirms a successful hit on a beetle or boss. Keep the score, prompts and rewards visible so a player can complete every rescue with the sound off. [Listen to or edit the five loops](../../../romkit/examples/bernadete/README.md#listen-to-the-soundtrack).

## What the example teaches

The [editable example](../../../romkit/examples/bernadete/README.md#edit-the-example) uses one version 3 workspace. Change a sky pixel and move the first row of spikes. Then trace one strawberry from its world position through camera movement, collision, scoring, a retry and the life counter.

The Go ROM owns level rules, story, powers and score. The [Go ROM API](../../../romkit/sms/sms.go) supplies hardware operations. The [machine](../../architecture.md) owns time. The [roadmap](../../roadmaps/v1.23.0.md) tracks the scrolling work and the evidence required before calling the game complete.
