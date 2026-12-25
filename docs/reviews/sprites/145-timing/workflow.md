# M145 · Timing and playback

[Roadmap](../../../roadmaps/v1.22.0.md#145-timing-and-playback) · [13 control reviews](../../../milestones/sprites-control-checklist.md#m145) · [Workspace tests](../../../../internal/smsengine/gui/editor/animation_playback_test.go) · [Artist guide](../../../guides/animation-workspace.md#work-on-the-timeline)

M144 supplied the animation library and frame edits. This review covers the [horizontal timeline](../animation-workspace/review.md) that replaced the original rows. All 13 controls passed scripted checks at 848 × 620 and 1160 × 820.

**Artist feedback.** The reviewer expected the sprite under the yellow line to appear on the canvas after pausing and liked the timeline on that condition. Keep the layout. No unaided creation session or response about changing the duration was recorded here. The end-to-end artist task belongs to M146.

## Preview

The tests opened disposable copies of [Pickup Room](../../../../romkit/examples/gopickuproom/smsengine.json). The two poses in `coin-spin` have the same anchor and zero frame offsets. The dispatch test compared the selection, pose ID, tick and running state with [IndexAt](../../../../internal/romkit/actor/sequence.go) and [FrameAt](../../../../internal/romkit/actor/animation.go) at each normal-speed update.

| Elapsed ticks | Loop on | Loop off |
| --- | --- | --- |
| 0–2 | Gold coin, frame 1 | Gold coin, frame 1 |
| 3–11 | Coin edge, frame 2 | Coin edge, frame 2 |
| 12 | Gold coin at tick 0, playing | Coin edge at tick 11, stopped |

[Play](play.md) now immediately selects just the active frame. Previously a range could remain active until the first transition and a quick duration edit could affect every selected frame. [Pause](pause.md) and [Duration](duration.md) now act before the next preview update. The previous order advanced from tick 2 to 3 on the same input. The retest kept Gold coin selected at 2 and resumed on Coin edge at 3. [Speed](speed.md) preserves a partial tick on pause and clears it on a new seek. Playing after a completed one-shot restarts it. Seeking directly to its final tick keeps that tick available.

The [transport](transport.md) stayed accessible with the inspector folded. [First](first.md) resolved the [original Restart finding](../139-inventory/review.md) for both stopped and running previews. [Previous](previous.md), [Next](next.md) and [Last](last.md) selected block starts. [Loop](loop.md) changed the saved sequence independently of the playhead.

For the [frame preview](frame-preview.md) check, the two distinct reference images came from ruler clicks at ticks 2 and 3. In 27 sampled desktop states at each size, the playhead position at 20 pixels per tick predicted the matching reference pixels in the central canvas region. This included playback, pause, returning from Sprites and the one-shot hold. The crosshair, pose position and colors were stable. This comparison checks editor consistency only. The GIFs show sampled states with a pointer indicator and extended pauses. Use the dispatch tests for timing.

## Long holds

[1160 × 820](long-1160.gif) · [848 × 620](long-848.gif) · [Ruler and focus](ruler.md)

A second sequence used 8 and 200 ticks. Revealing the whole second block shifted the ruler between press and release. The compact test turned tick 37 into 45 and the larger test turned 53 into 61. Zoom then hid the paused line. After the fix both sizes kept the requested tick across release and zoom. Home returned to Gold coin. In the short sequence a drag from 2 to 7 retained 7 through focus loss and return. The capture initially moved the pointer before the editor sampled release. Repeating with the pointer held still through release verified the intended endpoint.

## Recovery

[Duration field](duration-field.md) · [History](../../../../internal/smsengine/gui/editor/history.go) · [Project storage](../../../../internal/smsengine/gui/editor/project)

- Starting from 8 and 8, zero, `abc`, 65,536 and 65,528 were rejected for frame one. The field kept focus and selected the invalid draft. Esc cancelled. A hold of 65,527 plus 8 reached exactly 65,535. After Undo, assigning 32,768 to both frames failed without consuming Redo. Changing the first hold to 3 branched history.
- The second hold changed to 9. Opening Duration during playback and confirming the equivalent value `03` on frame one, pausing and cycling speed added no edits. Turning off Loop took one step. Two undos restored 3 and 8 with Loop on. Two redos returned to 3 and 9 with Loop off.
- Saving to a file used as a directory failed and preserved the dirty state. Retrying at the original root wrote the exact actor library. Undo, navigation and Redo returned to the clean save point. In the desktop run the project and comparison manifests stayed byte-identical before explicit Save.
- A new Loop edit survived cancelling replacement and close. Discard through replacement at 848 and through close at 1160 left the saved one-shot intact. Reopening cleared history, speed, completion and the playhead.

## Ownership

Each control review links a runtime diagram. The shared direct imports below were checked with `go list`. [Dispatch](../../../../internal/smsengine/gui/editor/workspace.go) surrounds accepted edits with history. [Animation input](../../../../internal/smsengine/gui/editor/animations/track.go) owns playback and selection. [View state](../../../../internal/smsengine/gui/editor/actorview/state.go) holds transient timing. ROMKit owns the sequence rules. The editor uses the shared [ruler geometry](../../../../internal/frontend/interaction/timeline.go) and [drawing](../../../../internal/frontend/ui/timeline.go).

```mermaid
flowchart LR
    editor --> animations
    editor --> actorview
    animations --> actorview
    animations --> interaction
    animations --> ui
    animations --> actor
    actorview --> ui
    actorview --> actor
    editor --> history
    history --> actor
    editor --> project
    project --> actor
```

## Verification

Linux X11 under Xvfb used `EGL_PLATFORM=x11`, a separate library and the normal `smsengine project open --library-dir` entry. The desktop checks also revisited Sprite mode, the animation browser and keyboard focus. The tests include Entities navigation, timeline close and reopen, sprite drops, event editing, icon bounds and the existing neighboring workspace suites. No physical display, console, ROM build or real-time cadence claim is part of M145.

The following checks passed. The full suite reported 42 packages with tests, including cached results. The dependency audit reported 16 direct, four indirect and zero test-only Ebitengine imports.

```sh
export EGL_PLATFORM=x11
xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/animations ./internal/smsengine/gui/editor -run 'Test(Animation|Actor|DisabledFrame|Sprite)'
CGO_ENABLED=0 go test -count=1 ./internal/romkit/actor ./internal/frontend/interaction ./internal/smsengine/history ./internal/smsengine/gui/editor/project
go run ./internal/uigen -all -check
python3 -B .agents/skills/verify-frontend/scripts/deps.py
xvfb-run -a go test ./...
go vet ./...
go build ./...
```
