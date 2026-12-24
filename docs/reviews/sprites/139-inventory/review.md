# M139 — Sprites and Animations inventory

[Roadmap](../../../roadmaps/v1.22.0.md#139-entry-standards-and-recovery) · [Control checklist](../../../milestones/sprites-control-checklist.md) · [Workspace comparisons](../../../milestones/108-editor-references.md#visual-review)

**Starting point, not a sign-off.** At revision `791bc074` the Sprites tab contains two modes. The secondary toolbar switches between them. Both use a library on the left, a canvas in the center and an inspector on the right. The preview palette menu is present only in Sprites. These are baseline observations, not approved visual references. See the [redesigned workspace](../139-sprites-tab/left-rail.md#desktop-checks) for the new rail, project browser and group picker.

| Mode | 1160 × 820 | 848 × 620 |
|---|---|---|
| Sprites | ![Player marker, pattern sheet and origin controls](sprites-1160.png) | ![Narrower composition with the same inspector actions](sprites-848.png) |
| Animations | ![Coin spin, playback controls and two timeline rows](animations-1160.png) | ![Coin spin with the compact timeline](animations-848.png) |

## Redesigned workspace inventory

Compare the [current workspace](../139-sprites-tab/left-rail.html) with the historical captures above. This assigns coverage, not a pass for every control.

| State | Verified route and remaining owner |
|---|---|
| Empty | [No sprites or animations](../139-animations-switch/review.md#s05--empty-project-and-retry): both mode buttons work. Create animation explains the missing sprite and works after creating one. M140 and M144 Find should distinguish an empty library from a filter with no results. |
| Populated | [Pose and frame edits](../139-sprites-switch/review.md#s03--reverse-a-frame-then-a-pose) share history but not pan or zoom. The two left buttons replace the old toolbar switch. The bottom browsers belong to M140 and M144. The five expansion headers belong to M141, M143, M144 and M145. Snap and Move pose are toolbar controls in M143; there is no Placement section or Set origin. |
| Overflowing | [Pose 12, Pose 20 and Turn 20](../139-sprites-tab/review.md#s15--return-to-pose-12-at-minimum-size) return visibly selected. M139 Inspector wheel and scrollbar own clipped panel routing. M144 Timeline row still needs a long sequence, not just a long list of animations. |
| Inline field | [Hidden draft](../139-sprites-tab/review.md#s17--resume-a-name-then-cancel-another) and [mode lock](../139-animations-switch/review.md#s02--pending-names-and-an-eight-tick-append) differ intentionally. Return to the tab to finish a draft; resolve it before changing modes. M140, M144 and M145 own field validation. |
| Modal | [Replacement and close](../139-sprites-tab/review.md#s19--return-to-a-duration-and-replace-the-project) consume clicks before navigation. The [M139 recovery checks](recovery.md) cover the folder picker, dialogs and project actions individually. |

The shared [inspector](../../../../internal/smsengine/gui/editor/actorview/inspector.go) now scrolls a full timeline. [Animation availability](../../../../internal/smsengine/gui/editor/animations/editor.go) now guards Earlier and Later. Retest those routes under M144 rather than treating the original failures below as current results. The [canvas](../../../../internal/smsengine/gui/editor/sprites/canvas.go) still uses the selection for right-click removal; keep M143 open.

## First findings to reproduce

| Priority for review | What happened at 848 × 620 | What to check next |
|---|---|---|
| [M144 · Timeline row](../../../milestones/sprites-control-checklist.md#m144) | Add four frames to Coin spin. [Frame six is selected](six.png). Select frame two, then one, then five. Wheel down over the timeline and press Down. [Only frames one to five are visible](stuck.png). | Can an artist get back to six without resizing or changing the sequence? The [timeline](../../../../internal/smsengine/gui/editor/animations/editor.go) derives its first visible row from selection and handles clicks only. Repeat with nine frames at default size. Compare with scrolling the library. |
| [M144 · Earlier](../../../milestones/sprites-control-checklist.md#m144) | On [clean Coin spin](animations-848.png), click Earlier on the first frame. [Order and ticks stay the same, but Undo and Save enable and Unsaved appears](earlier-848.png). Undo returned to clean. | This contradicts the [unavailable-command rule](../../../frontend-guide.md#interaction-standard). The move is conditional but the change notification is not. Test Later at the end, Remove on a sole frame and Add at capacity independently. |
| [M143 · Right-click removal](../../../milestones/sprites-control-checklist.md#m143) | Add tile 1 next to Player marker at (8, 0). With [that part selected](added.png), right-click empty canvas well above and left of the pose. [The selected part disappears](removed.png). The status line mentions only Delete. | The [handler](../../../../internal/smsengine/gui/editor/sprites/editor.go) uses the selection, not the part under the pointer. Compare right-click in Tiles and Map. Ask which part the artist expects to lose before testing over another part. |
| [M145 · Restart](../../../milestones/sprites-control-checklist.md#m145) | With playback stopped and Coin edge selected in the expanded sequence, Restart left Coin edge visible. | The action resets ticks, but the stopped preview at tick zero draws the selection. Check the [hint](../../../../internal/smsengine/gui/editor/animations/ui/inspector.yaml), first visible pose and next Play separately. |

## What the smoke run established

At minimum size, switching modes and toggling Grid worked by pointer. With pattern 1 selected, Create supplied a first part. Renamed the sprite **Badge**, copied it and deleted the spare. Turned Snap off, placed a second part, entered offset `9 2`, set the origin by pointer to (4, 5), then entered `4 8`. Next changed the sheet; Previous returned to the first page. The two uses of one tile yielded a 17 × 10 composition and a 32-byte pattern estimate.

Created **Blink** from Badge, copied it and deleted the spare. Added a frame, cycled it to Player marker and set its duration to 12 ticks. Earlier and Later moved the pose and duration together. Toggled Loop off, then Play and Pause, and removed the second frame. Saved and opened the same disposable project in a fresh process.

| [Reopened sprite](reopened.png) | [Reopened animation](blink.png) |
|---|---|
| Badge retained two tile-1 parts at (0, 0) and (9, 2), with origin (4, 8). | Blink retained a single 8-tick reference to Badge. The preview places the anchor at the canvas center. |

Checked those values in the saved manifest as well as the rendered views. This was a scripted round trip, not an unaided artist trial, full history and discard check, timing measurement or ROM test.

## Source inventory and standards

This original inventory predates the redesign. Use the [current checklist](../../../milestones/sprites-control-checklist.md) for controls drawn in Go as well as YAML actions. Compare the result on screen, not just the use of a shared type.

| Review | Source of controls | Standard to compare |
|---|---|---|
| [139](../../../milestones/sprites-control-checklist.md#m139) | [Shell](../../../../internal/smsengine/gui/editor/shell/ui/), [history](../../../../internal/smsengine/gui/editor/history.go), [toolbar](../../../../internal/smsengine/gui/editor/editor_toolbar.go) and [mode switch](../../../../internal/smsengine/gui/editor/actors.go) | Tiles tab, icon-only history, hover labels and project replacement. Can the artist distinguish current mode from destination? |
| [140](../../../milestones/sprites-control-checklist.md#m140), [144](../../../milestones/sprites-control-checklist.md#m144) | [Four library actions](../../../../internal/smsengine/gui/editor/actorview/ui/library.yaml) in each mode; [list rows and text fields](../../../../internal/smsengine/gui/editor/actors.go) | Entities uses the same library controls. Compare selection, long names and independent copies with Tiles. Check field focus and error recovery in each mode. |
| [141](../../../milestones/sprites-control-checklist.md#m141) | [Pattern grid and readouts](../../../../internal/smsengine/gui/editor/sprites/editor.go), [preview trigger](../../../../internal/smsengine/gui/editor/sprite_palette.go) and [menu rows](../../../../internal/smsengine/gui/editor/maps/palettes.go) | Map dropdown sizing and dismissal; Tiles Sprite colors, transparent ink and preview-only state. |
| [142](../../../milestones/sprites-control-checklist.md#m142) | [Viewport](../../../../internal/smsengine/gui/editor/actor_viewport.go), [pan gestures](../../../../internal/frontend/interaction/canvas.go) and [shared canvas](../../../../internal/frontend/ui/canvas.yaml) | Map pointer zoom and clipped scrollbars. Signed offsets around an origin are specific to actors. |
| [141](../../../milestones/sprites-control-checklist.md#m141), [143](../../../milestones/sprites-control-checklist.md#m143) | [Sprites manifest](../../../../internal/smsengine/gui/editor/sprites/ui/workspace.yaml), [six inspector actions](../../../../internal/smsengine/gui/editor/sprites/ui/inspector.yaml), [Delete](../../../../internal/smsengine/gui/editor/sprites/ui/shortcuts.yaml) and [composition](../../../../internal/smsengine/gui/editor/actorview/state.go) | Tiles and Map selection and drag capture; distinguish slot, part, anchor and view state. |
| [144](../../../milestones/sprites-control-checklist.md#m144), [145](../../../milestones/sprites-control-checklist.md#m145) | [Animations manifest](../../../../internal/smsengine/gui/editor/animations/ui/workspace.yaml), [nine inspector actions](../../../../internal/smsengine/gui/editor/animations/ui/inspector.yaml), [bounds](../../../../internal/smsengine/gui/editor/actorview/layout.go) and [timeline](../../../../internal/smsengine/gui/editor/animations/editor.go) | Sound separates asset, step and transport actions. Distinguish selected frame from playhead and saved Loop from transient Play. |

## Verification

Linux, Go 1.27.4, Xvfb at 1280 × 960, X11 EGL, xdotool input and ImageMagick window captures. The host emitted a DRI3 acceleration warning but rendered both layouts. From the repository root:

```sh
tmp=$(mktemp -d)
cp -R romkit/examples/gopickuproom "$tmp/project"
go build -o "$tmp/smsengine" ./cmd/smsengine
xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run 'Test(Actor|SpritePalette)' -v
go test -count=1 ./internal/romkit/actor
```

The build, four [actor controls tests](../../../../internal/smsengine/gui/editor/actor_controls_test.go), [palette isolation test](../../../../internal/smsengine/gui/editor/palettes_test.go) and actor package tests passed. For the desktop runs, start the following inside the isolated display and use the steps above:

```sh
env EGL_PLATFORM=x11 "$tmp/smsengine" project open --library-dir "$tmp/library" "$tmp/project"
```

Follow the [host-specific launch guidance](../../../../.agents/skills/verify-frontend/SKILL.md#desktop) elsewhere. The [Sprites tab review](../139-sprites-tab/review.md) follows the selected pose and frame across workspaces. See the [state-by-state retest](#redesigned-workspace-inventory) before using these baseline results.
