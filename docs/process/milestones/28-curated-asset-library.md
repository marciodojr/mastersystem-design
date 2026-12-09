# M28 process record — Editor workflow and curated asset library

[Milestone plan](../../milestones/28-curated-asset-library.md) · [v1.4.0 roadmap](../../roadmaps/v1.4.0.md)

## Sound editor pilot

Added an Error batch audition panel in the existing sound editor. It uses the M27 recipe and the existing PSG preview path. The selected cue is copied into the current project and gets a unique name when needed. Batches stay in memory for this first implementation.

Built and opened the sound editor on the desktop and verified that the Generate button was visible. The scripted click sequence did not establish a successful desktop insertion. The editor regression test verified candidate selection, preservation of existing effects, an independent editable copy, and repeat insertion with a unique name. Passed `EGL_PLATFORM=x11 go test -count=1 ./cmd/smssound ./cmd/smsasset ./internal/romkit/...`. Interactive audition and insertion, saved batches, the tile preview, and the curated library remain open.

## Desktop audition and save

The pilot author confirmed that audio preview, Add to project, and Save worked in the new sound editor workflow. The saved pilot project contains the original effect and an inserted Error cue. This completes the interactive check of the first sound editor workflow. Persisted batches, additional themes, and tile editor work remain open.

## Live tile preview

Added `smstile -preview-layout` to open the room layout from an M27 batch manifest. The Room view uses the active tile pixels and palette, with tile slots matching export order. Clicking a room cell selects that tile. Tile view remains available for isolated and repeated previews.

Opened a working copy of the edited Grass 06 project with the seed-42 Grass manifest and verified the room rendered on the desktop. The tile editor test covers layout loading, selecting a room cell, and handling an absent tile slot. Passed `EGL_PLATFORM=x11 go test -count=1 ./cmd/smstile ./cmd/smssound ./cmd/smsasset ./internal/romkit/...`. The pilot author confirmed that tile edits update the room immediately. Interactive palette changes have not been reported separately.

## Terrain picker

Added in-editor generation for Grass, Soil, and Concrete. The material picker shows eight seeded candidates in the same assembled room preview. New batch advances the seed. The original Grass recipe remains reproducible. Soil and Concrete use different palette ramps and floor markings while preserving the shared floor edges.

Use in new project creates a separate editable tile project and saves its seed, candidate ID, and layout in an adjacent file. Relaunching that project restores the room automatically. Switching projects requires saving existing unsaved edits. Unselected candidates are available in the current session.

Passed `EGL_PLATFORM=x11 go test -count=1 ./cmd/smstile ./cmd/smssound ./cmd/smsasset ./internal/romkit/...`, including a regression test for preserving the original project, restoring the saved layout, and keeping edits independent of the generated candidate. Built and opened the updated tile editor on a separate Grass 06 working copy. The pilot author confirmed the terrain generation workflow worked on the desktop. Verified saved Soil 01 and Concrete 01 projects, each with five tiles, a 16-color palette, and a matching layout file whose indices refer to the saved tile order.

## Sound roles and reusable batches

Added Pickup, Confirm, and Damage alongside Error. Pickup uses a rising three-note shape, Confirm uses a brief steady tone, and Damage starts with noise and ends with a lower tone tail. The existing Error seed sequence remains available. Save batch stores the editable library with its role, seed, and recipe version. Saved batches are shared across projects that use the same batch directory.

Passed `EGL_PLATFORM=x11 go test -count=1 ./cmd/smstile ./cmd/smssound ./cmd/smsasset ./internal/romkit/...`. The editor test generated and saved all four roles, opened them in a separate editor instance, and added a saved cue to the new project. Built and opened the updated sound editor on a fresh pilot project. The pilot author confirmed that the expanded sound workflow worked well on the desktop after trying the new roles and batch workflow. No per-role listening notes were supplied.

## Visual roles

Added Prop, Pickup, and Hazard generation alongside Terrain. The new roles use hand-authored silhouettes and seeded palette variants. The room material stays fixed across candidates in a batch. Each editable object project saves the room tiles and layout, opens with the generated tile selected, and records the role in its layout metadata.

Passed `EGL_PLATFORM=x11 go test -count=1 ./cmd/smstile ./cmd/smssound ./cmd/smsasset ./internal/romkit/...`. Tests cover every object role across Grass, Soil, and Concrete, same-seed repeatability, shared floor borders, and saving an editable pickup with its assembled room. Built and opened the updated tile editor on a fresh pilot project. The pilot author confirmed that the generated options look good and the roles are distinguishable on the desktop. The author proposed subtypes within each role, such as lava, spikes, hazardous water, and quicksand within Hazard. A subtype would determine what the generator draws, while the room material would still determine where it is previewed.

