# Proposing artwork for Grimoires

[Art collections](../art-direction.md) · [Drawing skill](../../../../.agents/skills/draw-grimoires-art/SKILL.md) · [Game design](../game-design.md#art-and-sound)

**Show the concept first. Implement only the drawing the user approves.** This applies to new art and visual changes to existing tiles, sprites and animation frames. Moving an unchanged object or fixing a reference does not require a new drawing.

## Where art lives

[Characters](characters/README.md) · [Creatures](creatures/README.md) · [Items](items/README.md) · [Effects](effects/README.md) · [Objects and hazards](objects/README.md) · [Environments](environments/README.md) · [Interface](interface/README.md)

**One drawing per file.** Give each subject one stable directory under `art/<collection>/<subject>/`. Use short lowercase names with hyphens. Reuse a subject across rooms and releases. The [healing fruit](items/fruit/README.md) is a single study. The [traveler](characters/traveler/README.md) has two views and a color study.

| File within a subject | Purpose |
|---|---|
| `README.md` | Visual brief, decisions, game references and checks |
| `concept.webp` | Current single study, or use descriptive names such as `front.webp`, `side.webp` and `palette.webp` for separate views and swatches |
| `animations/<action>/<pose>.png` | One drawing per distinct pose when adding animation art. Record order, repeated poses and timings in the brief. |
| `map.png` or another named preview | Optional reference rendered from the project. Label the source and scale. |

Use Markdown tables to assemble galleries and compare poses. Link to the same files from the subject and collection. Keep shared references and [game captures](../../../images/README.md) in one place. A change to an existing drawing should leave unrelated files alone. Game pixels and animation data remain in the [editable project](../../../../romkit/examples/grimoires/smsengine.json).

The initial concepts were generated from game references and separated losslessly from the three sheets at Git revision `051df27`. These studies and the [Velis mural](environments/velis-mural/README.md) predate the review process. They serve as references for new proposals.

## Propose a drawing

Give each proposal a distinct filename such as `front-02.webp`. For an edit, show the current art next to the proposed change. A labeled variation on an existing concept can be enough for a small edit. For movement, include the key poses at a common scale, the fixed contact point, frame order and intended rhythm. Record the following details with the proposal.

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

Once approved, record the selected variant and its content hash or Git revision in the subject’s `README.md`. Promote only that file to its stable name. Keep prior accepted versions in Git history and leave rejected drafts, raw generations, ROMs and test captures out of commits. Check permission before publishing third-party art or screenshots.

Draw the accepted design against the actual palettes. Preserve tile identities and references to shared patterns. Check the result at native resolution, including animation transitions and a second use of any edited shared tile. Follow the [ROM validation procedure](../../../../.agents/skills/validate-rom/SKILL.md) for game changes. Record what was implemented and verified separately from design approval.

The [future import proposal](../../../implementation-plans/concept-art-import.md) describes how a tool could assist with the conversion after approval.
