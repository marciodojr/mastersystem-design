# Grimoires of the Fallen Kingdom

Use the **arrow keys or D-pad** to explore the Forgotten Village. Walk north from the southern road, skirt the fountain and approach the red-roofed hall. Follow the western road to the page on its pedestal or take the eastern road to the rune-carved stone arch. Walk north through the arch to reach the cottage or follow the road below it to the east exit. The traveler can walk and turn. The village theme starts at the entrance. Walk north to hear the fountain fade in, then south to hear it fade out. The page chime is reserved for the recovery scene in milestone 73.

![The Forgotten Village running in SMS Engine](../../../docs/images/forgotten-village.png)

## Open the village

From the repository root, work on a copy so edits leave the reference scene intact.

```sh
mkdir -p romkit/build
village=$(mktemp -d romkit/build/grimoires.XXXXXX)
cp -R romkit/examples/grimoires/cmd romkit/examples/grimoires/smsengine.json "$village/"
go run ./cmd/smsengine workspace "$village"
```

Choose **Emulator → Build & Play**. See the [workspace guide](../../../docs/guides/smsengine-workspace.md) for desktop setup. For a display-free build from the original sources, run the following from the repository root.

```sh
mkdir -p romkit/build
go run ./cmd/smsengine-cli build -o romkit/build/grimoires.sms romkit/examples/grimoires/smsengine.json
```

The Go source and all 124 tile patterns, map cells and palettes are original contributions under the [repository license](../../../LICENSE). The manifest holds the editable art. The build regenerates binary exports locally.

The traveler’s cape flutters while standing and walking. It trails to the right when facing west.

![Cape flutter at the village entrance](../../../docs/images/grimoires-cape.gif)

The fountain cycles through four frames of spray and ripples in the ROM. The stone basin stays in place.

![Fountain animation in the village square](../../../docs/images/grimoires-fountain.gif)

The loose page floats above the pedestal in playback. The Map editor shows a fixed preview. Collection follows in milestone 73.

![The page floating above its pedestal](../../../docs/images/grimoires-page.gif)

## Meet the keeper

Walk around the fountain to the red-roofed hall. Stand below the white-haired keeper on the right side of the doorway (column 16, row 10). Tap Up to face north, then press **Z** (Button 1). Release and press again to receive the grimoire. A third press closes the message. Talk again for a clue about the loose page. Reset starts a new session. Page recovery and Light are planned for milestone 73.

![The keeper offers the traveler a grimoire](../../../docs/images/grimoires-keeper.png)

## Change the route

Use a working copy and zero-based coordinates. In **Map → Entities**, place the Traveler spawn at row 20, column 17, two cells east of its original position. In **Env. → Paint**, mark row 19, column 17 Solid. Choose **Save**, reopen the copy, then **Build & Play**. Up turns the traveler toward the hall but the new wall blocks the step. Move left once and then up to pass it.

The [movement notes](../../../docs/milestones/70-village-exploration.md#movement-and-artwork) describe the pose order and collision cell.

## Opening design

Every child at the ceremony receives a book. Yours has been scraped clean. The keeper insists the village has always belonged to three kingdoms, but one loose page remembers a fourth.

| Planned action | Result |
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
| Light | Reuse the tile and sound tools. Test the gate before and after recovery and record any missing runtime operations. |

## Tutorial outline

1. **Start a cartridge.** In a copy, change color index 10 in **Village daylight**, save and rebuild. Compare the hall roof with the cottages. Their shared pattern stays intact while **Slate roofs** keeps the cottages blue.
2. **Walk the village.** Move a wall and replay the route around the fountain.
3. **Score the village.** In your copy, open **Sound → Village**, change the first melody note, save and reopen the project. Choose **Emulator → Build & Play** and walk into and out of earshot of the fountain. Listen for the melody to keep time.
4. **Meet the keeper.** Compare the first conversation and the return visit.
5. **Reveal the inscription.** Teach Light and show how the gate responds.
6. **Replay the opening.** Trace a missed cue from controller input to a visible change.

The first four lessons use the current cartridge.
