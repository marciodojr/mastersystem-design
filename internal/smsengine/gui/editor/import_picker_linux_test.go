package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestImportDesktopChooser(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	bin := t.TempDir()
	args := filepath.Join(bin, "args")
	path := filepath.Join(bin, "Image study.png")
	if err := os.Rename(importFixture(t, w), path); err != nil {
		t.Fatal(err)
	}
	const script = `#!/bin/sh
printf '%s\n' "$@" > "$PICKER_ARGS"
printf '%s\n' "$PICKER_PATH"
exit "$PICKER_STATUS"
`
	if err := os.WriteFile(filepath.Join(bin, "zenity"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("PICKER_ARGS", args)
	t.Setenv("PICKER_PATH", path)
	defer w.closeImport()
	choose := func(status string) {
		t.Helper()
		t.Setenv("PICKER_STATUS", status)
		w.startImport()
		deadline := time.Now().Add(3 * time.Second)
		for w.importer != nil && w.importer.picker != nil {
			if time.Now().After(deadline) {
				t.Fatal("chooser timed out")
			}
			time.Sleep(time.Millisecond)
			w.pollArtworkPicker()
		}
		got, err := os.ReadFile(args)
		if err != nil || !strings.Contains(string(got), "--filename="+w.project.Root+"/\n") || !strings.Contains(string(got), "*.png") || !strings.Contains(string(got), "*.webp") {
			t.Fatalf("chooser arguments %q, error %v", got, err)
		}
	}
	choose("1")
	if w.importer != nil || w.hasUnsavedChanges() {
		t.Fatal("cancel left importer open or edited project")
	}
	choose("0")
	a := w.importer
	if a.path != path || a.review == nil || a.fields["name"].value != "Image study" {
		t.Fatal("selection", a.path, a.message)
	}
	importClick(t, w, w.importer.layout(w.Size).controls["cancel"].Min)
	choose("2")
	if w.importer.folder != w.project.Root || w.importer.review != nil {
		t.Fatal("expected fallback in project folder")
	}
}
