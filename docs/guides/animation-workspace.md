# Composing animations

Open **Sprites → Animations** on the left. The **Animations** panel on the right lists sets and sequences. Search by name, set or direction and click a sequence to open its timeline. Collapse the list to reach frame properties and the SMS inspector. The bottom **Project sprites** list supplies poses without changing your open sprite document.

Hover over the centered toolbar icons to see their actions. From left to right, the buttons are Undo, Redo, Grid, Copy, Rename, Delete, Sets, Onion, Tint and Parts.

The timeline is hidden until you have an animation. Click **×** beside the timeline zoom buttons to stop playback and close it. The preview area expands and the right list opens. Click any animation there to reopen the timeline. Closing leaves your edits intact.

![Walk South in the animation workspace](../reviews/sprites/animation-workspace/workspace-1160.png)

## Try a walk

From the repository root, create an independent example in a new folder.

```sh
python3 romkit/examples/grimoires/animations/example.py /tmp/animation-studies
go run ./cmd/smsengine project open /tmp/animation-studies
```

The [companion sequences](../../romkit/examples/grimoires/animations/sequences.json) use existing Grimoires poses. Try **Hero → Walk → South**. **Idle** uses unequal holds. **Attack lunge** uses a bottom-center anchor, horizontal offsets and two events. **Environment → Bramble drift** moves one sprite vertically. These are editor studies. The original game code still controls its own movement.

1. In **Project sprites**, click South 0, then Shift-click South 2. Numbered cards show source order. Ctrl-click toggles additional poses. Use Command on macOS.
2. Click **▾** beside **+** in the bottom list. Give the sequence a name, leave the target on **New** and click **Template** twice to go from None through Idle to Walk. Use eight ticks and enable Loop.
3. Check the four thumbnails and 32 ticks, then click **Generate**. The frames reference South 0, 1, 2 and 1. Editing a frame never duplicates the source art.
4. Press Space. Click the ruler at tick 8 to inspect frame two. Drag its right edge four ticks to the right to make a 12-tick hold. Drag the final pose before the first. Undo twice to restore the original timing and order.

![Template preview](../reviews/sprites/animation-workspace/generator.png)

## Work on the timeline

For a simple loop, select one or more poses in **Project sprites** and click **+** (**Create animation**) at the right of that list. Both halves of the split button are disabled until you select a pose. Ctrl-click the last selected pose to clear the selection. Each numbered pose becomes one eight-tick frame, in order. For example, selecting South 0, South 1 and South 2 creates a 24-tick loop. Undo removes the entire new sequence in one step.

Drag any selected sprite card onto the track. The numbered poses travel together. Check the message beside **Find sprite** before releasing. A plain click without dragging starts a fresh selection.

| Drop location | Preview and result |
| --- | --- |
| Block edge or ruler | A green line shows where the new frames will go. Use the ruler when the blocks are narrow. |
| Past the last block | The green line moves to the end. Inserted and appended frames use **Animation → Default**. |
| Center of a block | Blue outlines show which frames will receive new artwork. Their durations, offsets and events stay in place. |

A multi-sprite replacement starts at the target block and continues in numbered order. To replace specific frames, select them first and drop onto any member of that selection. The editor visits the selected frames in timeline order and repeats the poses if necessary. A warning means the entire drop will be rejected, for example if three sprites target only two frames. Press Escape or release outside the track and ruler to cancel. Each successful drop takes one Undo.

[See a replacement](../reviews/sprites/animation-workspace/replace.png) · [See an insertion](../reviews/sprites/animation-workspace/insert.png)

Each block spans its duration in VBlank ticks. Short blocks show less detail. Hover for the full name and hold, or zoom in. Use Ctrl-click for individual frames and Shift-click for a range. Move selected blocks together by dragging. Holds and offsets stay attached to their frames. **Frame → Duration** assigns one hold to the selection. Dragging a selected edge assigns the resulting whole-tick duration to all selected frames. Every sequence needs 1–127 frames, at least one tick per frame and at most 65,535 ticks overall.

| Input | Result |
| --- | --- |
| Space | Play or pause. The selected frame and inspector follow playback. |
| Left, Right, Home, End | Previous, next, first or last frame. |
| Ruler click or drag | Seek or scrub. The last tick of a one-shot holds until replay. |
| Wheel over timeline | Scroll horizontally. Drag the scrollbar for larger jumps. |
| + or −, Ctrl+wheel over timeline | Change timeline scale. Ctrl+wheel over the preview zooms pixels. |
| Middle drag or Space-drag | Pan the preview. |
| Shift+arrow | Nudge the selected frame offsets by a pixel. |
| Ctrl+A, Ctrl+C, Ctrl+X, Ctrl+V | Select all, copy, cut or paste within the workspace. Frame paste inserts after the selection. |
| Ctrl+D, Delete | Duplicate or remove. Keep at least one frame. |
| Ctrl+Z, Ctrl+Shift+Z or Ctrl+Y | Undo or redo. A completed drag or batch is one edit. |
| Escape | Cancel a drag or a dialog, or clear a focused search. |

### Check a hold

Press Space to play. The selection narrows to the active frame. Press Space again to pause. The canvas shows the pose under the playhead line. **Frame → Duration** edits that pose. To apply one duration to several poses, select them after pausing. If a value is too large or invalid, type a replacement within the range shown in the footer or press Esc.

