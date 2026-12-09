# M27 — Seeded Asset Batches

[v1.4.0 roadmap](../roadmaps/v1.4.0.md) · [M26 baseline](26-asset-library-pilot.md) · [Batches, recipes, and seeds](../concepts/19-the-asset-library.md#from-generation-to-a-rom)

Build a headless pilot generator for Grass terrain and Error cues. Use versioned recipes and a seeded PRNG. Publish each run to a new directory with a batch manifest, stable candidate IDs, and ordinary editable editor projects. A rerun leaves earlier batches available for comparison and reuse.

Grass candidates share a palette and wall edges. Vary floor interiors while holding their borders fixed. Give each candidate a sample layout for checking mixed floor variants, seams, and wall caps. Detect identical tile families. Error cues use a brief descending tone with a decay and a silent end. Vary tone periods, duration, and attenuation within the recipe. Detect identical encoded effects. Review near-duplicates by looking at the assembled terrain and listening to cues in sequence.

Verify that the same inputs reproduce project and export bytes, and that both editor project loaders and exporters accept the output. Open both generated projects on the desktop and use their edit, save, reopen, preview, and export controls before closing M27.

[Milestone process record](../process/milestones/27-seeded-asset-batches.md)
