// Command smsengine-gui provides only the GUI workspace, editors, and playback.
package main

import (
	"os"

	"github.com/marciodojr/mastersystem-design/internal/smsenginegui"
)

func main() {
	os.Exit(smsenginegui.Run("smsengine-gui", os.Args[1:], os.Stdout, os.Stderr))
}
