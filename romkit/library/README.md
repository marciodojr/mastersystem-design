# Bundled SMS asset library

The library contains editable Tile Sets, sound effects, and music for reuse in ROM projects. Each entry contains `project.json` and its `entry.json` metadata. The bundled assets are covered by the repository’s [MIT license](../../LICENSE).

Open **Tiles → Library** to browse, import, or publish a Tile Set. Open **Sound → Generate → Library** to browse and audition sound. Use `-library-dir` to select a different catalog. [Library guide](../../docs/guides/use-asset-library.md)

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
