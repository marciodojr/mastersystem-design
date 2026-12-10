# M21 process record — Go-to-Z80 compiler and first bootable ROM

## Delivery

1. Followed the Roadmap Tracker, Architecture, Milestone Planner, ROM Development, and Go Implementation guidance in the primary session. Confirmed M20's decisions and created the [milestone document](../../milestones/21-go-to-z80-compiler.md) and [implementation plan](../../implementation-plans/21-go-to-z80-compiler.md) before changing the toolchain.
2. Added the [Go compiler](../../../internal/romkit/rombuild/gocompile/compiler.go) and a version 2 manifest route in [smsbuild](../../../internal/romkit/rombuild/build.go). The Go path generates and resolves Z80 code directly and shares the cartridge header and checksum writer with version 1. M22 owns asset linking and the remaining hardware APIs.
3. Added the [Go screen-fill sample](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/gofill/main.go), [compiler checks](../../../internal/romkit/rombuild/gocompile/compiler_test.go), and [headless Go ROM checks](../../../internal/romkit/rombuild/go_integration_test.go). Updated the user manual, contribution guide, and kit instructions together.

## Verification

- Independently assembled a temporary fixture with SDCC 4.5.0's `sdasz80` to cross-check the reset vector, IRQ and NMI returns, absolute CALL and JP bytes, and the IX frame prologue, indexed load, and epilogue. This was a cross-check of encoder expectations. The Go backend does not call the assembler.
- From a fresh source copy over `a705e25`, built `smsbuild` with `CGO_ENABLED=0` and an empty `PATH` by calling Go by its full path. Used the resulting binary twice with the same empty `PATH`. The two clean builds produced identical 32 KiB images with SHA-256 `73b044f1d9f4096a5b4435957cea0ace1ba821afb2f6908487040d601042c07a`.
- `go test -count=1 ./internal/romkit/rombuild/...` passed from the source copy with the external toolchain absent. The Go ROM tests verify cartridge size, header and checksum, all 49,152 green pixels, ordered argument evaluation, storage and initialization, arithmetic wraparound, control flow, and an array bounds halt. Rejected programs report source locations for unsupported constructs and produce no replacement for existing output.
- `go test -count=1 -v ./internal/romkit/rombuild -args -verify-starter` passed with SDCC available for the v1.2 comparison tests. The v1.2 starter and pickup ROM hashes matched earlier results.
- `go test -count=1 ./...` with local display access, `go vet ./...`, all four command builds, and documentation link and whitespace checks passed.

## Handoff

M21 met the Go-only screen-fill milestone. Verification used the emulator, with physical cartridges outside scope. Version 1 projects stay available during migration. M22 can extend the new hardware interface and link the existing editor exports.
