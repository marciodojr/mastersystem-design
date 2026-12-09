# Build the green-screen Go ROM

1. From the repository root, build the example with Go 1.24 or newer. The `-o` flag sets the output path. The required final argument is the [project manifest](../../romkit/examples/gofill/project.json).

   ```sh
   manifest=romkit/examples/gofill/project.json
   ./scripts/go-desktop run ./cmd/smsengine build -o romkit/build/gofill.sms "$manifest"
   ```

2. Launch the emulator. If it hits the documented Wayland startup crash, uncomment the `export` line and rerun the launch in the same terminal. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

   ```sh
   # export EGL_PLATFORM=x11
   ./scripts/go-desktop run ./cmd/smsengine play romkit/build/gofill.sms
   ```

3. Look for a solid green screen. The [Go program](../../romkit/examples/gofill/main.go) calls `sms.FillScreen(0x0c)`.

   ![Emulator frame filled with solid green](../images/first-go-rom.png)

You can also verify the generated image headlessly with `go test -count=1 ./internal/romkit/rombuild -run '^TestGoFillROM$'`.
