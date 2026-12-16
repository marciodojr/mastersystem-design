# 114. Tiles review record

[Roadmap and exit criteria](../roadmaps/v1.19.0.md#114-control-lifecycle-floating-labels-and-backdrop) · [Review steps](../roadmaps/v1.19.0.md#how-to-review-each-control) · [Frontend guide](../frontend-guide.md)

**Complete.** All 15 [M114 controls](tiles-control-checklist.md#m114) passed the seven checks. The [inventory and two recorded walkthroughs](../reviews/tiles/114-inventory/inventory.md) cover the candidate based on `46dff0b` with local changes. Earlier recordings retain their original revision and findings.

## Control record

The [Tiles control review skill](../../.agents/skills/validate-tiles-control/SKILL.md) creates a review file and checks its scenario recordings. Keep reviewer comments and their resolution in the file alongside the evidence.

Use one record for each [checklist row](tiles-control-checklist.md). Expand repeated options and alternate entry points into individually identified cases. Link common captures or graphs by revision and name the specific path used. Record **Pass**, **Fail**, **Partial** or **Unreviewed** for each line. A blank or partial result keeps the row open.

| Check | Expected and observed result, evidence link, finding |
|---|---|
| Interaction | Apply the [interaction standard](../frontend-guide.md#interaction-standard). Record immediate feedback, repeated work, undo unit, duplicate activation and cancellation or focus loss. Link evidence or explain why a check does not apply. Carry gaps into the relevant lifecycle result. |
| Identity | Milestone, control ID, visible label, mode, variant, entry point, starting fixture and revision |
| Use | User goal, exact steps, visible feedback, state before and after, commit boundary and unaffected data |
| Usability | At both sizes, first action, hint, focus, wrong turns, recovery and the user's explanation of what will be saved |
| Undo | Exact data restored, active editor, dirty indicator, history position and disk state |
| Redo | Exact data reapplied, restored references and behavior after branching |
| Save | Saved data, reopen comparison, saved position and failed-save recovery |
| Discard changes | Unsaved delta, prompt cancellation, confirmed discard and reopen comparison |
| Cancel or reject | Draft or gesture rollback, invalid input, unavailable commands and preservation of earlier work |
| Runtime diagram | Entry point, handlers, state owners, success and rejection branches, tests that exercised them |
| Package diagram | Direct imports, interfaces and callbacks, display-free boundary checks and discrepancies |
| Decision | Keep, fix or defer, impact, owner, follow-up, rerun evidence and reviewer |

## Lifecycle procedure

Use disposable project A, a separate project B and a private library. Keep a copy of A's saved manifest and relevant files. Compare the decoded project as well as the screen. Record the selected tile ID, slot, pixels, palette, sheet links, room cells, dirty indicator and undo/redo availability where relevant.

| Control type | How to create a meaningful edit |
|---|---|
| Direct edit | Use the button or gesture on asymmetric artwork. Identify the actual commit, such as releasing a Pencil stroke. |
| View, navigation or selection | Make a known edit, use the control and verify it adds no project history or disk write. Use the resulting view or selection to make a second identifiable edit. Undo must target that edit. |
| Draft or multi-step action | Use the control, cancel once, then repeat and commit through Apply or the relevant confirmation. Verify draft-local behavior separately. Run project history after returning to the editor that owns the edit. |
| History, file or dialog control | Use an existing edit as the subject. Exercise the control at its natural step below. Verify unavailable states with no history or no changes. |
| External library operation | Check the isolated library independently. Test cancellation before publication. Import a copy and edit it to exercise project history, Save and Discard. Verify whether the external copy survives each step. |

1. **Establish S0.** Open saved project A. Make an identifiable change using the control, completing the surrounding task if needed. Call the committed result **S1**. Confirm unsaved feedback and that the saved project remains S0. For view controls, preserve the earlier edit as the pre-commit comparison point.
2. **Undo and Redo.** One Undo restores the state immediately before the commit, including dependent assets and allocations. One Redo restores S1. Check dirty status relative to the saved position. Repeat with available keyboard bindings. In a separate run, undo and make a different edit. The old Redo must be unavailable.
3. **Save.** Save S1. Check the dirty flag clears. Before reopening, undo past the save point and redo back to it. Verify dirty then clean and no disk change. Reopen A and compare to S1 without assuming history survived reopening. Exercise a failed save in a disposable fixture and confirm edits stay recoverable. Retry successfully.
4. **Discard changes.** Starting from saved S1, use the control again to create a distinct unsaved S2. Choose Open folder and select B. Cancel the discard prompt, return from the folder dialog and verify S2 and its history remain. Repeat, confirm Discard changes, then reopen A. Expect S1, with no S2 data. Repeat the unsaved branch via window close, first cancelling and then confirming discard. Verify B was not modified.
5. **Cancel or reject before commit.** Repeat with an earlier unrelated unsaved edit. Cancel the gesture, picker, preview or confirmation, or supply invalid input. Verify the earlier edit survives, no partial new edit is saved and the next Undo still targets the earlier edit. If the control has no cancellation state, exercise the surrounding task's cancellation point.

**Draft protection**. [Window close](../reviews/tiles/114-window-close/review.md) checks artwork and project edits separately. Verify cancellation retains the draft and that Import discard keeps the project edits. Untouched previews should close silently.

## Validate the diagrams

These are starting diagrams for Set backdrop. Reuse a diagram only if the control follows the same path. Otherwise add a small annotated diagram for the differing path. A view-only control should show where its own path ends and where the next project edit begins.

### Direct package dependencies

Arrows mean direct Go imports. Names below are relative to `internal`. The editor subpackages are under `smsengine/gui/editor`. This is a selected graph, not a complete dependency listing.

```mermaid
flowchart LR
  W["smsengine/gui/editor"] --> T["editor/tiles"]
  W --> S["editor/shell"]
  W --> P["editor/project"]
  W --> H["smsengine/history"]
  W --> M["editor/maps"]
  W --> U["frontend/ui"]
  T --> U
  S --> U
  U --> I["frontend/interaction"]
  T --> C["command"]
  T --> E["edit"]
  T --> H
  T --> D["romkit/tile"]
  P --> A["romkit/artwork"]
  P --> L["romkit/tileset"]
  H --> D
```

### Runtime sequence for Set backdrop

Arrows here mean calls or events. In particular the history session invokes the workspace through its source interface. Check the direction separately from the Go imports.

```mermaid
sequenceDiagram
  actor User
  participant W as editor workspace
  participant T as tiles view
  participant P as project
  participant H as history session
  participant S as shell dialog
  User->>W: Select ink 04 and click Set backdrop
  W->>W: updateImport sets background and refreshes preview
  W->>T: Snapshot current graphics
  W->>P: ReviewArtwork with recipe and live inputs
  P-->>W: Conversion and placement plan
  alt Cancel or close with a changed draft
    W->>S: Ask before discarding affected changes
    alt Cancel warning
      S-->>W: Keep draft and project history
    else Confirm import discard
      S-->>W: closeImport without a project edit
    else Confirm window close
      S-->>W: Exit without saving
    end
  else Apply
    W->>P: Recompute and compare review
    alt Invalid or stale plan
      W-->>User: Reject before commit
    else Valid plan
      W->>T: PrepareRestore
      W->>H: Checkpoint Tiles
      W->>W: Update affected room and commit prepared tiles
      W->>H: RecordImport with the set ID
      User->>W: Undo then Redo
      W->>H: Restore in each direction
      H->>W: PrepareRestore through projectState
      W->>T: Restore the target tile state
      opt Redo of an import
        W->>T: RevealImportedSet
      end
      User->>W: Save
      W->>P: SaveConfig
      P-->>W: Success or error
      W->>H: MarkSaved only on success
      User->>W: Make a second edit and open another folder
      W->>S: Show replacement confirmation
      alt Cancel
        S-->>User: Return to folder dialog with edits intact
      else Discard changes
        S->>W: Open requested project through callback
      end
    end
  end
```

For every control, record the following checks with file and symbol links.

- Compare each package arrow to `go list` output. Record extra dependencies on the reviewed path. Verify reusable rules and storage do not depend on the frontend. Check callbacks separately so a reverse runtime call is never mistaken for a reverse import.
- Trace pointer and keyboard routing in [dispatch](../../internal/smsengine/gui/editor/workspace.go), [import input](../../internal/smsengine/gui/editor/import_input.go) or [Tiles commands](../../internal/smsengine/gui/editor/tiles/commands.go). Identify the actual commit boundary in [Apply](../../internal/smsengine/gui/editor/import.go) or the relevant editor. Check [ReviewArtwork](../../internal/smsengine/gui/editor/project/import.go) and its display-free callees where applicable.
- Compare the success and failure paths with [history restore](../../internal/smsengine/history/history.go), [workspace checkpoints](../../internal/smsengine/gui/editor/history.go), [save](../../internal/smsengine/gui/editor/assets.go), [SaveConfig](../../internal/smsengine/gui/editor/project/project.go) and [dialog routing](../../internal/smsengine/gui/editor/shell/dialog.go). Cite the test or observed trace for each branch. Static inspection alone does not prove the sequence ran.
- Record expected versus actual ownership. Correct stale diagrams and add regression coverage for incorrect behavior before marking the row complete.

```sh
go list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/smsengine/gui/editor/... ./internal/smsengine/history ./internal/frontend/ui
go list -deps ./internal/smsengine/gui/editor/project ./internal/romkit/artwork ./internal/romkit/tileset
```

## Initial evidence

A source check against the local candidate confirmed all 16 pictured direct imports using `go list`. The dependency closures of the project, artwork and tileset packages contained neither the frontend nor Ebitengine. The [pilot](../reviews/tiles/114-set-backdrop/review.md#code-and-packages) compares the trace with observed results.

Eight focused workspace tests passed under Linux Xvfb. The [history tests](../../internal/smsengine/gui/editor/project_history_test.go) cover save points, restoration of references, invalid history targets, reopening, and text focus. The [import tests](../../internal/smsengine/gui/editor/import_test.go) cover replacement and backdrop assignment. The [folder confirmation test](../../internal/smsengine/gui/editor/editor_toolbar_test.go) exercises a dirty Map. The [replacement](../reviews/tiles/114-replacement-discard-changes/review.md) and [close](../reviews/tiles/114-close-discard-changes/review.md) reviews cover Tiles edits and reopening.

Use the [control checklist](tiles-control-checklist.md) as the run progresses. Expand it from [modes](../../internal/smsengine/gui/editor/tiles/ui/modes.yaml), [toolbar](../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml), [controls](../../internal/smsengine/gui/editor/tiles/ui/controls.yaml), [browser](../../internal/smsengine/gui/editor/tiles/ui/browser.yaml), [shortcuts](../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) and a walkthrough of each mode. Include actions that appear only after a selection, at compact widths or in a dialog.

| Feature | Behavior | Usability | Code organization | Evidence |
|---|---|---|---|---|
| [Floating labels](#floating-labels) | Pass | Pass | Pass | [Approved review](../reviews/tiles/114-floating-labels/review.md#file-review) and [caption samples](../reviews/tiles/114-floating-labels/inventory.md) |
| [Set backdrop](#set-backdrop) | Pass | Pass | Pass | [S21–S23 and F10](../reviews/tiles/114-set-backdrop/review.md#file-review) and [draft close](../reviews/tiles/114-window-close/review.md#scenarios) |

## Floating labels

[Desktop review](../reviews/tiles/114-floating-labels/review.md) and [caption inventory](../reviews/tiles/114-floating-labels/inventory.md) show the restored Import shortcut hints and clarified discard prompts. Test alternate states in the individual M115–M123 reviews.

**Goal for the reviewer** — Find what a tool does and whether it is available without activating it. Explain what a labeled control will change.

**Expected** — An icon reveals its action. A labeled control adds useful context. Available shortcut information is retained. Only the visible target owns the label. Hover leaves selection, project data and history unchanged.

**Initial evidence** — The Linux Xvfb run sampled navigation across all eight tabs, Tiles controls, Import fields, disabled Uncrop, the bottom edge and the folder dialog. The compact and standard workspace comparisons passed. Emulator hover and click checks passed at both sizes. These samples do not cover every control.

**Trace** — [Cursor tracking](../../internal/frontend/ui/cursor.go) handles clipping, surface coordinates, capture and modal reset. [Shared hints](../../internal/frontend/ui/hint.go) place the final label in window coordinates. [Workspace drawing](../../internal/smsengine/gui/editor/draw.go) renders it after the editor. [Cursor tests](../../internal/frontend/ui/cursor_test.go) cover placement, paint order and scaled targets. No asset command is expected.

**Shared results and remaining per-control checks**

- [ ] Check each inventoried control at both sizes, including keyboard equivalents, custom swatches, dropdown rows, overflow, clipped panels, disabled states and resize grips.
- [x] Verify that drag capture suppresses hints, opening a modal removes background hints and leaving a control clears its label.
- [ ] Record captions that only repeat the visible text or fail to explain the action. Check whether a tooltip obscures the value needed to make the decision.
- [x] Confirm the shared renderer contains no project rules and that editor-specific descriptions stay with the owning UI. Recheck other tabs when changing shared behavior.

## Set backdrop

**Goal for the reviewer** — Make transparent pixels and incomplete tile edges use color 04. Continue painting with color 11. Identify the current backdrop and predict what the button will do next.

**Fixture** — Use a disposable project with distinguishable palette colors at indices 00, 04 and 11. Import a 9 × 9 image with a fully transparent top-left corner and two distinct opaque markers. Choose Original size. Expect a 16 × 16 indexed result. Inspect transparent source pixel (0, 0), padded pixel (15, 15) and the untouched opaque marker separately.

| Action | Selected ink | Assigned backdrop | Expected result |
|---|---|---|---|
| Pick 04 | 04 | 00 | Outline moves. Backdrop swatch and converted background stay at 00. |
| Click Set backdrop | 04 | 04 | Button index and swatch change. Transparent and padded pixels use 04. |
| Pick 11 | 11 | 04 | Button stays at 04. Hover describes assigning 11. |
| Paint one opaque marker | 11 | 04 | Only the intended pixel changes to 11. |
| Apply Set only, save and reopen | Session dependent | Check stored pixels | Both background samples remain 04 and the painted sample remains 11. |

**Initial evidence** — A desktop walkthrough observed the button still showing 04 after selecting 11. [TestImportBackdropIndependentOfInk](../../internal/smsengine/gui/editor/import_test.go) checked the ink, backdrop and conversion recipe. The [standard Import reference](../images/frontend/import-1160.png) shows the initial assigned color separately from the outlined ink.

**Pilot walkthrough** — [Recorded scenarios](../reviews/tiles/114-set-backdrop/review.md#scenarios) cover the 9 × 9 fixture, keyboard assignment at compact width, history, save failure and retry, and both discard routes after Apply. All 256 saved indices matched on each of two sheets. S19 and S20 verify that import Redo now returns to Sheet and pattern edits retain Patterns. The maintainer accepted the revised Fill and Erase selection behavior in [F10](../reviews/tiles/114-set-backdrop/review.md#file-review).

**Trace** — [Import drawing](../../internal/smsengine/gui/editor/import_draw.go) reads the assigned index for the swatch and the selected ink for the hint. [Input handling](../../internal/smsengine/gui/editor/import_input.go) assigns the backdrop. [Preview construction](../../internal/smsengine/gui/editor/import.go) passes it to [artwork conversion](../../internal/romkit/artwork/convert.go). The [runtime sequence](../reviews/tiles/114-set-backdrop/review.md#code-and-packages) covers Apply, history and draft cancellation.

- [x] Run the table at both sizes. See [S21 with Palette 1](../reviews/tiles/114-set-backdrop/S21.gif). Reach the palette by scrolling at compact width. Compare pointer activation with Tab and Space.
- [x] Verify transparent, padded, corrected and opaque pixels for both palette slots after saving and reopening in [TestBackdropSheetRoundTrip](../../internal/smsengine/gui/editor/project/import_test.go).
- [x] Cancel a separate draft and check the original project and history. Apply another, undo, redo, save and reopen. Make a second backdrop change and exercise both discard routes. Compare the restored pixels with the saved samples.
- [x] Record how the maintainer distinguishes ink and backdrop. [F09 and F10](../reviews/tiles/114-set-backdrop/review.md#file-review) document the initial confusion and confirmation after the tools changed. This was a guided file review.

## Repeating the checks

Use the [desktop setup](../../.agents/skills/verify-frontend/SKILL.md) and [toolbar probe](../../.agents/skills/verify-toolbar-visual/SKILL.md). From the repository root on Linux with Xvfb available, run the relevant checks for the feature.

```sh
go run ./internal/uigen -all -check
python3 .agents/skills/verify-frontend/scripts/deps.py
go test ./internal/romkit/artwork ./internal/romkit/tile ./internal/romkit/tileset
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/uigen ./internal/frontend/... ./internal/smsengine/...
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' python3 .agents/skills/verify-frontend/scripts/workspace.py --out "$(mktemp -d)"
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' python3 .agents/skills/verify-toolbar-visual/scripts/check.py --hover-only
go vet ./...
```

Attach the command results and relevant captures to the control record. [Review differences](112-frontend-checks.md#review-a-difference) before changing a reference. Preserve failing examples until the fix has been checked.
