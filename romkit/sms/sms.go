// Package sms declares hardware operations understood by the SMS ROM compiler.
package sms

// FillScreen initializes the Mode 4 display with a solid six-bit CRAM color.
func FillScreen(color uint8) {
	panic("sms.FillScreen can only run in an SMS ROM built by smsbuild")
}
