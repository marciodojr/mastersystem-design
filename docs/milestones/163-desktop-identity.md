# 163 · Desktop identity and release policy

[Roadmap](../roadmaps/v1.26.0.md) · [Welcome baseline](162-welcome.md)

The v1.26.0 branch includes the work in [PR 26](https://github.com/marciodojr/mastersystem-design/pull/26). The domain and brand went live before the desktop release. The [code signing policy](../../SECURITY.md) describes which v1.26.0 downloads are signed. See the [published verification record](166-download-verification.md).

- `f40b3b0a` preserves the custom domain. Both HTTP hostnames and the HTTPS www hostname redirect to the HTTPS apex with paths preserved.
- `d7a8eafa` added the application and browser icons, square and landscape cards. Linux window checks, Windows resources and Mac iconset inspection are recorded in PR 26. Native Windows and Mac shell appearance still needs human observation.
- `e24959cf` matched Welcome's colors. The [Pages run](https://github.com/marciodojr/mastersystem-design/actions/runs/52635003581) served all 12 pages, the stylesheet, favicon and sharing assets as built. The tested text pairs had contrast of at least 7.28 to 1. The five v1.25.0 download hashes matched.
- Regenerated the Welcome release preview with `go run ./internal/uigen -all` and checked it with `-all -check`. The Welcome tests passed under Xvfb. The v1.26.0 Linux candidate installed 215 library files and reproduced the expected Red Suns ROM. This check establishes packaging behavior only.

On Linux with Xvfb and EGL X11, the version badge and release preview appeared at 1160 × 820 and 848 × 620. The editor exposed six icon sizes. The early preview carried an unreleased label. The public build shows the release date and the signing status.
