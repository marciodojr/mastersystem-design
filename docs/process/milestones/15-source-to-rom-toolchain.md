# M15 process record — Source-to-ROM toolchain

## Delivery

1. Applied the ROM Development, Go Implementation, and Roadmap Tracker specialist guidance in the primary session. Read the M14 hardware and tooling decisions and wrote the [milestone plan](../../milestones/15-source-to-rom-toolchain.md) and [implementation plan](../../implementation-plans/15-source-to-rom-toolchain.md) before implementing code.
2. Obtained the Ubuntu archive packages `sdcc=4.5.0+dfsg-4` (amd64) and `sdcc-libraries=4.5.0+dfsg-4` (all). Extracted them to a temporary directory without installing them. The executor reported SDCC 4.5.0 #15242 (Linux) and Go 1.27.4 linux/amd64.
3. Implemented [smsbuild](https://github.com/marciodojr/mastersystem-design/blob/v1.2.0/cmd/smsbuild/main.go), [manifest and build orchestration](../../../internal/romkit/rombuild/build.go), [asset conversion](../../../internal/romkit/rombuild/assets.go), and [cartridge packaging](../../../internal/romkit/rombuild/cartridge.go). Added the [source-only starter and build guide](../../../romkit/README.md). No acquired ROM was used.
4. Reviewed the downloaded package notices in `usr/share/doc/sdcc/copyright` and `usr/share/doc/sdcc-libraries/copyright`. The package documents GPL terms for the tools and different terms for library components, including exceptions for eligible runtime files. The starter linker map lists only the original `startup` and `main` modules. No SDCC runtime archive object or devkitSMS object was linked. Cross-checked the $7FF0 header placement and checksum range against [devkitSMS makesms](https://github.com/sverx/devkitSMS/blob/master/tools/makesms/src/makesms.c).

## Verification

With the matching SDCC package tools on PATH:

- `go run ./cmd/smsbuild -o romkit/build/mode4.sms romkit/examples/mode4/project.json` passed from a fresh copy of the working source tree with ignored files excluded. `file` identified a 32 KB Sega Master System ROM. Git ignore verification matched `/romkit/build/`.
- `go test -count=1 -v ./romkit/validation -args -verify-starter` passed. Two fresh build directories produced SHA-256 `e4d4a32224abd7fa91f2321a2bba70dc2fe5b9cd9fe5dcc9575e1588aa428c7c`, also matched by the CLI build. Checks covered the export SMS header byte $4C, checksum $E5F2, reset entry, and second-slot padding. At completed frame 6, all 49,152 pixels matched the expected red and green pattern. A second project confirmed that tile, palette, and PSG bytes survived asset conversion and linking.
- `go test -count=1 ./...` passed with local X11 access. The first sandboxed run could not open display :0 in the existing desktop packages. All headless packages passed on that run.
- `go vet ./...`, `go build ./cmd/mastersystem ./cmd/smsbuild`, repository link checks, and `git diff --check` passed.

The clean source copy was based on working-tree changes over `5d7f016`. Starter source SHA-256 values:

| File | SHA-256 |
|---|---|
| `startup.s` | `d203683c87b46722e6ee6d32f7ed8fd32be9f24134cf3cc64a017bc189535dd6` |
| `main.c` | `24caf34d91620b3ff4986fe5318057372dc413ee5493ff08776c675e4e1fabc8` |
| `project.json` | `39f07e9beae61fb4bcc85933923fbc3482be7f5ec758b362a71c0ad56727d29a` |

## Handoff

M15 meets the fixed-profile source-to-ROM exit criteria. M16 can target the accepted `tiles` and `palette` asset types. Physical cartridge boot and other native host toolchains remain unverified. The asset packaging check establishes byte preservation. Editor-driven graphics and PSG playback are later milestones.

The [current kit guide](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/README.md#build-the-mode-4-starter) uses `./internal/romkit/rombuild` for the ROM integration tests after their relocation.
