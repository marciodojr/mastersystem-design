# Grimoires of the Fallen Kingdom — Original concept

[Shared conversation “Black Clover Manga Knowledge”](https://chatgpt.com/share/6b1e86e7-bb18-83ea-9989-d130e599a618) · [Living game design](game-design.md) · [Progress across releases](game-design.md#progress-across-releases)

This archive preserves all four visible messages in their original order and wording. The speaker labels and navigation are editorial additions. The proposals below describe the initial idea. Track decisions and changes in the living game design.

| Explore the proposal | Sections |
|---|---|
| Adventure | [Game concept](#1-game-concept) · [Story](#2-story-structure) · [Ten chapters](#campaign) · [Magic](#3-magic-system) |
| SMS Engine | [Requirements](#4-game-mechanics-as-engine-requirements) · [Existing editors](#5-integration-with-your-existing-editors) · [Proposed editors](#6-new-editors-that-the-game-could-introduce) |
| Development | [Tutorial series](#7-video-tutorial-roadmap) · [First playable adventure](#8-development-strategy) |

## Conversation

---

**User**

Do you know about Black Clover manga?

---

**ChatGPT**

Yes! **Black Clover**, written and illustrated by Yūki Tabata.

I'm familiar with its universe, including:

- **Magic system** — mana, grimoires, magic attributes, spells and Mana Zone.
- **Anti-Magic** — Asta, Liebe and the five-leaf grimoire.
- **Magic Knights** — squads, ranks, captains and the Wizard King.
- **Kingdoms** — Clover, Diamond, Heart and Spade.
- **Devils** — contracts, Devil Union and the Tree of Qliphoth.
- **Advanced techniques** — Mana Skin, Mana Method, True Magic, Ultimate Magic and Zetten.
- **Characters, lore and major story arcs**, including manga developments beyond the original anime.

Are you thinking about discussing the manga itself or using its magic system as inspiration for a game in your Sega Master System engine?

---

**User**

I would like to create a fan game based on this manga, the idea is to have a complex history and mecanics to help validate my SMS Engine capabilities and also help in with future video tutorials about the engine.

---

**ChatGPT**

I think this is an excellent opportunity to develop a **reference game for your SMS Engine**, serving three purposes simultaneously.

- **Engine validation** — expose architectural limitations and missing features.
- **Educational material** — provide a continuous project for your video tutorials.
- **Game development** — produce a complete, enjoyable game that demonstrates what your engine can achieve.

I would create an original fantasy adventure inspired by Black Clover's magic system, social hierarchy, magical squads and character progression, with its own characters, kingdoms and storyline.

# 1. Game concept

**Working title:** Grimoires of the Fallen Kingdom

| Property | Description |
|---|---|
| Platform | Sega Master System |
| Genre | Action RPG |
| Perspective | Top-down |
| World | Semi-open and interconnected |
| Combat | Real-time |
| Progression | Skills, spells, equipment and reputation |
| Campaign | Chapter-based |
| Playtime target | 6–10 hours |
| Save system | Battery-backed SRAM |
| Visual style | 8-bit pixel art |

I would take inspiration from the mechanics of several games.

| Game | Inspiration |
|---|---|
| Golden Axe Warrior | World exploration |
| Ys | Action RPG progression |
| Phantasy Star | Worldbuilding and narrative |
| Wonder Boy III | Abilities unlocking new areas |
| Zelda | Dungeons and environmental puzzles |
| Final Fantasy | Magic and character development |

# 2. Story structure

The world is divided into four kingdoms, each possessing a different understanding of magic.

Every citizen receives a magical book upon reaching maturity. However, the protagonist receives an ancient book whose pages have been deliberately erased.

Throughout the adventure, the player recovers these pages and discovers that the history of the kingdoms has been manipulated.

Each recovered page introduces new abilities and reveals part of the world's forgotten history.

## Campaign

| Chapter | Story | Mechanics introduced |
|---|---|---|
| 1 | The Forgotten Village | Movement, dialogue, interaction |
| 2 | The Ceremony | Inventory and magic |
| 3 | The Entrance Trial | Combat and enemy AI |
| 4 | The Magical Orders | Factions and reputation |
| 5 | The First Mission | Quests and companions |
| 6 | The Ancient Ruins | Puzzles and dungeons |
| 7 | The Border Conflict | Multiple maps and conditional events |
| 8 | The Betrayal | Narrative decisions |
| 9 | The Forbidden Archive | Advanced magic and transformations |
| 10 | The Fallen Kingdom | Boss phases and multiple endings |

# 3. Magic system

This is where I would concentrate most of the game's mechanical complexity.

## Magic attributes

| Attribute | Combat | Exploration |
|---|---|---|
| Fire | Burning damage | Destroy vegetation |
| Water | Area attacks | Extinguish flames |
| Wind | Knockback | Cross gaps |
| Earth | Defense | Create platforms |
| Lightning | Chain damage | Activate mechanisms |
| Ice | Immobilization | Freeze rivers |
| Light | Fast projectiles | Illuminate caves |
| Shadow | Stealth | Traverse barriers |
| Void | Dispel magic | Remove magical seals |

Every magic attribute should have applications both inside and outside combat.

## Spell progression

Spells could evolve according to their usage, story events and recovered pages.

```mermaid
flowchart TD
    A[Fire Magic] --> B[Fireball]
    B --> C[Multiple Fireballs]
    B --> D[Explosive Fireball]
    B --> E[Fire Shield]
    C --> F[Fire Storm]
    D --> F
    E --> G[Flame Armor]
```

This would help validate your engine's capacity to represent reusable abilities through data definitions.

# 4. Game mechanics as engine requirements

I would maintain a direct relationship between game features and engine capabilities.

| Game mechanic | Engine capability | Complexity |
|---|---|---|
| Walking | Animation and collision | Low |
| NPC interaction | Entity system | Low |
| Dialogue | Text rendering | Low |
| Doors | Map transitions | Low |
| Treasure chests | Persistent state | Low |
| Magic projectiles | Dynamic entities | Medium |
| Enemy behavior | State machines | Medium |
| Inventory | UI components | Medium |
| Equipment | Attribute modifiers | Medium |
| Quests | Event system | Medium |
| Environmental puzzles | Map mutation | Medium |
| Companion characters | AI and navigation | High |
| Boss battles | Scripted behavior | High |
| Branching dialogue | Conditional scripting | High |
| Multiple endings | Global world state | High |
| Transformations | Dynamic graphics loading | High |
| Large interconnected world | ROM banking | High |
| Save and load | Serialization and SRAM | High |

# 5. Integration with your existing editors

Considering the tools you already have, this game could guide their evolution.

## Map Editor

Your four existing tools would have very concrete responsibilities.

| Tool | Game usage |
|---|---|
| **Visual** | Terrain, buildings, decorations and dungeons |
| **Env.** | Collision, water, hazards and interactive terrain |
| **Entities** | NPCs, enemies, doors, chests and triggers |
| **Select** | Inspection, configuration and bulk editing |

## Tile Editor

- Animated water and lava.
- Destructible terrain.
- Day and night palette variations.
- Dungeon-specific tilesets.
- Reusable building components.

## Sound Editor

- Overworld music.
- Village themes.
- Dungeon ambience.
- Boss battle music.
- Spell sound effects.
- Dialogue sounds.
- Musical transitions.

## Built-in Emulator

- Start directly on a selected map.
- Start with a predefined inventory.
- Force a specific quest state.
- Inspect entity attributes.
- Visualize collision layers.
- Monitor sprite usage.
- Inspect VRAM and RAM consumption.
- Simulate boss encounters.

These debugging capabilities could become a major differentiator for your engine.

# 6. New editors that the game could introduce

I would let the game's requirements drive the creation of new editors.

| Editor | Responsibility |
|---|---|
| Sprite Editor | Character graphics and animations |
| Entity Editor | Reusable entity definitions |
| Dialogue Editor | Conversations and choices |
| Event Editor | Triggers, actions and conditions |
| Quest Editor | Objectives and progression |
| Magic Editor | Abilities and effects |
| Item Editor | Equipment and consumables |
| UI Editor | Menus, HUD and interfaces |
| World Editor | Map connections and regions |
| Cutscene Editor | Scripted narrative sequences |

Given your existing YAML-based architecture, several of these editors could share a common property inspector and definition system.

For example, a spell could be represented conceptually as:

```yaml
id: fireball
name: Fireball
type: projectile
attribute: fire

cost:
  mana: 5

cooldown: 30

projectile:
  sprite: fireball_small
  speed: 2
  lifetime: 60

on_collision:
  - action: damage
    amount: 10

  - action: apply_status
    status: burning
    duration: 120

  - action: play_sound
    sound: fire_impact

  - action: destroy_self
```

The engine's build pipeline could compile these definitions into compact runtime data for the Z80.

# 7. Video tutorial roadmap

I would organize the tutorials into seasons, with every episode contributing to the same playable game.

## Season 1 — Building the world

1. Creating the project.
2. Understanding SMS graphics.
3. Creating palettes and tilesets.
4. Building the first village.
5. Configuring collisions.
6. Creating the protagonist.
7. Implementing movement.
8. Connecting maps.

## Season 2 — Bringing the world to life

9. Creating NPCs.
10. Implementing dialogue.
11. Creating interactive objects.
12. Implementing events.
13. Creating the first quest.
14. Implementing persistent state.

## Season 3 — Combat and magic

15. Creating enemies.
16. Implementing enemy AI.
17. Creating a health system.
18. Implementing magic.
19. Creating projectiles.
20. Implementing status effects.
21. Creating the first boss.

## Season 4 — RPG systems

22. Inventory.
23. Equipment.
24. Experience and levels.
25. Spell progression.
26. Shops and currency.
27. Save and load.

## Season 5 — Advanced development

28. Environmental puzzles.
29. Animated terrain.
30. Cutscenes.
31. Branching narratives.
32. ROM banking.
33. Performance optimization.
34. Debugging with the integrated emulator.
35. Building and releasing the ROM.

# 8. Development strategy

I would start with a **vertical slice** representing approximately 20–30 minutes of gameplay.

The first playable version would contain:

- One village.
- One forest.
- One dungeon.
- Five NPCs.
- Three enemy types.
- Three spells.
- One environmental puzzle.
- One boss.
- One main quest.
- Two optional quests.
- One narrative decision.
- Save and load functionality.

This is enough to exercise most fundamental engine subsystems before investing in the complete campaign.

---

**My strongest recommendation** is to treat this game as an executable specification of your SMS Engine.

Whenever you implement a game mechanic, consider three questions:

1. Can this mechanic be reused by another game?
2. Can a developer configure it through the engine's editors?
3. Can it be demonstrated independently in a tutorial?

This also aligns with your previous ideas about **Desenvolvimento Axiomático de Software com IA**. Each reusable mechanic becomes a formally specified capability that can subsequently be delegated to Codex, tested independently and composed into more complex behaviors.

I would even maintain three complementary documents throughout development.

- **Game Design Document (GDD)** — what the game should be.
- **Engine Requirements Document (ERD)** — what the engine must support.
- **Tutorial Roadmap** — how developers will learn to build it.

The game would become the common thread connecting all three.
