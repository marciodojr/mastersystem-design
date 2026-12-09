# M27 process record — Seeded asset batches

[Milestone plan](../../milestones/27-seeded-asset-batches.md) · [v1.4.0 roadmap](../../roadmaps/v1.4.0.md)

## First implementation

Added the shared Grass and Error recipes and the `smsasset` command. Grass candidates include an assembled PNG and the batch records tile roles and layout. Error candidates open as named effects in one sound library. Each invocation creates a separate directory so earlier batches and working copies stay available.

Ran `go test -count=1 ./cmd/smsasset ./internal/romkit/...`. The batch tests compare same-seed output, check that regeneration uses a new directory, and exercise edit, save, reopen, and export through both editors' data packages. The kit tests passed.

Generated eight candidates per theme with seed 42 under `romkit/build/assets/grass-2058006776` and `romkit/build/assets/error-757544354`. Copied the first Grass project and the Error library to `romkit/build/m27-review` and confirmed both desktop editors opened those projects using the existing XWayland launch settings. Interactive editing and export, visual comparison, and audible candidate review are pending.

## Candidate selections

The pilot author preferred Grass 06 and Error 05 from the seed-42 batches. Prepared editable copies at `romkit/build/m27-review/grass-06.json` and `romkit/build/m27-review/error-05.json`. The sound copy contains only the selected effect. The original batches are available for future review. Desktop edit, reopen, and export checks are pending.

## Desktop export verification and closeout

The author supplied `romkit/build/m27-review/tiles-313957146` and `romkit/build/m27-review/effects-1996558031`. The saved Grass 06 project changed two interior pixels on the first floor tile. The saved Error 05 project changed the final silent step from one frame to three. Re-read both saved JSON projects and independently encoded the tile, palette, and PSG bytes. All three files matched the supplied desktop snapshots byte for byte.

Re-ran `go test -count=1 ./cmd/smsasset ./internal/romkit/...`. All tests passed. M27 is complete. M28 covers the theme pickers, live assembled terrain preview, and curated starter library.
