package rombuild_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

const tileAssetManifest = `{"version":3,"sources":["main.go"],"assets":[{"name":"Patterns","type":"tiles","path":"tiles.bin"},{"name":"Colors","type":"palette","path":"colors.bin"}]}`

func TestExampleAssetDeclarationsAreCurrent(t *testing.T) {
	for _, example := range []string{"bernadete", "goassetpilot", "goassets", "golibraryroom", "gopickup", "gopickuproom", "gotiles", "grimoires", "mode4", "psg", "redsuns/starter", "redsuns/complete-game", "tidewatch/starter"} {
		t.Run(example, func(t *testing.T) {
			dir := filepath.Join(mode4Example, "..", example)
			generated, err := rombuild.GoAssetDeclarations(filepath.Join(dir, workspaceFilename))
			if err != nil {
				t.Fatal(err)
			}
			checkedIn, err := os.ReadFile(filepath.Join(dir, "cmd", "manifest_assets.go"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(generated, checkedIn) {
				t.Fatal("regenerate manifest_assets.go with smsengine project declarations")
			}
		})
	}
}

func TestGoROMTileAndCoordinateBounds(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, test := range []struct {
		name, command string
		visible       bool
	}{
		{"last visible cell and high tile index", "sms.UploadTile(447, Patterns, index); sms.SetBackgroundTile(23, 31, 447); return", true},
		{"source out of range", "index++; sms.UploadTile(447, Patterns, index)", false},
		{"destination overlaps name table", "sms.UploadTile(448, Patterns, index)", false},
		{"last name-table row", "sms.UploadTile(1, Patterns, 1); sms.SetNameTile(27, 31, 1); sms.SetVerticalScroll(32); return", true},
		{"name-table row out of range", "sms.SetNameTile(28, 0, 1)", false},
		{"vertical offset out of range", "sms.SetVerticalScroll(224)", false},
		{"header outside name table", "sms.ScrollHeader(27, 28)", false},
		{"header skips a row", "sms.ScrollHeader(0, 2)", false},
		{"bottom right of 16 pixel pose", "sms.UploadSpritePalette(Colors); sms.UploadTile(255, Patterns, 1); sms.SetSprite16(0, 240, 176, 252); sms.SetSpriteCount(4); return", true},
		{"last legal 16 pixel pose", "sms.SetSprite16(60, 247, 183, 252); sms.UploadTile(1, Patterns, 1); sms.SetBackgroundTile(23, 31, 1); return", true},
		{"pose outside sprite table", "sms.SetSprite16(61, 0, 0, 0)", false},
		{"pose wraps right column", "sms.SetSprite16(0, 248, 0, 0)", false},
		{"pose below screen", "sms.SetSprite16(0, 0, 184, 0)", false},
		{"pose wraps pattern", "sms.SetSprite16(0, 0, 0, 253)", false},
		{"empty sprite row", "sms.SetSpriteRowY(0, 0, 8)", false},
		{"sprite row too long", "sms.SetSpriteRowY(0, 65, 8)", false},
		{"sprite row outside table", "sms.SetSpriteRowY(63, 2, 8)", false},
		{"sprite row below screen", "sms.SetSpriteRowY(1, 2, 192)", false},
		{"row out of range", "sms.SetBackgroundTile(24, 0, 1)", false},
		{"column out of range", "sms.SetBackgroundTile(0, 32, 1)", false},
		{"pattern out of range", "sms.SetBackgroundTile(0, 0, 448)", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			// Pattern 1 uses color 1 throughout. Pattern 0 is blank.
			patterns := append(make([]byte, 32), bytes.Repeat([]byte{0xff, 0, 0, 0}, 8)...)
			if err := os.WriteFile(filepath.Join(dir, "tiles.bin"), patterns, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "project.json"), []byte(tileAssetManifest), 0o644); err != nil {
				t.Fatal(err)
			}
			palette := make([]byte, 16)
			palette[1] = 3
			if err := os.WriteFile(filepath.Join(dir, "colors.bin"), palette, 0o644); err != nil {
				t.Fatal(err)
			}
			src := "package main\nimport \"github.com/marciodojr/mastersystem-design/romkit/sms\"\nfunc main() { var index uint16 = 1; " +
				"sms.FillScreen(0); sms.WaitVBlank(); sms.UploadPalette(Colors); " +
				"if index == 1 { " + test.command + " }; sms.FillScreen(0x0c) }"

			if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			checkMode4Frame(t, buildTestROM(t, filepath.Join(dir, "project.json")), func(x, y int) [3]byte {
				if test.visible && x >= 248 && y >= 184 {
					return [3]byte{255, 0, 0}
				}
				return [3]byte{}
			})
		})
	}
}

