# M29 implementation plan — Library room

Use the established fixed 32 KiB NTSC Mode 4 target, one background palette, and existing Go ROM compiler APIs. Copy the approved Stone-backed Gem project's six tiles and palette exactly, and add original room markers in unused palette slots. Export both editable projects using the kit packages for a repeatable headless build. Retain a desktop export walkthrough.

Use the existing single PSG stream player. While playing, choose Ambience or Boss Encounter based on the room position and boss state. A gameplay cue preempts the current music and uses the PSG channels it needs. After the cue, restart the currently appropriate loop from its first frame. On map completion, let the event cue terminate and keep the PSG silent until restart. This policy keeps music and cues from writing competing values to the same register. [Audio asset terms](../concepts/19-the-asset-library.md#audio-asset-terms)

Use deterministic headless tests to compare fresh exports and room builds, then drive controller input and inspect completed frames and PCM from the emulated PSG. Validate both loop boundaries, cue interruption and restart, attack edge behavior, and completion silence. Check the same path with desktop editor exports and log user-facing controls and commands.
