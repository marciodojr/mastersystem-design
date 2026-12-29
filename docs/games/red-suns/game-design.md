# Escape the Red Suns

[SMS Engine tutorial roadmap](../../roadmaps/v1.24.0.md) · [All roadmaps](../../roadmap.md)

**Game design for v1.24.0.** [Lesson 5](../../guides/red-suns/05-entities.md) takes the astronaut from Earth through all three planets and back. [Lesson 6](../../guides/red-suns/06-sounds.md) adds the five sound effects. [Play the game](../../../romkit/examples/redsuns/README.md#escape-all-three-planets) or follow the [course](../../guides/red-suns/README.md) to build it.

An astronaut leaves Earth in a rocket. A wormhole throws him into another galaxy, where two red suns orbit each other. Both are about to explode. The rocket has enough range for one short hop at a time, and every world he can reach is the next one the blast will destroy.

On the first landing, a ration pack glints beside a gap in a basalt ridge. Through the gap he can see an oxygen tank. An alien keeps crossing the path between them. Should he wait for it to pass or take the long way round the ridge? On the way back, the last light on his display starts to blink.

## One landing, one escape

1. **Land.** Start at the lit hatch below the rocket. The top of the screen shows both suns, six lights counting down to the blast and two empty cargo outlines. Start the clock when the player gains control.
2. **Restock.** Touch a food pack and an oxygen cylinder in either order. Each disappears once and fills its matching outline. The food sustains the astronaut on the flight and the cylinder supplies the cabin. Both are needed for launch. Only the blast has a countdown.
3. **Evade.** Watch each alien turn at the ends of its patrol. Use gaps in the rock, bridge approaches and sheltered paths to get past. There is no combat. The astronaut's boots determine which cell he occupies. His helmet can overlap the edge of a ridge.
4. **Launch.** Return to the hatch and press Button 1. If anything is missing, blink the empty outline and keep playing. With both supplies aboard, lift off, consume the cargo and show the blast swallowing the planet below. The next landing starts with empty outlines and a full clock.
5. **Retry.** Contact with an alien or the arrival of the blast ends the attempt. Show the cause. A fresh press of Button 1 restores that planet's supplies, hatch position, patrols and clock. Keep earlier escapes.

After the last launch, the suns erupt together. Their light outlines the wormhole just long enough for the rocket to slip through. End on the same view of Earth as the opening, this time with the rocket approaching. A fresh press starts a new journey. Use short transitions for Earth, the wormhole and the destruction of each world. Every playable map represents a different planet.

### Controls and timing

| [Player 1 input](../../user-manual.md#controls) | Action |
|---|---|
| D-pad or arrow keys | Walk one cell at a time in four directions. Hold to keep walking. Turn to face left or right with each horizontal step. Keep that facing when standing still or moving vertically. |
| Button 1 or `Z` | Start, launch at the hatch, retry after a loss or begin again after the ending. Release and press again for each action. |

Start with eight frames per cell for the astronaut and sixteen for a patrolling alien. Each alien starts at the first endpoint, reverses at the second and repeats without pausing. Count six intervals of 300 emulated frames, roughly 30 seconds total at NTSC speed. As the last light starts blinking, sound one warning. Stop the clock during transitions and retries. Resolve contact or an expired clock before accepting a launch on the same frame. Test crossing an alien head-on as well as stepping into its cell.

## Three planet maps

Use one 32 × 24 room per planet. Coordinates are zero-based **(column, row)** from the upper left. Reserve rows 0–3 for the sky and instruments. Make the whole backdrop solid, including rows 4 and 23 and columns 0 and 31. Give each planet its own [shoreline and landmarks](../../guides/red-suns/03-terrain.md). Center a solid 3 × 3 rocket immediately above the walkable hatch. The hatch is also the player spawn.

| Planet and room | Hatch | Food | Oxygen | Route to try |
|---|---|---|---|---|
| Cinder · `main` | (4,14) | (8,9) | (25,9) | Take the gap on the way out. Return below the ridge to avoid the patrol. |
| Shoal · `room2` | (4,20) | (27,18) | (7,7) | Take the west bridge to oxygen first. Cross the north bank and return by the east bridge for food. |
| Shard · `room3` | (4,14) | (27,8) | (15,18) | Take the lower gaps to oxygen. Pass behind the second alien, collect food and return through the upper gaps. |

### Cinder

A river of lava eats into the east bank of a basalt island. Four glowing calderas break up the dark rock. The astronaut can cut through the gap at (15,9) or take the longer path below the ridge. One alien patrols from (18,6) to (18,15). Row 19 stays clear for the return trip.

The diagram shows walkable ground (`.`), barriers (`#`), rocket (`R`), hatch (`H`), food (`F`) and oxygen (`O`). The alien starts at `A` and follows `|` down and back. Leave the patrol cells walkable. The [complete game](../../../romkit/examples/redsuns/README.md#escape-all-three-planets) opens on Earth. This island is the first landing after the wormhole.

```text
   00000000001111111111222222222233
   01234567890123456789012345678901
04 ################################
05 ####.........###.....###....####
06 ###..####......#..A..##......###
07 ##...####......#..|.####......##
08 ##.............#..|.####......##
09 ####....F.........|......O....##
10 #####..........#..|.........####
11 ##.RRR.........#..|##......#####
12 #..RRR.........#..|###.......###
13 #..RRR.........#..|####........#
14 #...H..........#..|####........#
15 ##.......####..#..|.##........##
16 ###......####..#.............###
17 ###............#.....####...####
18 ###............#.....####....###
19 ##...........................###
20 ##..........###............#####
21 ###......########........#######
22 #####...###########....#########
23 ################################
```

### Shoal

White surf outlines two golden islands. The palm islets sit out in deep water. Two narrow bridges at columns 7 and 24 cross the channel on rows 12–14. One alien patrols from (5,11) to (12,11), the other from (21,15) to (28,15). Wait on a bridge until its far end clears. From the cylinder, either bridge leads to the food in 31 steps. Choose between passing the west patrol again and risking the east patrol for the first time.

### Shard

An ice shelf floats above a field of stars. Two holes expose the void. Make the holes solid and keep the thin blue cracks walkable. Two crystal walls split the shelf into three lanes. Leave gaps at rows 8 and 18 in column 10, and rows 10 and 20 in column 21. A spur on row 14, columns 11–17, forces anyone changing lanes in the middle to pass a patrol. One alien travels from (19,7) to (19,21). The other crosses from (22,12) to (29,12). Wait in the lower gap in the east wall, then head up the far side as the second alien turns away.

### Routes to test

Try these routes in the [map flight](../../guides/red-suns/03-maps.md#fly-your-maps) before adding the actors. Start and finish at the hatch, follow the turns below and repeat in reverse to collect the cargo in the other order. Each letter gives a direction and the number of cells to walk. Wait in a safe cell when a patrol is crossing.

| Planet | Out and back | Cells |
|---|---|---:|
| Cinder | `R4 U5 R17 D10 L21 U5` | 62 |
| Shoal | `R3 U13 R17 D11 R3 D2 L23` | 72 |
| Shard | `D4 R11 D2 R12 U12 D2 L12 U2 L7 D6 L4` | 74 |

At eight frames per cell these routes take 496, 576 and 592 frames of walking. In the [Lesson 5 replay](../../milestones/159-entities.md), waiting 64 frames on Shoal’s east bridge and 108 at Shard’s lower crossing left plenty of time on the 1,800-frame clock. Both routes also worked in reverse. Watch the aliens before stepping out if you arrive at a different time.

## What the six tutorials build together

| Asset | Design target |
|---|---|
| Palettes | **Dusk** in slot 0 gives the suns two reds, dark ground and bright edges to the terrain. **Suit** in slot 1 gives the visor, boots, aliens and cargo contrasting silhouettes. Leave ink 0 clear around sprite parts. |
| Tile Sets | **World** holds the sky, suns, Earth, wormhole, blast, rocket, hatch, terrain, bridges, cargo outlines, lights and prompts. **Terrain** supplies the lava, islands, ice and landing pad. **Crew** holds two strides per direction, two alien poses, a folded ration pack and a tall cylinder. Name reusable groups and mark sprite sources **Pose only**. |
| Maps | Reuse the same rocket group on each planet. Paint the ground and landmarks first, then mark the backdrop, rocket and obstacles solid. The route through each gap or bridge must remain clear. |
| Sprites and animations | Build each 16 × 16 pose from four tiles at (−4,−8), (4,−8), (−4,0) and (4,0) relative to the boot cell. Mirror each full stride for **Walk left** so the cyan visor leads and the orange pack trails. Alternate strides once per cell. Animate the alien's two poses and keep the supplies recognizable when still. |
| Entities | Use one player spawn and two distinct pickups per room. Use an 8 × 8 hitbox at (0,0) for the boots and for each single-tile supply. A pickup on one planet leaves its counterpart on the next planet available. |
| Sounds | Give food a short crunch and oxygen a hiss. Use a pulsing alarm for the last light, a low thud for alien contact and a rising roar for liftoff. Each [one-shot](../../../romkit/examples/redsuns/maps/cmd/sound.go) accompanies a visible change so the game works muted. |

### Where the game rules live

SMS Engine's [room layers](../../architecture.md#room-authoring-and-runtime-data) store artwork, terrain properties and placements. Its [actor records](../../rom-development/20-go-rom-contract.md#actor-library-asset) provide graphics, hitboxes and pickup effects. The editor offers **Player** and **Pickup**. For this example, interpret **Score** with value 1 as one ration and **Coin** with value 1 as one oxygen cylinder. Show the matching cargo icons in the game.

The [actor reader](../../../romkit/examples/redsuns/maps/cmd/crew.go) reads the saved placements and draws the poses. The [game loop](../../../romkit/examples/redsuns/maps/cmd/game.go) uses the spawn as the hatch, checks Solid and contact, updates the clock and cargo, moves aliens and changes rooms. Adjust the endpoints in `startPatrols` if you [move a wall](../../guides/red-suns/05-entities.md#share-a-copy-and-move-a-wall) into a patrol lane. Use [Pickup Room](../../../romkit/examples/gopickuproom/README.md) as a reference for reading the saved assets.
