# Bundled SMS asset library

The library contains editable Tile Sets, sound effects, and music for reuse in ROM projects. Each entry contains `project.json` and its `entry.json` metadata. The bundled assets are covered by the repository’s [MIT license](../../LICENSE).

Open **Tiles → Library** to browse, import, or publish a Tile Set. Open **Sound → Library → Browse** to browse and audition sound. Use `-library-dir` to select a different catalog. [Library guide](../../docs/guides/use-asset-library.md)

## Go example Tile Sets

| Example | Published Tile Set | Patterns |
|---|---|---:|
| [Asset pilot room](../examples/goassetpilot/README.md) | [Asset pilot room](tile-sets/8fd14581325e0ee288c9f7907ba85a12a74e2f429b74477924c6d8b43960b566/project.json) | 5 |
| [Go Pickup Room Tile Set](../examples/gopickuproom/README.md) | [Go Pickup Room Tile Set](tile-sets/2b6b06e65dd817e96f5e19457bcd357146d286be26caf64ecc8e6faf2564ca7c/project.json) | 198 |
| [Green screen](../examples/gofill/README.md) | [Green screen](tile-sets/0fd9c9cb96330ace838c88b634088b68c640ca8b67887d26fda7393eb23dd58d/project.json) | 1 |
| [Interactive pickup](../examples/gopickup/README.md) | [Interactive pickup](tile-sets/b153181ec3a58ac0b95f5eaba67d6754fe9348c5d845b68194e4ce3af1da693b/project.json) | 1 |
| [Library room](../examples/golibraryroom/README.md) | [Library room](tile-sets/218ba39ce97a4484042ad927d1d617587455dd83e6b6c8843d31b5f2f5e393d7/project.json) | 11 |
| [Mode 4 starter](../examples/mode4/README.md) | [Mode 4 starter](tile-sets/9eb447221aba5df419aa3c3c29b040d30eafb62552314457d0f4c18f8168e2d7/project.json) | 1 |
| [Pickup chime](../examples/psg/README.md) | [Pickup chime](tile-sets/d442d3ebaafaede890e79c6d61acb87aa5474f8cbf17c058df623fbdd4f021f7/project.json) | 1 |
| [Pickup gem tiles](../examples/gotiles/README.md) | [Pickup gem tiles](tile-sets/8295299518cb755425550dc283179c72162c210ebbd8d2f4bc2c3c996d131a9a/project.json) | 1 |
| [Tile and sound](../examples/goassets/README.md) | [Tile and sound](tile-sets/ffc63368cf16573cde32574add0ac7fbade43c59678df71ed2e5b528772e2c8e/project.json) | 1 |


The Green screen set contains a solid green tile matching the demo backdrop. Pickup chime includes a blank tile for reuse. Those examples do not use a tile asset in their ROMs.

## Go example sounds

Search for the example name in **Sound → Library → Browse**. Each of the 16 items is an independent snapshot of one authored effect. Examples with several effects use short cue labels to keep names within 24 characters. Green screen, Mode 4 starter and Pickup gem tiles have no sound assets.

| Example | Source effect | Published sound | Preview |
|---|---|---|---|
| [Asset pilot room](../examples/goassetpilot/README.md) | Confirm | [Asset pilot room Confirm](sound-effects/a57d8a0987e7706c3df58900b1257e452b0fae48ddbb8a84284d9af6bd5ac3a9/project.json) | One shot |
| [Asset pilot room](../examples/goassetpilot/README.md) | Damage | [Asset pilot room Damage](sound-effects/5a88ccc8ad3a12eee0567e11e82f3c505f63ce2eb0e3267d2ca4c2facb240274/project.json) | One shot |
| [Asset pilot room](../examples/goassetpilot/README.md) | Error | [Asset pilot room Error](sound-effects/42c39a8188d2e519d349da73b5e40982b224b59451c86278509db586a6f789e4/project.json) | One shot |
| [Asset pilot room](../examples/goassetpilot/README.md) | Pickup | [Asset pilot room Pickup](sound-effects/c7cdab07a62a2ef495cbdc52a3766fc0bee47efaaeddf4b65b0efeb54396e948/project.json) | One shot |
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

## Sound catalog

| Core audio role | One-shot effects |
|---|---:|
| Error | 24 |
| Pickup | 24 |
| Confirm | 24 |
| Damage | 24 |
| Attack | 22 |
| Jump | 21 |
| Landing | 21 |
| **Total** | **160** |

The sound catalog preserves the pilot approvals. Sound checks cover the encoded cues and terminal mute.

## Starter music and event picks

These first-pass picks cover the required music and named events. The catalog also keeps the approved alternatives for comparison. Each pick uses tone channels 1 and 2 and exports as one pass in NTSC video frames. The editor repeats the loop projects during preview. The game handles repeat and channel sharing at runtime.

| In-game use | Editable project | Preview | Frames |
|---|---|---|---:|
| Ambience | [Ruins Echo 01](sound/09cca61ae1425cf59b9a99911bd39ea87ab10f76006513a56acec416b7467be0/project.json) | Loop | 264 |
| Boss Battle | [Boss Encounter 01](sound/efad26d2a4ce72d2bc7cbb3c9acf3383dd69096958dcd72a84e6d2606958ac89/project.json) | Loop | 208 |
| Boss Victory | [Heroic Fanfare 01](sound/7feccd8b203eb58d714029eb4e22120123f298b8fb835975b64dc3f92e8f6d24/project.json) | One shot | 51 |
| Player Death | [Fading Fall 01](sound/99b1fe672ddb1fd2570bd13dc1719985851cda2d785d939d9acc0543403e4d55/project.json) | One shot | 52 |
| Map Complete | [Clear Cadence 01](sound/bc3064a10a1150787997b939f0ab2b08752ec9546c8cf7140868ef63aa1fdff9/project.json) | One shot | 35 |
| Power-up | [Extra Life 01](sound/68f6abd9eaca68d6675da40e280d681df540fc909b0ce503c85c7ad3d75798ca/project.json) | One shot | 22 |
