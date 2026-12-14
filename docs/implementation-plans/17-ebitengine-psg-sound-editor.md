# M17 implementation and verification plan

- Keep the CLI at `cmd/smssound`, application code at `internal/smsengine/gui/editor/sound`, and project, encoding, and PCM preview logic at `internal/romkit/sound`. Use the Ebitengine pin already in the root module and maintain the emulator boundary.
- Represent each step as a duration in NTSC frames and a unique set of channel updates. Emit ascending channel order, tone latch/data pairs, and attenuation. Split long steps into continuation records and terminate explicitly. Preview reads the exported bytes and uses the NTSC oscillator-to-frame and oscillator-to-PSG ratios for timing.
- Add a source-only SDCC player that writes records at vertical blank and mutes before playback and at termination. Verify known bytes, project round trips, preview timing and noise, and onset, pitch changes, and final silence of the ROM in the headless emulator.
- Test desktop save, reopen, preview, and export using the Ubuntu baseline. Capture app output from the audio monitor if available. Update the user manual and contributor instructions, and record toolchain and ROM validation evidence.
