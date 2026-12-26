package gocompile

import (
	"bytes"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/bus"
	"github.com/marciodojr/mastersystem-design/internal/cartridge"
	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
)

func TestUnsupportedBankSizes(t *testing.T) {
	for _, kib := range []int{-1, 0, 32, 48, 96, 768, 2048} {
		if _, _, _, err := CompileBanked(nil, kib); err == nil || !strings.Contains(err.Error(), "unsupported banked cartridge size") {
			t.Errorf("%d KiB: %v", kib, err)
		}
	}
}

func TestBankPlacement(t *testing.T) {
	b := newBankLayout(2)
	for _, tc := range []struct {
		size  int
		entry []byte
	}{
		{bankSize - 1, []byte{2, 0, 0, 255, 63}},
		{bankSize, []byte{3, 0, 0, 0, 64}},
		{1, []byte{2, 255, 63, 1, 0}},
	} {
		got, err := b.place("Art", bytes.Repeat([]byte{42}, tc.size))
		if err != nil || !bytes.Equal(got, tc.entry) {
			t.Fatalf("placement %v, %v", got, err)
		}
	}
	if !bytes.Equal(b.data, bytes.Repeat([]byte{42}, 2*bankSize)) {
		t.Fatal("wrong bank boundaries")
	}
	if _, err := b.place("Extra", []byte{1}); err == nil || !strings.Contains(err.Error(), "Extra") {
		t.Fatalf("overflow: %v", err)
	}
}

func TestBankedFixedCapacityIncludesDirectory(t *testing.T) {
	paths := []string{sourceFile(t, "func main() {}")}
	art := Asset{Name: "Art", Kind: "tiles", Data: make([]byte, 32)}
	_, _, base, err := CompileBanked(paths, 64, art)
	if err != nil {
		t.Fatal(err)
	}
	resident := Asset{Name: "Resident", Kind: "psg", Data: make([]byte, base.RemainingBytes())}
	fixed, _, usage, err := CompileBanked(paths, 64, art, resident)
	if err != nil || len(fixed) != romLimit || usage.RemainingBytes() != 0 {
		t.Fatalf("exact fit: %v %v", usage, err)
	}
	resident.Data = append(resident.Data, 0)
	if _, _, _, err := CompileBanked(paths, 64, art, resident); err == nil || !strings.Contains(err.Error(), "fixed ROM exceeds capacity by 1 byte") {
		t.Fatalf("one over: %v", err)
	}
}

type bankPorts struct{ data []byte }

func (*bankPorts) ReadPort(byte) byte { return 0xff }
func (p *bankPorts) WritePort(port, value byte) {
	if port == vdpData {
		p.data = append(p.data, value)
	}
}

