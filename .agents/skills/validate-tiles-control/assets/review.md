# {{milestone}} · {{control}}

[Checklist]({{checklist}}) · [Lifecycle]({{lifecycle}})

**Review status** Draft

## Process

{{Explain the user's task, why this control matters and where the workflow ends.}}

## Starting point

- Revision `{{revision}}` · {{working-tree differences, platform, display, fixture and isolation}}
- {{How to reproduce the initial screen, selected data, dirty state, history and disk baseline}}

## Control

{{Mode, location, caption, stable action ID, input routes and enablement conditions}}

## Expected behavior

{{task}}

{{Specify visible feedback, mutation boundary, undo unit, saved data, rejection and what must stay unchanged.}}

## Validation method

{{Describe the sequence, checks against screen and disk, sizes, inputs and repeatable commands. Identify test doubles and recording format.}}

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Unreviewed | {{Include each size and unprompted user observations separately}} |
| Undo | Unreviewed | {{Pre-commit state and dirty indicator}} |
| Redo | Unreviewed | {{Reapplication and branching}} |
| Save | Unreviewed | {{Save point, failure, retry and reopened data}} |
| Discard changes | Unreviewed | {{Cancel, replace, close and reopen}} |
| Runtime calls | Unreviewed | {{Trace and supporting checks}} |
| Package imports | Unreviewed | {{Edges checked and boundary results}} |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | {{First visible response at both sizes}} |
| Repeated work | {{Burst, pause, work count where relevant and final value}} |
| Undo unit | {{Logical change, grouping boundary and history owner}} |
| Repeated activation | {{Rapid clicks and shortcuts, overlap and retry}} |
| Cancellation and focus | {{Rollback, pending work and shortcut ownership}} |

## Scenarios

### S01 — {{Goal and window size}}

**Steps** {{Starting state, action and expected result}}

![{{Describe the visible change}}](S01.gif)

**Result** {{Pass, Fail or Partial followed by the observed result and data checks}}

## Code and packages

{{Link the actual handlers, state owners, tests and save or cancellation paths. Identify static traces and runtime observations.}}

```mermaid
sequenceDiagram
    {{Trace this control from input to feedback, commit, history, save and discard as applicable}}
```

```mermaid
flowchart LR
    {{Show the direct package imports verified for this control}}
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | {{Finding and proposed action}} | {{Owning package}} | Open | {{Scenario or trace and verification plan}} |
| R02 | Workflow | {{Finding and proposed action}} | {{Owning editor}} | Open | {{Scenario or trace and verification plan}} |

## File review

Comment on a scenario, diagram or suggestion in file review, or add your notes below. What did you expect to happen? What was unclear? Which changes should we make?

**Reviewer notes**

**Feedback log**

Pending reviewer input.
