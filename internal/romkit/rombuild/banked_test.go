package rombuild_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestBankedCartridge(t *testing.T) {
	dir := t.TempDir()
	source := `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main(){sms.FillScreen(0x0c)}
`
	path := writeGoProject(t, dir, source)
	output := filepath.Join(dir, "game.sms")
	romtest.Build(t, path)
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	m := rombuild.Manifest{Version: 3, Sources: []string{"main.go"}, Cartridge: "sega-64k"}
	save := func() {
		t.Helper()
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		write("project.json", data)
	}
	save()
	empty := romtest.Build(t, path)
	prefix := []byte{0x3e, 0, 0x32, 0xfc, 0xff, 0x3e, 0, 0x32, 0xfd, 0xff, 0x3e, 1, 0x32, 0xfe, 0xff, 0x3e, 2, 0x32, 0xff, 0xff}
	if len(empty) != 65536 || !bytes.HasPrefix(empty[0x100:], prefix) || !bytes.Equal(empty[32768:], bytes.Repeat([]byte{255}, 32768)) {
		t.Fatal("banked startup or padding missing")
	}
	// Two large records force bank 3. A later map fits back in bank 2.
	art := bytes.Repeat([]byte{0xab}, 14080)
	write("tiles.bin", art)
	write("map.bin", make([]byte, 1536))
	m.Assets = []rombuild.Asset{
		{Name: "First", Type: "tiles", Path: "tiles.bin"},
		{Name: "Second", Type: "tiles", Path: "tiles.bin"},
		{Name: "Room", Type: "tilemap", Path: "map.bin"},
	}
	save()
	usage, err := rombuild.BuildWithUsage(path, output)
	if err != nil {
		t.Fatal(err)
	}
	image, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(image, romtest.Build(t, path)) || usage.ImageBytes() != len(image) || usage.DirectoryBytes != 15 || usage.RemainingBytes() != 32752-usage.CodeBytes-15 || len(usage.BankFreeBytes) != 2 || usage.BankFreeBytes[0] != 765 || usage.BankFreeBytes[1] != 2302 {
		t.Fatal(usage)
	}
	expected := []byte{2, 0, 0, 2, 55, 3, 0, 0, 2, 55, 2, 2, 55, 1, 6}
	if !bytes.Equal(image[usage.CodeBytes:usage.CodeBytes+15], expected) {
		t.Fatal("incorrect resident directory")
	}
	for _, off := range []int{32768, 49152} {
		if !bytes.Equal(image[off:off+2], []byte{184, 1}) || !bytes.Equal(image[off+2:off+14082], art) {
			t.Fatal("bad switched record")
		}
	}
	if !bytes.Equal(image[32768+14082:32768+15619], make([]byte, 1537)) || image[32768+15619] != 255 || image[65535] != 255 {
		t.Fatal("bad map or padding")
	}
	romtest.CheckMode4Frame(t, image, func(int, int) [3]byte { return [3]byte{0, 255, 0} })
	t.Logf("%s SHA-256 %x", usage, sha256.Sum256(image))
	fail := func(want string) {
		t.Helper()
		save()
		if err := rombuild.Build(path, output); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want %q, got %v", want, err)
		}
		if got, err := os.ReadFile(output); err != nil || !bytes.Equal(image, got) {
			t.Fatal("failed build changed output")
		}
	}
	m.Cartridge = "sega-48k"
	fail("unsupported cartridge")
	m.Cartridge = "sega-64k"
	write("tiles.bin", make([]byte, 16384))
	fail("16386")
	write("tiles.bin", art)
	m.Assets = append(m.Assets, rombuild.Asset{Name: "Extra", Type: "tiles", Path: "tiles.bin"})
	fail("switched bank gaps")
	m.Assets = nil
	// Distinct word grids must still overflow the fixed banks even when
	// identical environments can share storage.
	flags := bytes.Repeat([]byte{0, 1}, 768)
	for i := range 22 {
		flags[0] = byte(i)
		name := fmt.Sprintf("Flags%d", i)
		write(name+".bin", flags)
		m.Assets = append(m.Assets, rombuild.Asset{Name: name, Type: "environment", Path: name + ".bin"})
	}
	fail("fixed ROM exceeds")
}
