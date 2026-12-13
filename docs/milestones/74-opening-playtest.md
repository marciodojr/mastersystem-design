# Milestone 74 — Playtest and teach the opening

[Roadmap](../roadmaps/v1.12.0.md#74-playtest-and-teach-the-opening) · [Previous milestone](73-first-spell.md)

**Blocked on first-time player feedback.** The automated replay and six lesson rehearsals passed. A player who has never seen the solution still needs to try the opening without hints. No player observations or cue revisions are claimed.

## First run

Before showing the walkthrough, give the player a fresh session. From the repository root, build the bundled source and launch the standalone game so the editor and guide do not reveal the route.

```sh
mkdir -p romkit/build
go run ./cmd/smsengine-cli build -o romkit/build/grimoires.sms romkit/examples/grimoires/smsengine.json
go run ./cmd/smsengine play romkit/build/grimoires.sms
```

Give the player the controller or identify the keyboard buttons (arrows, Z and X). Ask “Please try the opening and tell me when you think you’ve finished.” Let them explore without pointing out a destination or explaining an interaction. Afterwards ask what they thought changed and where they felt unsure.

Record the following before suggesting a fix.

| Observation | First run |
|---|---|
| Build, input device and time played | Pending |
| First hesitation, location, action and expected response | Pending |
| Missed control or misunderstood cue | Pending |
| Where the player stopped and whether they finished unaided | Pending |
| Change justified by the observation and replay result | Pending |

If the player finishes without difficulty, record that outcome and whether any change is warranted. For a missed cue, reproduce the action at the same location, change the smallest relevant prompt or visual, replay the affected steps and rerun the controller checks. Keep any coached follow-up separate from the first attempt.

## Replay evidence

The [six lessons and input route](../guides/grimoires-opening.md) use [0dfab67](https://github.com/marciodojr/mastersystem-design/commit/0dfab677c17f51271dc4c328aa50c98e630d6f3a4614f46471b6ce1e91660682). The CLI and all three unedited workspace builds produced the same 32 KiB ROM, SHA-256 `e3d78f6a1a02cedac1e6775878be1f66bcc860a5f0f773613683a9918acd4979`. Code occupied 10,847 bytes, assets 8,660 and the header 16, leaving 13,245 bytes free.

- **Headless.** The [village replay](../../internal/romkit/rombuild/grimoires_test.go), [audio loop](../../internal/romkit/rombuild/tracks_test.go) and [Pickup Room regression](../../internal/romkit/rombuild/room_gameplay_test.go) passed. The village test checks early visits, repeated presses, reset and full-screen restoration. All four authored Pickup Room scenarios passed.
- **Workspace.** On MARCIO-DIAS under Xvfb with process-local `EGL_PLATFORM=x11`, a temporary Go test overlay opened a fresh source copy per lesson, clicked Build & Play and captured the 900 × 680 workspace. It supplied Player 1 controller states by machine frame. Each route started after 65 frames. Directions lasted eight frames per cell followed by five neutral frames. Button presses lasted six frames followed by 27 neutral frames. This exercised the workspace playback path with scripted input. Physical keyboard timing and a human listening session were outside this run.
- **Edits.** The probe applied changes through workspace models, saved, reopened and rebuilt. For lessons 69, 70 and 71 the only changed asset exports were respectively `palette.bin`, `environment.bin` and `village.psg`. The [hall roof gained blue stripes](../images/grimoires-roof-edit.png), the wall blocked Up while Left then Up worked, and the changed first note altered captured audio in Genesis Plus GX. The fountain approach and departure also ran in the workspace. The [PSG trace](../../internal/romkit/rombuild/tracks_test.go) independently checks the water level.
- **Quest.** The second conversation gave the western clue. The gate ignored an early cast and revealed its name after page recovery. In the final rehearsal the sideways Z press left the screen unchanged at frame 212. The north-facing offer appeared by 258, the learned spell by 481, the inscription by 779 and the final conversation by 988. These are scripted observations, not player feedback.

## Reusable tools and game-specific limits

| Capability | What the workspace edits | Where to reproduce the boundary |
|---|---|---|
| Walkable paths | Map artwork, priority, Solid and spawn | Lesson 70 changes collision without changing artwork. Movement and facing rules are in [walk](../../romkit/examples/grimoires/cmd/main.go). |
| Music and effects | Sound steps, periods and attenuation | Lesson 71 changes pitch. The [track tests](../../internal/romkit/rombuild/tracks_test.go) check channel borrowing. Proximity, trigger timing and cooldown are game code. |
| Dialogue and spell state | Glyphs, gate letters and spark patterns in Tiles | Lessons 72–74 use [game-owned lines, conditions and session flags](../../romkit/examples/grimoires/cmd/main.go). Restart in the [village replay](../../internal/romkit/rombuild/grimoires_test.go) restores the original gate and page. Progress is session-only. |
