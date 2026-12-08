# M22 hardware decision — Go SMS APIs

Keep the fixed [M20 SMS II target](20-go-rom-target.md). Graphics use the background palette and 192-line Mode 4. Patterns occupy VRAM below $3800, the visible name table starts at $3800, and the sprite list starts at $3F00. Accept destination tile numbers 0–447 and visible coordinates 0–23 by 0–31. Trap when a dynamic index falls outside these ranges or the selected tile export.

Read status at $BF to acknowledge VBlank, and write VDP commands and data through $BF and $BE. Keep a single owner of status polling. Use VBlank for updates with the display enabled and keep each frame's writes within the available blanking time. Read Player 1 Buttons 1 and 2 at $DC bits 4 and 5, and Player 2 Buttons 1 and 2 at $DD bits 2 and 3. All four inputs are active low. The caller owns edge detection.

Embed the existing PSG records and write them to $7F. Starting an effect resets and mutes the four channels and schedules the first record for the next StepEffect call. Call StepEffect once per VBlank, including the first frame of an effect. Mute at the terminator and make idle steps safe. Use existing emulator input, completed frames, and PCM for verification.
