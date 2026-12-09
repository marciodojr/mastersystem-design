# M26 — Asset Library Pilot and Baseline

[v1.4.0 roadmap](../roadmaps/v1.4.0.md)

Use an original ruins-themed collection game as the first brief. A room needs floor and wall terrain, readable obstacles and hazards, and collectible gems. Pickup, confirm, error, and damage sounds should be distinguishable during play.

## Candidate recipes

| Role | Keep fixed | Allow variation | Review in context |
|---|---|---|---|
| Floor and wall | One palette, consistent light direction, terrain edge signatures, and required straight edges and corners | Interior cracks, clusters of pixels, and accents away from connection points | Mix variants in a room and inspect repeated areas, corners, and seams at native scale |
| Props, pickups, and hazards | Role-specific silhouettes and color ramps, footprint, and compatible backdrop or sprite transparency rules | Interior markings, small shape changes, and accents within the shared palette | Check recognition next to terrain and other roles. Keep collision and tile placement metadata separate from pixels |
| Pickup and confirm | Short, tone-led cues. Start with a rising two- or three-note pickup and a shorter, steady or repeated-note confirm | Transpose within a fixed note set and vary note length and attenuation over a narrow range | Alternate cues during play and keep variants that retain their role |
| Error and damage | Descending tone for error and a short noise burst with a tone tail for damage | Vary pitch steps, decay, and noise color inside each template's bounds | Check that the cues stay distinct at game volume and end cleanly, including on rapid retrigger |

### Visual constraints

Use 8×8 Mode 4 tiles and palette indices from the selected 16-color project palette. Give the recipe semantic color roles such as shadow, midtone, and highlight so that palette choices stay coherent. Generate connected families as a unit. Keep edge signatures fixed when changing interior texture. Check palette compatibility and the actual tile budget of the sample scene before approving a pack for reuse. A multi-tile prop or terrain family has one catalog ID with its constituent tiles listed in order.

### Sound constraints

Specify durations in NTSC frames. Start with 6–24 frames per one-shot and at most one tone channel plus noise for damage. Use complete channel updates, a controlled attenuation envelope, and the existing encoder and preview. Check that the decoded cue starts audibly, stays inside the declared channel and duration budget, and returns to silence. Test how the current player handles rapid retriggers and any shared channels before advertising combinations in the catalog.

## Baseline and pilot comparison

1. Hand-author one small connected terrain family, one pickup, and four cues covering the four sound roles. Save, reopen, make a representative edit, export, and play them in a kit sample or an equivalent original room.
2. Run the same workflow with generated candidates from an equivalent brief. Use the same reviewer, starting inputs, and approval criteria. Time candidate creation, preview and rejection, manual edits, export, and in-ROM review separately. Record generator or recipe setup separately so developers can see how many batches are needed to recover that investment.
3. Count approved entries only after the reviewer checks role recognition, coherence, hardware budgets, and editor-to-ROM output. Log rejected entries by reason and record the approval rate so a larger candidate batch cannot hide a slower curation pass.
4. Compare the construction stage for each medium using an equivalent brief. In the generated run, record candidate review and rework separately alongside the sample size and approval rate. An end-to-end speedup requires equivalent end-to-end timings.

The baseline record includes the brief, construction times, export evidence, and the first improvements to test. Use locally built ROMs under the [ROM provenance policy](../../testdata/roms/README.md).

## Timed manual run

Start with fresh project paths in the ignored build directory. Record active work in minutes and seconds for each stage. Pause for interruptions and record one-time tool setup separately. Run the manual brief before looking at generated candidates.

```sh
mkdir -p romkit/build/m26
go run ./cmd/smstile -project romkit/build/m26/manual-tiles.json
go run ./cmd/smssound -project romkit/build/m26/manual-effects.json
```

- **Tiles.** Draw five patterns in order: base floor, alternate floor, horizontal wall, wall end/post, and pickup against the base floor. Use the same edge colors on both floors and lighter accents on the pickup. Save, reopen, and revise an interior detail of the alternate floor. Export and record the snapshot path.
- **Sound.** Name and order the effects `Pickup`, `Confirm`, `Error`, `Damage`. Start with a rising two-note cue, a single short confirmation, a falling two-note cue, and a brief noise cue with a tone tail. Preview the four cues in sequence. Save, reopen, and revise one step of the damage decay. Export all four and record the snapshot path.
- **Review.** Use the same [review room](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/goassetpilot/main.go) for both runs. Check whether the floor repeats without seams, wall ends meet the wall strips, and the pickup reads immediately against the floor. Press Up, Right, Down, and Left for pickup, confirm, error, and damage respectively. Hold and then release/repress a direction to check one-shot behavior. Compare the four cues in fast succession and review whether damage and error are easy to tell apart.

Build the room using the paths printed by the two editors. Record assembly time separately, and record review or rework time against the assets being reviewed.

```sh
tile_snapshot=romkit/build/m26/tiles-REPLACE
sound_snapshot=romkit/build/m26/effects-REPLACE
room=romkit/build/m26/manual-room
mkdir -p "$room"
cp romkit/examples/goassetpilot/{main.go,project.json} "$room/"
cp "$tile_snapshot"/{tiles.bin,palette.bin} "$room/"
cp "$sound_snapshot"/*.psg "$room/"
go run ./cmd/smsbuild -o "$room/review.sms" "$room/project.json"
go run ./cmd/mastersystem "$room/review.sms"
```

Record the Git revision, Go version, editor launch commands, project paths, export paths, ROM hash, and any display or audio workarounds. Preserve the editable snapshots from the run. Count at most two visual entries and four effects under this brief.

| Medium | Construction | Author feedback |
|---|---|---|
| Tiles | 15:47 | Good first pass. Preview tiles assembled as they appear in-game. |
| Sound | 20:35 | Hard to author cues for specific gameplay events. Generate several candidates for a role, then audition and customize one. |

M26 closed with construction timings and qualitative feedback. The actual exports built the review ROM. The pilot had no separate timings for editing, export, or review, and no individual approval counts. Use the recorded times for a construction-stage comparison.

[Milestone process record](../process/milestones/26-asset-library-pilot.md)
