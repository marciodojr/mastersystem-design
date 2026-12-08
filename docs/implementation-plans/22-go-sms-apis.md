# M22 implementation and verification plan

1. Share the existing asset file validation between both manifest versions. Pass the validated snapshots to the Go backend and emit them in manifest order. Give each generated constant a distinct kit type, resolve calls to immutable ROM data, and reject mismatched or forged names.
2. Extend the private Z80 runtime with background palette and tile operations, visible tile placement, VBlank, Player 1 Button 1, and a frame-based PSG player. Retain bounds and stack accounting. Keep the emulator implementation untouched.
3. Use the example gem and chime through their original codecs. Build a Go fixture, check every pixel, assert Button 1 activation, check each effect frame and silence, and test malformed asset input. Verify legacy builds and normal Go checks.