func TestGoROMAssets(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	stageExportTestProject(t, filepath.Join(mode4Example, "..", "goassets"), dir, "")
	graphics, effect := pickupAssets(t, dir)
	image := buildTestROM(t, filepath.Join(dir, "project.json"))
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), image)
	if err != nil {
		t.Fatal(err)
	}
	silent := [4]int{15, 15, 15, 15}
	checkPSGWindow(t, machine, 2, silent, [4]int{})
	checkCompletedFrame(t, machine, func(_, _ int) [3]byte { return [3]byte{} })
	machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(input.Button1)})
	end := checkPSGEffect(t, machine, effect, 3)
	checkGem(t, machine, graphics, 11, 15)
	checkPSGWindow(t, machine, end, silent, [4]int{})
	checkPSGWindow(t, machine, end+1, silent, [4]int{})
	t.Logf("verified Go asset upload, Button 1, and %d frames of PSG playback; ROM SHA-256 %x", end-3, sha256.Sum256(image))
}

func TestGoROMRejectsInvalidAssets(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, test := range []struct {
		name, manifest, code, message string
		data                          []byte
	}{
		{"wrong type", "tiles", "sms.UploadPalette(Asset)", "cannot use Asset", make([]byte, 32)},
		{"invented handle", "palette", "sms.UploadPalette(sms.Palette(0))", "named manifest asset", make([]byte, 16)},
		{"invalid length", "palette", "sms.UploadPalette(Asset)", "16 colors", make([]byte, 15)},
		{"asset exceeds remaining ROM capacity", "tiles", "sms.UploadTile(1, Asset, 0)", "ROM payload", make([]byte, 0x7fe0)},
		{"missing terminator", "psg", "sms.StartEffect(Asset)", "missing PSG terminator", []byte{20, 0}},
		{"reserved name", "palette", "sms.UploadPalette(Asset)", "invalid or duplicate Go asset name", make([]byte, 16)},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			src := "package main\nimport \"github.com/marciodojr/mastersystem-design/romkit/sms\"\nfunc main() {" + test.code + "}"
			manifest := writeGoProject(t, dir, src)
			name := "Asset"
			if test.name == "reserved name" {
				name = "uint8"
			}
			json := `{"version":3,"sources":["main.go"],"assets":[{"name":"` + name + `","type":"` + test.manifest + `","path":"asset.bin"}]}`
			if err := os.WriteFile(manifest, []byte(json), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "asset.bin"), test.data, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := rombuild.Build(manifest, filepath.Join(dir, "output.sms")); err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("got %v, want %q", err, test.message)
			}
		})
	}
}

func TestRemovedCombinedRoomAsset(t *testing.T) {
	dir := t.TempDir()
	path := writeGoProject(t, dir, "package main\nfunc main() {}")
	manifest := `{"version":3,"sources":["main.go"],"assets":[{"name":"Room","type":"roomdata","path":"room.bin"}]}`
	if err := os.WriteFile(path, []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	// A formerly valid export has a two-byte spawn followed by 768 cells.
	if err := os.WriteFile(filepath.Join(dir, "room.bin"), make([]byte, 770), 0644); err != nil {
		t.Fatal(err)
	}
	const want = `unsupported asset type "roomdata"`
	if _, err := rombuild.GoAssetDeclarations(path); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("declarations: %v", err)
	}
	if err := rombuild.Build(path, filepath.Join(dir, "game.sms")); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("build: %v", err)
	}
	cfg := rombuild.Manifest{Name: "Removed", Version: 3, Sources: []string{"cmd/main.go"}, Assets: []rombuild.Asset{{Name: "Room", Type: "roomdata", Path: "build/assets/room.bin"}}}
	if err := cfg.ValidateWorkspace(); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("workspace: %v", err)
	}
}

