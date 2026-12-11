# Milestone 44 — Migrate Sprites and Entities

[Roadmap and exit criteria](../roadmaps/v1.8.0.md#44-migrate-sprites-and-entities)

Sprites uses the shared 1×–8× zoom slider in its centered secondary toolbar, alongside Undo, Redo, Grid, and Animations. The inspector uses the space from the old zoom buttons for pattern browsing and properties. The pattern grid shares one rectangle for drawing and selection. Sprite composition and hardware resource counts remain in the workspace.

On `MARCIO-DIAS` in Xvfb with `EGL_PLATFORM=x11`, Sprites zoom and Grid changed the canvas, selecting a pattern and adding a part saved the expected tile slot, and the Animations switch opened its view. The edited workspace built into a ROM. The full Go suite and vet passed. Animation playback, Entities migration, and the full Map placement workflow remain open.

Wheel up and down now use the same zoom-step behavior over the Tiles, Map, Sprites, Animations, and Entities canvases. Entities has its own toolbar Zoom and Grid controls. On `MARCIO-DIAS` in Xvfb with `EGL_PLATFORM=x11`, wheel zoom changed the visual previews in Tiles, Sprites, Animations, and Entities. The Entities slider and Grid toggle responded, and the project manifest was unchanged.

## Entity graphics

Entities uses the shared dropdown for selecting a sprite or animation by name. The selection persists by asset ID, and assigning a graphic preserves the entity definition and its Map placements.

On `MARCIO-DIAS` in Xvfb with `EGL_PLATFORM=x11`, the Gold Coin entity changed from a static sprite to Coin spin. Its preview advanced, reopening kept the animation ID, and Build & Play rendered the ROM. The existing Map placements were unchanged. This check did not exercise creating or moving a Map placement.

## Completion verification

On `MARCIO-DIAS` in Xvfb with `EGL_PLATFORM=x11`, the Animations editor advanced Coin spin in its preview. In a temporary copy of Pickup Room, Map placed a Spinning Coin at row 2, column 2, then moved it to row 2, column 3. Saving and reopening preserved its placement ID, entity definition, destination, and all original placements. Build & Play produced and rendered the edited cartridge. The ROM SHA-256 was `3f37294eff28373457d2bf9766ce5cc05aff824286dbe8254af944e56853f891` from the worktree based on `036d7a6`. The full Go test suite and vet passed. Xvfb reported no DRI3 hardware acceleration.
