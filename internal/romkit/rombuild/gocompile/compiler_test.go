package gocompile

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/bus"
	"github.com/marciodojr/mastersystem-design/internal/cartridge"
	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
)

func TestEmittedVectorsAndAbsoluteTargets(t *testing.T) {
	image, err := Compile([]string{sourceFile(t, "func main() {}")})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(image[:7], []byte{0xf3, 0x31, 0xf0, 0xdf, 0xc3, 0x00, 0x01}) ||
		!bytes.Equal(image[0x38:0x3a], []byte{0xed, 0x4d}) ||
		!bytes.Equal(image[0x66:0x68], []byte{0xed, 0x45}) {
		t.Fatalf("incorrect vector bytes: %x", image[:0x68])
	}
	e := emitter{}
	target := e.label()
	e.branch(call, target)
	e.branch(jumpZ, target)
	e.code = append(e.code, make([]byte, 0x1234-len(e.code))...)
	e.bind(target)
	e.emit(0xc9)
	linked, err := e.resolve()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(linked[:6], []byte{0xcd, 0x34, 0x12, 0xca, 0x34, 0x12}) {
		t.Fatalf("incorrect absolute branch bytes: %x", linked[:6])
	}
	var frame emitter
	frame.prologue(0)
	frame.epilogue()
	want := []byte{0xdd, 0xe5, 0xdd, 0x21, 0, 0, 0xdd, 0x39, 0xdd, 0xf9, 0xdd, 0xe1, 0xc9}
	if !bytes.Equal(frame.code, want) {
		t.Fatalf("incorrect frame bytes: %x, want %x", frame.code, want)
	}
}

func TestRejectUnsupportedPrograms(t *testing.T) {
	for _, test := range []struct {
		name, source, message string
	}{
		{"import", "import \"fmt\"\nfunc main(){ fmt.Println(0) }", "unsupported import"},
		{"default int", "func main(){ value := 1; _ = value }", "unsupported local"},
		{"constant overflow", "var v = uint8(256); func main(){}", "overflows"},
		{"constant bounds", "var a [2]uint8; func main(){ a[2] = 1 }", "out of bounds"},
		{"unsupported statement", "func main(){ go main() }", "unsupported statement"},
		{"nonconstant init", "var v = f(); func f() uint8 { return 1 }; func main(){}", "expected a representable"},
		{"type", "type value uint8; func main(){}", "unsupported declaration"},
		{"recursion", "func f(){main()}; func main(){f()}", "recursive calls"},
		{"static overflow", "var a [2048]uint8; var b uint8; func main(){}", "static RAM"},
		{"header overlaps stack", `import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main(){var a [1700]uint8; a[0] = 1; sms.ResetHeader()}`, "stack needs"},
		{"expanded header overlaps stack", `import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main(){var a [1500]uint8; a[0] = 1; sms.AddHeaderTiles(64,96)}`, "stack needs"},
		{"stack overflow", "func f(){ var b [500]uint8; b[0] = 1 }; func main(){var a [1600]uint8; a[0] = 1; f()}", "stack needs"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := Compile([]string{sourceFile(t, test.source)})
			if err == nil || !strings.Contains(err.Error(), "main.go:") || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("got %v, want a source-located %q diagnostic", err, test.message)
			}
		})
	}
}

func TestRejectROMOverflow(t *testing.T) {
	source := "var v uint8; func main() { " + strings.Repeat("v++;\n", 8500) + "}"
	_, err := Compile([]string{sourceFile(t, source)})
	if err == nil || !strings.Contains(err.Error(), "ROM payload") {
		t.Fatalf("got %v, want ROM overflow", err)
	}
}

func sourceFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(path, []byte("package main\n"+body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestUsageReportsRAMSeparately(t *testing.T) {
	path := sourceFile(t, "var flags [3]uint8; func visit(){}; func main(){visit()}")
	image, usage, err := CompileWithUsage([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	// Three two-byte scalar slots. Two return addresses, two saved IX registers and two bytes for NMI.
	if usage.StaticRAMBytes != 6 || usage.StackBudgetBytes != 10 || usage.CodeBytes != len(image) || usage.AssetBytes != 0 {
		t.Fatalf("unexpected RAM or ROM accounting: static %d stack %d %v", usage.StaticRAMBytes, usage.StackBudgetBytes, usage)
	}
}

func TestScrollHeaderStackBudget(t *testing.T) {
	path := sourceFile(t, `import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main() { sms.ScrollHeader(0, 27) }`)
	_, usage, err := CompileWithUsage([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	// Main and ScrollHeader save IX and a return address each. Include
	// both arguments, the three-row buffer, and NMI headroom.
	if want := 8 + 4 + 192 + 2; usage.StackBudgetBytes != want {
		t.Fatalf("scroll stack budget = %d, want %d", usage.StackBudgetBytes, want)
	}
}

func TestCompactGlobalInitializers(t *testing.T) {
	image, err := Compile([]string{sourceFile(t, "var table = [3]uint16{255, 0, 256}; var ready = true; func main() {}")})
	if err != nil {
		t.Fatal(err)
	}
	// The zero slot needs no store. Both byte and word stores retain
	// two-byte spacing, including the boolean after the array.
	want := []byte{
		0x3e, 0xff, 0x32, 0x00, 0xc0,
		loadHL, 0x00, 0x01, 0x22, 0x04, 0xc0,
		0x3e, 0x01, 0x32, 0x06, 0xc0,
	}
	if !bytes.Contains(image, want) {
		t.Fatal("unexpected stores for mixed-width initial values")
	}

	// On a warm start the omitted bytes must not retain old RAM.
	rom := make([]byte, 2*bankSize)
	copy(rom, image)
	cart, err := cartridge.Load(rom)
	if err != nil {
		t.Fatal(err)
	}
	mem, err := bus.NewSystem(cart, nil)
	if err != nil {
		t.Fatal(err)
	}
	values := []byte{255, 0, 0, 0, 0, 1, 1, 0}
	for i := range values {
		mem.Write(staticStart+uint16(i), 0xaa)
	}
	cpu := z80.NewCPU(mem, mem)
	for n := 0; n < 500 && !cpu.Halted; n++ {
		cpu.Step()
	}
	if !cpu.Halted {
		t.Fatal("main did not return")
	}
	for i, v := range values {
		if got := mem.Read(staticStart + uint16(i)); got != v {
			t.Fatalf("static byte %d = %d, want %d", i, got, v)
		}
	}
}

func TestCompactScalarOperands(t *testing.T) {
	image, err := Compile([]string{sourceFile(t, `
var n uint16
func draw(x, y uint16) { n = x - y }
func main() { draw(0x1234, n+0x5678) }
`)})
	if err != nil {
		t.Fatal(err)
	}
	// The second argument is evaluated first with its constant in DE.
	// Neither a stack reservation nor a temporary left operand is needed.
	want := []byte{0x2a, 0, 0xc0, loadDE, 0x78, 0x56, 0x19, pushHL, loadHL, 0x34, 0x12, pushHL, call}
	if !bytes.Contains(image, want) {
		t.Fatal("missing direct argument pushes with immediate right operand")
	}
}

func TestByteComparisonImmediate(t *testing.T) {
	image, err := Compile([]string{sourceFile(t, "var n uint8; func main(){if n < 255 { n++ }}")})
	if err != nil {
		t.Fatal(err)
	}
	// LD HL,($c000); LD A,L; CP $ff; JP NC,after
	if !bytes.Contains(image, []byte{0x2a, 0, 0xc0, 0x7d, 0xfe, 0xff, jumpNC}) {
		t.Fatal("missing unsigned byte comparison with immediate operand")
	}
}

func runScalarProgram(t *testing.T, image []byte) *bus.System {
	t.Helper()
	rom := make([]byte, 2*bankSize)
	copy(rom, image)
	cart, err := cartridge.Load(rom)
	if err != nil {
		t.Fatal(err)
	}
	mem, err := bus.NewSystem(cart, nil)
	if err != nil {
		t.Fatal(err)
	}
	cpu := z80.NewCPU(mem, mem)
	for i := 0; i < 3000 && !cpu.Halted; i++ {
		cpu.Step()
	}
	if !cpu.Halted {
		t.Fatal("main did not return")
	}
	return mem
}

func TestIndexedLocalStoresAndByteWrap(t *testing.T) {
	image, err := Compile([]string{sourceFile(t, `
var answer uint16
var wrap [2]uint8
func inc(v uint16) uint16 { return v+1 }
func store(n uint16) uint16 {
	var padding [63]uint8
	v := inc(n)
	other := inc(v)
	padding[62]--
	n = inc(other)
	wrap[1] = padding[62]
	return n
}
func main(){
	wrap[0]--
	wrap[0]++
	answer = store(0x12fe) + uint16(wrap[0])
}
`)})
	if err != nil {
		t.Fatal(err)
	}
	// v straddles the first two accessible bytes. The next word must
	// use a computed address instead of wrapping the IX displacement.
	if !bytes.Contains(image, []byte{0xdd, 0x75, 0x80, 0xdd, 0x74, 0x81}) {
		t.Fatal("missing indexed store at IX-128")
	}
	mem := runScalarProgram(t, image)
	for i, want := range []byte{1, 0x13, 0, 0, 255, 0} {
		if got := mem.Read(staticStart + uint16(i)); got != want {
			t.Fatalf("static byte %d = %d, want %d", i, got, want)
		}
	}
}

func TestImmediateArithmetic(t *testing.T) {
	image, err := Compile([]string{sourceFile(t, `
var start uint8 = 250
var count uint16 = 1
var mask uint16 = 0x1234
var results [10]uint16
func main() {
	x:=start
	x++
	results[0]=uint16(x+10)
	x--
	results[1]=uint16(x-251)
	results[2]=uint16(x&15)
	results[3]=uint16(x|5)
	results[4]=uint16(x^15)
	results[5]=uint16(x&^3)
	results[6]=count-2
	results[7]=count+mask
	if x>249 && x<=250 {results[8]=count+1}
	if x>250 || x<=249 {results[9]=1}
}
`)})
	if err != nil {
		t.Fatal(err)
	}
	mem := runScalarProgram(t, image)
	for i, want := range []uint16{5, 255, 10, 255, 245, 248, 65535, 0x1235, 2, 0} {
		addr := uint16(staticStart + 6 + 2*i)
		got := uint16(mem.Read(addr)) | uint16(mem.Read(addr+1))<<8
		if got != want {
			t.Errorf("results[%d] = %d, want %d", i, got, want)
		}
	}
}
