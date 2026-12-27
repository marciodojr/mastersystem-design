# Bundled SMS asset library

The library contains editable Tile Sets, sound effects, and music for reuse in ROM projects. Each entry contains `project.json` and its `entry.json` metadata. The bundled assets are covered by the repository’s [MIT license](../../LICENSE).

Open **Tiles → Library** to browse, import, or publish a Tile Set. Open **Sound → Library → Browse** to browse and audition sound. To share a local effect, choose **Sound → Library → Publish**, select the effect and choose **Publish copy**. Use `--library-dir` to select a different catalog. [Library guide](../../docs/guides/use-asset-library.md)

## Go example Tile Sets

All nine examples with graphics have a saved sheet. Open **Tiles → Library → Browse**, select an example and import a local copy. Use **Sheet** for the assembled artwork and **Patterns** for its original slot order. A single tile uses the implicit **Whole set** group.

Each published layout carries its complete palette pair. Grimoires uses Village daylight and Slate roofs. Pickup Room uses Pickup Room and Pickup Room sprites. A single-palette sheet repeats the same colors for both slots. Import keeps the destination game slots and all pixel indices.

| Example | Published Tile Set | Layout in tiles | Patterns | Named groups |
|---|---|---:|---:|---:|
| [Asset pilot room](../examples/goassetpilot/README.md) | [Asset pilot room](tile-sets/8fd14581325e0ee288c9f7907ba85a12a74e2f429b74477924c6d8b43960b566/project.json) | [18 × 10](tile-sets/8fd14581325e0ee288c9f7907ba85a12a74e2f429b74477924c6d8b43960b566/layout.json) | 5 | 4 |
| [Bernadete's Adventures](../examples/bernadete/README.md) | [Bernadete's Adventures](tile-sets/28864d6f9cacc63669394925b0aed40fe9069d5360af40f83d3d5db565f49e7a/project.json) | [6 × 76](tile-sets/28864d6f9cacc63669394925b0aed40fe9069d5360af40f83d3d5db565f49e7a/layout.json) | 447 | 57 |
| [Go Pickup Room Tile Set](../examples/gopickuproom/README.md) | [Go Pickup Room Tile Set](tile-sets/2b6b06e65dd817e96f5e19457bcd357146d286be26caf64ecc8e6faf2564ca7c/project.json) | [32 × 25](tile-sets/2b6b06e65dd817e96f5e19457bcd357146d286be26caf64ecc8e6faf2564ca7c/layout.json) | 198 | 14 |
| [Grimoires of the Fallen Kingdom](../examples/grimoires/README.md) | [Grimoires of the Fallen Kingdom](tile-sets/80f7c7dd75109b27b4b0010b98a1d95151d3030bec1fe71d776ca60d8b6244d2/project.json) | [32 × 56](tile-sets/80f7c7dd75109b27b4b0010b98a1d95151d3030bec1fe71d776ca60d8b6244d2/layout.json) | 431 | 70 |
| [Interactive pickup](../examples/gopickup/README.md) | [Interactive pickup](tile-sets/b153181ec3a58ac0b95f5eaba67d6754fe9348c5d845b68194e4ce3af1da693b/project.json) | [1 × 1](tile-sets/b153181ec3a58ac0b95f5eaba67d6754fe9348c5d845b68194e4ce3af1da693b/layout.json) | 1 | 0 |
| [Library room](../examples/golibraryroom/README.md) | [Library room](tile-sets/218ba39ce97a4484042ad927d1d617587455dd83e6b6c8843d31b5f2f5e393d7/project.json) | [20 × 24](tile-sets/218ba39ce97a4484042ad927d1d617587455dd83e6b6c8843d31b5f2f5e393d7/layout.json) | 11 | 10 |
| [Mode 4 starter](../examples/mode4/README.md) | [Mode 4 starter](tile-sets/9eb447221aba5df419aa3c3c29b040d30eafb62552314457d0f4c18f8168e2d7/project.json) | [1 × 1](tile-sets/9eb447221aba5df419aa3c3c29b040d30eafb62552314457d0f4c18f8168e2d7/layout.json) | 1 | 0 |
| [Pickup gem tiles](../examples/gotiles/README.md) | [Pickup gem tiles](tile-sets/8295299518cb755425550dc283179c72162c210ebbd8d2f4bc2c3c996d131a9a/project.json) | [1 × 1](tile-sets/8295299518cb755425550dc283179c72162c210ebbd8d2f4bc2c3c996d131a9a/layout.json) | 1 | 0 |
| [Tile and sound](../examples/goassets/README.md) | [Tile and sound](tile-sets/ffc63368cf16573cde32574add0ac7fbade43c59678df71ed2e5b528772e2c8e/project.json) | [1 × 1](tile-sets/ffc63368cf16573cde32574add0ac7fbade43c59678df71ed2e5b528772e2c8e/layout.json) | 1 | 0 |

