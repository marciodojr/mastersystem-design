# Master System Emulator Roadmap

This index links to the versioned roadmaps. Each versioned file is the authoritative source for its milestone statuses, dependencies, checklists, and evidence.

[Grimoires game design and progress across releases](games/grimoires/game-design.md#progress-across-releases)

## Versions

- [v1.0.0: Emulator Foundation](roadmaps/v1.0.0.md): milestones 0-8.
- [v1.1.0: Contributor Onboarding](roadmaps/v1.1.0.md): milestones 9-13.
- [v1.2.0: SMS ROM Development Kit](roadmaps/v1.2.0.md): milestones 14-19.
- [v1.3.0: Go-to-Z80 ROM Development](roadmaps/v1.3.0.md): proposed milestones 20-25.
- [v1.4.0: Game Asset Library](roadmaps/v1.4.0.md): milestones 26-29.
- [v1.5.0: Unified SMS ROM Development](roadmaps/v1.5.0.md): proposed milestones 30-35.
- [v1.6.0: Agent Organization](roadmaps/v1.6.0.md): milestones 36-37.
- [v1.7.0: Build a Small Game in smsengine](roadmaps/v1.7.0.md): milestones 38-41.
- [v1.8.0: Standardize the smsengine Frontend](roadmaps/v1.8.0.md): milestones 42-46, all complete.
- [v1.9.0: Declarative YAML-Driven UI](roadmaps/v1.9.0.md): milestones 47-53, all complete.
- [v1.10.0: Modular SMS Engine editors](roadmaps/v1.10.0.md): milestones 54-62, all complete.
- [v1.11.0: Indexed tiles and reusable palettes](roadmaps/v1.11.0.md): milestones 63-68, all complete.
- [v1.12.0: Grimoires of the Fallen Kingdom](roadmaps/v1.12.0.md): milestones 69-74, milestones 69–73 complete. [Milestone 74](milestones/74-opening-playtest.md) awaits first-time player feedback.
- [v1.13.0: Beyond the village](roadmaps/v1.13.0.md): milestones 75–80 complete. Read the [release notes](releases/v1.13.0.md) or see the [round-trip playtest and cartridge budget](milestones/80-round-trip.md).
- [v1.14.0: The first dungeon](roadmaps/v1.14.0.md) covers milestones 81–86. All six are complete. Read the [release notes](releases/v1.14.0.md) or see the [three-room playtest and combat budget](milestones/86-three-room-journey.md).
- [v1.15.0: The first encounter](roadmaps/v1.15.0.md) covers milestones 87–92. Milestones 87–91 are complete. Players can [evade or stun moths](milestones/91-forest-patrol.md) on the way to the [healing fruit](milestones/90-healing-fruit.md) and the tablet. The [encounter replay](milestones/92-encounter-playtest.md) passed. First-time player observations remain open after [release](releases/v1.15.0.md) as part of milestone 92.
- [v1.16.0: A hidden chamber](roadmaps/v1.16.0.md) covers milestones 93–98 for optional ROM banking through 1 MiB and a fourth room in Grimoires. [Milestone 93](milestones/93-fourth-room-budget.md), [milestone 94](milestones/94-banked-cartridge.md), [milestone 95](milestones/95-switched-room-reads.md), [milestone 96](milestones/96-cartridge-sizes.md), [milestone 97](milestones/97-hidden-chamber.md) and [milestone 98](milestones/98-return-journey.md) are complete. Read the [release notes](releases/v1.16.0.md).

## Future release proposals

- [Import approved artwork](implementation-plans/concept-art-import.md) as editable tiles, sprites and timed animations. Start with a palette-constrained tile preview and test it on Grimoires. Release and milestone numbers remain open.

## Status key

- **Not started**: no scoped work is present.
- **In progress**: some scoped work exists, but exit criteria are incomplete.
- **Blocked**: progress depends on a recorded decision, prerequisite, or external constraint.
- **Complete**: all exit criteria are met and verified.

Status is tracked per milestone based on completed work and verification. A package directory or documentation stub alone does not satisfy a milestone's deliverables.

## Updating this roadmap

When changing a status or checklist item, cite the relevant deliverables and verification in the change description. Mark a milestone **Complete** only when every listed task and its exit criteria are satisfied. If work cannot proceed, mark it **Blocked** and record the specific blocker next to the milestone; do not treat planned or stub work as complete.
