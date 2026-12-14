# Build the green-screen Go ROM

1. Copy the [green-screen project](../../romkit/examples/gofill/) to a writable directory and open it with `smsengine project open <folder>`. [Copy and open an example](smsengine-workspace.md#open-a-working-copy-of-an-example)
2. Open **Emulator** and choose **Build & Play**. Check the status bar for the build result or open **Log** for its details.
3. Look for a solid green screen. The [Go program](../../romkit/examples/gofill/cmd/main.go) calls `sms.FillScreen(0x0c)`.

   ![Emulator frame filled with solid green](../images/first-go-rom.png)

Verify the image headlessly with `go test -count=1 ./internal/romkit/rombuild -run '^TestGoFillROM$'`.
