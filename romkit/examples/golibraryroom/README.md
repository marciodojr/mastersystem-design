# Library room

Collect the cyan gem, avoid the red floor spikes, defeat the red boss from an adjacent tile, and reach the exit once it turns green. Move with the arrow keys or D-pad. Press **Z** or controller Button 1 to attack. Press **X** or Button 2 to restart. The left side plays Ruins Echo. Enter the right side while the boss is active to hear Boss Encounter.

1. From the repository root, copy the example into an ignored build folder and open it as a workspace.

   ```sh
   mkdir -p romkit/build
   room=$(mktemp -d romkit/build/library-room.XXXXXX)
   cp -R romkit/examples/golibraryroom/. "$room/"
   # export EGL_PLATFORM=x11
   go run ./cmd/smsengine workspace "$room"
   ```

2. Open **Emulator** and choose **Build & Play**. Enable the commented setting if the emulator hits the documented Wayland startup crash. [Linux runtime guidance](../../../docs/user-manual.md#linux-runtime-guidance)

3. Move right to collect the gem, approach the boss and attack, then enter the green exit. The room plays its completion cue and then goes silent.

   ![Library Room with Stone terrain, a cyan gem, floor spikes, the boss, and a locked exit](../../../docs/images/library-room.png)

## Assets and playback

The [Library Room Tile Set](../../library/tile-sets/218ba39ce97a4484042ad927d1d617587455dd83e6b6c8843d31b5f2f5e393d7/project.json) contains all 11 exported patterns, including Stone terrain, the gem, and room markers. The room also uses one blank runtime pattern and one 16-color background palette. The [starter audio selection](../../library/README.md#starter-music-and-event-picks) supplies two loops and four event cues. [Melee Swing 01](../../library/sound/c42183abbf604eb8e9be9864ce4849d546af150cf7f03a42c7fe03dba77d890f/project.json) supplies the attack cue.

The sample uses one PSG stream at a time. Cues interrupt music, use the tone and noise channels in their own export, and then restart the appropriate loop from the beginning. Completion plays its cue once and leaves the room silent until restart. The fixed NTSC cartridge is 32 KiB, including 1,022 bytes of embedded tile, palette, and PSG assets. [Audio asset terms](../../../docs/concepts/19-the-asset-library.md#audio-asset-terms)

## Verify the saved workspace

The integration test compares a clean workspace build with an independent build using exports from the saved assets. It then drives the room and checks the expected video and audio.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestLibraryRoomROM$'
```
