# Animation workspace verification

The [walkthrough](../../../guides/animation-workspace.md) starts from an independent copy of Grimoires. The editor captures below use its existing South 0, 1 and 2 poses. These checks cover the new workspace. The M144 review records the former vertical list. See [M145](../145-timing/workflow.md) for artist feedback and timing tests. [M146](../146-playable-pickup/workflow.md) compares Map with the scene in play.

[848 × 620](workspace-848.png) · [1160 × 820](workspace-1160.png) · [Walk template](generator.png) · [SMS inspector](hardware.png) · [Attack with onion skinning](attack.png)

![Editor with a four-frame walk and two footstep markers](workspace-1160.png)

## Timeline controls

On Linux with Xvfb at both sizes, the [empty workspace](empty.png) showed the sprite picker and the searchable right panel. Both halves of Create animation stayed disabled until a pose was selected. Creating opened an eight-tick frame. The × beside timeline zoom [closed the timeline](closed.png) and gave the space back to the preview. Clicking the same animation in the right panel reopened it. Closing and reopening Walk South left the saved project unchanged.

All ten workspace toolbar icons share one centered row at both sizes. Clicking **+** beside the sprite cards created a 24-tick sequence from three selected poses. At 848 × 620 the arrow opened the generator before the first animation existed. Cancelling left the project unchanged. Quick creation, Undo and Redo then opened, hid and restored the timeline. At 1160 × 820 the arrow opened the same dialog with three ordered poses. Cycling **Template** to Walk previewed four frames over 32 ticks. The workspace tests also cover opening options with the timeline closed and appending at the 64-animation limit.

## Sprite picker and timeline drops

The bottom Project sprites list supplies numbered poses. The status beside search previews the pending edit. The [drop handler](../../../../internal/smsengine/gui/editor/animations/drop.go) uses the center of a frame for [replacement](replace.png) and reserves its edges and the ruler for [insertion](insert.png). Dropping beyond the final frame appends. Moving existing timeline blocks still reorders them.

On Linux with Xvfb at both sizes, the desktop run dragged South 0, 1 and 2 over frames two through four of Walk South, inserted the same three before frame two, undid the insertion, appended South 0 and saved. The manifest contained five eight-tick frames in order 0, 0, 1, 2, 0. Both footstep markers stayed on frames two and four. Automated tests cover nonadjacent target frames, rejected batches, offsets, undo, redo, cancellation and the frame and tick limits.

## How edits reach the project

The [workspace YAML](../../../../internal/smsengine/gui/editor/animations/ui/workspace.yaml) imports the existing actor library actions and declares its inspector and keys. The UI generator checks action groups and emits the actor view and shortcut registry. The [layout](../../../../internal/smsengine/gui/editor/actorview/layout.go) keeps the transport and track outside the inspector clip. The compact layout retains frame duration and offsets, with the current pose in the preview footer.

The input and drawing paths share [tick geometry](../../../../internal/frontend/interaction/timeline.go) and [ruler, block and playhead drawing](../../../../internal/frontend/ui/timeline.go). A block covers its start up to, but excluding, the next boundary. Insertion uses the nearer edge. The [editor](../../../../internal/smsengine/gui/editor/animations/track.go) renders visible blocks using cached sprite patterns. The hardware report is keyed by selection, edit revision and tile contents. Playback, clipboard, drafts, source order, preview tints and drag feedback belong to the view.

[ROMKit](../../../../internal/romkit/actor/sequence.go) owns frame timing, validation and sequence edits. [Generation](../../../../internal/romkit/actor/generate.go) and [collections](../../../../internal/romkit/actor/collections.go) use the same model without window APIs. A completed drag, generator operation or set change is one history entry. Checkpoints copy nested frame, template and event slices. A rejected or cancelled gesture leaves the saved library alone.

## Assets and compatibility

The existing project JSON keeps its `actorLibrary` field. Sprite IDs address the original poses. Animation IDs remain the references used by entities. A frame stores `sprite` and positive `ticks`, with optional signed pixel offsets `x` and `y`. The sequence owns its name, loop flag and ordered frames. Optional `anchor`, `anchorX` and `anchorY` establish a common alignment, and `defaultTicks` sets the initial hold for additions. Without these fields the original pose origin and eight-tick insertion default apply. Existing holds are unchanged. No migration or generated frame IDs are required.

`animationSets` lists set names, including empty sets. A member stores an optional `set` and `direction`. The explorer groups variants by their shared action name. Removing a set releases its members. Synchronization changes holds on other members of matching length.

Each item in `animationTemplates` stores a reusable pattern. A step uses a zero-based index into the ordered source list. For example, the Walk preset with two optional events looks like this.