func TestSwitchedReaders(t *testing.T) {
	path := sourceFile(t, `import "github.com/marciodojr/mastersystem-design/romkit/sms"
func early() {
 sms.RestoreMapTile(0,0,Room)
 if sms.TileCount(Art)==511 {return}
 sms.UploadTile(0,Art,0)
}
func draw() {
 if sms.TileCount(Art) != 511 { return }
 sms.UploadTile(0, Art, 510)
 sms.UploadTilemap(Room)
 early()
 sms.LowerMapTile(0,0,Room)
}
func main(){draw()}`)
	art := bytes.Repeat([]byte{0x42}, 511*32)
	room := bytes.Repeat([]byte{0x15, 0x11}, 1536/2)
	fixed, banks, usage, err := CompileBanked([]string{path}, 64, Asset{Name: "Art", Kind: "tiles", Data: art}, Asset{Name: "Room", Kind: "tilemap", Data: room})
	if err != nil {
		t.Fatal(err)
	}
	image := make([]byte, 4*bankSize)
	copy(image, fixed)
	copy(image[2*bankSize:], banks)
	cart, err := cartridge.Load(image)
	if err != nil {
		t.Fatal(err)
	}
	ports := &bankPorts{}
	mem, err := bus.NewSystem(cart, ports)
	if err != nil {
		t.Fatal(err)
	}
	cpu := z80.NewCPU(mem, mem)
	want := append(bytes.Clone(art[:32]), room...)
	want = append(want, 0x15, 0x11, 0x15, 0x01)
	for _, boot := range []string{"cold", "scrambled", "reset"} {
		mem.Reset()
		cpu.Reset()
		ports.data = nil
		if boot == "scrambled" {
			for i := range 4 {
				mem.Write(uint16(0xfffc+i), 3)
			}
		}
		interrupted := false
		for steps := 0; steps < 30000 && !cpu.Halted; steps++ {
			cpu.Step()
			if cpu.SP < stackTop-uint16(usage.StackBudgetBytes) && steps > 0 {
				t.Fatalf("unexpected SP %04x", cpu.SP)
			}
			if !interrupted && mem.Read(staticStart) == 3 {
				// Model the pause edge's pushed PC and vector entry. Execute the ROM's RETN.
				pc, sp := cpu.PC, cpu.SP
				cpu.SP -= 2
				mem.Write(cpu.SP, byte(pc))
				mem.Write(cpu.SP+1, byte(pc>>8))
				cpu.PC = 0x66
				cpu.Step()
				if cpu.PC != pc || cpu.SP != sp || mem.Read(0x8001) != room[0] {
					t.Fatal("pause interrupted switched read")
				}
				interrupted = true
			}
		}
		if !interrupted || !cpu.Halted || cpu.SP != stackTop || mem.Read(staticStart) != 2 || mem.Read(0x8002) != art[0] || !bytes.Equal(ports.data, want) {
			t.Fatalf("%s: PC %04x SP %04x shadow %d, %d VDP bytes", boot, cpu.PC, cpu.SP, mem.Read(staticStart), len(ports.data))
		}
		for i, v := range []byte{0, 0, 1, 2} {
			if mem.Read(uint16(0xfffc+i)) != v {
				t.Fatalf("mapper write %d", i)
			}
		}
	}
}

// The public readers are synchronous leaves. Compose two real reader frames
// here to exercise the stack discipline with a non-default caller bank.
func TestNestedSwitch(t *testing.T) {
	c := compiler{bankShadow: staticStart, static: staticStart + 1}
	c.code = make([]byte, codeStart)
	c.trap = c.label()
	main, outer, inner := c.label(), c.label(), c.label()
	c.startup(main, nil)
	c.bind(main)
	c.word(loadHL, 0x4000)
	c.emit(pushHL)
	c.branch(call, outer)
	c.emit(popHL, 0xc9)
	c.bind(outer)
	c.prologue(0)
	c.selectAsset(4)
	c.word(loadHL, 0x4005)
	c.emit(pushHL)
	c.branch(call, inner)
	c.emit(0x7d) // LD A,L
	c.word(0x32, staticStart+3)
	c.emit(popHL)
	c.emit(0x3a, 0, 0x80)
	c.word(0x32, staticStart+1)
	c.word(0x3a, staticStart)
	c.word(0x32, staticStart+2)
	c.restoreBank()
	c.epilogue()
	c.bind(inner)
	c.assetWord(true)
	code, err := c.resolve()
	if err != nil {
		t.Fatal(err)
	}
	image := make([]byte, 4*bankSize)
	copy(image, code)
	copy(image[bankSize:], []byte{3, 0, 0, 2, 0, 2, 0, 0, 2, 0})
	image[2*bankSize] = 22
	image[3*bankSize] = 33
	cart, err := cartridge.Load(image)
	if err != nil {
		t.Fatal(err)
	}
	mem, err := bus.NewSystem(cart, nil)
	if err != nil {
		t.Fatal(err)
	}
	cpu := z80.NewCPU(mem, mem)
	for n := 0; n < 500 && !cpu.Halted; n++ {
		cpu.Step()
	}
	if mem.Read(staticStart+3) != 22 {
		t.Fatal("inner reader missed bank 2")
	}
	if !cpu.Halted || cpu.SP != stackTop || mem.Read(staticStart+1) != 33 || mem.Read(staticStart+2) != 3 || mem.Read(0x8000) != 22 || mem.Read(staticStart) != 2 {
		t.Fatal("nested reader failed to restore both mappings")
	}
}

