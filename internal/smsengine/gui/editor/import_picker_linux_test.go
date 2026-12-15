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
	w.startImport()
	defer w.closeImport()
	a := w.importer
	l := importLayoutFor(w.Size)
	browse := func(status, folder string) {
		t.Helper()
		t.Setenv("PICKER_STATUS", status)
		importClick(t, w, l.controls["browse"].Min)
		deadline := time.Now().Add(3 * time.Second)
		for a.picker != nil {
			if time.Now().After(deadline) {
				t.Fatal("chooser timed out")
			}
			time.Sleep(time.Millisecond)
			w.pollArtworkPicker(false)
		}
		got, err := os.ReadFile(args)
		if err != nil || !strings.Contains(string(got), "--filename="+folder+"/\n") || !strings.Contains(string(got), "*.png") || !strings.Contains(string(got), "*.webp") {
			t.Fatalf("chooser arguments %q, error %v", got, err)
		}
	}
	browse("0", w.project.Root)
	if w.importPath() != path || a.review == nil {
		t.Fatal("selection", w.importPath(), a.message)
	}
	grid, _ := a.gridBounds(l.grid)
	importClick(t, w, l.swatches[2].Min)
	importClick(t, w, grid.Min)
	review := a.review
	t.Setenv("PICKER_PATH", "ignored.png")
	browse("1", bin)
	if a.folder != "" || w.importPath() != path || review == nil || a.review != review || len(a.edits) != 1 {
		t.Fatal("cancel changed the review", a.message)
	}
	browse("2", bin)
	if a.folder != bin || a.review != review {
		t.Fatal("expected fallback in selected image directory")
	}
}
