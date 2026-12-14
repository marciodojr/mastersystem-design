# Bundled SMS asset library

The library contains editable Tile Sets, sound effects, and music for reuse in ROM projects. Each entry contains `project.json` and its `entry.json` metadata. The bundled assets are covered by the repository’s [MIT license](../../LICENSE).

Open **Tiles → Library** to browse, import, or publish a Tile Set. Open **Sound → Library → Browse** to browse and audition sound. To share a local effect, choose **Sound → Library → Publish**, select the effect and choose **Publish copy**. Use `--library-dir` to select a different catalog. [Library guide](../../docs/guides/use-asset-library.md)

## Go example Tile Sets

The six shared previews in `palettes/` preserve the original swatch order. Version 3 Tile Sets store two optional preview IDs in slot order. The bundled sets put the original preview in slot 0. Grimoires also supplies Slate roofs in slot 1 for its traveler, gate and ruined chamber. Each ID is the SHA-256 digest of the 16 ordered color bytes. Import keeps the destination palettes and copies all indices unchanged.

The bundled `tile-sets/` folder contains the eight Tile Sets published from examples with graphics. Search for an example name in **Tiles → Library → Browse** to inspect its patterns and palette.

| Example | Published Tile Set | Patterns |
|---|---|---:|
| [Asset pilot room](../examples/goassetpilot/README.md) | [Asset pilot room](tile-sets/8fd14581325e0ee288c9f7907ba85a12a74e2f429b74477924c6d8b43960b566/project.json) | 5 |
| [Go Pickup Room Tile Set](../examples/gopickuproom/README.md) | [Go Pickup Room Tile Set](tile-sets/2b6b06e65dd817e96f5e19457bcd357146d286be26caf64ecc8e6faf2564ca7c/project.json) | 198 |
| [Grimoires of the Fallen Kingdom](../examples/grimoires/README.md) | [Grimoires of the Fallen Kingdom](tile-sets/80f7c7dd75109b27b4b0010b98a1d95151d3030bec1fe71d776ca60d8b6244d2/project.json) | 309 |
| [Interactive pickup](../examples/gopickup/README.md) | [Interactive pickup](tile-sets/b153181ec3a58ac0b95f5eaba67d6754fe9348c5d845b68194e4ce3af1da693b/project.json) | 1 |
| [Library room](../examples/golibraryroom/README.md) | [Library room](tile-sets/218ba39ce97a4484042ad927d1d617587455dd83e6b6c8843d31b5f2f5e393d7/project.json) | 11 |
| [Mode 4 starter](../examples/mode4/README.md) | [Mode 4 starter](tile-sets/9eb447221aba5df419aa3c3c29b040d30eafb62552314457d0f4c18f8168e2d7/project.json) | 1 |
| [Pickup gem tiles](../examples/gotiles/README.md) | [Pickup gem tiles](tile-sets/8295299518cb755425550dc283179c72162c210ebbd8d2f4bc2c3c996d131a9a/project.json) | 1 |
| [Tile and sound](../examples/goassets/README.md) | [Tile and sound](tile-sets/ffc63368cf16573cde32574add0ac7fbade43c59678df71ed2e5b528772e2c8e/project.json) | 1 |

## Go example sounds

The bundled `sound-effects/` folder contains only the 23 sounds published from the Go examples. Search for an example name in **Sound → Library → Browse**. Each publication is an independent snapshot of one effect. Examples with several effects use short cue labels to keep names within 24 characters. Green screen, Mode 4 starter and Pickup gem tiles have no sound assets.

| Example | Source effect | Published sound | Preview |
|---|---|---|---|
| [Asset pilot room](../examples/goassetpilot/README.md) | Confirm | [Asset pilot room Confirm](sound-effects/a57d8a0987e7706c3df58900b1257e452b0fae48ddbb8a84284d9af6bd5ac3a9/project.json) | One shot |
| [Asset pilot room](../examples/goassetpilot/README.md) | Damage | [Asset pilot room Damage](sound-effects/5a88ccc8ad3a12eee0567e11e82f3c505f63ce2eb0e3267d2ca4c2facb240274/project.json) | One shot |
| [Asset pilot room](../examples/goassetpilot/README.md) | Error | [Asset pilot room Error](sound-effects/42c39a8188d2e519d349da73b5e40982b224b59451c86278509db586a6f789e4/project.json) | One shot |
| [Asset pilot room](../examples/goassetpilot/README.md) | Pickup | [Asset pilot room Pickup](sound-effects/c7cdab07a62a2ef495cbdc52a3766fc0bee47efaaeddf4b65b0efeb54396e948/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Fountain | [Grimoires Fountain](sound-effects/7a90643f6fcb89e5b7cc896b755c355234bdd593f037777c364a8317fa7c0436/project.json) | Loop |
| [Grimoires](../examples/grimoires/README.md) | Light | [Grimoires Light](sound-effects/54d597a1fb9e19f78b1e3aa7cf37b77f9abdfa562e0bbca20b674eb6f19d82a5/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Page | [Grimoires Page](sound-effects/71b1e69d88cf02e356e4044b104712479beef445cb81e68b622b81e3dd201580/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Ruins | [Grimoires Ruins](sound-effects/05b681fcb2e7e842d4c085e6e9d01935ba4d2e9572bbd7e0944b05cedf7bd380/project.json) | Loop |
| [Grimoires](../examples/grimoires/README.md) | Thorns | [Grimoires Thorns](sound-effects/db644c3dec15a9245021743719756e247721155991dd3dca5350ea63ea91c9b4/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Fruit | [Grimoires Fruit](sound-effects/0686fb6ba19603337832e81ecf80dfce41db323abf18e9d33162c56336747c42/project.json) | One shot |
| [Grimoires](../examples/grimoires/README.md) | Village | [Grimoires Village](sound-effects/2817ce3b0616132d9e03b64ebeb4eb1552af1b8e9ef18f8e3cd49f37f14c6858/project.json) | Loop |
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
