# M40 — Build diagnostics

[Owning roadmap](../roadmaps/v1.7.0.md#40-improve-build-diagnostics)

## Scope

Milestones 38 and 39 provide authored maps and gameplay assets. M40 makes saved-project build failures actionable from the workspace Log and reports how much space remains in the fixed 32 KiB cartridge format.

## Deliverables

- Map errors identify the authored cell by zero-based row and column. Asset-loading errors identify the manifest asset name. Go diagnostics for an undefined binding include the source location and identifier.
- The compiler measures bytes as emitted. The code count includes vectors and runtime code, and the asset count includes generated data and link-time prefixes. The available payload is 32,752 bytes before the reserved 16-byte cartridge header.
- Build and Build & Play report code, assets, and remaining capacity. An oversized payload reports the overage and the code and asset counts.
- A failed build leaves the published ROM and running session available. A corrected Build & Play publishes and starts the new image.

## Verification

- `./scripts/go-desktop test -count=1 ./...` and `./scripts/go-desktop vet ./...` passed.
- `TestWorkspaceBuildDiagnosticsAndRecovery` used the workspace's Build & Play control and verified Log messages for tile 999 at cell (0, 2), a missing PSG effect bound to `Chime`, and an undefined `MissingRoom` reference with its source line. A generated oversized program exceeded the payload limit by 77,063 bytes. Each error preserved the on-disk cartridge and active playback instance. A repaired source produced a different ROM and new playback instance.
- Both commands built. Two clean Pickup Room copies built through the CLI produced identical cartridges with SHA-256 `cd480268a1c752828304a697eb63a292dd04569d6f6e4db99959f7816bb92cd4`. This was the local working tree based on `cec3bd4`, including the uncommitted Pickup Room changes. The ROMs were generated outside the repository.
- An isolated X11 run used Build & Play on a clean Pickup Room copy and opened the rendered Log with the capacity summary.
