package bus

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/cartridge"
	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
)

type fakePorts struct {
	readPort  uint8
	readValue uint8
	reads     int
	writePort uint8
	writeData uint8
	writes    int
}

func (ports *fakePorts) ReadPort(port uint8) uint8 {
	ports.readPort = port
	ports.reads++
	return ports.readValue
}

func (ports *fakePorts) WritePort(port uint8, value uint8) {
	ports.writePort = port
	ports.writeData = value
	ports.writes++
}

func TestSystemRoutesMemoryAndIOTrafficSeparately(t *testing.T) {
	ports := &fakePorts{readValue: 0x6A}
	system := newTestSystem(t, ports)

	if got := system.Read(0x4000); got != 1 {
		t.Fatalf("Read($4000) = %d, want cartridge bank marker 1", got)
	}
	system.Write(0xC000, 0x42)
	if got := system.Read(0xE000); got != 0x42 {
		t.Fatalf("Read($E000) = %#02x, want mirrored RAM value $42", got)
	}

	if got := system.ReadPort(0x3E); got != 0x6A {
		t.Fatalf("ReadPort($3E) = %#02x, want fake port value $6A", got)
	}
	system.WritePort(0x7F, 0x93)
	if ports.reads != 1 || ports.readPort != 0x3E || ports.writes != 1 || ports.writePort != 0x7F || ports.writeData != 0x93 {
		t.Fatalf("port traffic = %+v, want the two explicit port operations", ports)
	}

	system.Write(0xFFFD, 3)
	if ports.reads != 1 || ports.writes != 1 {
		t.Fatalf("memory-mapped mapper write reached I/O handler: %+v", ports)
	}
}

func TestMapperWritesOverlapMirroredRAM(t *testing.T) {
	system := newTestSystem(t, nil)
	for _, write := range []struct {
		address uint16
		value   byte
	}{
		{0xFFFC, 0xA1},
		{0xFFFD, 3},
		{0xFFFE, 2},
		{0xFFFF, 1},
	} {
		system.Write(write.address, write.value)
		if got := system.Read(write.address); got != write.value {
			t.Errorf("Read(%#04x) = %#02x after write, want RAM value %#02x", write.address, got, write.value)
		}
	}
	if got := system.Read(0x0400); got != 3 {
		t.Errorf("slot 0 bank after $FFFD write = %d, want 3", got)
	}
	if got := system.Read(0x4000); got != 2 {
		t.Errorf("slot 1 bank after $FFFE write = %d, want 2", got)
	}
	if got := system.Read(0x8000); got != 1 {
		t.Errorf("slot 2 bank after $FFFF write = %d, want 1", got)
	}
	if got := system.Read(0x03FF); got != 0 {
		t.Errorf("slot 0 fixed byte changed after bank write: got %d, want 0", got)
	}
}

func TestSystemResetRestoresMappingAndClearsRAM(t *testing.T) {
	system := newTestSystem(t, nil)
	system.Write(0xFFFD, 3)
	system.Write(0xC000, 0x55)
	system.Reset()

	for _, check := range []struct {
		address uint16
		want    byte
	}{{0x0400, 0}, {0x4000, 1}, {0x8000, 2}, {0xC000, 0}, {0xE000, 0}} {
		if got := system.Read(check.address); got != check.want {
			t.Errorf("Read(%#04x) after reset = %#02x, want %#02x", check.address, got, check.want)
		}
	}
}

func TestSystemWithoutPortHandlerIsDeterministic(t *testing.T) {
	system := newTestSystem(t, nil)
	if got := system.ReadPort(0x3E); got != 0xFF {
		t.Fatalf("ReadPort($3E) = %#02x, want deterministic $FF", got)
	}
	system.WritePort(0x3E, 0)
}

func newTestSystem(t *testing.T, ports z80.IO) *System {
	t.Helper()
	image := make([]byte, 4*16*1024)
	for bank := 0; bank < 4; bank++ {
		start := bank * 16 * 1024
		for index := start; index < start+16*1024; index++ {
			image[index] = byte(bank)
		}
	}
	cart, err := cartridge.Load(image)
	if err != nil {
		t.Fatal(err)
	}
	system, err := NewSystem(cart, ports)
	if err != nil {
		t.Fatal(err)
	}
	return system
}
