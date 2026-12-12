package smsengine

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (w *workspace) loadVisibilityPreference() {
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
	for _, section := range generatedMapInspector.Sections {
		if section.ID == "visibility" && expanded != w.room.sectionOpen(section) {
			w.room.toggleSection(section.ID)
			return
		}
	}
}

func (w *workspace) saveVisibilityPreference() {
	path := w.visibilityPreferencePath
	if path == "" {
		return
	}
	for _, section := range generatedMapInspector.Sections {
		if section.ID == "visibility" {
			if os.MkdirAll(filepath.Dir(path), 0700) == nil {
				_ = os.WriteFile(path, []byte(strconv.FormatBool(w.room.sectionOpen(section))+"\n"), 0600)
			}
			return
		}
	}
}