## Asset type picker

Added a named subtype for each generated visual batch. Terrain Materials are Grass, Soil, and Concrete. Prop types are Crate, Boulder, and Column. Pickup types are Gem, Heart, and Coin. Hazard types are Spikes, Lava, Deep Water, and Quicksand. For objects, Room Material can be selected independently of the asset type. Saved projects include the type and room material in the filename and layout metadata.

The ROM kit suite passed. Tests generate every subtype on every compatible backdrop, verify seed repeatability, and compare the asset pixels and palette across room materials. Built and opened an updated desktop tile editor with a fresh `tile-types.json` pilot project. The pilot author confirmed that the subtype picker passed the desktop check.

## Shared curated asset library

Added candidate approval and a Library view to both editors. Approved entries retain editable projects, stable IDs, generation metadata, and a license. The tile view filters by role and type and previews the saved room. The sound view filters by role and lets users audition approved cues. Both show progress toward the curated library targets. Reusing an entry opens a working copy.

Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. The catalog regression test verifies editable round trips and deduplicates the same terrain object across preview backdrops and identical PSG bytes across display names. Built and opened both editors on fresh curation pilot projects using the shared default library. Desktop approval and reuse of the first pilot entries are ready for review. The curated inventory counts and music deliverables remain open.

## Bundled catalog

Moved the editor default to the repository's `romkit/library` source directory. Copied all 61 approved visual entries from the local pilot catalog byte for byte. The prior catalog contained no approved sound entries. Existing local data remains available via `-library-dir`. The repository catalog is for reusable assets, and complete ROM demos stay under `romkit/examples`.

The bundled-catalog test opens every editable project, checks room tile references, and verifies exports. Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. Launched updated editors from the repository root using the new default.

## First music recipes

Added Ambience and Boss Victory to the sound generator. Ambience uses two tone channels for a sparse minor melody and bass, and repeats during preview. Boss Victory is a short two-tone rising fanfare that ends muted. The Loop preview setting is saved with the editable effect. PSG exports still contain one pass, with ROM playback integration scoped to M29. Library totals for the four core one-shot roles exclude the music and named event cue categories.

Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. Tests verify loop metadata on reopen, sample-for-sample repetition across a boundary, preservation of the existing PSG export, and saved-batch reuse for both recipes. Built and opened the updated editor on a fresh music pilot project. The pilot author confirmed both recipes worked on the desktop and reported that candidates within each category sounded similar.

## Musical styles

Added three styles each for Ambience and Boss Victory. Styles change the phrasing and rhythmic structure. The previous recipes remain available as Ruins Echo and Heroic Fanfare. Saved batches and approvals retain the style. Earlier batches and approvals open under the corresponding default style.

Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. Tests verify distinct step structures, seed repeatability, loop settings, terminal silence, and reopening non-default styles. Built and opened an updated editor on the music styles pilot project. Subjective listening feedback on the new styles is pending.

## Core audio styles

The editor and user manual now use Audio role for a gameplay purpose and Style for the sound pattern. Error, Pickup, Confirm, and Damage each have three styles. The first style in each role reproduces the previous recipe. Saved batches and approvals keep the style, and legacy entries remain available under the role's first style.

Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. Tests generated 32 distinct encoded candidates per style, checked for duplicates within each role, and verified that the first style preserves the original export bytes. Built and opened the updated editor on a desktop pilot project. Audible distinction between the new styles awaits pilot feedback.

## Attack audio role

The pilot author confirmed the expanded audio styles worked and requested a separate Attack role. Added Melee Swing, Projectile Launch, and Charged Release. Attack cues mark when the player performs the action, including a miss. Damage cues mark when a hit harms a character. Attack approvals contribute to the existing one-shot library target.

Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. The generator test verifies 32 distinct candidates per Attack style, and the editor tests cover saving and reopening Attack batches. Built and opened an updated sound editor for a desktop listening pass.

## Movement audio and grouped picker

Added Jump styles Light Hop, Spring Jump, and Power Jump, and Landing styles Soft Step, Heavy Landing, and Skid Landing. The Generate view now uses Group, Audio role, and Style controls. Gameplay contains the existing action and feedback cues, Movement contains Jump and Landing, and Music & Events contains Ambience and Boss Victory. Jump and Landing count toward the one-shot library goal.

Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. Generator tests verify 32 distinct candidates per movement style, and editor tests verify batch save and reopen for both new roles. Built and opened the updated sound editor. Desktop listening and usability feedback on the grouped picker are pending.

