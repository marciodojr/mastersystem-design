# Library room

Collect the cyan gem, avoid the red floor spikes, defeat the red boss from an adjacent tile, and reach the exit once it turns green. Move with the arrow keys or D-pad. Press **Z** or controller Button 1 to attack. Press **X** or Button 2 to restart. The left side plays Ruins Echo. Enter the right side while the boss is active to hear Boss Encounter.

1. From the repository root, build the project.

   ```sh
   ./scripts/go-desktop run ./cmd/smsengine build -o romkit/build/m29/library-room.sms romkit/examples/golibraryroom/project.json
   ```

2. Run the result. Enable the commented setting if the emulator hits the documented Wayland startup crash. [Linux runtime guidance](../../../docs/user-manual.md#linux-runtime-guidance)

   ```sh
   # export EGL_PLATFORM=x11
   ./scripts/go-desktop run ./cmd/smsengine play romkit/build/m29/library-room.sms
   ```

3. Move right to collect the gem, approach the boss and attack, then enter the green exit. The room plays its completion cue and then goes silent.

   ![Library Room with Stone terrain, a cyan gem, floor spikes, the boss, and a locked exit](../../../docs/images/library-room.png)

## Assets and playback

The first six patterns come from the approved [Stone room and Gem](../../library/tiles/f18c4141dfb68c571e5fb6f4ed84cc6fa5e13fb51ddeebd7ea610883062040fa/project.json). The room adds player, spikes, boss, and two exit patterns using spare palette indices. Together they occupy 11 exported patterns, one blank runtime pattern, and one 16-color background palette. The [starter audio selection](../../library/README.md#starter-music-and-event-picks) supplies two loops and four event cues. [Melee Swing 01](../../library/sound/c42183abbf604eb8e9be9864ce4849d546af150cf7f03a42c7fe03dba77d890f/project.json) supplies the attack cue.

The sample uses one PSG stream at a time. Cues interrupt music, use the tone and noise channels in their own export, and then restart the appropriate loop from the beginning. Completion plays its cue once and leaves the room silent until restart. The fixed NTSC cartridge is 32 KiB, including 1,022 bytes of embedded tile, palette, and PSG assets. [Audio asset terms](../../../docs/concepts/19-the-asset-library.md#audio-asset-terms)

## Check fresh desktop exports

Open `room-tiles.json` in `smsengine tiles` and `room-audio.json` in `smsengine sound`. Use **Export** and **Export all PSG**. Pass absolute snapshot paths to the integration test. It checks that the exports reproduce the bundled build and then drives the room in the emulator.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestLibraryRoomROM$' -args \
  -room-tile-snapshot /absolute/path/to/tiles-snapshot \
  -room-sound-snapshot /absolute/path/to/effects-snapshot
```

Run the same test without the snapshot arguments to regenerate both exports from the editable sources headlessly.
