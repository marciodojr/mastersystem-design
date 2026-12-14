# Proposing artwork for Grimoires

[Art collections](../art-direction.md) · [Drawing skill](../../../../.agents/skills/draw-grimoires-art/SKILL.md) · [Game design](../game-design.md#art-and-sound)

**Show the concept first. Implement only the drawing the user approves.** This applies to new art and visual changes to existing tiles, sprites and animation frames. Moving an unchanged object or fixing a reference does not require a new drawing.

## Where art lives

- Pick the closest collection in [art direction](../art-direction.md). Each collection has an index and a shared `overview.webp`. The three original concept sheets were generated from the game’s visual references. Treat them as a design baseline. They do not authorize future edits.
- Give each new subject one stable folder, `art/<collection>/<subject>/`, using short lowercase names with hyphens. Link it from its collection index. Reuse the same folder across rooms and releases. Give a growing group its own collection and link it from art direction.
- Keep the brief and decisions in the subject’s `README.md`. Use `concept-01.webp`, `concept-02.webp` and so on, or lossless PNG for pixel studies. Give alternatives distinct filenames. Link to shared studies and [existing captures](../../../images/README.md) instead of copying them. A later revision must leave the reviewed image identifiable.
- Keep game data in the [project](../../../../romkit/examples/grimoires/smsengine.json). Store an optional approved preview beside the record, clearly labeled with its source and scale. Keep raw generations, rejected drafts, ROMs and test captures out of commits. Check permission before publishing third-party art or screenshots.

The [Velis mural](places/velis-mural/README.md) is an example of tracing an existing drawing back to its references. Its history predates this review process.

## Propose a drawing

For an edit, show the current art next to the proposed change. A labeled variation on an existing concept can be enough for a small edit. For movement, include the key poses at a common scale, the fixed contact point, frame order and intended rhythm. Record the following details with the proposal.

| Field | What to capture |
|---|---|
| Subject and purpose | What the player should recognize, where it appears and what must stay unchanged |
| Concept | Link the exact image revision and variant, its origin and any source references or permissions |
| Target | Tile, scenery, sprite or animation, pixel footprint, palette, relevant cells or pose IDs and shared uses |
| Recognition check | Two details to preserve and the surroundings or states to compare at play size |
| Decision | Start as **Proposed**. On explicit approval, record the selected revision, variant and scope. Summarize any requested changes without copying private messages. |
| Implementation | After approval, link the resulting project references, preview if available, tests and any unverified states |

**Review the picture with the user.** Ask which revision they approve for implementation. If they request changes, present a new proposal. Leave the game and the last accepted art intact until the decision. Approval for one variant or pose does not settle another. When a revision changes an agreed feature, return to concept review. Keep a previous implementation active while its replacement is under review.

## Implement and check

Draw the accepted design against the actual palettes. Preserve tile identities and references to shared patterns. Check the result at native resolution, including animation transitions and a second use of any edited shared tile. Follow the [ROM validation procedure](../../../../.agents/skills/validate-rom/SKILL.md) for game changes. Record what was implemented and verified separately from design approval.

The [future import proposal](../../../implementation-plans/concept-art-import.md) describes how a tool could assist with the conversion after approval.
