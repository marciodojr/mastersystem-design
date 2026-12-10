package smsengine

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspaceBuildFailureKeepsPlayingROM(t *testing.T) {
	p, err := createProject(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w := &workspace{project: p}
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := w.finish(nil); err != nil {
			t.Error(err)
		}
	})
	first := w.play
	image := bytes.Clone(w.playingROM)
	path := filepath.Join(p.root, "cmd", "main.go")
	if err := os.WriteFile(path, []byte("invalid Go"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := w.build(true); err == nil {
		t.Fatal("invalid source built")
	}
	saved, err := os.ReadFile(p.output)
	if err != nil || !bytes.Equal(saved, image) || w.play != first || !bytes.Equal(w.playingROM, image) {
		t.Fatalf("failed build replaced the last working session or output: %v", err)
	}
	if err := os.WriteFile(path, []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := w.build(false); err != nil {
		t.Fatal(err)
	}
	if w.play != first || !bytes.Equal(w.playingROM, image) {
		t.Fatal("Build interrupted playback")
	}
	if err := w.restart(); err != nil {
		t.Fatal(err)
	}
	if w.play == first || !bytes.Equal(w.playingROM, image) {
		t.Fatal("Restart did not reset the currently playing image")
	}
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(w.playingROM, image) {
		t.Fatal("the repaired ROM did not replace the previous image")
	}
}

func TestProjectCreationPreservesExistingSource(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.go")
	const original = "existing source"
	if err := os.WriteFile(path, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := createProject(dir); err == nil {
		t.Fatal("created a project over existing source")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != original {
		t.Fatalf("existing source changed: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(dir, workspaceManifest)); !os.IsNotExist(err) {
		t.Fatalf("creation left an incomplete manifest: %v", err)
	}
}

func TestOpenWorkspaceCreatesAndReopensInCurrentDirectory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	first, err := openWorkspace(".")
	if err != nil {
		t.Fatal(err)
	}
	second, err := openWorkspace(dir)
	if err != nil {
		t.Fatal(err)
	}
	if first != second || filepath.Base(first.manifest) != workspaceManifest {
		t.Fatalf("created workspace %v, reopened %v", first, second)
	}
}

func TestOpenWorkspaceCreatesInNamedFolder(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	const folder = "named folder"
	if _, err := openWorkspace(folder); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, folder, workspaceManifest)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, workspaceManifest)); !os.IsNotExist(err) {
		t.Fatalf("unexpected manifest in caller's directory: %v", err)
	}
}

func TestWorkspaceBuildUsesSavedEmbeddedAssets(t *testing.T) {
	dir := t.TempDir()
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(dir); err != nil {
		t.Fatal(err)
	}
	if w.tiles == nil || w.sound == nil {
		t.Fatal("workspace did not load both editors")
	}
	cfg, err := w.project.readConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Tiles.Palette[1] = 0x3f
	if err := w.project.saveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err := w.build(false); err != nil {
		t.Fatal(err)
	}
	palette, err := os.ReadFile(filepath.Join(dir, "build", "assets", "palette.bin"))
	if err != nil || len(palette) != 16 || palette[1] != 0x3f {
		t.Fatalf("generated palette = %v: %v", palette, err)
	}
	names, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 3 || names[0].Name() != "build" || names[1].Name() != "cmd" || names[2].Name() != workspaceManifest {
		t.Fatalf("unexpected workspace layout: %v", names)
	}
}
