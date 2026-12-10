// Package sms declares hardware operations understood by the SMS ROM compiler.
package sms

// Tiles names an immutable tile export from the project manifest.
type Tiles uint16

// Palette names an immutable background palette export.
type Palette uint16

// Effect names an immutable PSG effect export.
type Effect uint16

// FillScreen initializes Mode 4 with a solid six-bit CRAM color.
func FillScreen(color uint8) { targetOnly() }

// WaitVBlank waits for and acknowledges the next vertical blank.
func WaitVBlank() { targetOnly() }

// UploadTile copies a pattern from tiles into a Mode 4 pattern slot.
func UploadTile(destination uint16, tiles Tiles, index uint16) { targetOnly() }

// UploadPalette copies the 16 background colors into CRAM.
func UploadPalette(palette Palette) { targetOnly() }

// SetBackgroundColor writes a six-bit SMS color to a background palette index (0–15).
func SetBackgroundColor(index, color uint8) { targetOnly() }

// SetBackgroundTile writes the pattern number at a visible tile coordinate.
func SetBackgroundTile(row, column uint8, pattern uint16) { targetOnly() }

// UpPressed reports the current state of Player 1 Up.
func UpPressed() bool { targetOnly(); return false }

// DownPressed reports the current state of Player 1 Down.
func DownPressed() bool { targetOnly(); return false }

// LeftPressed reports the current state of Player 1 Left.
func LeftPressed() bool { targetOnly(); return false }

// RightPressed reports the current state of Player 1 Right.
func RightPressed() bool { targetOnly(); return false }

// Button1Pressed reports the current state of Player 1 Button 1.
func Button1Pressed() bool { targetOnly(); return false }

// Button2Pressed reports the current state of Player 1 Button 2.
func Button2Pressed() bool { targetOnly(); return false }

// Player2Button1Pressed reports the current state of Player 2 Button 1.
func Player2Button1Pressed() bool { targetOnly(); return false }

// Player2Button2Pressed reports the current state of Player 2 Button 2.
func Player2Button2Pressed() bool { targetOnly(); return false }

// StartEffect mutes and initializes PSG playback for the supplied effect.
func StartEffect(effect Effect) { targetOnly() }

// StepEffect advances playback by one video frame. Call it once per VBlank.
func StepEffect() { targetOnly() }

func targetOnly() {
	panic("sms hardware operations can only run in an SMS ROM built by smsengine")
}
