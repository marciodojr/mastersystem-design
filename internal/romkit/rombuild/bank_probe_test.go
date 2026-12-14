package rombuild

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
)

// Pack each bank exactly with 511 tiles and sixteen two-byte record prefixes.
// The first tile count and final pattern byte identify opposite ends of the bank.
func markerBanks(t *testing.T, kib int) []byte {
	t.Helper()
	root := t.TempDir()
	write := func(name string, data []byte) string {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	m := Manifest{Version: ProjectVersion, Cartridge: fmt.Sprintf("sega-%dk", kib), Sources: []string{"main.go"}}
	save := func() string {
		raw, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		return write("smsengine.json", raw)
	}
	add := func(count int, end byte) {
		path := fmt.Sprintf("tiles%d.bin", count)
		if count != 1 {
			data := make([]byte, 32*count)
			data[len(data)-1] = end
			write(path, data)
		}
		m.Assets = append(m.Assets, Asset{Name: fmt.Sprintf("Art%d", len(m.Assets)), Type: "tiles", Path: path})
	}
	write("tiles1.bin", make([]byte, 32))
	var src strings.Builder
	src.WriteString(`package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main() {
`)
	for bank := 2; bank < kib/16; bank++ {
		fmt.Fprintf(&src, "if sms.TileCount(Art%d) != %d { sms.FillScreen(3); return }\n", len(m.Assets), bank)
		add(bank, 0)
		for range 14 {
			add(1, 0)
		}
		add(511-14-bank, ^byte(bank))
	}
	src.WriteString("sms.FillScreen(12)\n}")
	write("main.go", []byte(src.String()))
	output := filepath.Join(root, "game.sms")
	u, err := BuildWithUsage(save(), output)
	if err != nil {
		t.Fatal(err)
	}
	rom, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if u.ImageBytes() != kib*1024 || u.DirectoryBytes != 5*len(m.Assets) || len(rom) != kib*1024 {
		t.Fatal(u)
	}
	checkMarkerScreen(t, rom, [32]byte{}, true)
	data := rom[CartridgeSize:]
	for i, gap := range u.BankFreeBytes {
		bank := byte(i + 2)
		if gap != 0 || data[i*16384] != bank || data[(i+1)*16384-1] != ^bank {
			t.Fatalf("incorrect placement in bank %d", bank)
		}
	}
	add(1, 0)
	if err := Build(save(), output); err == nil || !strings.Contains(err.Error(), "switched bank gaps") {
		t.Fatalf("overflow: %v", err)
	}
	if got, err := os.ReadFile(output); err != nil || !bytes.Equal(got, rom) {
		t.Fatal("overflow replaced previous image")
	}
	return data
}

// A test-only Z80 reader checks the linked data independently of directory
// lookups. D holds the first failing bank (red) or the pass count (green).
func markerROM(t *testing.T, kib int) []byte {
	t.Helper()
	data := markerBanks(t, kib)
	code := []byte{0xf3, 0x31, 0xf0, 0xdf, 0xc3, 0, 1} // DI, LD SP,$DFF0, JP $0100
	code = append(code, make([]byte, 0x100-len(code))...)
	copy(code[0x66:], []byte{0xed, 0x45})
	emit := func(b ...byte) { code = append(code, b...) }
	for i, v := range []byte{0, 0, 1, 2} {
		emit(0x3e, v, 0x32, 0xfc+byte(i), 0xff)
	}
	emit(0x1e, 3) // LD E,red
	check := func(bank byte) {
		emit(0x16, bank, 0x7a, 0x32, 0xff, 0xff) // LD D,bank; LD A,D; LD ($FFFF),A
		// Compare ($8000) and ($BFFF) with the two markers, JP NZ,$0800.
		emit(0x3a, 0, 0x80, 0xfe, bank, 0xc2, 0, 8)
		emit(0x3a, 0xff, 0xbf, 0xfe, ^bank, 0xc2, 0, 8)
	}
	for bank := 2; bank < kib/16; bank++ {
		check(byte(bank))
	}
	check(2)
	emit(0x16, byte(kib/16-2), 0x1e, 12) // LD D,count; LD E,green
	if len(code) > 0x800 {
		t.Fatal("probe overlaps display routine")
	}
	code = append(code, make([]byte, 0x800-len(code))...)
	out := func(port, v byte) { emit(0x3e, v, 0xd3, port) }
	control := func(lo, hi byte) { out(0xbf, lo); out(0xbf, hi) }
	for i, v := range []byte{4, 0, 14, 0, 0, 126, 0, 0, 0, 0} {
		control(v, 0x80+byte(i))
	}
	control(0, 0x7f)
	out(0xbe, 0xd0) // No sprites.
	control(0, 0xc0)
	emit(0x7b, 0xd3, 0xbe) // Background from E.
	out(0xbe, 0x3f)
	control(0, 0x78)
	emit(0x21, 0, 0x10, 0x01, 0xbe, 0) // HL = zero page, BC = $00BE
	for range 6 {
		emit(0xed, 0xb3)
	} // OTIR clears the name table.
	control(0, 0x40)
	emit(0x06, 32, 0xed, 0xb3) // Blank tile zero.
	emit(0x6a, 0x26, 0)        // HL = D
	for range 5 {
		emit(0x29)
	} // Multiply by 32.
	emit(0x01, 0, 0x18, 0x09, 0x01, 0xbe, 32, 0xed, 0xb3) // Upload tile at $1800 + 32*D.
	control(0xde, 0x7a)                                   // Cell (15,11).
	out(0xbe, 1)
	control(0x40, 0x81)
	emit(0x76)
	if len(code) > 0x1000 {
		t.Fatal("probe overlaps zero page")
	}
	code = append(code, make([]byte, 0x1800-len(code))...)
	for n := range 64 {
		tile := numberTile(n)
		emit(tile[:]...)
	}
	image, err := cartridgeWithBanks(code, data)
	if err != nil {
		t.Fatal(err)
	}
	return image
}

func numberTile(n int) [32]byte {
	digits := [10][5]byte{
		{7, 5, 5, 5, 7}, {2, 6, 2, 2, 7}, {7, 1, 7, 4, 7}, {7, 1, 7, 1, 7}, {5, 5, 7, 1, 1},
		{7, 4, 7, 1, 7}, {7, 4, 7, 5, 7}, {7, 1, 2, 2, 2}, {7, 5, 7, 5, 7}, {7, 5, 7, 1, 7},
	}
	var tile [32]byte
	for y := range 5 {
		tile[(y+1)*4] = digits[n/10][y]<<4 | digits[n%10][y]
	}
	return tile
}

func checkMarkerScreen(t *testing.T, image []byte, tile [32]byte, pass bool) {
	t.Helper()
	m, err := emulator.NewROMMachine(emulator.DefaultConfig(), image)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		for m.FrameNumber() < 6 {
			if _, err := m.Step(); err != nil {
				t.Fatal(err)
			}
		}
		pixels := m.CompletedFrame().Pixels
		for y := range 192 {
			for x := range 256 {
				want := [3]byte{255, 0, 0}
				if pass {
					want = [3]byte{0, 255, 0}
				}
				if x/8 == 15 && y/8 == 11 && tile[(y%8)*4]&(128>>(x%8)) != 0 {
					want = [3]byte{255, 255, 255}
				}
				i := 3 * (y*256 + x)
				if !bytes.Equal(pixels[i:i+3], want[:]) {
					t.Fatalf("pixel %d,%d: got %v, want %v", x, y, pixels[i:i+3], want)
				}
			}
		}
		m.Reset()
	}
}

func TestBankMarkers(t *testing.T) {
	for _, kib := range []int{64, 128, 256, 512, 1024} {
		t.Run(fmt.Sprintf("%dKiB", kib), func(t *testing.T) {
			image := markerROM(t, kib)
			if len(image) != kib*1024 || !bytes.Equal(image, markerROM(t, kib)) {
				t.Fatal("size or reproducibility failure")
			}
			t.Logf("%d bytes SHA-256 %x", len(image), sha256.Sum256(image))
			checkMarkerScreen(t, image, numberTile(kib/16-2), true)
			if dir := os.Getenv("SMS_BANK_PROBES"); dir != "" {
				path := filepath.Join(dir, fmt.Sprintf("banks-%d.sms", kib))
				if err := os.WriteFile(path, image, 0644); err != nil {
					t.Fatal(err)
				}
			}
			if kib == 1024 {
				for _, offset := range []int{31 * 16384, 32 * 16384, 0xfffff} {
					image[offset] ^= 1
					checkMarkerScreen(t, image, numberTile(offset/16384), false)
					image[offset] ^= 1
				}
			}
		})
	}
}
