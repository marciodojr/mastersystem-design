# M33 implementation plan

[Milestone](../milestones/33-consolidate-authoring-tools.md) · [Migration matrix](31-smsengine-artifact-plan.md#command-migration)

Move option parsing into `cmd/smsengine` with separate flag sets for each command. Reuse the current compiler and catalog installer. Move batch output into `assetgen` and call the editor runners through the new dispatcher. Keep machine timing, ROM formats, asset layouts, and public Go ROM operations unchanged.

Preserve default paths and option names where the operation retains them. Usage errors exit 2, operational errors exit 1, and help exits 0. Keep declaration stdout free of diagnostics. Build output remains atomic and errors leave existing ROMs in place. Keep the editor Run wrappers as direct entry points to the reusable views until M34 supplies the workspace.

Verify command success, malformed arguments, errors, and nondestructive failures. Compare each maintained ROM against the M32 build, regenerate declaration companions, and compare seeded batches and catalog integrity. Use the checkout build script for an isolated two-binary install. Test scripted operations without desktop services and open the existing project files in each editor under X11. Run the full test suite and vet through the patched startup path.
