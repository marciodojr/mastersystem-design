# Choosing filters and palettes for artwork import

**Study proposal.** The first question is where the [Grimoires dungeon](../games/grimoires/art/environments/dungeon/concept.webp) loses detail. Can you still distinguish a pillar from the wall, follow the floor edges and see the glow around a lamp at game size? Compare the same crop at each stage before deciding which filters to implement.

## What the importer does today

The [workspace](../guides/smstile.md#import-artwork) and [CLI](../guides/import-tile-sets.md) share the [ROMKit converter](../../internal/romkit/artwork/convert.go). New imports use version 2 recipes.

1. Round each source RGB channel to 0, 85, 170 or 255. These four levels per channel give the SMS its 64 colors. Keep alpha and mask coverage separate.
2. Sample the crop at the requested size. A 24 × 18 tile sheet has 192 × 144 pixels. Area sampling averages covered pixels. Exact grid sampling reads the center of each whole source block.
3. Match each sample to the closest entry in the selected 16-color palette by squared RGB distance. Apply corrections and determine which patterns can be reused.
4. Check the proposed set and placement against the project. [Tiles, palettes and video memory](16-tiles-palettes.md) explains the difference between a sheet cell and a stored pattern.

A blue shadow can survive the 64-color conversion and disappear when two blues share one palette entry. Sharpening the source would do little to separate those shades. Conversely, a narrow crack that disappears during resizing needs attention before palette matching.

## First experiment — compare the stages

[Milestone 113](../milestones/113-artwork-comparison.md) implements **Original** and **Indexed** in one canvas with shared zoom, pan and crop coordinates. Additional **Adjusted** and **SMS 64** views and simultaneous side-by-side comparison remain proposals. Include a 1× view of the final sheet. Keep pixel corrections on the indexed result and label the stage and dimensions of each view.

| Where detail disappears | What to try first | What to inspect |
|---|---|---|
| Original to SMS 64 | Adjust brightness, contrast, gamma or saturation before rounding | Lost shadow levels and clipped highlights |
| Full source to target size | Compare area, nearest neighbor, bilinear and Lanczos sampling with one fixed palette | Thin outlines, blurred edges and halos |
| Sampled colors to indexed tiles | Compare the project palette with a generated palette, then compare RGB and OKLab distance | Distinct materials collapsing into one shade |
| Smooth gradients in the indexed result | Compare dithering off, ordered Bayer, Floyd–Steinberg and Atkinson | Banding, visible texture and extra patterns |

To isolate resizing, include an intermediate sampled image in the study output. Area averages can fall between hardware colors. Label this image as a diagnostic so the artist can distinguish it from the final palette preview.

## Second experiment — choose the palette

Generate a candidate from the visible crop at target size. Count colors in proportion to coverage so transparent margins cannot dominate. Keep the backdrop and artist-locked entries at their existing indices. As a first baseline, fill remaining slots with the most frequent distinct SMS colors. Compare that with selecting colors that reduce the total matching error, including less frequent highlights.

Show the candidate alongside the current palette and preview other tiles and rooms that share the destination slot. Let the artist lock colors, regenerate the remaining entries and explicitly choose whether to use or publish the result. Cancelling must leave project palettes and library entries unchanged.

## Measure the cost of detail

Use a disposable project. Record the source digest, crop, target dimensions, palette bytes, backdrop, sampling mode and reuse setting. Fix the dimensions after opening so an automatic size reduction cannot skew the comparison. Change one setting per run.

| Test input | What the comparison should reveal |
|---|---|
| [Dungeon](../games/grimoires/art/environments/dungeon/README.md) at 24 × 18 tiles | Shadow separation, lamp highlights and repeated floor patterns |
| [Broken pillar](../games/grimoires/art/objects/pillar-fragment/README.md) at 2 × 2 tiles | Whether the smallest silhouette details survive at 16 × 16 pixels |
| [Orientation fixture](../../internal/romkit/tilemap/testdata/orientations.txt) at 4 × 3 tiles | Whether processing introduces differences between identical, flipped or rotated cells |

In a workspace trial at commit `76a9aac`, opening the full dungeon WebP in an empty project with the default palette and reuse enabled produced a 24 × 18 sheet. The preview reported 411 new patterns and 21 reused cells. Including the project's initial pattern, 412 of 448 slots were occupied. That leaves 36 slots for any additional patterns. Repeat the measurement in the intended project before choosing a filter.

Record each result at 1× alongside color RMSE, ambiguous pixels, editable patterns, reused cells, generated patterns, pattern bytes and remaining background slots. When comparing filters, also measure against one fixed reference image. The current RMSE uses each run’s own samples, so a blur can lower that score while erasing useful detail.

Try a 4 × 4 Bayer matrix anchored to the sheet origin. Its phase repeats every eight pixels, which may help identical tiles stay identical. Check mirrored tiles separately because mirroring can change the alignment of the dither pattern. Compare with error diffusion across tile boundaries. A visually attractive result can still exceed the project's 448 background slots, even when it fits the converter's 512 editable patterns.

## Suggested implementation order

1. Build comparison views and capture baseline results for the three inputs.
2. Prototype palette generation with locked entries. Evaluate it before changing default color matching.
3. Add the adjustments and resampling methods that address observed losses. Test mild sharpening and noise reduction separately against the unfiltered image.
4. Evaluate perceptual matching and dithering. Keep an explicit off setting and report the change in tile usage.
5. Save useful combinations as presets after collecting visual and budget evidence.

Keep the algorithms in ROMKit. Expose the same options through scoped CLI commands, the [conversion skill](../../.agents/skills/convert-tile-set/SKILL.md) and expandable inspector panels. Record the processing order, parameters, resolved palette and any dither origin in a versioned recipe. Preserve existing recipe replay. Before adopting a default, verify that the workspace and CLI produce identical indexed pixels, patterns and layout for the same inputs, and document any trade-off the artist still needs to choose.
