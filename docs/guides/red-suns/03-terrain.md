# Terrain and coastlines for Escape the Red Suns

[Lesson 3 · Maps](03-maps.md) · [Cinder](#cinder) · [Shoal](#shoal) · [Shard](#shard) · [Draw Terrain](#draw-terrain) · [Finished project](../../../romkit/examples/redsuns/checkpoints/03-maps.json)

## Read a coastline

The grids below show **map cells**. Start each planet with the sky and instruments from [Lesson 3](03-maps.md#stamp-the-sky). Fill the rest of **Visual → Base** with the planet’s backdrop, then stamp land over it. The two lines at the top give the tens and units of X. The number at the left gives Y.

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

## Draw Terrain

If you already [imported Terrain](03-maps.md#bring-in-terrain), use this section to check a pattern or change it in your own project. To draw the set yourself, start from the Lesson 2 copy before importing anything.

1. In **Tiles → Editor**, [create a set](02-tiles.md#start-with-the-game-colors) named `Terrain` with **16 columns** and **8 rows**. Keep **Background**, **0 · Dusk** and **1 · Suit**.
2. Each block below is half a sheet row. Each eight-character word is one line of pixels in one tile. Count from the left using the column range above the block. Draw the [ink numbers](01-palettes.md#fill-in-both-palettes) with the [fill and pencil tools](02-tiles.md#draw-your-first-patch-of-ground).
3. Use **Shift+M** to select the rectangle for **Lagoon**. In **Tile colors → Selected tiles**, choose **1 · Suit** and click **Apply**. Press **Esc**. Repeat for **Palms**, **Sparkle** and **Bubble**. Check for **22 Suit** cells and **106 Dusk** cells. The turquoise water and green fronds use the same inks as the astronaut.
4. [Make a group](02-tiles.md#join-the-rocket-across-three-rows) for each rectangle with the name shown. Keep all 61 groups available in Map. Save with **Ctrl+S**. To reuse the set elsewhere, [publish it](02-tiles.md#publish-both-sets) from Tiles.
5. Return to [the first room](03-maps.md#make-the-first-room). Keep the earlier sheets in place.

| Group | Sheet cell | Size | Tile colors |
|---|---|---|---|
| Lava | [(0,0)](#terrain-row-0) | 4 × 2 | 0 · Dusk |
| Lava bank NW | [(4,0)](#terrain-row-0) | 1 × 1 | 0 · Dusk |
| Lava bank N | [(5,0)](#terrain-row-0) | 1 × 1 | 0 · Dusk |
| Lava bank NE | [(6,0)](#terrain-row-0) | 1 × 1 | 0 · Dusk |
| Lava bank W | [(7,0)](#terrain-row-0) | 1 × 1 | 0 · Dusk |
| Caldera | [(8,0)](#terrain-row-0) | 4 × 2 | 0 · Dusk |
| Scoria | [(12,0)](#terrain-row-0) | 1 × 1 | 0 · Dusk |
| Coal | [(13,0)](#terrain-row-0) | 1 × 1 | 0 · Dusk |
| Ember | [(14,0)](#terrain-row-0) | 1 × 1 | 0 · Dusk |
| Stone | [(15,0)](#terrain-row-0) | 1 × 1 | 0 · Dusk |
| Lava bank E | [(4,1)](#terrain-row-1) | 1 × 1 | 0 · Dusk |
| Lava bank SW | [(5,1)](#terrain-row-1) | 1 × 1 | 0 · Dusk |
| Lava bank S | [(6,1)](#terrain-row-1) | 1 × 1 | 0 · Dusk |
| Lava bank SE | [(7,1)](#terrain-row-1) | 1 × 1 | 0 · Dusk |
| Fault | [(12,1)](#terrain-row-1) | 1 × 1 | 0 · Dusk |
| Sparkle | [(13,1)](#terrain-row-1) | 1 × 1 | 1 · Suit |
| Fault end | [(14,1)](#terrain-row-1) | 1 × 1 | 0 · Dusk |
| Smoke | [(15,1)](#terrain-row-1) | 1 × 1 | 0 · Dusk |
| Lagoon | [(0,2)](#terrain-row-2) | 4 × 2 | 1 · Suit |
| Surf NW | [(4,2)](#terrain-row-2) | 1 × 1 | 0 · Dusk |
| Surf N | [(5,2)](#terrain-row-2) | 1 × 1 | 0 · Dusk |
| Surf NE | [(6,2)](#terrain-row-2) | 1 × 1 | 0 · Dusk |
| Surf W | [(7,2)](#terrain-row-2) | 1 × 1 | 0 · Dusk |
| Coral | [(8,2)](#terrain-row-2) | 4 × 2 | 0 · Dusk |
| Ochre | [(12,2)](#terrain-row-2) | 1 × 1 | 0 · Dusk |
| Grain | [(13,2)](#terrain-row-2) | 1 × 1 | 0 · Dusk |
| Shell | [(14,2)](#terrain-row-2) | 1 × 1 | 0 · Dusk |
| Starfish | [(15,2)](#terrain-row-2) | 1 × 1 | 0 · Dusk |
| Surf E | [(4,3)](#terrain-row-3) | 1 × 1 | 0 · Dusk |
| Surf SW | [(5,3)](#terrain-row-3) | 1 × 1 | 0 · Dusk |
| Surf S | [(6,3)](#terrain-row-3) | 1 × 1 | 0 · Dusk |
| Surf SE | [(7,3)](#terrain-row-3) | 1 × 1 | 0 · Dusk |
| Dune | [(12,3)](#terrain-row-3) | 4 × 1 | 0 · Dusk |
| Spires | [(0,4)](#terrain-row-4) | 4 × 4 | 0 · Dusk |
| Ice lip NW | [(4,4)](#terrain-row-4) | 1 × 1 | 0 · Dusk |
| Ice lip N | [(5,4)](#terrain-row-4) | 1 × 1 | 0 · Dusk |
| Ice lip NE | [(6,4)](#terrain-row-4) | 1 × 1 | 0 · Dusk |
| Ice lip W | [(7,4)](#terrain-row-4) | 1 × 1 | 0 · Dusk |
| Crevasse | [(8,4)](#terrain-row-4) | 4 × 2 | 0 · Dusk |
| Ice | [(12,4)](#terrain-row-4) | 1 × 1 | 0 · Dusk |
| Spark | [(13,4)](#terrain-row-4) | 1 × 1 | 0 · Dusk |
| Floe | [(14,4)](#terrain-row-4) | 1 × 1 | 0 · Dusk |
| Hail | [(15,4)](#terrain-row-4) | 1 × 1 | 0 · Dusk |
| Palms | [(4,5)](#terrain-row-5) | 4 × 3 | 1 · Suit |
| Sheen | [(12,5)](#terrain-row-5) | 4 × 1 | 0 · Dusk |
| Mat left | [(8,6)](#terrain-row-6) | 1 × 1 | 0 · Dusk |
| Mat right | [(9,6)](#terrain-row-6) | 1 × 1 | 0 · Dusk |
| Rail left | [(10,6)](#terrain-row-6) | 1 × 1 | 0 · Dusk |
| Rail right | [(11,6)](#terrain-row-6) | 1 × 1 | 0 · Dusk |
| Pad left | [(12,6)](#terrain-row-6) | 1 × 1 | 0 · Dusk |
| Pad right | [(13,6)](#terrain-row-6) | 1 × 1 | 0 · Dusk |
| Dock | [(14,6)](#terrain-row-6) | 1 × 1 | 0 · Dusk |
| Pad top | [(15,6)](#terrain-row-6) | 1 × 1 | 0 · Dusk |
| Ice lip E | [(8,7)](#terrain-row-7) | 1 × 1 | 0 · Dusk |
| Ice lip SW | [(9,7)](#terrain-row-7) | 1 × 1 | 0 · Dusk |
| Ice lip S | [(10,7)](#terrain-row-7) | 1 × 1 | 0 · Dusk |
| Ice lip SE | [(11,7)](#terrain-row-7) | 1 × 1 | 0 · Dusk |
| Icicle | [(12,7)](#terrain-row-7) | 1 × 1 | 0 · Dusk |
| Bubble | [(13,7)](#terrain-row-7) | 1 × 1 | 1 · Suit |
| Cinders | [(14,7)](#terrain-row-7) | 1 × 1 | 0 · Dusk |
| Slag | [(15,7)](#terrain-row-7) | 1 × 1 | 0 · Dusk |

### Terrain row 0

Columns 0–7

```text
A99988AB BBBAA999 98899999 9AAABBAA BCCCBBBC BCCCBBBC CBBBCCCB BB248888
BA99988A 99999888 88999999 9ABBBBCB CCCCBBBA BACABBBA ABBBCCCC CA228888
CBBA9999 9AAAA999 99AAABBB CCAABBCC CCCAB992 22B09992 299BACCC CCB02888
BBCCBBAA A99988AA ABBBCCCC BA999ABB CCAA9902 42022202 2099AACC CA028888
AAABCCCB BBBBBBBB CCCCCBBB A998899A BBB99208 88284228 80299BBB BB924888
999ABBBC CCCDCCCC BAABBAAA 99999999 BB992228 88888888 822299BB BB922888
88999AAA BBBBBAAA 9999998A AABBA998 BB900228 88888888 822009BB BB902888
99999999 9AAA9998 8899AAAB CCCCCBAA CA228888 88888888 888822AC CA228888
```

Columns 8–15

```text
88888888 88888888 88888888 88888888 88888888 88888888 88888888 88888888
88888888 88822244 44422288 88888888 88888888 88888888 88888888 88884488
88888888 2429BBCC BBBB9422 28888888 88888888 88828888 88888888 88842228
88888822 4BB98899 99998ABB 42888888 88888888 88202888 88898888 88422208
8888824B A8000000 00000088 B4288888 88888888 88888288 88888B88 88200088
888824A8 00002222 22200000 8B428888 88888888 88888888 88888888 88888888
88824B80 00299AAA ABA99200 0AB42888 88888888 88888888 88888888 88888888
8882AB00 29ABBBBB BCCBAA90 00B42888 88888888 88888888 88888888 88888888
```

### Terrain row 1

Columns 0–7

```text
BBAA9988 88899999 999ABCCB BAAABCCC 888842BB CA228888 88888888 888822AC
CCBBBAA9 9999AAAA ABBBBAAA 9999ABCC 888822AC BB900228 88888888 822009BB
BBCCCCCB BBBBBBBC CCBBA999 98899ABB 88820BCC BB992228 88888888 822299BB
9AABBBCC CCCCCDCB BA999888 999999AA 888820AC BBB99208 88284228 80299BBB
999AAABB BBBBBBAA 99999999 AAABBA99 888429BB CCAA9902 42022202 2099AACC
88999999 9AAA9999 99AAABBB CCCCCCB9 888229BB CCCAB992 22B09992 299BACCC
99AA9999 9999A999 999ABA99 889AACBA 888209BB CCCCBBBA BACABBBA ABBBCCCC
AABBBBAA ABBAAA99 98888888 8899AAAA 888822AC BCCCBBBC BCCCBBBC CBBBCCCB
```

Columns 8–15

```text
88829B89 ABCCCDCC CCCCCBAA 9BB42888 88888888 33333333 88888888 88888888
888824BB CCCCCCDD DCDCCCCC BB228888 88888888 33335333 88888888 88882888
88888244 BBBBCCCC CCCBBBB9 42228888 88888888 33336333 88888888 88288888
88888822 2449BBAA AAA94442 22888888 88888888 33566653 88888888 88888888
88888888 22242224 42222222 08888888 28888888 33336333 88888882 88888888
88888888 88002222 22222008 88888888 B9288888 33335333 88882AB2 88888888
88888888 88888000 00088888 88888888 82BB2888 33333333 882BB888 88288828
88888888 88888888 88888888 88888888 8882B922 33333333 AB288888 88888888
```

### Terrain row 2

Columns 0–7

```text
33333333 33333443 33333333 34444433 FFFFFFEE EEEFFFEE EEFFFFFF E7DCCCCC
33333333 33333333 33333333 33333333 FFEFEE77 777EEE77 77EEFEFF E7DCCCCC
33334444 43333333 33333333 33333333 FEEEE77D DDDE777D D77EEEEF E7DCCCCC
33445555 44333333 33333334 44333333 FFEE77CC CCCDDDCC CC77EEFF FEEDCCCC
34433333 33333333 33344555 54444333 FEE77DCC CCCCDCCC CCD77EEF FE7DDCCC
33333333 33333433 33343333 33333333 FE77DDCC CCCCCCCC CCDD77EF FE7DCCCC
33333333 33333333 33333333 33333333 E77CCCCC CCCCCCCC CCCCC77E E77CCCCC
33333333 33333333 33333333 33333333 E7DCCCCC CCCCCCCC CCCCCD7E E7DCCCCC
```

Columns 8–15

```text
CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC
CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCC6CCC
CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCBCCCBC CCCDDDCC CCCCBCCC
CCCCCCCC 6CCCCCCC CCCCCCCC 6CCCCCCC CCCCCCCC CCCCCCCC CCD767DC C66BBB6C
CCCCC6CC 6CCCC6CC CCCCCCCC 6CC6CCCC CCCCCCCC CCCCCCCC CCB666BC CCCBABCC
CCCCC6C6 BCC66CCC CCC6CCC6 BC6BCCCC CCCCCCCC CCCCBCCC CCCBBCCC CCBBCCBC
CCC6C6C6 BC6BCCC6 CCCC6BC6 B6BCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CC6CCCCC
CCCC6BBA B6BCCC6B CCCC6BBA BBC6CCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC
```

### Terrain row 3

Columns 0–7

```text
33333333 33334444 44333333 33333333 CCCCCD7E E7DCCCCC CCCCCCCC CCCCCD7E
33333333 33344555 44443333 33333333 CCCCCD7E E77CCCCC CCCCCCCC CCCCC77E
44333333 33333333 33333333 33333344 CCCCCD7E FE77DDCC CCCCCCCC CCDD77EF
54333333 33333333 33333333 33333455 CCCCDEEF FEE77DCC CCCCDCCC CCD77EEF
33333333 33333333 33333343 33333333 CCCDD7EF FFEE77CC CCCDDDCC CC77EEFF
33333333 33333333 33333333 33333333 CCCCD7EF FEEEE77D DDDE777D D77EEEEF
33333333 33333333 33333333 33333333 CCCCC77E FFEFEE77 777EEE77 77EEFEFF
33333333 33333333 33333333 33333333 CCCCCD7E FFFFFFEE EEEFFFEE EEFFFFFF
```

Columns 8–15

```text
CC666A9A AB6666BC CCCC6A9A A66BCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC
CCCC69A9 9BAAABCC C666BA99 AABCCCCC CCCCCCCC CCCCCDDD DCCCCCCC CCCCCCCC
CCCCB899 99BBBCCC CCCBB899 BBCCCCCC CCCCCCCC CCDDDCCC CDDDCCCC CCCCCCCC
CCCCCBB8 B8BCCCCC CCCCCBB8 BCCCCCCC CCCCCCCD DDCCCCCC CCCCDDDD CCCCCCCC
CCCCCCCB BBBBBCCC CCCCCCCB BCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC
CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCBBB CCCCCCCC
CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC
CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC CCCCCCCC
```

### Terrain row 4

Columns 0–7

```text
11111111 11111111 11111111 11111111 1111155E EE5EE55E E5511111 E7533333
11111111 11111111 111111E1 11111111 1111EE77 777E7E77 77EE1111 E7533333
11111111 11111111 111117EE 11111111 111E7555 55555555 5557E111 57533333
11111111 11111111 111177EE 11111111 11EE5333 33333333 3335EE11 EE533333
11111111 11111111 111777EE E1111111 1E753333 33333333 333357E1 E7533333
11111111 11111111 111777EE E1111111 5E533333 33333333 333335E5 5E533333
11111111 11111111 117777EE EE111111 57533333 33333333 33333575 57533333
11111111 11111111 177777EE EE111111 E7533333 33333333 3333357E E7533333
```

Columns 8–15

```text
33333333 33333333 33333333 33333355 33333333 33333333 33333335 33333333
33333333 33333333 33333333 333355F3 33333333 33335333 33333353 33333533
33333333 33333333 33333333 3355F333 33333333 33335333 33333533 33333333
33333333 33333333 33333333 55F33333 33333333 3355E553 33335333 33333333
33333333 33333333 3333335E F3333333 33333333 33335333 33353333 33333333
33333333 33333333 3555EEF3 33333333 33333333 33335333 33533333 33533333
33333333 33333333 51111F33 33333333 33333333 33333333 35333333 33333333
33333333 33333355 1FFF3333 33333333 33333333 33333333 53333333 33333333
```

### Terrain row 5

Columns 0–7

```text
11111111 11E11111 777777EE EEE11111 33333333 33333333 33333333 33333333
11111111 17E11117 777777EE EEE11111 33333333 CC333333 33333333 33333333
11111111 77EE111E 577777EE EE411111 3333333B BCC33333 CC333333 33333333
11111117 77EE111E E57777EE E4411111 333333CB DBBC33CC BBC33333 33333333
11111117 77EEE11E E55577EE 44411111 333333BD 3DBBCBBB DBBC3333 33333333
11111177 77EEE11E E55557E4 44411111 333333D3 33DBBBD3 33BD3333 33333333
11111777 77EEEE1E E5555744 44211111 33333333 CCCBBDBC CC3D3333 33333333
11117777 77EEEE7E E5555744 433E1111 333333CC BBBDDBBB BBCC3333 33333333
```

Columns 8–15

```text
33333333 335555F1 33333333 33333333 33333333 33333333 33333355 55533533
33333333 55FFF1FF 33333333 33333333 33333333 33333333 33333555 55335333
3333335E FF11333F F3333333 33333333 33333333 33333333 33335555 53353333
333335FF 33333333 FF333333 33333333 33333333 33333333 33355555 33533333
33335F33 33333333 33F33333 33333333 33333333 33333333 33555553 35333333
3335F333 33333333 333F3333 33333333 33333333 33333333 35555533 53333333
35533333 33333333 3333F333 33333333 33333333 33333333 55555335 33333333
53333333 33333333 33333333 33333333 33333333 33333335 55553353 33333333
```

### Terrain row 6

Columns 0–7

```text
1111E577 77EEE77E E5555743 337E1111 33333CBB DDB99DDB DDBBC333 33333333
1111EE57 77E3777E E5555333 377EE311 33333BD3 3BD89DBC 33DBD333 33333333
1111EE35 5333777E EE553333 377E3311 3333BD33 3D38933B C33D3333 33333333
1111E335 3337777E EE533333 77333311 3333D333 33389C33 D33333CC 33333333
11113333 3377777E EE333337 77333E11 33333333 33389C33 3CC33CBC 33333333
11173333 3777777E 33333777 7333EE11 33333333 333889C3 CBBCCBDD 33333333
111333E3 3E577733 334557E5 333EE411 33333333 333389C3 DDBBBBCC C3333333
11733EE5 5EE57333 344557E3 337E4211 33333333 3333889C 3BB99BBC BC333333
```

Columns 8–15

```text
00555555 55555500 0C311111 111113C0 00311111 11111300 11111111 00555500
03533333 33333530 0C311111 111113C0 00311111 11111300 11111111 33333333
05311111 11111350 00311111 11111300 05333333 33333350 33333333 11111111
05311111 11111350 00311111 11111300 033DD333 333DD330 33333333 11111111
0C311111 111113C0 0C311111 111113C0 003DD333 333DD300 33333333 11111111
0C311111 111113C0 0C311111 111113C0 00033333 33333000 33333333 11111111
00311111 11111300 00311111 11111300 00000000 00000000 00000000 11111111
00311111 11111300 00311111 11111300 00000000 00000000 00000000 11111111
```

### Terrain row 7

Columns 0–7

```text
17337EE5 5EE53333 442FFFEE 55742F11 33333333 333CCD89 CDB983BD 3D333333
1E577EFF FEE33334 442FFFFE 557FFF11 33333334 4CCCBBD8 9CD98333 33333333
1FE57FFF FE333374 422FFFFF FFFFFF11 33333445 6BBBDDDD DBDDDCC4 43333333
1FFFFFF1 FEE55574 4FF111FF FFFFFF11 33334456 55DD8888 8999DDBB C4333333
1FFFFFF1 1FE5557F FFF11111 1FFFF111 33333544 55665555 55555555 44333333
1111FFF1 1FFFFFFF FFF11111 11111111 33333333 34444455 54444443 33333333
11111111 1FFFFFFF FF111111 11111111 33333333 33333333 33333333 33333333
11111111 11111FFF F1111111 11111111 33333333 33333333 33333333 33333333
```

Columns 8–15

```text
3333357E 24475333 33333333 33357442 33333333 33333333 A999AABB 999999AA
3333357E F4575333 33333333 3335754F 35333335 33353333 9BA999AA AABBBAAA
33333575 233E5333 33333333 3335E332 3E553355 33333333 ABCDABBA BB9899AB
333335EE 12F57555 55555555 55575F21 3E55E573 33333333 BCCCBABC BB8009BB
3333357E 11F35E77 777E7E77 77E53F11 35735353 33333633 BAA9999A BBA889AB
333335E5 111FF354 5E545354 453FF111 33F33533 33336353 99AABBAA 9ABBBA99
33333575 11112344 3F43F344 44321111 33333333 33333533 8999AAA9 99AA99AA
3333357E 111112F2 F22F22F2 2F211111 33333333 33333333 99999999 AA9999AA
```

[Back to Maps](03-maps.md) · [Course](README.md)
