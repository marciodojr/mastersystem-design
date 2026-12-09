package smsengine

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/soundeditor"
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
	path := filepath.Join(p.root, "main.go")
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
	if _, err := os.Stat(filepath.Join(dir, "project.json")); !os.IsNotExist(err) {
		t.Fatalf("creation left an incomplete manifest: %v", err)
	}
}

func TestPublishStagesBothAssetsBeforeReplacingEither(t *testing.T) {
	p, err := createProject(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tiles := publication{rombuild.Asset{Path: "assets/tiles.bin"}, []byte("new tiles")}
	palette := publication{rombuild.Asset{Path: "../colors.bin"}, []byte("new palette")}
	if err := p.publish(publication{tiles.asset, []byte("old tiles")}); err != nil {
		t.Fatal(err)
	}
	if err := p.publish(tiles, palette); err == nil {
		t.Fatal("published an escaping asset")
	}
	checkFile := func(path, want string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(p.root, path))
		if err != nil || string(data) != want {
			t.Fatalf("%s = %q, want %q: %v", path, data, want, err)
		}
	}
	checkFile(tiles.asset.Path, "old tiles")
	palette.asset.Path = "assets/colors.bin"
	if err := p.publish(tiles, palette); err != nil {
		t.Fatal(err)
	}
	checkFile(tiles.asset.Path, "new tiles")
	checkFile(palette.asset.Path, "new palette")
}

func TestSoundPublicationConfirmsReplacingNamedEffect(t *testing.T) {
	p, err := createProject(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	manifest := `{"version":2,"sources":["main.go"],"assets":[{"name":"Chime","type":"psg","path":"chime.psg"}]}`
	if err := os.WriteFile(p.manifest, []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	view, err := soundeditor.Open(filepath.Join(p.root, "sound.json"), "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := bindingPublication(map[string]editorBinding{
		"Chime": {Project: "sound.json", Effect: "Original"},
	})
	if err != nil {
		t.Fatal(err)
	}
	old := publication{rombuild.Asset{Path: "chime.psg"}, []byte("old")}
	if err := p.publish(old, metadata); err != nil {
		t.Fatal(err)
	}
	w := &workspace{project: p, sound: view}
	if err := w.publishSound(); err == nil || !strings.Contains(err.Error(), "Original") {
		t.Fatalf("expected a confirmation naming the old effect, got %v", err)
	}
	data, err := os.ReadFile(filepath.Join(p.root, old.asset.Path))
	if err != nil || !bytes.Equal(data, old.data) {
		t.Fatalf("publication changed the old effect before confirmation: %v", err)
	}
	if err := w.publishSound(); err != nil {
		t.Fatal(err)
	}
	bindings, err := p.loadBindings()
	if err != nil || bindings["Chime"].Effect != "Effect 1" {
		t.Fatalf("new effect binding was not persisted: %v %v", bindings, err)
	}
}
