# Master System Emulator Roadmap

This index links to the versioned roadmaps. Each versioned file is the authoritative source for its milestone statuses, dependencies, checklists, and evidence.

[Escape the Red Suns game design](games/red-suns/game-design.md) · [Tidewatch game design](games/tidewatch/game-design.md) · [Bernadete's Adventures game design](games/bernadete/game-design.md) · [Grimoires game design and progress across releases](games/grimoires/game-design.md#progress-across-releases)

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
- [v1.12.0: Grimoires of the Fallen Kingdom](roadmaps/v1.12.0.md): milestones 69–74 complete. [Opening playtest and tutorial results](milestones/74-opening-playtest.md).
- [v1.13.0: Beyond the village](roadmaps/v1.13.0.md): milestones 75–80 complete. Read the [release notes](releases/v1.13.0.md) or see the [round-trip playtest and cartridge budget](milestones/80-round-trip.md).
- [v1.14.0: The first dungeon](roadmaps/v1.14.0.md) covers milestones 81–86. All six are complete. Read the [release notes](releases/v1.14.0.md) or see the [three-room playtest and combat budget](milestones/86-three-room-journey.md).
- [v1.15.0: The first encounter](roadmaps/v1.15.0.md) covers milestones 87–92. Milestones 87–91 are complete. Players can [evade or stun moths](milestones/91-forest-patrol.md) on the way to the [healing fruit](milestones/90-healing-fruit.md) and the tablet. The [encounter replay](milestones/92-encounter-playtest.md) passed. First-time player observations remain open after [release](releases/v1.15.0.md) as part of milestone 92.
- [v1.16.0: A hidden chamber](roadmaps/v1.16.0.md) covers milestones 93–98 for optional ROM banking through 1 MiB and a fourth room in Grimoires. [Milestone 93](milestones/93-fourth-room-budget.md), [milestone 94](milestones/94-banked-cartridge.md), [milestone 95](milestones/95-switched-room-reads.md), [milestone 96](milestones/96-cartridge-sizes.md), [milestone 97](milestones/97-hidden-chamber.md) and [milestone 98](milestones/98-return-journey.md) are complete. Read the [release notes](releases/v1.16.0.md).
- [v1.17.0: From artwork to optimized Tile Sets](roadmaps/v1.17.0.md) covers milestones 99–107. Use SMS Engine and CLI skills to convert whole sheets, reuse flipped and rotated tiles, [edit the assembled artwork](implementation-plans/106-tile-set-editing.md) and place a broken pillar fragment in the Grimoires dungeon. [Milestone 99](milestones/99-pillar-fragment.md), [milestone 100](milestones/100-artwork-conversion.md), [milestone 101](milestones/101-pattern-reuse.md), [milestone 102](milestones/102-tile-set-cli.md), [milestone 103](milestones/103-cobra.md), [milestone 104](milestones/104-tile-set-skills.md) and [milestone 105](milestones/105-workspace-import.md) are complete. [Milestone 106](milestones/106-sheet-editing.md) and [milestone 107](milestones/107-dungeon-fragment.md) are complete. Read the [release notes](releases/v1.17.0.md).
- [v1.18.0: Consistent SMS Engine interfaces and editor code](roadmaps/v1.18.0.md) covers milestones 108–113. The [reference review](milestones/108-editor-references.md), [catalog](milestones/109-workspace-catalog.md), [operation examples](milestones/110-editor-operations.md), [planning workflow](milestones/111-frontend-planning.md), [automated checks](milestones/112-frontend-checks.md) and [artwork comparison pilot](milestones/113-artwork-comparison.md) are complete. Read the [release notes](releases/v1.18.0.md).
- [v1.19.0 — Tiles workspace review](roadmaps/v1.19.0.md) covers milestones 114–123, all complete. See the [end-to-end results](milestones/123-end-to-end.md) and [release notes](releases/v1.19.0.md). Start with the [hover labels and backdrop review](milestones/114-tiles-review.md), then [review each Tiles control](milestones/tiles-control-checklist.md) through Undo, Redo, Save, Discard changes and its code and package diagrams.
- [v1.20.0 — Grimoires and the unanswered bell](roadmaps/v1.20.0.md) covers milestones 124–132. See the [release notes](releases/v1.20.0.md). The [two-spell prototype](milestones/124-two-spells.md), [bellringer encounter](milestones/125-bellringer.md), [Wind page](milestones/126-wind-page.md), [moth crossing](milestones/127-wind-moths.md), [possession at the curtain](milestones/128-lady-at-curtain.md), [first miniboss fight](milestones/129-drive-out-the-demon.md), [mural reveal](milestones/130-wind-mural.md) and [two-toll reply](milestones/131-answer-the-bell.md) are complete. The [homeward playtest](milestones/132-homeward-journey.md) is in progress. Revealing the mural opens a passage to the bell and bellringer in the winter ruins. Players were unsure what the bell was for. The Wind page, lady and bellringer now explain the signal. An unaided playtest of the revised clues is still open.
- [v1.21.0 — Grimoires and the names beneath the ivy](roadmaps/v1.21.0.md) covers milestones 133–138. See the [release notes](releases/v1.21.0.md). The [third-page prototype](milestones/133-third-page-budget.md) is complete. The [village scribe](milestones/134-scribe.md) now identifies the names after Light reveals Velis. The [Fire page](milestones/135-fire.md) lights the winter city brazier. The [bramble guard](milestones/136-bramble-guard.md) now patrols the forest detour. The [choice at the gate](milestones/137-names.md) is playable. The roadmap closed after players confirmed they understood Fire. See the [route comparison and retest limits](milestones/138-journey.md).
- [v1.22.0 — Sprites workspace review](roadmaps/v1.22.0.md) covers milestones 139–146, all complete. All [123 controls](milestones/sprites-control-checklist.md) passed scripted checks. See the [playable pickup verification](reviews/sprites/146-playable-pickup/workflow.md) and [release notes](releases/v1.22.0.md).
- [v1.23.0 — Bernadete's Adventures](roadmaps/v1.23.0.md) covers milestones 147–153. Milestones 147–152 are complete. [Play all twelve phases](../romkit/examples/bernadete/README.md), see the [replay results](milestones/147-153-bernadete.md#walking-tick-and-dots-markings) or read the [release notes](releases/v1.23.0.md). Milestone 153 awaits an unaided first-time playtest.
- [v1.24.0 — Learn SMS Engine with Escape the Red Suns](roadmaps/v1.24.0.md) covers milestones 154–161. [Desktop downloads](https://omg.xyz.br/install.html), the [optional game](https://github.com/marciodojr/mastersystem-design/releases/download/v1.24.0/red-suns-complete-game.zip) and [seven lessons](https://omg.xyz.br/tutorials.html) are live. See the [release notes](releases/v1.24.0.md) and [verification results](milestones/161-desktop-course.md). Hands-on desktop checks and a new reader run remain open.
- [v1.25.0 — SMS Engine Welcome screen](roadmaps/v1.25.0.md) has one milestone. [162 · Welcome screen](milestones/162-welcome.md) is complete. See the [release notes](releases/v1.25.0.md) and [downloads](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.25.0).
- [v1.26.0 — Desktop identity and signed downloads](roadmaps/v1.26.0.md) covers milestones 163–166. The [published release](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.26.0) includes the new desktop icon and signed Linux downloads. See the [verification record](milestones/166-download-verification.md) for results and remaining desktop checks. Windows signing and macOS Developer ID signing and notarization follow in a future release.
- [v1.27.0 — Tidewatch, a second SMS Engine tutorial](roadmaps/v1.27.0.md) covers milestones 167–177. The [Red Suns visual review](milestones/167-red-suns-visuals.md) is complete. The [Lantern Pier prototype](milestones/168-lantern-pier.md) passed both emulators. [Both courses](milestones/169-two-courses.md) now open independently in development builds. [Lesson 1](guides/tidewatch/01-pier.md) lets you change the route and defend it. [Lesson 2](guides/tidewatch/02-towers.md) introduces six towers and three practice waves. [Lesson 3](guides/tidewatch/03-enemies.md) teaches an editable walk and twelve enemy counters. [Lesson 4](guides/tidewatch/04-upgrades.md) adds 24 upgrades across twelve branches. [Lesson 5](guides/tidewatch/05-items.md) adds 18 items and a Net cast made in Sound. [Lesson 6](guides/tidewatch/06-fleet.md) completes the 30-wave campaign with three bosses. [Lesson 7](guides/tidewatch/07-opening.md) changes Skitter spacing and the price of Pierce in a separate project. Verification of both courses remains open.

## Future release proposals

- Continue the [artwork study](concepts/22-artwork-import-filters.md) after the [comparison pilot](roadmaps/v1.18.0.md#113-try-the-workflow-on-artwork-comparison). Evaluate filters and palette generation against visual detail and tile usage.
- [Extend artwork import](implementation-plans/concept-art-import.md) to sprites and timed animations after the static tile workflow. Release and milestone numbers remain open.

## Status key

- **Not started**: no scoped work is present.
- **In progress**: some scoped work exists, but exit criteria are incomplete.
- **Blocked**: progress depends on a recorded decision, prerequisite, or external constraint.
- **Complete**: all exit criteria are met and verified.

Status is tracked per milestone based on completed work and verification. A package directory or documentation stub alone does not satisfy a milestone's deliverables.

## Updating this roadmap

When changing a status or checklist item, cite the relevant deliverables and verification in the change description. Mark a milestone **Complete** only when every listed task and its exit criteria are satisfied. If work cannot proceed, mark it **Blocked** and record the specific blocker next to the milestone; do not treat planned or stub work as complete.
