# Curated SMS asset library

The tile and sound editors open this library by default when launched from the repository root. It contains editable projects for reuse in new games. The neighboring [examples](../examples) directory holds complete ROM projects that demonstrate the kit.

The [tiles](tiles) directory contains visual projects. The [sound](sound) directory contains effects and music. Each entry directory contains the editable `project.json` and its `entry.json` metadata. [Library entries, stable IDs, and other terms](../../docs/concepts/19-the-asset-library.md) The assets are original generated material under the repository's [MIT license](../../LICENSE).

Use **Generate → Library** in either editor to browse the catalog. **Approve** adds the selected candidate to the tracked library. Review additions as source changes. Use `-library-dir` for a separate scratch catalog. [Curation guide](../../docs/guides/use-asset-library.md)

## Catalog coverage

| Visual role | Entries | Coverage |
|---|---:|---|
| Terrain | 90 | 18 families each for Grass, Soil, Concrete, Brick, and Stone |
| Prop | 54 | 18 each for Crate, Boulder, and Column |
| Pickup | 48 | 16 each for Gem, Heart, and Coin |
| Hazard | 48 | 12 each for Spikes, Lava, Deep Water, and Quicksand |
| **Total** | **240** | A connected terrain family counts as one entry |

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

The library preserves the desktop approvals from the pilot. Additional entries were selected from seeded batches by comparing tile colors and patterns, or PSG pitch, duration, and attenuation. All visual entries were rendered in their saved room layouts. The bundled-library test also compares the palette colors across adjacent tile edges in each preview. Sound checks cover the encoded cues and terminal mute.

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
