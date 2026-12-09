# M26 process record — Asset library pilot and baseline

[Milestone plan](../../milestones/26-asset-library-pilot.md) · [v1.4.0 roadmap](../../roadmaps/v1.4.0.md)

## 2026-12-08

Started M26 after reviewing the completed M25 release record, the existing tile and sound project formats, and the v1.4.0 pilot brief. Added a repeatable timed brief and a source-only review room with the same inputs for the manual and generated trials.

The shell reports `DISPLAY=:0`, but `xwininfo -root -tree` could not open that display. Active authoring times, visual review, audible cue recognition, and the measured throughput threshold are pending. The version branch could not be created because Git metadata is read-only in this workspace.

## Build verification

Using Go 1.27.4 and a writable temporary Go build cache, built the review room twice with repeated assets from the existing pickup example. The temporary ROMs matched byte for byte (SHA-256 `71d5e4eeb46d73ac21385a52e79fceccbf3eec6b33479a52f3296c4f3acfc24f`). These assets exercised the manifest and compiler. The timed pilot will use fresh editor exports.

Passed `go test -tags=smsrom ./romkit/examples/goassetpilot` and `go test -count=1 ./internal/romkit/tile ./internal/romkit/sound ./internal/romkit/rombuild`.

## Desktop access restored

After the workspace permission change, the shell could open the existing XWayland display using the logged-in user's display authorization. Created the local `v1.4.0` branch. Built both desktop editors and launched them with the host-specific `EGL_PLATFORM=x11` setting. The X11 window tree showed both editor windows open on the live desktop. Both use the fresh manual pilot paths. Window launch is verified. Manual authoring, timing, export, and audible playback are pending.

## Manual exports and review build

The pilot author supplied `romkit/build/m26/tiles-2851183178` and `romkit/build/m26/effects-1975928351`. The tile snapshot contains five patterns and one palette. The sound snapshot contains Pickup, Confirm, Error, and Damage in manifest order. Built `romkit/build/m26/manual-room/review.sms` from those snapshots (SHA-256 `6c32290e3f34c6fe2ec6d551460f8b56160f0a534ae9537d630b7c6736a22f08`) and confirmed the emulator window opened using `EGL_PLATFORM=x11`. Timings and the author's visual and audible observations are pending.

## Pilot author observations

The author reported **15:47** for tile construction and **20:35** for sound construction. The tiles were good for a first pass. The author wanted to see them assembled as they would appear in-game while editing. Context-specific sound authoring was difficult. The author proposed generating and saving multiple cues for a chosen gameplay role, then auditioning and customizing a candidate. For tiles, the equivalent starting point is a terrain material such as soil, grass, or concrete.

The roadmap now calls for theme selection in both editors, reusable candidate batches, and a live assembled tile preview. Individual cue recognition, repeat behavior, approved counts, and time spent beyond construction were unreported. The recorded times serve as the construction baseline.

## Closeout

The author confirmed that the existing pilot evidence is sufficient. M26 is complete with the measured construction times, successful review ROM build from both editors’ exports, and qualitative feedback. Separate stage timings and per-asset approvals were outside the final baseline. M27 can start with terrain and Error cue recipes. Compare construction times on an equivalent brief and record generated candidate review and rework separately.
