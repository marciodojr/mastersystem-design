# The Asset Library

An **asset** is a reusable piece of a game's graphics or audio. A Stone floor, a Gem pickup, a jumping sound, and a boss battle track are all assets. The **asset library** is the shared collection of editable assets that have been selected for reuse. Both editors open the bundled library at `romkit/library` when launched from the repository root. A **catalog** is the set of entries that the editors show when you choose **Library**.

A **library entry** pairs an editable `project.json` with an `entry.json` record. The record identifies the asset by a **stable ID** and includes information such as its role, recipe version, seed, and license. Published Tile Sets are under `romkit/library/tile-sets/`. Approved effects and music are under `romkit/library/sound/`. [Manually published sound copies](../guides/use-asset-library.md#publish-a-sound) use `sound-effects/` in the same catalog. The stable ID identifies the approved asset even when its display name resembles another entry's name. [Bundled catalog and coverage](../../romkit/library/README.md)

## Visual asset terms

| Editor term | What it means |
|---|---|
| **Tile** | An 8 × 8 pixel graphic. Each pixel selects a color from the project's shared palette. |
| **Palette** | The ordered table of 16 colors used by the tile project. Color positions matter when combining tiles from different projects. |
| **Tile role** | The visual asset's purpose. **Terrain** forms floors, walls, and edges. **Prop** furnishes the level with objects such as crates. **Pickup** depicts something the player can collect. **Hazard** marks a dangerous part of the level, such as floor spikes or lava. |
| **Terrain material** | What the generated floor and walls look like, such as Grass, Brick, or Stone. |
| **Terrain family** | A set of compatible tiles, such as related floors, walls, and caps. A **wall cap** is the tile that finishes the end of a wall. A **clean join** has matching colors along adjoining tile edges. |
| **Asset type** | What the generator draws for a Prop, Pickup, or Hazard. For example, **Hazard → Lava** selects a lava tile. |
| **Room material** | The backdrop used to preview a prop, pickup, or hazard. Switching the room from Grass to Stone keeps the chosen Lava asset. |
| **Room layout** | A grid that records where to place tiles by their position in the project. The **Room** preview assembles that grid with the current tile graphics and palette. |

An enemy is a game entity with its own behavior, movement, and often animation. A hazard tile marks a dangerous part of the level. The ROM code decides whether a prop blocks movement, a pickup can be collected, or a hazard causes damage. A **contact sheet** shows many assembled previews together so you can compare joins, repeated patterns, and how easy an object is to see against its backdrop. [Tiles and palettes](16-tiles-palettes.md) · [Generate and compare tile types](../guides/generate-assets.md#generate-a-hazard-tile)

## Audio asset terms

| Editor term | What it means |
|---|---|
| **Group** | A navigation category that organizes related audio roles, such as **Gameplay**, **Movement**, or **Music & Events**. |
| **Audio role** | When or why the game plays the sound. **Jump** plays on takeoff, **Landing** on ground contact, and **Error** when an action is rejected. |
| **Style** | How a role sounds. In **Error → Double Reject**, Error is the role and Double Reject is the two-pulse style. |
| **Sound effect** or **cue** | A sound that signals an action or event. A **one-shot** plays once, such as a pickup chime or a Boss Victory fanfare. |
| **Music loop** | A musical phrase intended to repeat, such as Ambience or Boss Battle. **Loop preview** makes the editor repeat it. The game controls repetition during play. |
| **Step** and **frame** | A step specifies PSG channel settings and how long to hold them. Its duration is measured in video frames. |

A sound project can hold several named effects. The kit encodes each one as a stream of writes to the Master System's **PSG**, its sound chip. A **channel budget** is the set of tone or noise channels reserved for a piece. **Channel sharing** is how the game decides which sound can use those channels when music and cues overlap. **Terminal mute** means a finished one-shot leaves its channels silent. [PSG steps and frames](17-steps-frames.md)

### Audio role and style reference

| Audio role | In-game use | Available styles |
|---|---|---|
| **Error** | An action is rejected or unavailable. | **Falling Beep** descends in pitch, **Double Reject** uses two separated pulses, and **Low Buzz** gives a brief low warning. |
| **Pickup** | The player collects an item. | **Rising Chime** climbs through three notes, **Coin Ping** is a bright metallic accent, and **Power Sparkle** uses a quick zigzag flourish. |
| **Confirm** | A menu choice or action succeeds. | **Soft Tick** is a short steady tone, **Double Tap** repeats the same pitch twice, and **Bright Chord** sounds two notes together. |
| **Damage** | A hit or hazard harms the player. | **Noise Hit** starts with noise and trails into a low tone, **Heavy Thud** drops in pitch after a bass-heavy attack, and **Shield Crack** uses two bursts of noise. |
| **Attack** | The player performs an attack. | **Melee Swing** swells into a short swish, **Projectile Launch** starts bright and drops quickly, and **Charged Release** builds to a stronger burst. |
| **Jump** | The player leaves the ground after starting a jump. | **Light Hop** is a quick rising chirp, **Spring Jump** bounces in pitch, and **Power Jump** adds a second tone to a stronger upward sweep. |
| **Landing** | The player touches the ground after being airborne. | **Soft Step** is a short muted contact, **Heavy Landing** adds a low impact, and **Skid Landing** trails into a scrape. |
| **Ambience** | Background music repeats during exploration. | **Ruins Echo** pairs a slow minor melody with soft bass, **Meadow Drift** uses short bright notes and moving bass, and **Lab Hum** combines a sustained drone with electronic pulses. |
| **Boss Battle** | Music repeats during a boss encounter. | **Boss Encounter** uses a pulsing bass and an urgent minor motif. |
| **Boss Victory** | A short musical cue marks a boss defeat. | **Heroic Fanfare** climbs to a held chord, **Quick Triumph** uses a short upbeat and a bright chord, and **Heavy Victory** ends two spaced low strikes with a broad chord. |
| **Player Death** | The player loses a life. | **Fading Fall** descends and fades into silence. |
| **Map Complete** | The player finishes a map or stage. | **Clear Cadence** uses a short pause followed by a bright finish. |
| **Power-up** | The player gains an ability or an extra life. | **Extra Life** is a quick sparkle for use during normal play. |

Play an **Attack** cue when the player performs the move, even on a miss. Play a **Damage** cue when a hit lands and harms a character. Play **Jump** on takeoff and **Landing** on ground contact.

## From generation to a ROM

1. **Generate** creates a **batch** of **candidates**, or variations to compare. A **recipe** defines what can vary, such as floor details or sound timing. A **seed** is the number that controls those variations. The same recipe version, selections, and seed reproduce the same batch. **New batch** advances the seed. In the audio editor, **Save batch** keeps the candidates available for later audition.
2. **Curation** is the process of comparing candidates and choosing which ones belong in the library. In Tiles, add a generated candidate to your project before publishing its set. **Import set** makes an editable copy of a published set. In Sound, **Approve** stores a cue in the library and **Add to project** makes a working copy.
3. **Save** writes the editable project. **Export** creates a **snapshot**, a folder of game-ready files from that state of the project. Tile exports contain `tiles.bin` and `palette.bin`. Sound exports contain one `.psg` stream per effect or music piece, with one pass per stream.
4. Save the selected assets in the workspace. The `smsengine.json` **manifest** lists the Go source and asset bindings. The builder encodes the saved assets and embeds them in the ROM. The game code decides where to draw graphics and when to play or repeat sounds. [Use library assets in a ROM project](../guides/use-asset-library.md#use-library-assets-in-a-rom-project) · [Build and play Library Room](../../romkit/examples/golibraryroom/README.md)
