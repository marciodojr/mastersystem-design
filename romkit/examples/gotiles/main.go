//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(Colors)
	// Replacing pattern 0 repeats the first exported tile in every cell.
	sms.UploadTile(0, Patterns, 0)
}
