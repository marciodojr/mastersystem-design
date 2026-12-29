# 164 · Linux and archive verification

[Roadmap](../roadmaps/v1.26.0.md) · [Identity and release policy](163-desktop-identity.md)

The Linux archive must be verifiable without a Windows account or long-lived signing key. Keep signing credentials out of pull requests. Use Sigstore to bind the final archive to the approved repository, workflow and source commit. Include a machine-readable inventory of executable dependencies.

**Baseline.** The Linux candidate installed the expected library and rebuilt Red Suns under Xvfb. An approved production signing run and independent verification are pending.
