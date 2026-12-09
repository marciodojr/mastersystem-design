# M28 — Editor Workflow and Curated Asset Library

[v1.4.0 roadmap](../roadmaps/v1.4.0.md) · [M27 generator](27-seeded-asset-batches.md) · [Asset library concepts](../concepts/19-the-asset-library.md)

Start with the two validated M27 recipes. Let developers audition Error candidates in the sound editor and insert the selected effect into their current project. In the tile editor, add a live preview using a Grass candidate’s assembled layout. Keep batch review separate from project edits.

Expand the recipes and pickers after the first desktop pass. Save reusable batches with recipe identifiers, seed, and candidate IDs. Include Grass, Soil, Concrete, Brick, and Stone among the terrain materials and Pickup, Confirm, Error, Damage, Attack, Jump, and Landing among the sound roles. Validate the workflow from a new project and from an existing project with unsaved changes.

Curate at least 240 visual entries and 160 one-shot effects, plus the four named event cues and two to four editable music loops defined in the roadmap. Index approved assets by theme and role. Record editor behavior, candidate review, and export verification. The M26 construction timings remain historical baseline data. The project owner waived a timed comparison for M28. The release ROM uses selected assets from the library.

## First implementation

Put a **Generate** control in the sound editor header. Open an audition panel with the Error recipe and an ordered batch of eight effects. Use the existing PSG preview path for the selected candidate. Inserting a candidate adds it as a new effect and keeps the current project's other effects and unsaved changes. Later work adds persisted batches and the remaining recipe choices.

## Live terrain preview

Launch the tile editor with the generated project and its batch manifest using `-preview-layout`. Render the layout from the active project's tiles and palette. Room cells use the game's tile order and can select the corresponding tile for editing. Keep the existing Tile view available. Verify the preview opens with the edited Grass 06 pilot project, and check that changing a pixel or palette color updates every affected cell.

## Asset types and materials

Use **Tile role** for Terrain, Prop, Pickup, and Hazard. Terrain uses **Terrain material** to choose Grass, Soil, Concrete, Brick, or Stone. The other roles use **Asset type** to choose what is drawn, and **Room material** to choose the preview backdrop. The first types are Crate, Boulder, and Column for Prop, Gem, Heart, and Coin for Pickup, and Spikes, Lava, Deep Water, and Quicksand for Hazard. Saved object filenames and layout metadata record the asset type and room material.

## Curation workflow

Approve generated candidates from either editor. Both editors use the same local catalog of editable assets with stable IDs and recipe metadata. Browse approved tiles by role and type and approved sounds by role, and show totals against the release target. Reuse an approved entry through a working copy. Count a visual object once across preview backdrops.

## First music recipes

Generate Ambience and Boss Battle loops and Boss Victory, Player Death, Map Complete, and Power-up one-shots for audition in the sound editor. Retain the preview loop setting in editable projects and saved batches. Export each piece as one pass in the existing PSG stream format. Repetition and channel use in the ROM are verified in M29.

[Milestone process record](../process/milestones/28-curated-asset-library.md)