For a three-tick pose followed by a nine-tick hold, click ruler tick 2 to see the first pose and tick 3 to see the second. With **Loop** on, tick 12 returns to the beginning. With it off, playback stops at tick 11 and the next Play starts over. A manual pause or scrub resumes from that tick. Home stops and returns to the first pose.

Hover over any timeline button to see its action. The left group controls playback. Play switches to Pause during playback. Use the center buttons to move selected frames earlier or later, duplicate them or delete them. The − and + buttons on the right zoom the timeline.

The highlighted **Loop** arrow means the animation repeats. This setting is saved with the animation. Click the dial to cycle through 1×, 2× and ½× preview speed. Its needle changes position with the speed. Hover to see the exact rate. Speed, zoom, scrolling, playback and source selection are session controls. Ticks remain the unit throughout. This project targets NTSC and does not offer a PAL clock selector.

## Alignment

The default **Origin** uses the pose's existing origin. Cycle the anchor button for top left, top center, center, bottom left, bottom center or custom. Presets use the bounding rectangle of the sprite parts. Shift-click the button to enter a custom anchor as `x,y` relative to the sprite origin. Positive X moves right and positive Y moves down. Drag the preview, use **Offset**, or nudge with the keyboard. **Reset** clears the selected offsets. The cross marks the animation origin.

The overlapping circles (**Onion**) cycle through previous, next, both and off. Hover to check the current mode. **Tint** adjusts depth, opacity and the two colors for this session. Overlays stop at sequence ends. **Parts** outlines each 8 × 8 part. The preview uses the sprite palette from Map 1. The editor overlays never reach the game.

![Attack lunge with neighboring poses, part outlines and two event bindings](../reviews/sprites/animation-workspace/attack.png)

## Generate, organize and reuse

Click **▾** next to **+** to open **Generate animation** with the same selected sprites. Preview the sequence before clicking **Generate**. Press Esc to cancel. Cycle **Order** through selection, name, natural numeric order, reverse and manual. For manual changes, pick a source in the dialog and use **Move right**. Scroll over the source cards or the preview independently. **Pattern** controls the stored sequence. Reverse plays the list backward, Repeat twice concatenates two copies, and Ping-pong returns through the interior poses. One or two poses need no return leg. Loop is independent.

**New** makes an animation. **Append** and **Insert** add frames to the current sequence at the end or before the active block and retain its settings. **Replace** asks for confirmation, preserves the animation ID used by entities and replaces the sequence and settings.

**Sets** creates, renames, duplicates or removes a collection. Choose a set and **Move here** to transfer the active animation. Ungrouped releases it from the set. Removing a set leaves its members intact. **Sync timing** copies holds from the active member to members of equal length. Other lengths and individual sprite references are unchanged. Use the search above the tree to filter by set, direction or name. Scroll over the explorer for additional entries.

The **Template** button cycles through Idle, Walk, Run, Jump, Attack, Take damage, Death and Environment. The template supplies the order and holds. Check the selected source count and preview before generating. To save your own, edit a sequence, enter a unique template name in the generator's name field and choose **Save template**. This captures the active timeline, including repeated references, offsets and events. Shift-click **Save template** to remove the selected project template. Existing generated animations stay independent.

**Directions** groups selected names such as `Asta Walk South 2`. Edit the direction vocabulary to match the project. Spaces, underscores, hyphens, dots and slashes separate tokens. The final number orders each group. The final remaining word is the action, preceded by the optional set. Bare names like `South 2` default to Walk. Click a detected group to correct `Set/Action/Direction` or Shift-click to exclude it. A selected target set overrides detected sets. Review counts before creating all variants together. There is no automatic mirroring. Use ordinary generation for names outside this convention.

## Events

Click the lane below the blocks to enter a notification name and optional value. Shift-click creates a frame marker. **T** labels an absolute tick. **F** labels the start of a one-based frame. Click a marker to select it, then Enter to edit or change the binding. Drag it to another tick or frame. Ctrl-click creates another marker at an occupied point. Repeated clicks cycle overlapping markers.

Frame markers move, duplicate, cut and paste with their poses and disappear with a removed pose. Absolute markers retain their ticks when poses change. A shortened sequence clamps them to its final tick. Select a marker to use the editing shortcuts on the event track. Copied events retain their positions within the destination's bounds. Events are editor metadata. They do not trigger game actions or sound.

## SMS inspector

The inspector reports current dimensions, part count and peak scanline use, exact pattern slots, previous-frame reuse, estimated new pattern bytes, and sequence maxima and warnings. For a loop the predecessor of frame one is the last frame. The estimate counts 32 bytes per newly referenced slot. Resident patterns can need no transfer. The palette strip shows the project sprite palette, with ink zero transparent in the preview.

The kit uses normal 8 × 8 parts. A frame with nine parts crossing a line exceeds the eight-per-line limit even if several parts use the same pattern. The inspector identifies the first affected local line range of the active warning or the first flagged frame. A valid pose does not guarantee scene safety. The 64-object and eight-per-line budgets are shared across all visible objects. Tall and magnified runtime modes are outside this estimate.

[Compact workspace](../reviews/sprites/animation-workspace/workspace-848.png) · [Architecture, asset format and verification](../reviews/sprites/animation-workspace/review.md)
