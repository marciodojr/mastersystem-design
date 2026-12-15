# Broken pillar fragment

**Approved · Revision 01 · 2026-12-14** · [Milestone 99](../../../../../milestones/99-pillar-fragment.md) · [Dungeon reference](../../environments/dungeon/README.md)

![A chipped fluted stone shaft lying diagonally on the blue floor](concept.webp)

Generated with ImageGen from the project's dungeon study. SHA-256 of the proposal is `e7f8ad84ef3a7374802fa25804cb6a35915ac3b8d9ebce255b922f60d7f8b6fa`.

Place a 16 × 16 decorative fragment southeast of the upper-left pillar on the [dungeon floor](../../../../../images/grimoires-ruins.png). Use columns 5–6 and rows 10–11, counting from zero. Use slot 1 (Slate roofs) and leave all four cells walkable.

At game size, keep the jagged lower-left break and dark groove leading to a pale rim. Check that the fragment reads as fallen stone beside the upright pillar and stays distinct from the bridge star and glowing carving with Light off and on. Preserve existing pillars and shared floor patterns. The concept and placement are approved for conversion in SMS Engine. The original floor patterns remain available in the project.

The lossless WebP matches the approved PNG pixel for pixel. WebP SHA-256 is `15c3654e2870c1027a1c364e6b0988246dd97adde9382e1e75f09730f2f77dd4`.

[Milestone 100](../../../../../milestones/100-artwork-conversion.md) tested the [automatic reduction](import.json) using the dungeon palette. The approved study remains the visual reference for checking the broken edge and groove in the editor.

## In the game

[Milestone 107](../../../../../milestones/107-dungeon-fragment.md) placed revision 01 in the dungeon. The [production recipe](recipe.json) uses version 2 sampling with 53 local pixel corrections to preserve the fluted channel, chipped end and pale rim at 16 × 16. The original reduction softened the silhouette into the floor. The production pass trades higher color error for a legible outline. It keeps the same Slate roofs palette.

The **Broken pillar** sheet uses four distinct patterns, tile IDs 310–313, at slots 309–312. All four base cells remain walkable. The [native-size capture](../../../../../images/pillar-sms1204.png) shows the stone at the west entrance. Use **Tiles → Broken pillar** in the set dropdown to inspect the saved sheet.
