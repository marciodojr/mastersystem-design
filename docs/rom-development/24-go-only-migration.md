# M24 tooling plan — Go-only ROM examples

Migrate the remaining original examples using the [milestone plan](../milestones/24-go-only-migration.md), [hardware decision](../hardware-decisions/24-go-only-migration.md), and [Go ROM contract](20-go-rom-contract.md). The target is a fixed 32 KiB North American NTSC Master System II cartridge. The Go builder supplies startup, Z80 code generation, linker layout, header, checksum, and padding. Reuse the current editor exports and the version 2 manifest. The historical [devkitSMS reference and license inventory](14-kit-tooling-and-asset-contracts.md#build-workflow-and-ownership) still document the earlier workflow. The migration imports no upstream source or runtime library.

1. Port the Mode 4 starter to Go using the existing video operations. Bundle the original red and green pattern as an editable tile project and its tile and palette exports. Load the first pattern into slot 0 after screen initialization, which makes it visible in every name-table cell.
2. Give the tile export demonstration a separate version 2 project under `romkit/examples/gotiles`. It uses the first tile and palette from the supplied editor exports. Retain the editable pickup gem in its existing location.
3. Port the standalone PSG demonstration to `romkit/examples/psg`. Start the effect once and step it on every VBlank. Preserve the editable rising and descending chimes for the pickup demo. Generate assets' IDE declarations with `smsbuild -asset-declarations`.
4. Retire the C, assembly, and header entry points, including the legacy pickup project. Keep the existing Go pickup project as the maintained interactive sample.
5. Stage the manifests and assets in clean output directories and build with a `CGO_ENABLED=0` builder and an empty `PATH`. Compare repeat builds and verify the expected Mode 4 frames and PSG output through the emulator integration tests. Keep generated cartridge images local under the [ROM provenance policy](../../testdata/roms/README.md).

## Example smoke tests

Built `smsbuild` from the working tree with `CGO_ENABLED=0 go build -o "$work/smsbuild" ./cmd/smsbuild` using Go 1.27.4 on linux/amd64. Staged the editable starter and pickup gem exports and the rising chime with their intended manifests. In each of two independent directories, ran `PATH="$work/empty" "$work/smsbuild" -o "$run/$sample.sms" "$run/$sample/project.json"`. The corresponding images matched byte for byte and passed checks for the 32 KiB layout, reset entry, export header, and checksum.

| Example | SHA-256 |
|---|---|
| Mode 4 starter | `cc3968f98de106249ebb982d8db3d3788ff376736697bd6b3d845bed4a27a5a0` |
| Tile export, with the pickup gem | `158f754ea49f91b96cd633aa5e17d431f9e36e11f805c9b72bd88e00731ac6e2` |
| PSG export, with the pickup chime | `0bd1c05102b84f40eb84b300596ebcd70ed925aabe9c284b7beea4636b012125` |

The headless emulator matched all 49,152 pixels at completed frame 6 for both video samples. The PSG sample produced audio in each of the chime's 25 effect frames, with silence before and after. `go test -tags=smsrom ./romkit/examples/{mode4,gotiles,psg}` type-checked each example and its generated IDE declarations. These checks cover local builds, the headless emulator, and editor codec exports.
