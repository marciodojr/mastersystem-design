# Milestone 12: User Manual Screenshots Process Record

**Date:** 2026-12-07
**Scope:** Two authorized homebrew gameplay frames for the user manual. No ROM binaries are included in the repository.

## Selection and Rights

The user chose homebrew alternatives after the initially requested titles lacked recorded permission evidence. The [candidate decision](../../rom-decisions/2026-12-07-m12-homebrew-screenshots.md) records the author-published revisions, applicable visual-asset permissions, and third-party limitations. The [ROM ledger](../../../testdata/roms/README.md) records the ignored local files and SHA-256 values. Zig Saber's hash matched its publisher's manifest; Scorched SMS's hash was computed locally. Both paths were confirmed Git-ignored before and after acquisition.

The [image attribution and license notices](../../images/README.md) preserve the applicable MIT copyright and permission notices and link the original projects and Zig Saber's third-party notices. Screenshots were inspected for private information and contain only native emulated frame pixels, not desktop or window content.

## Capture Procedure and Observations

A temporary Go test constructed each real ROM-backed machine, advanced it by whole CPU steps, read completed VDP RGB24 frames, and encoded 256x192 PNGs in a private temporary directory. It submitted logical controller states directly; it did not send physical keyboard events or capture the Ebitengine window. The probe was removed after capture. The selected PNGs were visually inspected before copying into `docs/images`.

- **Zig Saber SMS 1.0:** after 120 frames, the image showed the title. Logical Port 1 Button 1, mapped to Z by the frontend, was held for five frames and released; the selected canyon gameplay image is frame 300. Image: [zig-saber-gameplay.png](../../images/zig-saber-gameplay.png), SHA-256 `08d4a811c949ed032af607b878f05d0edeb9b12a115975228f762488f05961e9`.
- **Scorched SMS v1.1.0:** after 120 frames, Button 1 was held for five frames and released, opening setup. At frame 300, ten Down presses of five frames each, separated by five released frames each, selected `START GAME`. Button 1 opened the equipment screen; after waiting to frame 580, Button 2, mapped to X, was held for five frames and released. The selected terrain-and-tanks image is frame 760. Image: [scorched-sms-gameplay.png](../../images/scorched-sms-gameplay.png), SHA-256 `246a05d66a3b3d46fa7f1f6deeeb2995b85c0f3370ca065a6d4a64507b2306f3`.

The capture test ran as `go test -count=1 -timeout=90s ./internal/emulator -run '^TestM12ScreenshotProbe$' -v`; its Scorched-only follow-up used `-run '^TestM12ScreenshotProbe/scorched$'`. Both passed while the temporary probe existed. After removal, `go test -count=1 ./internal/emulator -run '^TestMachineFrameNumberTracksVDPAndReset$'` passed. These checks and screenshots establish only the observed scenes and logical-input sequence, not physical keyboard delivery, audible output, full gameplay, or broad compatibility.

## Documentation and Verification

The [user manual](../../user-manual.md#example-gameplay) embeds both images with descriptive alt text and captions. The text identifies them as native frames, explains the input sequences, and does not imply the ROMs are bundled or fully supported. The screenshots have no desktop or user data; each is 256x192 and was visually reviewed. Markdown diagnostics, local links, image presence, and whitespace are checked as part of M12 completion.