package rombuild_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

// Replay a validate-rom report against the same cartridge, preserving the
// capture frame numbers across resets. Write only to a disposable directory.
func TestReplayGXRoute(t *testing.T) {
	root := os.Getenv("SMS_REPLAY_DIR")
	if root == "" {
		t.Skip("set SMS_REPLAY_DIR to a directory of Genesis Plus GX reports")
	}
	reports, err := filepath.Glob(filepath.Join(root, "*", "report.json"))
	if err != nil || len(reports) == 0 {
		t.Fatal("missing route reports", err)
	}
	keys := map[string]input.Button{"wait": 0, "up": input.ButtonUp, "down": input.ButtonDown, "left": input.ButtonLeft, "right": input.ButtonRight, "1": input.Button1, "2": input.Button2}
	for _, path := range reports {
		dir := filepath.Dir(path)
		var r struct {
			Route    string
			Captures []int
			SHA256   string
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(raw, &r); err != nil {
			t.Fatal(err)
		}
		if r.Route == "" {
			continue
		}
		t.Run(filepath.Base(dir), func(t *testing.T) {
			rom, err := os.ReadFile(filepath.Join(root, "game.sms"))
			if err != nil {
				t.Fatal(err)
			}
			if fmt.Sprintf("%x", sha256.Sum256(rom)) != r.SHA256 {
				t.Fatal("cartridge differs from GX report")
			}
			m, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
			if err != nil {
				t.Fatal(err)
			}
			frame := 0
			for _, step := range strings.Fields(r.Route) {
				k, count, _ := strings.Cut(step, ":")
				num, err := strconv.Atoi(count)
				if err != nil || num < 1 {
					t.Fatal(step)
				}
				if k == "reset" {
					m.Reset()
					k = "wait"
				}
				b, ok := keys[k]
				if !ok {
					t.Fatal(k)
				}
				for i := 0; i < num; i++ {
					romtest.Advance(t, m, b, 1)
					frame++
					if len(r.Captures) == 0 || r.Captures[0] != frame {
						continue
					}
					image := m.CompletedFrame()
					if image.Width != 256 || image.Height != 192 {
						t.Fatal("unexpected frame dimensions")
					}
					data := append([]byte("P6\n256 192\n255\n"), image.Pixels...)
					if err = os.WriteFile(filepath.Join(dir, fmt.Sprintf("sms%d.ppm", frame)), data, 0644); err != nil {
						t.Fatal(err)
					}
					r.Captures = r.Captures[1:]
				}
			}
			if len(r.Captures) > 0 {
				t.Fatal("missed frames", r.Captures)
			}
		})
	}
}