func TestBankedInitialRAM(t *testing.T) {
	// The first record leaves 30 bytes: too little for the 35-byte image.
	// A second large record forces inline startup despite 60 bytes free in total.
	art := Asset{Name: "Art", Kind: "tiles", Data: bytes.Repeat([]byte{0x42}, 511*32)}
	dense := "var data = [16]uint16{255,0,256,4,5,6,7,8,9,10,11,12,13,14,15,0xabcd}"
	want := []byte{255, 0, 0, 0, 0, 1, 4, 0, 5, 0, 6, 0, 7, 0, 8, 0, 9, 0, 10, 0, 11, 0, 12, 0, 13, 0, 14, 0, 15, 0, 0xcd, 0xab, 1, 0, 2}
	for _, tc := range []struct {
		name, decl        string
		secondTiles, free int
		want              []byte
	}{
		{"switched", dense, 1, bankSize - 34 - len(want), want},
		{"fragmented", dense, 511, 30, want},
		{"sparse", "var data = [16]uint16{255}", 1, bankSize - 34, []byte{0: 255, 32: 1, 34: 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := sourceFile(t, tc.decl+"; var ready = true; func main() {}")
			second := Asset{Name: "More", Kind: "tiles", Data: make([]byte, tc.secondTiles*32)}
			fixed, banks, usage, err := CompileBanked([]string{path}, 64, art, second)
			if err != nil {
				t.Fatal(err)
			}
			if usage.StaticRAMBytes != len(tc.want) || usage.BankFreeBytes[0] != 30 || usage.BankFreeBytes[1] != tc.free || usage.DirectoryBytes != 10 {
				t.Fatalf("unexpected layout: %v, RAM %d", usage, usage.StaticRAMBytes)
			}
			image := make([]byte, 4*bankSize)
			copy(image, fixed)
			copy(image[2*bankSize:], banks)
			cart, err := cartridge.Load(image)
			if err != nil {
				t.Fatal(err)
			}
			mem, err := bus.NewSystem(cart, nil)
			if err != nil {
				t.Fatal(err)
			}
			cpu := z80.NewCPU(mem, mem)
			for boot := range 2 {
				if boot != 0 {
					cpu.Reset()
					mem.Write(0xffff, 3)
					for i := range tc.want {
						mem.Write(staticStart+uint16(i), 0xaa)
					}
				}
				for steps := 0; steps < 1000 && !cpu.Halted; steps++ {
					cpu.Step()
				}
				if !cpu.Halted || mem.Read(0x8002) != 0x42 {
					t.Fatalf("boot %d: main did not return with bank 2 mapped", boot)
				}
				for i, v := range tc.want {
					if got := mem.Read(staticStart + uint16(i)); got != v {
						t.Fatalf("boot %d: RAM byte %d = %x, want %x", boot, i, got, v)
					}
				}
			}
		})
	}
}

// The middle room differs in just one flag. In the word case that
// difference is entirely in the high byte.
func TestBankedSharedEnvironments(t *testing.T) {
	path := sourceFile(t, `import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main(){
 sms.SetBackgroundTile(0,0,sms.EnvironmentFlags(Garden,767))
 sms.SetBackgroundTile(0,1,sms.EnvironmentFlags(Orchard,767))
 sms.SetBackgroundTile(0,2,sms.EnvironmentFlags(Loft,767))
}`)
	grid := make([]byte, 1536)
	grid[1534] = 1
	for _, flag := range []uint16{2, 257} {
		other := bytes.Clone(grid)
		other[1534], other[1535] = byte(flag), byte(flag>>8)
		fixed, _, usage, err := CompileBanked([]string{path}, 64,
			Asset{Name: "Garden", Kind: "environment", Data: grid},
			Asset{Name: "Orchard", Kind: "environment", Data: other},
			Asset{Name: "Loft", Kind: "environment", Data: bytes.Clone(grid)})
		if err != nil {
			t.Fatal(err)
		}
		wantBytes := 2 * 768
		if flag > 255 {
			wantBytes *= 2
		}
		if usage.AssetBytes != wantBytes {
			t.Fatalf("flag %d: %v, want %d resident bytes", flag, usage, wantBytes)
		}
		image := make([]byte, 4*bankSize)
		copy(image, fixed)
		cart, err := cartridge.Load(image)
		if err != nil {
			t.Fatal(err)
		}
		ports := &bankPorts{}
		mem, err := bus.NewSystem(cart, ports)
		if err != nil {
			t.Fatal(err)
		}
		cpu := z80.NewCPU(mem, mem)
		for step := 0; step < 2000 && !cpu.Halted; step++ {
			cpu.Step()
		}
		if !cpu.Halted || !bytes.Equal(ports.data, []byte{1, 0, byte(flag), byte(flag >> 8), 1, 0}) {
			t.Fatalf("flag %d: background writes %x", flag, ports.data)
		}
	}
}

