# Build the Mode 4 starter ROM

1. Copy the [Mode 4 starter project](../../romkit/examples/mode4/) to a writable directory and open it with `smsengine project open <folder>`. Its red and green tile and palette load in the editor. [Copy and open an example](smsengine-workspace.md#open-a-working-copy-of-an-example)
2. Open **Emulator** and choose **Build & Play**.
3. Look for the repeating red and green pattern. Mode 4 repeats the same tile across the name table. [Master System video modes](../concepts/18-master-system-video-modes.md)

   ![Repeating red and green tile pattern in the starter ROM](../images/mode4-starter.png)

Verify the build and all frame pixels headlessly with `go test -count=1 ./internal/romkit/rombuild -run '^TestMode4Starter$'`.
