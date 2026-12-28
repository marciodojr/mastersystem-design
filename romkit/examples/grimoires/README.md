# Grimoires of the Fallen Kingdom

Use the **arrow keys or D-pad** to explore the Forgotten Village. Walk north from the southern road, skirt the fountain and approach the red-roofed hall. Follow the western road to the page on its pedestal or take the eastern road to the rune-carved stone arch. Walk north through the arch to reach the cottage or follow the road below it to the east exit. The traveler can walk and turn. The village theme starts at the entrance. Walk north to hear the fountain fade in, then south to hear it fade out. Recover the page to hear its chime over the continuing theme.

![The Forgotten Village running in SMS Engine](../../../docs/images/forgotten-village.png)

## Open the village

From the repository root, work on a copy so edits leave the reference scene intact.

```sh
mkdir -p romkit/build
village=$(mktemp -d romkit/build/grimoires.XXXXXX)
cp -R romkit/examples/grimoires/cmd romkit/examples/grimoires/smsengine.json "$village/"
go run ./cmd/smsengine project open "$village"
```

Choose **Map → Project maps → forest** to inspect the second map. The western road opens at column 0, rows 15–17. Use the [east road](#walk-to-the-forest) to visit it in the game.

Choose **Map → Project maps → dungeon** to inspect the ruined chamber. The star marks the near edge of the broken floor. Toggle **Collision** to see the four blocked columns between the traveler and the tablet. [Enter the ruins](#enter-the-ruins) to try the route in play.

Choose **Map → Project maps → chamber** to inspect the curtain, aisle and stairs. Toggle scenery to see the mural and the passage on its right. Both are hidden at the start.

Choose **Map → Project maps → city** to inspect the fifth map. Toggle scenery to see the snow beneath the bell and bellringer. The [64 KiB cartridge](../../../docs/milestones/132-homeward-journey.md) includes both views.

Choose **Emulator → Build & Play**. See the [workspace guide](../../../docs/guides/smsengine-workspace.md) for desktop setup. For a display-free build from the original sources, run the following from the repository root.

```sh
mkdir -p romkit/build
go run ./cmd/smsengine-cli rom build -o romkit/build/grimoires.sms romkit/examples/grimoires/smsengine.json
```

The Go source and all 431 editable tile patterns, map cells and palettes are original contributions under the [repository license](../../../LICENSE). The manifest holds the editable art. See the [individual concept drawings and tile references](../../../docs/games/grimoires/art-direction.md) for character, object and room designs. The build regenerates binary exports locally.

The traveler’s cape flutters while standing and walking. It trails to the right when facing west.

![Cape flutter at the village entrance](../../../docs/images/grimoires-cape.gif)

The fountain cycles through four frames of spray and ripples in the ROM. The stone basin stays in place.

![Fountain animation in the village square](../../../docs/images/grimoires-fountain.gif)

The loose page floats above the pedestal in playback. The Map editor shows a fixed preview.

![The page floating above its pedestal](../../../docs/images/grimoires-page.gif)

## Animation studies

The [companion example](animations/example.py) creates a separate editable project using existing poses for Idle, four walking directions, Attack lunge and Bramble drift. See [Composing animations](../../../docs/guides/animation-workspace.md) for setup and controls. The village game keeps its original movement logic.

## First-time play

For a first playtest, give the player only the [controls and goal](../../../docs/milestones/132-player-card.md), not the walkthrough below. Start a fresh game. Both side quests are optional, and you can complete them on the same trip.

<details>
<summary>Scripted route times, not player targets</summary>

From startup to closing the keeper’s final line: **0:50** directly, **2:05** with the bell, **2:16** with the names, or **2:28** with both. The combined route takes a detour after one toll and comes back to finish the reply. Players initially missed Fire’s purpose and reported understanding it after the [clues were revised](../../../docs/milestones/138-journey.md#fire-feedback-and-revision). These [rehearsed runs](../../../docs/milestones/138-journey.md) include fixed waits, not time spent discovering clues.

</details>

## Play the three-room journey

Use the **D-pad** or **arrow keys** to walk. Tap a direction to face an object, **Z** (Button 1) to interact or advance dialogue and **X** (Button 2) to cast the selected spell. After learning [Wind](#recover-the-wind-page), hold **Z** while standing still away from an interaction to turn the page. Release the crossing direction when you enter a room.

1. **Village.** [Meet the keeper](#meet-the-keeper) north of the fountain. Visit the western pedestal to [learn Light](#learn-light). For the tablet-first route, walk east along the road below the arch without casting there.
2. **Forest.** [Clear the roots](#open-the-forest-trail) with Light. Continue east to the blue arch. Turn north at the single step and hold Up to [enter the ruins](#enter-the-ruins).
3. **Ruins.** Walk east to the star and [cast Light](#cross-the-broken-floor). Cross the stones and walk north between the torches to [read the tablet](#read-the-tablet). Press Z again to close it. Look just to its right for a [second page](#recover-the-wind-page).
4. **Return.** [Clear the crossing with Wind](#pass-the-dungeon-patrols) or wait for the bridge moth to pass. Optionally [look for the hidden chamber](#find-the-hidden-chamber). Leave through the west opening and walk south and west to the village. Speak to the keeper. If the gate is still dark, cast Light just below it and speak to the keeper again.
5. **Restart** in the emulator toolbar to begin with an empty inventory, the roots in place and the floor broken again.

## Meet the scribe

Look north of the east road for an old man in a red cap. Face him from either side or from below and press **Z**. You can also face north below the ivy-covered stone and press **Z**. He points out the missing names even before the ceremony.

Cast Light at the arch, then ask him again. The inscription and the list are separate clues. You can leave by any of the three road rows without speaking to him.

| Before the ceremony | After reading the arch |
|---|---|
| ![The ivy hides the last names](../../../docs/images/grimoires-scribe.png) | ![These names are from Velis](../../../docs/images/grimoires-scribe-velis.png) |

## Choose who hears the names

Bring [Fire](#recover-the-fire-page) home from the winter city. Select it **before** facing the stone: holding Z at a conversation starts talking instead of turning the page. Stand at (24, 13), face north and tap **X**. Fire clears the ivy, but only Light can read the arch.

Advance with **Z**. If the list points you back to the arch or the keeper, follow that clue, finish the keeper’s explanation, then speak to the scribe or read the stone again. You can also hear the explanation before burning the ivy.

Once a choice is fully visible, **Z** (Button 1) switches between the two answers. Release and press **X** (Button 2) to confirm. Press **Down** instead to leave undecided. Return to the list whenever you are ready.

<details>
<summary>What changes after choosing?</summary>

**Read aloud** sends the scribe to the west side of the hall. Stand at (14, 12) and face north to hear him. **Keep private** leaves him by the gate to help families individually. Ask the keeper how he feels about your choice. His account of Velis and the bellringer’s confession remain available.

| Read aloud | Keep private |
|---|---|
| ![The keeper and scribe at the hall](../../../docs/images/grimoires-names-public.png) | ![The scribe stays by the arch](../../../docs/images/grimoires-names-private.png) |

You can choose only once per game. Leaving the village or losing a life preserves the decision. Restarting clears it.

</details>

## Meet the bellringer

The bell hangs in a snowy city beyond the [mural room](#find-the-hidden-chamber). The castle has three towers, but only two still have roofs.

<details>
<summary>Find the city, talk to the bellringer and return</summary>

[Free the lady](#drive-out-the-demon) and [draw back the curtain](#draw-back-the-curtain) with Wind. When the last fold clears, listen for stone sliding and two rising notes. Watch the arch to the right of the mural light up from top to bottom. Walk right along the top edge of the carpet to (28, 13) and press **Up**. Release **Up** in the snow.

![A winding street, a ruined castle and the bellringer in the snowy plaza](../../../docs/games/grimoires/art/environments/winter-city/map.png)

From the south gate, walk nine steps north, nine east and one north. Face the bareheaded man from (24, 13) and tap **Z**. Release and tap again for each line. He tells you who is waiting for a reply and how to send it. You can [answer the bell](#answer-the-bell) now or come back later.

To return, follow the street south to the gap in the wall. Walk **Down** through it and release **Down** in the mural room. Walk left to the carpet and south to the stair. Press **Down** again at (15, 20) to enter the dungeon.

</details>

## Recover the Fire page

From the winter city's south gate, walk eight steps north and eleven west. Face north toward the brass-rimmed bowl at (4, 14). Press **Z** to take the page. It asks you to light the bowl and burn the ivy to reveal the names. Your current spell stays selected. It doesn't matter how many times the bell has rung.

Stand just below the bowl. Hold **Z** for about 0.4 seconds and release for each turn: **Light → Wind → Fire → Light**. Press **X** with Fire selected. The flames reveal the gate mark and stay lit when you leave. Wind scatters ash; Light lets you inspect the bowl. Neither can light it.

![The gate mark points back home](../../../docs/images/grimoires-fire-gate.png)

Back home, [face the ivy and cast Fire](#choose-who-hears-the-names). If you forget the target, ask the scribe. On the way there, Fire can also [burn through the bramble guard](#pass-the-bramble-guard).

To finish a half-answered bell, turn from Fire to Light, release, then turn to Wind. Walk east to the bell and cast once more. The brazier does not count as a toll.

## Answer the bell

You can ring the bell before or after talking to the bellringer. You can also finish the keeper’s story without touching the bell.

<details>
<summary>How to send the reply and find the bellringer</summary>

The lady rang once to ask if you made it home. The Wind page explains the answer. Two rings tell Velis you are safe.

1. After learning Wind, stand just below the bell on either half of the cut rope at (21, 13) or (22, 13). If you have Light selected, stand still and hold **Z** until the label changes to **Wind**. Release **Z**.
2. Tap **X**. Listen for a toll and look for one white star above the bell. It stays there until you answer, even if you leave the city or lose a life. If you talk to the bellringer now, he asks for one more ring.
3. Release **X** and tap it again after the gust ends. A second star appears and the bellringer walks south across the snow. Follow him, face north at (24, 16) and press **Z**. His first two lines explain the cut rope. Talk to him again to confirm that Velis knows you are safe.
4. Return through the south gate. Stand below the lady at (18, 15) or (19, 15), face north and press **Z** to hear her response.

Starting a new game clears both stars and returns the bellringer to the bell.

</details>

### Listen to the passage and the city

In **Sound → Editor**, preview **Passage** for the scrape and chime. Select **Winter City** to hear the descending melody and soft wind between phrases. Both are also in **Sound → Library → Browse** under **Grimoires**. In the game the ruins music returns as soon as you leave the snow.

### Change the bell sound

In a [working copy](#open-the-village), open **Sound → Editor** and select **Bell**. Select step 7. Change **Tone 2 → Period** from 214 to 428, press **Enter** and choose **Save**. Reopen the copy and check that the readout shows 261.4 Hz. Choose **Emulator → Build & Play** and [ring the bell](#answer-the-bell) to hear the lower note in each toll.

## Walk to the forest

From the starting position, walk up four cells to the road just south of the fountain. Hold Right past the arch and off the east edge. You can cross on any of the three road tiles at the edge. The traveler stops on the same row at the west end of the forest road. Release Right, then press it again to walk into the clearing. The trees block the way north after two steps from the entrance.

To return, follow the same road west and walk off the left edge on rows 15–17. Release Left when you arrive. You can make the trip before the ceremony or after learning Light. The book, collected page and revealed letters survive the trip. Restart clears your progress.

## Avoid the thorns

The hearts in the gold frame at the upper left show your health in all five rooms. You start with three full hearts. Stay on the forest road to pass safely. To try the detour, start at the west entrance on the middle row of the road. Walk six steps right and two down onto the orange spikes.

You lose one heart, hear a falling tone and blink for about two seconds. Step off the spikes while you blink. If you’re still on them when blinking ends, you lose another heart and start blinking again. Lost hearts stay empty across room changes.

## Lives and restart

The three gold diamonds below the hearts count your lives, including your current one. When the last heart empties, one diamond disappears. If any remain, you return to the west entrance of the forest or ruins with three full hearts. Release the direction you were holding to move again. Your quest progress stays intact.

After the third defeat, **YOU LOSE** appears. Release **Z** if you were holding it, then press **Z** (Button 1) to start again in the village. The new game restores all three lives, refills the hearts and resets the quest.

## Collect the healing fruit

Use Light to [clear the roots](#open-the-forest-trail). Follow the road toward the ruins, then head north through the grass just west of the stone arch. Look for the red fruit near the trees in the northeast clearing.

Walk onto the fruit with an empty heart to refill one heart and hear a rising chime. At full health the fruit stays where it is. Once collected, it stays gone even if you leave the forest or lose your last heart. Restart the game to bring it back.

## Pass the bramble guard

Watch the clearing from the road. A thorny guard patrols the grass just below the fruit, two rows north of the moth. To slip past without casting, wait for the moth to pass and walk straight up column 24, in line with the fruit. The guard turns back one tile short of that column.

![The traveler passes the moth with the guard to the west](../../../docs/images/grimoires-bramble.png)

Within three tiles of the guard, cast **Light** to stop it for about two seconds. The star flickers before it wakes. **Wind** pushes it away, but touching it still costs a heart. **Fire** burns the shell and sends the guard underground until you leave and return. The moth keeps flying.

## Pass the moth

A moth flies the full width of the clearing below the fruit. Touching it costs one heart and starts the same two seconds of protection as the thorns. Line up below the fruit, wait a step south of the flight path and cross just after the moth passes. Watch for it again on the way back.

With **Light** selected, stand three steps below the moth and press **X** when it flies near you. A star appears over the moth and it stops for about two seconds. Walk past while it’s still. When its wings start flashing, you have about half a second to get clear. Release X before casting again.

On a return trip, [Wind](#recover-the-wind-page) can push this moth sideways from up to six steps away. Watch for it turning back at the edge of the clearing.

## Open the forest trail

The road ends at tangled roots under a faded star. If you arrive with an empty book, return west and [learn Light](#learn-light). Walk east along the forest road until the roots stop you. Release Right and press **X** (Button 2). The star lights up and the roots give way to a road. Walk through to explore the eastern clearing. You can do this before or after reading the inscription at the village gate.

The passage stays open when you leave and come back. Restart restores the barrier. In **Map → Project maps → forest**, the **Collision** overlay shows the starting state. The two root cells at columns 12 and 13 on row 16 are Solid. The game changes them only for the current session.

## Enter the ruins

After clearing the roots, follow the road east and turn north at the blue arch. Hold **Up** through the single step at (28, 14). Release Up when you arrive facing east in the chamber.

Inside, listen for a low drone, wind and echoing drops. Cast Light to hear the spell take the place of a drop while the drone continues. You can preview the loop in **Sound → Ruins**.

To leave before or after solving the puzzle, walk back to the west opening at (0, 16) and hold **Left**. Release Left, then walk south to the forest road. The outdoor theme resumes in time and the roots stay clear on the way home.

## Find the hidden chamber

First [read the tablet](#read-the-tablet). The top of the carving between the two torches on the west side of the ruins now glows. Light cannot open the passage before you read the tablet. This detour is optional. The tablet and the gate can still be discovered in either order.

<details>
<summary>Reveal the route and return path</summary>

Back on the west side of the bridge, follow row 16 to column 7 and walk eleven steps north. At (7, 5), cast **Light** with **X**. Once the doorway lights up, press **Up** to enter and release it at the stair. The lady in blue greets you as soon as you arrive. The gold hem of the curtain stirs behind her.

Read the speaker’s name above each message. Tap **Z** (Button 1) once per page, releasing between presses. After the traveler replies, look to the lady’s right. A small demon appears there and threatens you. The lady speaks once more. Press **Z** after her warning to see the demon fly into her face.

The battle music begins when you dismiss the warning. Movement and spells resume after the transformation. **The stairs stay locked until you free the lady.**

</details>

## Drive out the demon

<details>
<summary>Survive the attacks and free the lady</summary>

1. When the lady vanishes, three black orbs fall. One targets the column where you stood. Move a step or two sideways once you see them.
2. Watch where she reappears. Her hair spreads into sharp points on both sides. Before the tips snap down, move at least three rows or four columns away from the center of her dress. The corners of the 7 × 5 area can hit you too.
3. After three attacks she shrinks. The demon bobs beside the pulsing star over her head. Get within three tiles, stop moving and tap **X** to cast **Light**. You have about two seconds. If you have Wind selected, stand still and hold **Z** to change spells.
4. Listen for a sharp impact and watch for three quick blinks to confirm a hit. Land one hit in each of three openings. If you miss, try again while the star is visible. When it fades, dodge three more attacks. Earlier hits still count. Losing a life restarts the fight on the stair with your spells intact.

On the third hit she returns to the center and the demon escapes. Press **Z** after she tells you about the bell. Press **Down** on the stair at (15, 20) to leave. She stays free when you return. Starting a new game resets the encounter.

[Watch the fight](../../../docs/milestones/129-drive-out-the-demon.md).

</details>

## Draw back the curtain

Watch the gold trim behind the rescued lady. The center lifts every few moments. If you left the loose page beside the tablet, you can [go back for it](#recover-the-wind-page) now. The lady will be safe when you return.

<details>
<summary>How to uncover the painting</summary>

Walk up the carpet until you reach its top edge, on row 13 at column 14, 15 or 16. Stop. If the label by the hearts reads **Light**, hold **Z** until it says **Wind**, then release. Tap **X** once. If you cast on the way up, release **X** and press it again at the top.

The [curtain opens](../../../docs/milestones/130-wind-mural.md) from the center. When the whole painting is visible, a chime announces the [passage to the winter city](#meet-the-bellringer) on the right. The mural and passage stay open if you leave or lose a life. Starting a new game closes both and brings back the demon.

</details>

## Cross the broken floor

Walk east to the glowing star at (12, 16). Press **X** (Button 2) on the star or one step north, south, east or west of it. Four blue stones appear across the gap as Light blooms. Walk right along the stones, then head north to the tablet between the torches.

You can walk back across the stones. Casting again leaves them in place, even if you leave the chamber and return. Restart restores the gap.

## Pass the dungeon patrols

Watch the moth flying up and down over the gap. It crosses the hidden bridge at (16, 16). After revealing the stones, wait for it to pass and walk east. A second moth flies across the approach to the tablet. With Light selected, press **X** near a moth to stun it for two seconds. Each cast stops one moth. The other keeps flying and can still hurt you. If both are in range, Light targets the tablet guard.

On your way back with [Wind](#recover-the-wind-page), stop at (20, 16), four steps east of the bridge moth. As it approaches the stones from the north, press **X** and walk west. The gust sends it back up the gap. If it is below the stones, the gust sends it south.

![Two green gusts as the traveler pushes the bridge guard north](../../../docs/images/grimoires-wind-bridge.png)

Wind reaches six steps in each direction and pushes one moth up to four steps along its path. Near the bridge it favors the bridge guard. Near the tablet it favors the moth flying across the room. **A gust wakes a stunned moth.** It keeps flying and can hurt you right away.

Both patrols pause while you read. Watch them again before walking south. If you lose a life and still have one left, the stones stay in place and you keep your discoveries.

## Read the tablet

Stand directly below the tablet at (24, 10), face north and press **Z** (Button 1). Release and press again to close the message. You can read it as often as you like.

Walk south to the stones and return west through the forest. In the village, go north through the arch and turn west toward the hall. Face the keeper and press **Z**. Release and press again for the second line, then once more to close it.

You can read the tablet and reveal the gate inscription in either order. If the keeper sends you to the east gate, cast Light there and come back for the rest of the story. Restart clears both discoveries.

## Recover the Wind page

Read the tablet and close the message. A loose page lies between the tablet and the right torch. Move one step right, face north at (25, 10) and press **Z**. Read both lines, releasing and pressing **Z** again each time. You can come back for this page later. The page describes a bell signal you can use later.

The spell name appears beside your hearts. **Light** stays selected. Stand still with nothing to examine and hold **Z** for about 0.4 seconds to turn to **Wind**. Release before turning again. Once you have [Fire](#recover-the-fire-page), it comes after Wind. Press **X** for a pair of green curls and a short rush of air. Wait for the cast to finish before pressing again.

![Two green curls sweep out from the traveler in the ruins](../../../docs/images/grimoires-wind.png)

Use Light for the roots, stones, hidden passage and village inscription. Your pages and selection survive room changes and lost lives. Restarting clears them.

## Meet the keeper

Walk around the fountain to the red-roofed hall. Stand below the white-haired keeper in front of the doorway. Your feet should be at column 16, row 11. Tap Up to face north, then press **Z** (Button 1). Release and press again to receive the grimoire. A third press closes the message. Talk again for a clue about the loose page. Reset starts a new session.

## Learn Light

1. From the hall, walk down the left side of the fountain. Follow the road west to the pedestal. Stand just below it, face north and press **Z** (Button 1). If you came before the ceremony, the page stays there and gives a clue.
2. With the book, the page vanishes and a chime plays. Press **Z** twice more, releasing between presses, to read the instructions and close the message.
3. Follow the road below the fountain to the eastern arch. Stand in front of the opening and tap **X** (Button 2). A rising chime accompanies the star and two sparks. Wait for the 24-frame animation to finish (about 0.4 seconds), then press **X** again to recast. Holding the button or tapping early won’t queue a spell. At the gate, the letters appear one at a time.
4. Close the message with **Z**. Walk north through the gate, turn west and return to the keeper. Face north and press **Z** to learn why the name disappeared.

![Light blooming above the traveler beside the pedestal](../../../docs/images/grimoires-cast.gif)

<details>
<summary>Show the revealed inscription</summary>

![The illuminated arch and the name of the fourth kingdom](../../../docs/images/grimoires-light.png)

</details>

![The keeper offers the traveler a grimoire](../../../docs/images/grimoires-keeper.png)

## Change the route

Use a working copy and zero-based coordinates. In **Map → Entities**, place the Traveler spawn at row 20, column 17, two cells east of its original position. In **Env. → Paint**, mark row 19, column 17 Solid. Choose **Save**, reopen the copy, then **Build & Play**. Up turns the traveler toward the hall but the new wall blocks the step. Move left once and then up to pass it.

The [movement notes](../../../docs/milestones/70-village-exploration.md#movement-and-artwork) describe the pose order and collision cell.

[Original concept](../../../docs/games/grimoires/concept.md) · [Full game design and progress across releases](../../../docs/games/grimoires/game-design.md) · Includes story spoilers.

## Opening design

Every child at the ceremony receives a book. Yours has been scraped clean. The keeper insists the village has always belonged to three kingdoms, but one loose page remembers a fourth.

| Action | Result |
|---|---|
| Walk north with the D-pad | Find the keeper at the hall. The fountain splits the approach into two paths. |
| Face the keeper and press Button 1 | Receive the book and learn where to search. |
| Examine the loose page with Button 1 | Learn Light. Finding it early leaves it in place until the ceremony. |
| Cast Light with Button 2 at the east gate | Read the missing kingdom’s name. |
| Return to the keeper | A new answer ends the opening. Reset clears the quest. |

## Engine requirements log

| Capability | Current evidence or next check |
|---|---|
| Two palettes on one map | The hall and cottages reuse roof tiles. The map selects their colors. The [village test](../../../internal/romkit/rombuild/grimoires_test.go) compares every pixel after boot. |
| Walking and collision | The replay verifies a moved spawn, a new wall and the detour. The gate and the traveler share slot 1. |
| Music and ambience | Use the cartridge’s four PSG channels to play a looping theme and fountain sound together. Check that a chime can interrupt a channel without restarting the theme. |
| Dialogue and quest state | The [ceremony replay](../../../docs/milestones/72-keeper.md) checks button holds, repeat visits and map restoration. |
| Light | The [spell replay](../../../docs/milestones/73-first-spell.md) checks the pickup and spell sounds, cooldown, gate lettering and reset. Edit the cast in **Sound → Light** and the miniboss impact in **Sound → Light Hit**. |

## Tutorial outline

1. **Start a cartridge.** In a copy, change color index 10 in **Village daylight**, save and rebuild. Compare the hall roof with the cottages. Their shared pattern stays intact while **Slate roofs** keeps the cottages blue.
2. **Walk the village.** Move a wall and replay the route around the fountain.
3. **Score the village.** In your copy, open **Sound → Village**, change the first melody note, save and reopen the project. Choose **Emulator → Build & Play** and walk into and out of earshot of the fountain. Listen for the melody to keep time.
4. **Meet the keeper.** Compare the first conversation and the return visit.
5. **Reveal the inscription.** Teach Light and show how the gate responds.
6. **Replay the opening.** Trace a missed cue from controller input to a visible change.

All six lessons use the current cartridge. Follow the [step-by-step rehearsals](../../../docs/guides/grimoires-opening.md) for clean copies, expected results and the full controller route.
