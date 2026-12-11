// Package smsenginecmd contains command routing shared by the smsengine app.
package smsenginecmd

// IsGUICommand reports whether command starts a windowed smsengine operation.
func IsGUICommand(command string) bool {
	switch command {
	case "workspace", "gallery", "play", "tiles", "sound":
		return true
	default:
		return false
	}
}

// IsCLICommand reports whether command starts a supported command-line operation.
func IsCLICommand(command string) bool {
	switch command {
	case "build", "asset-declarations", "assets":
		return true
	default:
		return false
	}
}