```json
{
  "name": "Walk with steps",
  "loop": true,
  "steps": [
    {"spriteIndex": 0, "ticks": 8},
    {"spriteIndex": 1, "ticks": 8},
    {"spriteIndex": 2, "ticks": 8},
    {"spriteIndex": 1, "ticks": 8}
  ],
  "events": [
    {"name": "footstep", "frame": 2, "value": "left"},
    {"name": "footstep", "tick": 24, "value": "right"}
  ]
}
```

Steps also support optional `x` and `y`. Capturing a timeline assigns indices in order of first use. Applying a template resolves the indices to sprite IDs and copies the event list. A later template change cannot alter generated timelines.

[Events](../../../../internal/romkit/actor/events.go) require a name and accept one optional string value. A positive one-based `frame` binds to that frame's start. Otherwise `tick` is absolute and zero-based, defaulting to zero. A nonzero tick and positive frame cannot coexist. Frame markers follow their frames on move, copy and delete. Absolute markers remain at their ticks, clamped to the last tick after shortening.

## Runtime boundary

[Alignment](../../../../internal/romkit/actor/alignment.go) translates the effective pose in previews. At export the [encoder](../../../../internal/romkit/actor/encode.go) reuses one additional part list per distinct sprite and nonzero translation. It retains the pattern data and the three-byte frame record. Each translated coordinate must fit a signed byte. All sprite records and sequences share the 255-entry directory. Builds report the sequence and frame if alignment cannot fit.

The current runtime has no animation notification stream. Sets, templates, event markers, authoring defaults and preview settings add no fields to ROM records. A future runtime needs a versioned event table, per-instance playback position and a consumer-neutral notification queue. Dispatch each crossed marker in order, including loop wraps and tick zero on entry. Define how seeking, restarts and skipped ticks affect delivery before enabling gameplay consumers. Keep sound and entity actions in their respective consumers.

[Hardware estimates](../../../../internal/romkit/actor/budget.go) use normal 8 × 8 parts, the sprite palette and the encoder's pattern-slot lookup. The inspector flags the first contiguous over-budget local scanline range. Transfer bytes assume only the preceding pose is resident. It cannot account for a project's VRAM caching policy, tall or magnified modes, clipping, or other objects competing for the 64 slots and eight sprites per line.

## Evidence

| Scenario | Observed check |
| --- | --- |
| A · Walk | Three ordered sources generate 0, 1, 2, 1. The four eight-tick holds wrap at tick 32. |
| B · Editing | [Workspace tests](../../../../internal/smsengine/gui/editor/animation_track_test.go) resize the second hold to 12, move the last frame first, duplicate, delete, undo and redo. They also cover drag insertion, scrubbing, range cut and paste, and gesture cancellation. |
| C · Attack | [Alignment](../../../../internal/romkit/actor/generate_test.go) checks translated records, reuse and signed overflow. [Event tests](../../../../internal/romkit/actor/events_test.go) move, shorten and remove differently sized poses. The editor tests exercise marker dragging and preview dialog cancellation. The desktop capture shows the second pose at (6, 0) with both neighbors, bottom-center alignment, part outlines and the attack marker. |
| D · Directions | The editor creates four Walk sequences from 12 Grimoires poses in one undoable batch. [Domain tests](../../../../internal/romkit/actor/collections_test.go) check natural order, insufficient sources and independent edits followed by timing sync. |
| E · Hardware | A synthetic attack reports nine parts on local lines −5 through 2 for frame two. Frame one stays clear. The source parts remain unchanged and the warning allows encoding. |
| F · Existing projects | The original Coin spin from gopickuproom retains its ID, references, two eight-tick holds and loop boundary after save and reopen. Separate checks reopen generated offsets, sets and markers. |

Focused tests ran after each phase. The full suite passed with 42 packages reporting tests under `xvfb-run -a go test ./...`. The editor suite passed again after the search focus and legacy project checks. `go build ./...`, `go vet ./...` and `go run ./internal/uigen -all -check` passed. Interaction, actor, history, project and UI generator tests also passed with `CGO_ENABLED=0`.

Linux desktop checks used X11 and Xvfb. The shared Tiles and Import visual regression script passed at both sizes. The disabled compact state differed by 34 pixels within tolerance. The dependency check reported 16 direct, four indirect and zero test-only Ebitengine dependencies.

Two CLI builds of the [companion project](../../../../romkit/examples/grimoires/animations/example.py) produced identical 65,536-byte images with SHA-256 `5d9adf405a8d05db857a288d3e9e0d4a2fdad7eb03f130a621cd986a0632e172`. The banked validation run used Genesis Plus GX v1.7.4 20221128, SMS II NTSC-U, BIOS disabled, for 100 frames followed by reset and another 100 frames. Both captures showed the opening village. The test covers startup and reset. The original game logic does not play the companion timelines. No physical console was tested.
