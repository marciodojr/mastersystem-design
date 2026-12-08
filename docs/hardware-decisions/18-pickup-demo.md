# M18 hardware decision — Pickup demo

Use the [M14 fixed 32 KiB NTSC SMS II profile](14-sms-rom-kit.md). Load the first exported 8×8 pattern and 16-entry palette into Mode 4 video memory, with tile zero reserved as the solid background. Use the standard controller's active-low Button 1 at port $DC, bit 4. Poll once per vertical blank by reading VDP status at $BF. Start the existing frame-based PSG player on a press edge. A held button should play the effect once. Release and press again to replay it.

Move the gem between two background tile positions on each press. This provides a visible input result independent of audio. Use the emulator's existing logical input, completed-frame, and PCM batch APIs for verification. Both input and playback fit the current emulator profile.