The Grimoires project keeps **Broken pillar** (2 × 2), **Signal bell** (2 × 3), **Bellringer** (1 × 2) and [**Wind**](../../docs/games/grimoires/art/effects/wind/README.md) (1 × 1) on separate sheets. The [chamber scene](../../docs/milestones/128-lady-at-curtain.md) adds five more groups below the original 32 × 24 layout. The [battle](../../docs/milestones/129-drive-out-the-demon.md) adds **Shadow orb** and **Hair whips** (2 × 6) alongside them. The [Winter City](../../docs/games/grimoires/art/environments/winter-city/README.md) fills the last 24 rows. [Scribe and Ivy](../../docs/milestones/134-scribe.md) use three patterns in the existing layout. The [Brazier](../../docs/games/grimoires/art/objects/brazier/README.md) adds one more pattern. The [Bramble guard](../../docs/games/grimoires/art/creatures/bramble-guard/README.md) replaces the left of two unused stone details. The published sheet preserves all 431 patterns and each sheet’s palette and flips. The project gives 87 repeated curtain cells and 740 repeated city cells separate identities for editing. The library and cartridge reuse those patterns. [See the example and library review](../../docs/reviews/tiles/example-library.md).

## Design review Tile Sets

Search for `Review` in **Tiles → Library → Browse**. These five original sheets come from the [full-set canvas design](../../docs/reviews/tiles/114-tiles-tab/full-set.md). They share the [Design review palette](palettes/ef496079f66709218ef7cc24e65c95935dba70cb20a4e0e4d55e488749d4417d/project.json) in slot 0. The 15 drawing colors match the source. Index 0 uses SMS black for the prototype's empty background.

| Tile Set | Layout in tiles | Patterns | Named groups |
|---|---:|---:|---:|
| [Review · Coin](tile-sets/3bc071e1402fbde050bdb4319567e5be9caedf8b476ce5cd74529da945dade01/project.json) | [1 × 1](tile-sets/3bc071e1402fbde050bdb4319567e5be9caedf8b476ce5cd74529da945dade01/layout.json) | 1 | 0 |
| [Review · Furniture](tile-sets/663ac7e85125b8e6e7ce9cb0227361dc5197f04d2f8d7492c52b49c8c8156f97/project.json) | [24 × 16](tile-sets/663ac7e85125b8e6e7ce9cb0227361dc5197f04d2f8d7492c52b49c8c8156f97/layout.json) | 173 | 6 |
| [Review · Great hall](tile-sets/702b1f7dd21ee06c169b6b712979807fa3615d82a1db08f79144a2538bffe798/project.json) | [40 × 28](tile-sets/702b1f7dd21ee06c169b6b712979807fa3615d82a1db08f79144a2538bffe798/layout.json) | 264 | 2 |
| [Review · Player](tile-sets/624390fccb67e02169c677763727c8678feed7fbae404dc93be023ffebaa1c64/project.json) | [12 × 4](tile-sets/624390fccb67e02169c677763727c8678feed7fbae404dc93be023ffebaa1c64/layout.json) | 29 | 4 |
| [Review · Study](tile-sets/8aefbf3313530c2cbd02d476a16388117a8a77283557d3dbc3bad1f58181c73d/project.json) | [32 × 24](tile-sets/8aefbf3313530c2cbd02d476a16388117a8a77283557d3dbc3bad1f58181c73d/layout.json) | 265 | 2 |

