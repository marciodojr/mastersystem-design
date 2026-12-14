package maps

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (w *Editor) LoadVisibilityPreference() {
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	w.visibilityPreferencePath = filepath.Join(dir, "smsengine", "map-visibility-expanded")
	data, err := os.ReadFile(w.visibilityPreferencePath)
	if err != nil {
		return
	}
	expanded, err := strconv.ParseBool(strings.TrimSpace(string(data)))
	if err != nil {
		return
	}
	for _, section := range Inspector.Sections {
		if section.ID == "visibility" && expanded != w.Room.sectionOpen(section) {
			w.Room.ToggleSection(section.ID)
			return
		}
	}
}

func (w *Editor) saveVisibilityPreference() {
	path := w.visibilityPreferencePath
	if path == "" {
		return
	}
	for _, section := range Inspector.Sections {
		if section.ID == "visibility" {
			if os.MkdirAll(filepath.Dir(path), 0700) == nil {
				_ = os.WriteFile(path, []byte(strconv.FormatBool(w.Room.sectionOpen(section))+"\n"), 0600)
			}
			return
		}
	}
}
