---
name: verify-toolbar-visual
description: Probe the SMS Engine Emulator toolbar’s YAML variants, rendering, tooltips and click targets under Linux Xvfb.
---

From the repository root with the frontend build dependencies installed, run the smallest relevant probe.

```sh
command -v go python3 Xvfb xvfb-run xauth xdotool magick
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' \
  python3 .agents/skills/verify-toolbar-visual/scripts/check.py --case order
```

- `--hover-only` checks the baseline at 1160×820 and 848×620, including Play colors, click routing and history hints.
- Repeat `--case` for `label`, `icon`, `variant`, `order`, `spacing` or `vertical`. Each run includes the baseline. Omit both flags for all 14 checks.

The probe checks generation, then overlays temporary variants of the default toolbar. If the fixture changed, inspect its geometry and assumptions before interpreting failures. Use the printed artifact directory for crops and logs. Inspect the crops when exact appearance matters. Use [desktop checks](../verify-frontend/SKILL.md#desktop) for actual playback.
