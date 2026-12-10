# Video hardware

- Use the [VDP decision](../../docs/hardware-decisions/04-vdp-and-video-output.md) and, for counter reads, the [V/H counter decision](../../docs/hardware-decisions/2026-12-06-vh-counter-reads.md). Verify affected port, raster, or interrupt behavior at relevant boundaries and check completed native frames before assessing host presentation.
