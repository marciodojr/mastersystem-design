# Coastlines and landmarks for Escape the Red Suns

[Lesson 3 · Maps](03-maps.md) · [Cinder](#cinder) · [Shoal](#shoal) · [Shard](#shard) · [Terrain tile grids](02-tile-grids.md#terrain) · [Finished project](../../../romkit/examples/redsuns/checkpoints/03-maps.json)

## Read a coastline

Use the **World** and **Terrain** groups you made in [Lesson 2](02-tiles.md). The grids below show **map cells**. Start each planet with the sky and instruments from [Lesson 3](03-maps.md#stamp-the-sky). Fill the rest of **Visual → Base** with the planet’s backdrop, then stamp land over it. The two lines at the top give the tens and units of X. The number at the left gives Y.

| Mark | On Base | In Env. |
|---|---|---|
| `~` | Keep the backdrop, including any decorations on it. | Paint **Solid**. Erase the six planks on Shoal after painting the water. |
| `.` | Stamp the interior tile. | Leave clear. |
| A digit | Stamp the edge facing the backdrop. | Leave clear. You can walk right to the edge. |

Read the digits like a phone keypad. The middle square is the interior. Use the direction after the planet’s edge name, so a `3` on Shoal means **Surf NE**.

```text
1 NW    2 N    3 NE
4 W     .      6 E
7 SW    8 S    9 SE
```

**Try one row.** On Cinder at Y = 5, skip the first four lava cells. Stamp **Lava bank NW** at X = 4. Drag **Lava bank N** from 5 through 11 and finish with **Lava bank NE** at 12. Skip two cells of lava before the next stretch. For wider areas, drag the interior across each uninterrupted strip of land, then replace its edges. Save as you finish each section.

The tables give the **upper left** of each group. Work down the table after shaping the land. A later stamp can cover an earlier one. Only Cinder’s four calderas add new barriers in these detail tables. Follow the main lesson for the landing pad, obstacles and Scenery.

## Cinder

Fill rows 4–23 with **Terrain → Lava**. Stamp this 4 × 2 group eight times across, starting at (0,4) and ending at (28,4). Repeat the band every two rows through row 22. Use **Scoria** for the interior and **Lava bank** for the edges.

```text
   00000000001111111111222222222233
   01234567890123456789012345678901
04 ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
05 ~~~~122222223~~122223~~~1223~~~~
06 ~~~1.........22.....6~~1....3~~~
07 ~~1..................22......3~~
08 ~~78.........................6~~
09 ~~~~7.......................89~~
10 ~~~~~4.............88......9~~~~
11 ~~122.............6~~7....6~~~~~
12 ~1................6~~~7....23~~~
13 ~4................6~~~~4.....23~
14 ~7................6~~~~4......9~
15 ~~7................3~~1......9~~
16 ~~~4................22......9~~~
17 ~~~4.......................6~~~~
18 ~~~4........................3~~~
19 ~~1.........888............89~~~
20 ~~7......889~~~78........89~~~~~
21 ~~~78...9~~~~~~~~78....89~~~~~~~
22 ~~~~~789~~~~~~~~~~~7889~~~~~~~~~
23 ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
```

| Terrain group | Stamp at |
|---|---|
| **Caldera** | (5,6), (20,7), (9,15), (21,17) |
| **Coal** | (5,8), (12,7), (18,8), (6,10), (25,10), (10,12), (7,13), (17,12), (8,17), (17,20), (20,17), (26,17), (7,20) |
| **Stone** | (5,9), (12,6), (17,7), (26,8), (11,13), (25,12), (26,15), (7,16), (11,18), (19,18), (23,20) |
| **Smoke** | (11,6), (7,9), (9,10), (10,14), (6,15), (14,16), (17,16), (13,18), (17,18), (18,19), (23,9), (26,13), (27,15) |
| **Ember** | (9,6), (18,6), (25,8), (9,12), (14,11), (26,14), (17,15), (11,17), (5,19), (8,20), (19,20), (24,19) |
| **Cinders** | (0,7), (2,16), (20,12), (30,5), (12,22), (28,21), (29,12), (0,20) |
| **Slag** | (2,5), (1,10), (22,4), (20,14), (30,11), (2,17), (10,21), (25,22) |
| **Fault** | (11,9), (16,13), (7,18), (23,10) |
| **Fault end** | (12,9), (17,13), (8,18), (24,10) |

The 219 lava cells include the tongue of lava east of the ridge. Each **Caldera** occupies 4 × 2 solid cells. The thin glowing faults are safe to cross. Return to Lesson 3 to [cut the ridge](03-maps.md#cut-a-gap-on-cinder).

## Shoal

Repeat the 4 × 2 **Terrain → Lagoon** across rows 4–23, starting each band at X = 0 on even rows from 4 to 22. Use **Ochre** for the interior and **Surf** for the edges.

```text
   00000000001111111111222222222233
   01234567890123456789012345678901
04 ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
05 ~~~~~~122223~~~~~~~12223~~~~~~~~
06 ~~~~12......223~~12.....223~~~~~
07 ~~~1...........22..........23~~~
08 ~~1..........................23~
09 ~~7...........8888............9~
10 ~~~78........9~~~~78........89~~
11 ~~~~~78888889~~~~~~~78888889~~~~
12 ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
13 ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
14 ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
15 ~~~~~~122223~~~~~~~~~12222223~~~
16 ~~~122......3~~~~~122........3~~
17 ~~1..........23~12............3~
18 ~1.............2..............6~
19 ~4...........................89~
20 ~7..........888888.........89~~~
21 ~~78.....889~~~~~~78....889~~~~~
22 ~~~~78889~~~~~~~~~~~7889~~~~~~~~
23 ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
```

| Terrain group | Stamp at |
|---|---|
| **Palms** | (0,4), (14,12) |
| **Coral** | (9,8), (8,17), (21,18) |
| **Dune** | (4,9), (13,8), (21,7), (8,20), (13,19), (23,17) |
| **Grain** | (7,6), (10,7), (16,8), (18,9), (25,8), (22,10), (27,9), (6,8), (4,17), (9,16), (12,18), (16,19), (19,20), (25,19), (28,18), (21,21) |
| **Shell** | (12,7), (19,8), (27,8), (8,10), (6,16), (17,18), (28,17) |
| **Starfish** | (5,7), (12,9), (23,8), (7,18), (19,17), (26,19) |
| **Bubble** | (28,6), (31,10), (1,11), (4,14), (12,13), (18,12), (22,14), (30,13), (30,21), (13,22), (16,5) |
| **Sparkle** | (28,5), (4,13), (11,14), (21,12), (29,22), (1,21) |

Leave the 305 water cells under the palms, foam flecks and future bridges solid for now. The white surf marks the last walkable sand. Return to Lesson 3 to [lay the bridges](03-maps.md#lay-two-bridges).

## Shard

Fill rows 4–23 with **World → Ash**. Before laying the ice, stamp **World → Dust** at (2,4), (25,5), (2,8), (17,5), (0,19), (25,15), (2,21) and (23,22). These flecks become distant stars. Switch to **Terrain** and use **Ice** for the interior and **Ice lip** for the edges.

```text
   00000000001111111111222222222233
   01234567890123456789012345678901
04 ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
05 ~~~~~~~~~122223~~~~~~1223~~~~~~~
06 ~~~~~~~~1......3~~~~1....3~~~~~~
07 ~~~~~~~1........3~12......3~~~~~
08 ~~~~~~1..........2.........23~~~
09 ~~~~~1.......................3~~
10 ~~~12.........................3~
11 ~12...........................6~
12 ~4......................8.....9~
13 ~4.....................9~7...9~~
14 ~7..........88........6~~~4.6~~~
15 ~~7........6~~4........3~~4.6~~~
16 ~~~4.......6~~4.........3~4.6~~~
17 ~~~4.......6~1...........2...3~~
18 ~~~78.......2................6~~
19 ~~~~~7......................89~~
20 ~~~~~~7........88..........9~~~~
21 ~~~~~~~7....889~~7.....8889~~~~~
22 ~~~~~~~~7889~~~~~~78889~~~~~~~~~
23 ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
```

| Terrain group | Stamp at |
|---|---|
| **Spires** | (1,5), (28,20) |
| **Crevasse** | (12,7), (22,9), (6,15), (16,15) |
| **Sheen** | (6,10), (15,12), (16,19), (23,19) |
| **Floe** | (8,8), (9,7), (16,8), (15,9), (7,14), (8,13), (9,12), (20,9), (15,16), (23,12), (24,11), (13,20), (14,19), (8,19), (9,18) |
| **Hail** | (12,6), (18,10), (26,11), (8,12), (4,15), (19,18), (18,19), (26,19), (7,19), (11,21), (19,21) |
| **Spark** | (9,9), (14,10), (22,7), (27,10), (20,11), (8,14), (17,18), (11,20), (24,18) |
| **Icicle** | (5,11), (12,6), (20,7), (28,11), (7,18), (22,19) |

Count 235 cells of open space, including the two holes inside the shelf. The outlying spires stand in space. You can cross the thin cracks on the ice. Return to Lesson 3 to [build the crystal walls](03-maps.md#thread-the-crystal-walls-on-shard).

[Back to Maps](03-maps.md) · [Course](README.md)