func TestRemovedCombinedRoomAPI(t *testing.T) {
	for _, name := range []string{"RoomData", "RoomSpawn", "RoomFlags"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeGoProject(t, dir, `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main(){ _ = sms.`+name+` }
`)
			if err := rombuild.Build(path, filepath.Join(dir, "game.sms")); err == nil || !strings.Contains(err.Error(), "undefined: sms."+name) {
				t.Fatalf("compile: %v", err)
			}
		})
	}
}

func scrollMachine(t *testing.T, source string) *emulator.Machine {
	t.Helper()
	dir := t.TempDir()
	patterns := append(make([]byte, 32), bytes.Repeat([]byte{255, 0, 0, 0}, 8)...)
	for name, data := range map[string][]byte{
		"project.json": []byte(tileAssetManifest),
		"tiles.bin":    patterns,
		"colors.bin":   make([]byte, 16),
		"main.go":      []byte(source),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	m, err := emulator.NewROMMachine(emulator.DefaultConfig(), buildTestROM(t, filepath.Join(dir, "project.json")))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestGoHorizontalScroll(t *testing.T) {
	m := scrollMachine(t, `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.SetBackgroundColor(1, 3)
	sms.UploadTile(1, Patterns, 1)
	sms.SetBackgroundTile(1, 2, 1)
	sms.SetBackgroundTile(2, 2, 1)
	sms.SetBackgroundTile(3, 1, 1)
	camera := uint8(5)
	for {
		sms.WaitVBlank()
		if sms.Button1Pressed() {
			sms.SetHorizontalScroll(0, false, false)
		} else {
			sms.SetHorizontalScroll(0-camera, !sms.LeftPressed(), !sms.RightPressed())
		}
	}
}`)
	// The first tile is in the lockable rows. The third crosses the
	// masked column. Verify the two switches independently.
	spans := func(top, middle, left, end int) func(int, int) [3]byte {
		return func(x, y int) [3]byte {
			if y >= 8 && y < 16 && x >= top && x < top+8 ||
				y >= 16 && y < 24 && x >= middle && x < middle+8 ||
				y >= 24 && y < 32 && x >= left && x < end {
				return [3]byte{255, 0, 0}
			}
			return [3]byte{}
		}
	}
	checkMode4Machine(t, m, spans(16, 11, 8, 11))
	advanceRoom(t, m, input.ButtonLeft, 3)
	checkCompletedFrame(t, m, spans(11, 11, 8, 11))
	advanceRoom(t, m, input.ButtonRight, 3)
	checkCompletedFrame(t, m, spans(16, 11, 3, 11))
	advanceRoom(t, m, input.Button1, 3)
	checkCompletedFrame(t, m, spans(16, 16, 8, 16))
}

func TestGoVerticalScroll(t *testing.T) {
	m := scrollMachine(t, `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.SetBackgroundColor(1, 3)
	sms.UploadTile(1, Patterns, 1)
	sms.SetNameTile(0, 1, 1)
	sms.SetNameTile(1, 2, 1)
	sms.SetNameTile(2, 3, 1)
	sms.SetNameTile(3, 4, 1)
	for !sms.Button1Pressed() { sms.WaitVBlank() }
	sms.ScrollHeader(0, 27)
	for !sms.Button2Pressed() { sms.WaitVBlank() }
	sms.ScrollHeader(27, 0)
	for !sms.LeftPressed() { sms.WaitVBlank() }
	sms.WaitVBlank()
	sms.SetVerticalScroll(3)
}`)
	// The first two rows keep their positions across the wrap. The
	// third repeats on the way up. Raw pixel scroll moves all four.
	view := func(lift, pixels int) func(int, int) [3]byte {
		return func(x, y int) [3]byte {
			line := y + pixels
			if line >= 24 {
				line -= lift
			}
			if line < 32 && x/8 == line/8+1 {
				return [3]byte{255, 0, 0}
			}
			return [3]byte{}
		}
	}
	checkMode4Machine(t, m, view(0, 0))
	advanceRoom(t, m, input.Button1, 4)
	checkCompletedFrame(t, m, view(8, 0))
	advanceRoom(t, m, input.Button2, 4)
	checkCompletedFrame(t, m, view(0, 0))
	advanceRoom(t, m, input.ButtonLeft, 4)
	checkCompletedFrame(t, m, view(0, 3))
}

func TestGoPanHeader(t *testing.T) {
	t.Run("compact", func(t *testing.T) { checkPanHeader(t, 3, 5, "") })
	t.Run("two-pixel", func(t *testing.T) {
		checkPanHeader(t, 2, 6, `sms.AddHeaderTiles(64, 47)
	sms.AddHeaderTiles(176, 49)`)
	})
}

func checkPanHeader(t *testing.T, low, high int, reserve string) {
	t.Helper()
	halfway := ""
	if reserve != "" {
		halfway = "sms.PanHeader(4)"
	}
	m := scrollMachine(t, fmt.Sprintf(`package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"

func prepare() {
	for !sms.PrepareHeader(Patterns, 16, 292) { sms.WaitVBlank() }
}

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.SetBackgroundColor(1, 3)
	sms.UploadTile(1, Patterns, 1)
	sms.ResetHeader()
	%s
	sms.SetHeaderTile(0, 3, 1)
	sms.SetHeaderTile(1, 4, 1)
	sms.SetNameTile(2, 5, 1)
	sms.SetNameTile(3, 6, 1)
	prepare()
	sms.PanHeader(%d)
	for !sms.Button1Pressed() { sms.WaitVBlank() }
	sms.WaitVBlank()
	sms.SetHeaderTile(0, 3, 0)
	sms.SetHeaderTile(0, 31, 1)
	prepare()
	%s
	for !sms.Button2Pressed() { sms.WaitVBlank() }
	sms.PanHeader(%d)
	for !sms.LeftPressed() { sms.WaitVBlank() }
	sms.PanHeader(8)
	sms.SetHeaderTile(1, 4, 0)
	sms.SetHeaderTile(1, 0, 1)
	prepare()
	for !sms.RightPressed() { sms.WaitVBlank() }
	sms.PanHeader(%d)
	%s
	sms.PanHeader(%d)
	sms.PanHeader(0)
}`, reserve, low, halfway, high, high, halfway, low))
	// The first two rows stay pinned across both scratch ranges. The first
	// strip of scenery extends down to meet the moving fourth row.
	check := func(lift, score, hint int) {
		t.Helper()
		checkCompletedFrame(t, m, func(x, y int) [3]byte {
			column := -1
			switch {
			case y < 8:
				column = score
			case y < 16:
				column = hint
			case y < 24+lift:
				column = 5
			case y < 32+lift:
				column = 6
			}
			if x/8 == column {
				return [3]byte{255, 0, 0}
			}
			return [3]byte{}
		})
	}
	advanceRoom(t, m, 0, 44)
	check(low, 3, 4)
	advanceRoom(t, m, input.Button1, 6)
	if halfway != "" {
		check(4, 31, 4)
	} else {
		check(low, 31, 4)
	}
	advanceRoom(t, m, input.Button2, 4)
	check(high, 31, 4)
	advanceRoom(t, m, input.ButtonLeft, 6)
	check(8, 31, 0)
	advanceRoom(t, m, input.ButtonRight, 6)
	check(0, 31, 0)
}