Each `layout.json` preserves the arrangement of every cell, including repeats, flips and blanks. Keep it beside the corresponding `project.json`. The sheets also preserve 14 named rectangles. Furniture includes Bookcase, Clock, Wardrobe, Chest, Fern and Writing desk. Player includes Idle, Step L, Stride and Step R. Each room includes Window and Rug. Coin is a single tile with no named groups. Hover over **Sheet** in the editor to check the names.

[Browse the review sheets](../../docs/guides/use-asset-library.md#open-a-design-review-sheet) · [Import with the CLI](../../docs/guides/import-tile-sets.md#share-through-a-local-library)

## Go example sounds

The bundled `sound-effects/` folder includes 39 sounds published from the Go examples and 39 original themed cues below. Search for an example name in **Sound → Library → Browse**. Each publication is an independent snapshot of one effect. Examples with several effects use short cue labels to keep names within 24 characters. Green screen, Mode 4 starter and Pickup gem tiles have no sound assets.

| Example | Source effect | Published sound | Preview |
|---|---|---|---|
| [Asset pilot room](../examples/goassetpilot/README.md) | Confirm | [Asset pilot room Confirm](sound-effects/a57d8a0987e7706c3df58900b1257e452b0fae48ddbb8a84284d9af6bd5ac3a9/project.json) | One shot |
| [Asset pilot room](../examples/goassetpilot/README.md) | Damage | [Asset pilot room Damage](sound-effects/5a88ccc8ad3a12eee0567e11e82f3c505f63ce2eb0e3267d2ca4c2facb240274/project.json) | One shot |
| [Asset pilot room](../examples/goassetpilot/README.md) | Error | [Asset pilot room Error](sound-effects/42c39a8188d2e519d349da73b5e40982b224b59451c86278509db586a6f789e4/project.json) | One shot |
| [Asset pilot room](../examples/goassetpilot/README.md) | Pickup | [Asset pilot room Pickup](sound-effects/c7cdab07a62a2ef495cbdc52a3766fc0bee47efaaeddf4b65b0efeb54396e948/project.json) | One shot |
| [Bernadete's Adventures](../examples/bernadete/README.md) | Berry Lane | [Bernadete Berry Lane](sound-effects/c0f5f8e1d0315a3e73e622d33b0e315c29364481c302e3442702353332af0257/project.json) | Loop |
| [Bernadete's Adventures](../examples/bernadete/README.md) | Berry pop | [Bernadete Berry pop](sound-effects/9e5353bbee6add775462e7be04b1e1585895230d9f25ab8fd3f19119989e9106/project.json) | One shot |
| [Bernadete's Adventures](../examples/bernadete/README.md) | Player hit | [Bernadete Player hit](sound-effects/222a718868ea4977dbfbd823fff9ba7182ae371413d4c8b2987fafb60fde2477/project.json) | One shot |
| [Bernadete's Adventures](../examples/bernadete/README.md) | Boss hit | [Bernadete Boss hit](sound-effects/5f3013df1ac44b67a7698b1e86b5fe1baf26df8a0ca7bb8185cd7c1a3a49b88c/project.json) | One shot |
| [Bernadete's Adventures](../examples/bernadete/README.md) | Life lost | [Bernadete Life lost](sound-effects/403f038c078bbea0cb625e96f0d69e5400911b35853a0b611a22d93382500f78/project.json) | One shot |
| [Bernadete's Adventures](../examples/bernadete/README.md) | Found it | [Bernadete Found it](sound-effects/21a5b2e723367b9c32dd3fa2e050ffb7d0cf085881bbcace416cfb84c35cd9dd/project.json) | One shot |
| [Bernadete's Adventures](../examples/bernadete/README.md) | Branch Hop | [Bernadete Branch Hop](sound-effects/63bb5be08576b0a0bdde46a2f2b27dc9c20f8505eb10e6fc41b2f52d33d621cd/project.json) | Loop |
| [Bernadete's Adventures](../examples/bernadete/README.md) | Home Again | [Bernadete Home Again](sound-effects/6447ae6a8a09cffbf7460c427f0f47bb073909487d30aad38e88432d7a75ef01/project.json) | Loop |
| [Bernadete's Adventures](../examples/bernadete/README.md) | Soft Paws | [Bernadete Soft Paws](sound-effects/b6b0f86c2afad2415b8314046e97db1d17ca510ab1e9ed339176eae674d08f15/project.json) | Loop |
| [Bernadete's Adventures](../examples/bernadete/README.md) | Stand Fast | [Bernadete Stand Fast](sound-effects/3bc2cf85b0c6fe568f955d5449912889104626c6681a40263c3a6a3a333f3d01/project.json) | Loop |
| [Grimoires](../examples/grimoires/README.md) | Bell | [Grimoires Bell](sound-effects/8ca78a2afe54d9b49c46f066b7b2e72705c879667ee771f452047f59f59a2081/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Fountain | [Grimoires Fountain](sound-effects/7a90643f6fcb89e5b7cc896b755c355234bdd593f037777c364a8317fa7c0436/project.json) | Loop |
| [Grimoires](../examples/grimoires/README.md) | Light | [Grimoires Light](sound-effects/54d597a1fb9e19f78b1e3aa7cf37b77f9abdfa562e0bbca20b674eb6f19d82a5/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Light Hit | [Grimoires Light Hit](sound-effects/d532f07755acb00b6fd3d04b6e0057c96188501b5813748eee0e9a9e4869ae61/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Page | [Grimoires Page](sound-effects/71b1e69d88cf02e356e4044b104712479beef445cb81e68b622b81e3dd201580/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Passage | [Grimoires Passage](sound-effects/613623cb4bcadbf2ea7adf8dfb2db509d5d94c65ec000c9ecc5b7273367586da/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Possession | [Grimoires Possession](sound-effects/d3da79f172f69ff360308fadcc7763dbcb8a4acfe2f9ff967a0a36effd8231d1/project.json) | Loop |
| [Grimoires](../examples/grimoires/README.md) | Ruins | [Grimoires Ruins](sound-effects/05b681fcb2e7e842d4c085e6e9d01935ba4d2e9572bbd7e0944b05cedf7bd380/project.json) | Loop |
| [Grimoires](../examples/grimoires/README.md) | Thorns | [Grimoires Thorns](sound-effects/db644c3dec15a9245021743719756e247721155991dd3dca5350ea63ea91c9b4/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Fruit | [Grimoires Fruit](sound-effects/0686fb6ba19603337832e81ecf80dfce41db323abf18e9d33162c56336747c42/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Village | [Grimoires Village](sound-effects/2817ce3b0616132d9e03b64ebeb4eb1552af1b8e9ef18f8e3cd49f37f14c6858/project.json) | Loop |
| [Grimoires](../examples/grimoires/README.md) | Wind | [Grimoires Wind](sound-effects/71f68b67787b3e01fbbfa85a3a107de4730ce587748e5bdef0ba17b88622fde7/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Winter City | [Grimoires Winter City](sound-effects/3dc8a5a08a9b45135a3b2f1ce74469e1287a82d7707450382b38d057d2a53927/project.json) | Loop |
| [Interactive pickup](../examples/gopickup/README.md) | Pickup | [Interactive pickup Rise](sound-effects/a17a3933d5dc42a88fa330137198281bee40833d6c1d48c92b02a6338a982b35/project.json) | One shot |
| [Interactive pickup](../examples/gopickup/README.md) | Restore | [Interactive pickup Fall](sound-effects/cdd042ddb5614567c32e9a7e55ed62ba0e2c85c8ae2d770084810ac4abb0ab32/project.json) | One shot |
| [Library room](../examples/golibraryroom/README.md) | Boss Encounter 01 | [Library room Boss battle](sound-effects/805fc127370f8f4eca17d6393613253ea51beaca082e267594f838e3abca76ea/project.json) | Loop |
| [Library room](../examples/golibraryroom/README.md) | Clear Cadence 01 | [Library room Complete](sound-effects/72d1f13d332e372d542001712160fb6e7f134a8f0c9b27483a86fa16e466cfd4/project.json) | One shot |
| [Library room](../examples/golibraryroom/README.md) | Extra Life 01 | [Library room Power up](sound-effects/a7a511a507dc6c4547119a06e4aa9511d7f5078d03a6a9a16a66a4481b64d261/project.json) | One shot |
| [Library room](../examples/golibraryroom/README.md) | Fading Fall 01 | [Library room Death](sound-effects/a1a507553deb1853e87ba6e9a2a4a3ab96a9a3eb6c097534ff534bf845553d05/project.json) | One shot |
| [Library room](../examples/golibraryroom/README.md) | Heroic Fanfare 01 | [Library room Victory](sound-effects/511100a504c16c540cf94d3d2e1ba3efc1ea09dd17094968b6b27fcc60fc5d2f/project.json) | One shot |
| [Library room](../examples/golibraryroom/README.md) | Melee Swing 01 | [Library room Attack](sound-effects/605901cf590f8e1d73e191e6dbb68f2c417303cc71fec1c83bc8f47c06621861/project.json) | One shot |
| [Library room](../examples/golibraryroom/README.md) | Ruins Echo 01 | [Library room Ambience](sound-effects/eae0ad86a27bf1fd3c965ec14bc9e46a40b0a4c3ea108df2e16018b2795aa220/project.json) | Loop |
| [Pickup Room](../examples/gopickuproom/README.md) | Pickup | [Pickup Room](sound-effects/f8db56b78812ad04b1a5da6fe2fcb01589c4ab895cbbefc7c2c1a85821c56f85/project.json) | One shot |
| [Pickup chime](../examples/psg/README.md) | Pickup | [Pickup chime](sound-effects/e4678245767fe7c45df76465ed5437073085713a0b2ac34101f0bbfca5a6e121/project.json) | One shot |
| [Tile and sound](../examples/goassets/README.md) | Pickup | [Tile and sound](sound-effects/9279ae15edbb4e7edc1957926fad45def7f3194e64228d35b4a3cea14b5c8c93/project.json) | One shot |


## Original game sound collections

Search for `Space`, `City`, or `Farms` in **Sound → Library → Browse**. Each collection provides 13 independent, editable PSG cues: three music loops (Title, Explore and Danger), plus ten event sounds. Import the cues you need individually. The loops are intended for game menu, exploration and danger tracks; event cues are short one-shots for UI, actions, feedback and outcomes. The world interaction cue is specific to the setting.

The original compositions use only three monophonic square-wave tone channels and the PSG noise channel. Space uses minor intervals and rising arpeggios; City uses a syncopated minor motif; Farms uses a slower major-key melody. Bass and harmony sustain across shorter melody and rhythm updates, making the loops useful for studying the pitch/time view. The named cues are not sampled audio or third-party music and are included under the catalog's MIT license. Preview looping does not automatically configure runtime game bindings.

| Cue | Space | City | Farms |
|---|---|---|---|
| Title | [Space Title](sound-effects/d43c2b1b618ebbc8441d0eddbfef89d14134eae1a78bb420a43dd3111dbb73e8/project.json) | [City Title](sound-effects/e0a4698f08b0a0543dcff10ec841a44ba4c729802989aac841305cb885cb6b32/project.json) | [Farms Title](sound-effects/c8fb97a313bcfb8f820934f10cdf284e7790f8cbbb60965bfee4ed4fd901a81b/project.json) |
| Explore | [Space Explore](sound-effects/f238ff382d450a86b19c902511d65616224f87e167bc5839826914266da2f949/project.json) | [City Explore](sound-effects/3915a9ea9d1b25a3cdfd9f60629024825960102eb28e6c03e7a8c049a599ff96/project.json) | [Farms Explore](sound-effects/79a148a0a860abf351f5efd420eab77f24777d7b2d761e6eeafb89e73e71f5c7/project.json) |
| Danger | [Space Danger](sound-effects/86c2d3cc256df69d62d798cbf5e4b037a6c3e44b4727615ab942667fc3b496b8/project.json) | [City Danger](sound-effects/c6cd5e0efb6fcf90c5ceab98333f8e0391a6e7bf337c161c3de281cc86b95407/project.json) | [Farms Danger](sound-effects/5444c2e9d2a51898bc69934c3fa248e033912afe0a9caa4a3bc39b371a61dae8/project.json) |
| Confirm | [Space Confirm](sound-effects/1433da73d3de9a3d3783de51bf28f47b1f386fa61870cae74acd4e8cd80cfb58/project.json) | [City Confirm](sound-effects/307300e6ed64fad12bbbbc20f358cbf6cabb322780e1667b4148872d8509002a/project.json) | [Farms Confirm](sound-effects/eb7ca500a66216debedec95d241c5f4cda97120a230524a304f218ec05b02cbb/project.json) |
| Pickup | [Space Pickup](sound-effects/425bc75800cf563731a73256b69ab6cf9d3e1ed0f74ff2d813a149093b067b64/project.json) | [City Pickup](sound-effects/64dbe40896bb5d486a96bc3e2e7f6bb602505553bc4955788736f6c8a65fcaa6/project.json) | [Farms Pickup](sound-effects/414815de0170343253b642d657bc224b8052963114919d3f050ac799d4acd945/project.json) |
| Error | [Space Error](sound-effects/71f35d756bf7c6ef35b2251b0ad038a81c2fd65c60039357d7bc41f703f03a2c/project.json) | [City Error](sound-effects/217b1399fcf2024a8073616fa4de4203576cc5f6b5044d793fb998972a9f4393/project.json) | [Farms Error](sound-effects/1bd448004cc5e08a48640f73f578a00ca987289c9d6636cab7a04fdf2d137fc0/project.json) |
| Damage | [Space Damage](sound-effects/38ec64f71a1f161d54dccd03fef5de184846f231f7ec99a0e46736a34ba15a0d/project.json) | [City Damage](sound-effects/1764dce4c544a89ced01c8a3373d0c2adecf2c5da713d681304175a1bbc53ad0/project.json) | [Farms Damage](sound-effects/ae0911019aedf2105cbdf61062971db7d1c1dfba3097a5e5d2f9ab1144b53865/project.json) |
| Move | [Space Move](sound-effects/392b5b6b4c50f1ec7d5ec20f5de70b46389e9af7adf3f0c8a60f9d1062084042/project.json) | [City Move](sound-effects/22ad0ffa0048dc764aa705e7acf033faf60f22117a670ecd62206e5496789987/project.json) | [Farms Move](sound-effects/4f471ff6962409b6227a64188097204b9bd9c60ea5b4e736c9a8c3ba3480b241/project.json) |
| Action | [Space Action](sound-effects/b55d65ef8e2d1641115a1a6160b79b6b6f8956b7b8eca8320d7dc543dbb1d5a8/project.json) | [City Action](sound-effects/fb8f7699d18e2d9b56f67848761d785ca900b7f867de646341796a711d7653a7/project.json) | [Farms Action](sound-effects/f8a4b9bdac060bd4ab1d2ea04e4347b1a4f64db9553d73ee881bcd935000f001/project.json) |
| Power up | [Space Power up](sound-effects/c0bcaa255502c7a5830beef9d0c9629814558f259c11fcefc37cf99129641ea8/project.json) | [City Power up](sound-effects/0933c8687c7f7ba5e0d014c8bd08c1f20c76a6430de623344ceb3202a941170b/project.json) | [Farms Power up](sound-effects/9674f049a7a231d574aabc2ebf1d98ebf6e61ec040aa679be0b1d93b8d5cfbfa/project.json) |
| Success | [Space Success](sound-effects/41f9130b5a992b626ff36c441a14749fd247ddbf08897f335f3f0fdc75f9357c/project.json) | [City Success](sound-effects/9e3ce58086a50116e6347dec4dd60d635d24fe1b2e68918fde0db5dc7d966739/project.json) | [Farms Success](sound-effects/c0160dd37c16e8033390193f79725c4f10c3dac03b7acb072b97b27bc6f0fa7a/project.json) |
| Failure | [Space Failure](sound-effects/535b6e9c1ede60ee0d5f5bd0c9f5003eff9b3ed8312eddbb41b71555ba8c6e5e/project.json) | [City Failure](sound-effects/27acd08eeca4a9021032fb174360a753fa605c922beab5093f0dae8198cfa7d5/project.json) | [Farms Failure](sound-effects/5ff98a0c9ba314978ab91b2d5160cfb156fd0b47513f3de286cfe143960970f7/project.json) |
| World interaction | [Space Dock](sound-effects/d6c5d3e6861e3113a15dbee4af36bffebdd8e32b071ac1a736346a473f15b83a/project.json) | [City Door](sound-effects/ee2ff55a2253a480902368ddb83b9f22e734979abd72e52aef1b29b2332b33b5/project.json) | [Farms Harvest](sound-effects/9f225fed5f643201671fe1173d33f87c8240c7f0b73ccf49264fa7aa54f6b070/project.json) |
