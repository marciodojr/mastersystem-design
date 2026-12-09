# M32 implementation plan — Desktop startup

The [M31 startup decision](../frontend-decisions/31-smsengine-startup.md) verified that Ebitengine v2.9.8 can defer Linux desktop initialization until a desktop command enters its main loop. Both commands need the existing Ebitengine host loop and the [machine architecture](../architecture.md) keeps video, input, and audio hardware independent of that loop. This plan covers dependency startup and the checkout build path.

## Implementation

1. Add a small versioned patch for Ebitengine v2.9.8. Keep the main-thread lock and in-memory defaults on Linux. Defer native platform setup, GLFW initialization, and monitor registration until desktop entry, before window centering or sizing queries. Preserve upstream initialization on other platforms. Apply the patch only to an isolated copy of the downloaded module.
2. Add a POSIX checkout wrapper for Go build, test, vet, run, list, and install commands. Use a temporary module file and Ebitengine copy. Verify the requested pin and downloaded dependency, apply the patch without fuzzy matching, and clean up after the command. Disable ambient Go workspace overrides for this checkout path.
3. Forward build and installation commands to the orchestrator for contributor and user instruction updates. External projects use the installed tools. Remote versioned `go install` does not apply the checkout overlay.

## Verification

- Build the standalone command with the wrapper. With display variables absent, verify help succeeds and a desktop launch with an original sample reports a graphics startup error.
- Launch that same executable with the original green-screen sample on the documented desktop. Verify desktop startup and clean exit. Run shared playback and engine command tests through the wrapper as those entry points land.
- Verify the wrapper leaves the repository module files and Go module cache unmodified, produces only the requested binaries, and fails when the checked-in dependency version diverges from the patch.

The prototype and production smoke checks establish Linux behavior on the current host. Native prerequisites and broader host support remain governed by the platform record. Updating Ebitengine requires reviewing and revalidating the patch against the new pin.
