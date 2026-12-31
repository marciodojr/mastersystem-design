package tidewatch_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/examples/tidewatch"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestTidewatchOpening(t *testing.T) {
	root := t.TempDir()
	practice := filepath.Join(root, "Practice")
	copyDir := filepath.Join(root, "Long Pier")
	recovered := filepath.Join(root, "Practice 07")
	if err := tidewatch.Practice(practice, 6); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(copyDir, os.DirFS(practice)); err != nil {
		t.Fatal(err)
	}
	if err := tidewatch.Practice(recovered, 7); err != nil {
		t.Fatal(err)
	}
	read := func(dir, file string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	manifest := filepath.Join(copyDir, romtest.ManifestName)
	original := romtest.Build(t, manifest)
	const file = "cmd/opening.go"
	save := func(data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(copyDir, file), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	edit := bytes.Replace(read(copyDir, file), []byte("= 20"), []byte("= 40"), 1)
	edit = bytes.Replace(edit, []byte("= 1"), []byte("= 2"), 1)
	save(bytes.Replace(edit, []byte("runners"), []byte("runnners"), 1))
	err := rombuild.Build(manifest, filepath.Join(root, "invalid.sms"))
	if err == nil || !strings.Contains(err.Error(), "opening.go:") || !strings.Contains(err.Error(), "undefined: runnners") {
		t.Fatalf("wrong diagnostic for the broken wave: %v", err)
	}
	save(edit)
	changed := romtest.Build(t, manifest)
	if !bytes.Equal(read(recovered, file), edit) || !bytes.Equal(read(recovered, romtest.ManifestName), read(practice, romtest.ManifestName)) ||
		!bytes.Equal(romtest.Build(t, filepath.Join(recovered, romtest.ManifestName)), changed) {
		t.Fatal("recovery must reproduce both edits with the same artwork")
	}
	if !bytes.Equal(romtest.Build(t, filepath.Join(practice, romtest.ManifestName)), original) {
		t.Fatal("changed Practice")
	}

	// Launch the same Pierce Bolt from the bend. Each unimpeded Skitter
	// advances one pixel every two ticks. No shots reach the entrance.
	const buy = "X----ZZLUZ"
	for _, tc := range []struct {
		name    string
		rom     []byte
		gap     int
		balance byte
	}{
		{"Practice", original, 20, 8},
		{"Long Pier", changed, 40, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spawns := 0
			trace := tracePier(t, tc.rom, buy+"RZ", func(f pierFrame, m z80.Memory) {
				if spawns == 4 || f.life[spawns] == 0 {
					return
				}
				if spawns > 0 {
					// distance starts at 0xc012 in game.go, two bytes per entry.
					ahead := m.Read(0xc012 + 2*uint16(spawns-1))
					if int(ahead) != tc.gap {
						t.Fatalf("spawn %d after %d pixels", spawns+1, ahead)
					}
				}
				spawns++
			})
			end := trace[len(trace)-1]
			if spawns != 4 || end.finished != 1 || end.health != 2 || end.coins != tc.balance {
				t.Fatalf("%d spawns, result %+v", spawns, end)
			}
			// Sell before launching, once with Pierce and once with
			// both Pierce and Skewer. Refund exactly what was paid.
			for _, sell := range []string{"X", "UZX"} {
				frames := tidewatchTrace(t, tc.rom, buy+sell)
				if f := frames[len(frames)-1]; f.coins != 11 || f.tower != 3 {
					t.Fatalf("%s: wrong refund %+v", sell, f)
				}
			}
		})
	}
}