// Leave the mixer idle while a tile upload temporarily maps bank 3.
// Its next note and cue must both read from the restored bank 2.
func TestBankedTrackOverflow(t *testing.T) {
	path := sourceFile(t, `import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main() {
 sms.StartMusic(Theme)
 sms.StepAudio()
 sms.UploadTile(0, Art, 0)
 sms.PlayCue(Pop)
 sms.StepAudio()
 sms.StepAudio()
}`)
	theme := Asset{Name: "Theme", Kind: "psg", Data: []byte{1, 3, 0x81, 2, 0x93, 1, 3, 0x84, 5, 0x96, 0}}
	pop := Asset{Name: "Pop", Kind: "psg", Data: []byte{1, 3, 0xa7, 8, 0xb9, 0}}
	art := Asset{Name: "Art", Kind: "tiles", Data: bytes.Repeat([]byte{0x55}, 511*32)}
	padding := Asset{Name: "Table", Kind: "actorlib"}
	build := func() ([]byte, Usage) {
		t.Helper()
		fixed, data, u, err := CompileBanked([]string{path}, 64, art, theme, pop, padding)
		if err != nil {
			t.Fatal(err)
		}
		image := make([]byte, 64*1024)
		copy(image, fixed)
		copy(image[2*bankSize:], data)
		return image, u
	}
	resident, base := build()
	if resident[0x8002] != 0x55 {
		t.Fatal("a fitting project moved its graphics")
	}
	padding.Data = make([]byte, base.RemainingBytes()+1)
	image, u := build()
	const tracks = 3*recordSize + 2
	if u.RemainingBytes() != tracks-1 || u.BankFreeBytes[0] != bankSize-tracks || image[0xc002] != 0x55 {
		t.Fatalf("wrong fallback layout: %s", u)
	}
	trace := func(image []byte) []byte {
		t.Helper()
		cart, err := cartridge.Load(image)
		if err != nil {
			t.Fatal(err)
		}
		ports := new(mixerPorts)
		mem, err := bus.NewSystem(cart, ports)
		if err != nil {
			t.Fatal(err)
		}
		cpu := z80.NewCPU(mem, mem)
		for i := 0; i < 30000 && !cpu.Halted; i++ {
			cpu.Step()
		}
		if !cpu.Halted || mem.Read(0xffff) != 2 || !bytes.Equal(ports.data, art.Data[:32]) {
			t.Fatal("graphics read failed to restore bank 2")
		}
		return ports.psg
	}
	want, got := trace(resident), trace(image)
	if !bytes.Equal(got, want) || !bytes.Contains(got, []byte{0x84, 5, 0x96, 0xa7, 8, 0xb9}) {
		t.Fatalf("banked mixer %x, resident %x", got, want)
	}
	// Overfull tracks must not spill into another bank or hide the
	// original fixed-region error.
	theme.Data = append(bytes.Repeat([]byte{1, 3, 0x81, 2, 0x93}, bankSize/recordSize+1), 0)
	if _, _, _, err := CompileBanked([]string{path}, 64, art, theme, pop, padding); err == nil || !strings.Contains(err.Error(), "fixed ROM exceeds") {
		t.Fatalf("oversized track bundle: %v", err)
	}
}

type mixerPorts struct {
	bankPorts
	psg []byte
}

func (p *mixerPorts) WritePort(port, value byte) {
	if port == psgPort {
		p.psg = append(p.psg, value)
	}
	p.bankPorts.WritePort(port, value)
}
