# M18 implementation and verification plan

- Add the pickup cartridge entry point and project manifest under `romkit/examples/pickup`. Read the tile, palette, and effect through existing typed build assets. Reuse the Mode 4 startup and the PSG upload and playback sources from M15 and M17.
- Render the gem in one of two fixed positions. Use one active-low Button 1 sample per VBlank and act only on the transition to pressed. Clear the old tile, set the new tile, and start the effect without changing emulator implementation.
- Extend the opt-in integration checks to build this project with the shipped editable assets or actual editor exports. Inject a press, hold, release, and second press. Verify exact completed images, per-frame PSG output against the saved sequence, and silence while idle and after playback. Run these fixtures with SDCC 4.5.0 and run the normal Go test, vet, and build commands.
- Document the full editor-to-ROM workflow in the user manual, expose the check in the contributor workflow, and report the desktop and headless evidence separately.
