# Build the Mode 4 starter ROM

1. From the repository root, build the [starter project](../../romkit/examples/mode4/project.json). It includes the tile and palette exports.

   ```sh
   ./scripts/go-desktop run ./cmd/smsengine build -o romkit/build/mode4.sms romkit/examples/mode4/project.json
   ```

2. Run the ROM. If it hits the documented Wayland startup crash, enable the commented setting and rerun the launch. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

   ```sh
   # export EGL_PLATFORM=x11
   ./scripts/go-desktop run ./cmd/smsengine play romkit/build/mode4.sms
   ```

3. Look for the repeating red and green pattern. Mode 4 repeats the same tile across the name table. [Master System video modes](../concepts/18-master-system-video-modes.md)

   ![Repeating red and green tile pattern in the starter ROM](../images/mode4-starter.png)

To verify the build and all frame pixels without opening a window, run `go test -count=1 ./internal/romkit/rombuild -run '^TestMode4Starter$'`.