## Required music and event recipes

The pilot author confirmed the earlier sound variety was sufficient to move on. Added Boss Encounter under Boss Battle, Fading Fall under Player Death, Clear Cadence under Map Complete, and Extra Life under Power-up. Boss Encounter repeats in preview. The other three play once. Each new recipe uses at most two tone channels and ends muted. All appear under Music & Events and can be approved without changing the core one-shot count.

Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. Tests cover loop flags, channel budgets, duration, terminal mute, and saved-batch reuse for the required roles. Built and opened the updated sound editor. Review and selection of the bundled music and event cues remain open.

## Stable object preview backdrop

Separated the object candidate seed from the room seed. New batches for Prop, Pickup, and Hazard vary the selected asset while retaining the preview floor, walls, and layout. Terrain batches continue to vary terrain. The editor shows both seeds in object previews, and saved projects and new approvals record the room seed. Older approvals use the original seed for their backdrop when creating a working copy.

Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. The regression test confirms that rerolling each object role changes its candidates while preserving all room tiles, palette colors, and placement. Built and opened the updated tile editor on a separate pilot project.

## Brick and Stone materials

Added Brick with staggered courses and Stone with irregular joints to the terrain recipe and both material pickers. Their compatible floor variants, walls, and caps use distinct palette ramps. The original material recipes retain their seed behavior.

Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. Tests cover 32 candidates of each new material, consistent floor edges and wall-cap joins, and their use as object backdrops. Built and opened the updated tile editor for desktop review.

## First starter library curation pass

Audited the bundled library before adding entries. It held 61 visual entries and 10 core one-shots. Added one seed-42 terrain candidate each for Soil, Concrete, Brick, and Stone. Added one candidate each for Attack, Jump, and Landing, which were missing from the catalog. The library now covers all terrain materials and core audio roles with 65 visual entries and 13 core one-shots.

Selected six first-pass music and event assets. Reused the existing Ruins Echo and Heroic Fanfare approvals, and added Boss Encounter, Fading Fall, Clear Cadence, and Extra Life from seed 42. The library guide links the two selected loops and four selected cues, with channel use and duration. Earlier approvals remain available as alternatives.

Created a local six-effect audition project and exported its six PSG streams with the sound library exporter. Opened it in the desktop sound editor. Passed `EGL_PLATFORM=x11 go test -count=1 ./...`, including checks for the bundled assets. The first-pass additions are agent selections. Human listening review of the complete set and expansion to the target counts remain open.

## Starter audio acceptance and catalog expansion

The pilot author approved the six-piece starter audio set after listening. Preserved all 91 existing catalog entries byte for byte, including that selection, and added 322 new entries. The bundled catalog now has 240 visual entries and 160 core one-shots. The visual distribution is 90 terrain families, 54 props, 48 pickups, and 48 hazards. The sound distribution is 24 each for Error, Pickup, Confirm, and Damage, 22 for Attack, and 21 each for Jump and Landing.

For the new entries, checked continuous floor edges and wall joins, ranked candidates by pixel and palette differences, and reviewed assembled contact sheets across all visual types. For audio, selected within each style by PSG pitch, timing, active channels, and attenuation compared with existing approvals. Screened additions for one-shot duration and terminal mute. The new additions were screened programmatically. The pilot author's listening feedback covers the six-piece starter set.

Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. The bundled-catalog test checks both minimum counts, opens all projects, validates layout references, exports tile data, and encodes the sound projects. Opened a local 21-cue sampler containing one representative of each core style. The M26 comparison and the in-game playback checks remain open.

## Full visual catalog recheck

Re-rendered the saved room preview for all 240 bundled visual entries, including the pre-expansion approvals. Reviewed contact sheets covering all 15 visual types. Compared 15,120 neighbor and repeat joins using rendered palette colors. The audit covered both orientations, floor-variant combinations, wall repeats and caps, and the object border against its floor. Every layout used the expected tile slots and all joins passed, so no entry required replacement.

Added the saved-room neighbor edge check to the bundled-catalog regression test. Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. Local contact sheets and the audit summary are in `romkit/build/m28-review/join-audit`.

## Closeout

The project owner waived the timed comparison. The M26 construction times remain recorded, and M28 makes no measured speedup claim. Verified the approved Ambience and Boss Battle projects against three consecutive desktop-preview PCM cycles in the bundled-catalog test. Documented palette and tile-order compatibility and how to pin editor exports to stable ROM manifest paths.

Passed `EGL_PLATFORM=x11 go test -count=1 ./...`. M28 is complete. M29 will use the bundled catalog in a playable ROM and verify looping and PSG channel sharing in-game.
