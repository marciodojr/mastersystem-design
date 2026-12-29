package project

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/romkit/examples/redsuns"
)

func TestIndependentDesktopProjects(t *testing.T) {
	root := t.TempDir()
	d, err := LoadDesktop(filepath.Join(root, "preferences"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", ".", "..", "../data", "one/two", "one\\two", root} {
		if _, err := Destination(root, name); err == nil {
			t.Fatal("accepted", name)
		}
	}
	if _, err := Existing(root); err == nil {
		t.Fatal("silently created project")
	}
	course := filepath.Join(root, "Red Suns")
	if err := redsuns.Setup(course); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(course, "Practice")
	if err := d.Remember(dir, true); err != nil {
		t.Fatal(err)
	}
	if err := d.Remember(filepath.Join(course, "Imports"), false); err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(d.Library(), "my publication")
	if err := os.WriteFile(custom, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	d, err = LoadDesktop(d.Root)
	if err != nil || d.Practice[d.Course] != dir || d.Recent[1] != dir || d.Catalog(dir) != d.Catalog(d.Recent[0]) || d.Catalog(dir) == d.Library() {
		t.Fatal(d, err)
	}
	if v, _ := os.ReadFile(custom); string(v) != "keep" {
		t.Fatal("lost publication")
	}
	p, err := Existing(dir)
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(root, "Cópia da estação")
	if err = p.Copy(dest); err != nil {
		t.Fatal(err)
	}
	if err = p.Copy(dest); !os.IsExist(err) {
		t.Fatal("overwrote destination")
	}
	clone, err := Existing(dest)
	if err != nil {
		t.Fatal(err)
	}
	source, err := clone.GoSource()
	if err != nil || source != filepath.Join(dest, "cmd", "main.go") {
		t.Fatal("wrong entry point", source, err)
	}
	original, err := p.GoSource()
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(source, append(bytes.Clone(before), []byte("\n// saved externally\n")...), 0644); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(original); err != nil || !bytes.Equal(data, before) {
		t.Fatal("copy changed original", err)
	}
	if err = os.RemoveAll(course); err != nil {
		t.Fatal(err)
	}
	if _, err := clone.Build(); err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(source); err != nil {
		t.Fatal(err)
	}
	if _, err := clone.GoSource(); !os.IsNotExist(err) {
		t.Fatal("missing source", err)
	}
	missing := filepath.Join(root, "broken")
	if err = clone.Copy(missing); err == nil {
		t.Fatal("copied incomplete game")
	}
	if _, err = os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("left partial copy", err)
	}
}

func TestSourceCannotEscape(t *testing.T) {
	p, err := Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(p.Root, "cmd/main.go")
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err = os.WriteFile(outside, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(outside, path); err != nil {
		t.Skip(err)
	}
	if _, err := p.GoSource(); err == nil {
		t.Fatal("followed link")
	}
	if err = p.Copy(filepath.Join(p.Root, "copy")); err == nil {
		t.Fatal("copied external file")
	}
	if data, _ := os.ReadFile(outside); !bytes.Equal(data, []byte("keep")) {
		t.Fatal("external file modified")
	}
}

func TestProjectIconTravels(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Original")
	p, err := Create(dir)
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(p.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	if ReadIcon(dir) != 0 || SaveIcon(dir, 0) == nil || SaveIcon(dir, 257) == nil {
		t.Fatal("invalid icon")
	}
	if err = SaveIcon(dir, 256); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(p.Manifest)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("changed the manifest")
	}
	copy := filepath.Join(root, "Copy")
	if err = p.Copy(copy); err != nil || ReadIcon(copy) != 256 {
		t.Fatal("copy lost icon", err)
	}
	moved := filepath.Join(root, "Moved")
	if err = os.Rename(copy, moved); err != nil {
		t.Fatal(err)
	}
	d, err := LoadDesktop(filepath.Join(root, "preferences"))
	if err != nil {
		t.Fatal(err)
	}
	if err = d.Remember(moved, false); err != nil {
		t.Fatal(err)
	}
	if err = SaveIcon(moved, 7); err != nil {
		t.Fatal(err)
	}
	d, err = LoadDesktop(d.Root)
	if err != nil || d.Icons[moved] != 7 || ReadIcon(dir) != 256 {
		t.Fatal("restart did not refresh icons", err)
	}
}

func TestInvalidProjectIcon(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, IconFile)
	for _, data := range []string{"preserve", "SMS Engine icon 999\n", "SMS Engine icon 000\n"} {
		if err := os.WriteFile(file, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
		if ReadIcon(dir) != 0 || SaveIcon(dir, 4) == nil {
			t.Fatal("accepted invalid metadata")
		}
		if got, err := os.ReadFile(file); err != nil || string(got) != data {
			t.Fatal("overwrote unrelated data")
		}
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	if err := SaveIcon(other, 4); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(other, IconFile), file); err != nil {
		t.Skip(err)
	}
	if ReadIcon(dir) != 0 || SaveIcon(dir, 6) == nil || ReadIcon(other) != 4 {
		t.Fatal("followed link")
	}
}
