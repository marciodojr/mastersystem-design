---
name: verify-frontend
description: Verify Master System desktop frontend behavior when a check opens an Ebitengine window, including workspace, editor, and playback interaction checks.
---

# Verify the desktop frontend

Use the repository's [desktop build wrapper](../../../CONTRIBUTING.md#build-and-test-shared-playback) for the executable or test. Exercise the normal entry point and check the specific behavior affected by the change.

Apply the host workaround when `git config --local --get smsengine.eglX11Host` matches the current `hostname`. For any check that opens a window on that host, start with a command-scoped override:

```sh
env EGL_PLATFORM=x11 ./scripts/go-desktop run ./cmd/smsengine workspace /path/to/project
```

If window startup or rendering fails, retry the same command once with the variable unset:

```sh
env -u EGL_PLATFORM ./scripts/go-desktop run ./cmd/smsengine workspace /path/to/project
```

On other hosts, use the normal launch environment. Keep the override scoped to window-opening commands. Run headless checks using the usual headless setup.

Record the host, launch variant, behavior checked, and any limits. When both launches fail, record both outcomes and retain the desktop check as unverified. [Platform records](../../../docs/platform-decisions/README.md)
