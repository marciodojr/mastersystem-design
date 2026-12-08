# Video and the VDP

The **video display processor** (VDP) is the console's video hardware. The CPU writes commands and data to its ports; the VDP keeps video memory and display registers, then generates a picture as its raster advances. A **raster** is the sequence of pixel positions and scanlines used to build a video frame. See the [Master System overview](00-mastersystem-overview.md#graphics) for tiles, backgrounds, sprites, and palettes.

## Hardware Target and Implementation

The project's selected target is an NTSC Master System II with a 315-5246 VDP in [Mode 4](18-master-system-video-modes.md), with a 256-by-192 active picture. The [VDP decision](../hardware-decisions/04-vdp-and-video-output.md) records the hardware sources, supported scope, and deferred modes. Selecting this profile does not mean every game or VDP behavior is compatible.

In this implementation, [`internal/vdp/vdp.go`](../../internal/vdp/vdp.go) owns VDP memory, registers, and port behavior; [`timing.go`](../../internal/vdp/timing.go) advances raster state and interrupts; and [`render.go`](../../internal/vdp/render.go) produces pixels. The machine routes CPU I/O to the VDP, and the frontend receives completed snapshots rather than owning VDP timing.

The profile uses 342 pixel positions per scanline and 262 scanlines per raster. Each pixel position is two machine ticks, so a full raster takes `342 * 262 * 2 = 179208` ticks. The active picture is smaller than the complete raster. A completed frame contains 256-by-192 RGB24 pixels and separate 8:7 pixel-aspect metadata. See [`profile.go`](../../internal/emulator/profile.go), the [frame contract](../../internal/vdp/frame.go), and [shared timing](10-machine-timing-and-interrupts.md).

## Try a ROM-Free Test

From the repository root, run:

```sh
go test -count=1 ./internal/vdp -run '^TestExactFrameAndCallerOwnedSnapshots$' -v
```

The test should report `PASS`. In [`vdp_test.go`](../../internal/vdp/vdp_test.go), follow how it advances one tick short of a full raster, advances the final tick, checks frame metadata, then produces a second frame. It verifies that a previously returned snapshot is not changed by later frames. It creates device state in memory and needs no ROM, display, or audio device.

This test demonstrates the selected deterministic frame contract, not physical-chip equivalence or general game compatibility. The emulator advances devices after whole CPU steps; exact intra-instruction raster effects, other VDP models, PAL, and additional display modes remain outside the current claim. See [known accuracy limits](../compatibility/known-issues.md).