# Milestone 39 — Collision and object placement

[Roadmap and exit criteria](../roadmaps/v1.7.0.md#39-add-collision-and-object-placement)

Keep collision and objects on the same 32 × 24 grid as the background. A cell can be solid or hold a spawn or pickup. Visual painting preserves those properties. Provide one player spawn and any number of pickups.

Export the gameplay data as a typed `roomdata` asset alongside the visual `tilemap`. Keep gameplay flags in ROM. The game owns movement, collision, and which pickups have been collected. A visual map can still build without a gameplay asset.

Verify that a saved room starts at the authored spawn, that the player stops at a solid cell, and that collecting a pickup starts the existing PSG chime. Change those cells and repeat the check using a fresh cartridge build.

## Verification

- `TestWorkspaceRoomPaintSaveAndBuild` moved the spawn, marked a solid cell and pickup, painted artwork over the solid cell, and saved and reopened the project. Build & Play exported the expected spawn and flags. A temporary Ebitengine probe in isolated X11 independently checked the three saved Map markers.
- `TestPickupRoomUsesAuthoredGameplay` booted the sample and a rebuild with a relocated spawn and pickup and a new solid cell. It checked displayed positions, blocked movement, a one-shot pickup chime in emulator PCM, and restoration of the underlying flipped Palette 1 artwork after movement.
- The recorded cartridge SHA-256 values were `b20bfa41d2187ec36fb6513afdfff44e24299185016a65beae0b56ab4172cc1f` for the sample and `ba0a8040379ee221d049877a5bf01b00a79c4a54e2a87f5ea8f13f1b4c080024` for the edited room. Both were built from the M39 working tree on revision `cec3bd4` and stayed in temporary directories.
- `./scripts/go-desktop test -count=1 ./...`, `./scripts/go-desktop vet ./...`, and the sample's `smsrom` type check passed. Verification used emulated playback.

## Three-layer follow-up

The Visual layer now owns all scenery and name-table attributes. Separate ROM assets store Environment property words and Entity placement records. The editor can display collision, entities, priority, and palette overlays independently of its active editing layer. Pickup Room follows the authored background priority throughout play.

`TestPickupRoomUsesAuthoredGameplay` verified both hidden and visible coins, collision at both priority settings, and a mixed-priority tree with partial sprite visibility through color-zero pixels. The revised sample built byte-for-byte reproducibly. Its ROM SHA-256 was `b248c5c817b3796dcd97f4ee69e939f5e1956d4ae3555a29cc7ca36adc1b65f0` in the layered working tree on `cec3bd4`. [Coin-tree walkthrough](../guides/smsengine-workspace.md#put-a-tree-in-front-of-the-player)
