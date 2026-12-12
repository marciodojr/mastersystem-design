---
name: verify-toolbar-visual
description: Run automated SMS Engine Emulator toolbar visual checks for YAML changes and hover feedback. Compare rendered toolbar crops at default and minimum desktop sizes and check that a moved Play button receives input.
---

Run from the repository root on Linux with Go and the frontend build dependencies. Check the visual tools before launching the probe.

```sh
command -v go python3 Xvfb xvfb-run xauth xdotool magick
EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' \
  python3 .agents/skills/verify-toolbar-visual/scripts/check.py --hover-only
```

Omit `--hover-only` to also check YAML changes to button order, label, icon, variant, spacing and orientation. The script prints one result per case and window size. Use the printed artifact path to inspect saved PNG crops and logs when a check fails. Pass `--artifacts` with a new directory to choose where they go.

## How the probe works

- `xvfb-run -a` gives each run an isolated X11 display. The screen is larger than both tested window sizes. `EGL_PLATFORM=x11` selects the matching graphics backend.
- The probe launches a temporary workspace at 1160×820 and 848×620. It finds the window by PID with `xdotool search`, focuses it, and waits for the requested geometry. It uses window-relative pointer coordinates for hover and click.
- ImageMagick 7 (`magick`) captures the toolbar crop before and after hover. The probe samples a solid Play button pixel away from its centered icon and checks it against the theme's default and hover colors. It then clicks Play and checks for the missing ROM diagnostic.
- The full run changes one property at a time in the reusable `core_actions` group, builds with generated Go overlays, and compares the affected crop against the baseline. The label case compares the tooltip below the icon on hover. The baseline and vertical cases check the Undo and Redo tooltips in the first two slots of the centered six-button group. The order case clicks Play in its new position. The vertical variant checks its color, hint beside the rail and click target. The minimum size is set at startup to avoid resizing artifacts under Xvfb.

For another control, use the same sequence in a temporary workspace. Keep the target window and crop fixed, move the pointer from a neutral spot to the control, and compare a solid pixel with its expected color. Use the action's observable result to confirm click routing.

A visual pass shows that the changed property affected its expected region. Inspect the relevant crops when exact appearance matters. Report isolated X11 results as such. Use [verify-frontend](../verify-frontend/SKILL.md) for physical desktop, playback, build success and recovery, and other checks outside this probe.
