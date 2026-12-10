# Milestone 38 — Author and build a tilemap

[v1.7.0 roadmap and exit criteria](../roadmaps/v1.7.0.md#38-author-and-build-a-tilemap) · [Workspace lifecycle](../frontend-decisions/34-workspace.md) · [Go ROM target contract](../rom-development/20-go-rom-contract.md)

Start with a single 32 × 24 room so every saved cell maps to a visible Mode 4 background cell. Use a working copy of the pickup project to take a room through the same workspace and compiler paths that developers use today.

## Saved map and tile references

- Add an optional `tilemap` field to the version 2 workspace manifest. Store 24 rows of 32 tile indices in row-major order. Use zero-based indices into the editable tile set and render with its existing palette. Keep `tileLayout` for the Tiles editor preview.
- Initialize new maps with tile zero in every cell. Validate exact dimensions, tile references, and the ROM background pattern limit. Report invalid cells with their coordinates.
- Apply tile reorder operations to map indices so cells keep their artwork. Reject a swap that would move a referenced tile beyond the usable background pattern slots. Append generated candidates to the workspace tile set and keep the palette entries in use so painted cells retain their artwork.
- Include map edits in workspace dirty-state checks and the existing Save action. Projects with no map continue to load and build without a migration.

## ROM build path

- Add a typed `tilemap` asset that the headless workspace builder encodes from the saved map. Encode each cell as a little-endian Mode 4 name-table word with the pattern index and default attributes. Route the bytes through the existing asset staging and ROM payload checks.
- Expose the asset through generated Go declarations and add a target operation that copies it to the visible background name table. The sample uploads its palette and referenced patterns before drawing the room. Use the ROM target's existing VDP access and timing practices. Keep the compiler independent of desktop initialization and preserve machine ownership of emulated time.
- Keep the existing Build & Play transition. A successful build starts the new cartridge from reset and a failed build preserves the prior playable cartridge and session.

## Implementation and verification

1. Get a hand-authored room into an original ROM before building the editor. Exercise the last visible cell and an index above 255 to verify address bounds and both bytes of the name-table word. Run the ROM headlessly and check the expected background patterns.
2. Add a Map tab using the existing workspace tile and palette data. Support selecting a tile and painting the grid. Verify save and reopen, tile reorder, and unsaved edits when switching projects.
3. Walk through a fresh pickup-derived workspace. Paint recognizable changes, save, reopen, and select Build & Play. Compare the displayed room with the saved map. Check that an existing map-free workspace still builds and that a failed mapped build preserves playback.
4. Update the workspace guide and user manual once the interaction is available. Run focused compiler, build, and workspace tests, then the full ROM-free suite because the change crosses the editor and compiler boundary. Record observed results in the roadmap and keep generated ROMs local.

Collision, object placement, and the finished starter game belong to later milestones.

## Verification

- `TestWorkspaceRoomPaintSaveAndBuild` copied the Pickup Room sample, selected a tile, painted a cell, and confirmed that Build & Play used the previous saved room until Save. After reopening, the painted cell appeared in the name-table export and the booted image changed. A failed mapped build preserved the previous cartridge and playback session. `TestRoomSwapRemapsUsedTiles` confirmed that swaps preserve references and reject moves past the usable pattern range.
- A temporary Ebitengine probe in isolated X11 drove the workspace's Map, Save, reopen, and Build & Play actions and checked the painted tile pixels in both desktop views.
- `TestGoPickupTilemapROM` built a pickup-derived manifest through the headless builder and matched every completed-frame pixel against the authored map. It used pattern 256 in the last visible cell to exercise the second byte of the name-table word and the end of the transfer. The test ROM SHA-256 was `282f64ba208b6ee107e7eda600ec4627708553f6b911b0fe0062e726bf4b8337`.
- `./scripts/go-desktop test -count=1 ./...` and `./scripts/go-desktop vet ./...` passed. Both commands built with `./scripts/go-desktop build`. Two CLI builds of a clean Pickup Room copy were byte-identical with SHA-256 `1c89aa194f5a334a8932dbb6554a95ca49a00a257460e3e3dfc62d52e08daac1`. All ROMs and generated exports stayed in temporary directories. Verification used emulated playback.
- The transform follow-up checked both flip bits and all three rotations against every pixel of a headless frame. The test also confirmed that repeated quarter turns share a generated pattern. A separate capacity test exercised reuse and overflow at 448 patterns. The isolated X11 probe rendered a saved clockwise quarter turn in both Map and Play. [Transform reference](../guides/smsengine-workspace.md#transform-a-map-cell)
