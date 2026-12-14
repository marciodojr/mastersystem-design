---
name: verify-frontend
description: Check Ebitengine dependencies, display-free playback and editor input, or verify SMS Engine desktop behavior.
---

Choose by impact from the repository root.

- **Imports** — Run `python3 .agents/skills/verify-frontend/scripts/deps.py` for direct, transitive and test imports. Add `--list` for the inventory. For startup or import changes check [both commands](../../../docs/frontend-decisions/31-smsengine-startup.md#verification).
- **Headless** — Use `CGO_ENABLED=0 go test -count=1` on affected packages like `./internal/frontend/interaction`, `./internal/playback`, `./internal/uigen` or `./internal/smsengine/gui/editor/project`. Check audio concurrency separately with `go test -race ./internal/playback`.
- **Emulator toolbar** — Use the [visual probe](../verify-toolbar-visual/SKILL.md) for layout, hover and clicks.

## Desktop

Use a graphical session for `smsengine` and GUI tests. Build once and reuse a disposable project.

When `git config --local --get smsengine.eglX11Host` matches `hostname`, prefix window launches with `env EGL_PLATFORM=x11` and retry startup or rendering failures once with `env -u EGL_PLATFORM`. Elsewhere launch normally.

```sh
tmp=$(mktemp -d) &&
go build -o "$tmp/smsengine" ./cmd/smsengine &&
"$tmp/smsengine" project open --library-dir "$tmp/library" "$tmp/project"
```

Check affected controls at default and minimum sizes, focus, tab transitions and preview cleanup. For Build & Play, exercise failure with an active ROM and recovery. For shared playback, also run `rom play` with an authorized ROM and check input, focus, audio and shutdown.

Report [host](../../../docs/platform-decisions/README.md), launch variants, observed behavior and gaps. Distinguish Xvfb and audio counters from physical checks.
