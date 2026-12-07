package emulator

import (
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/audio"
)

func TestROMMachineRoutesEveryPSGWriteMirrorAndCounterReadMirror(t *testing.T) {
	config := DefaultConfig()
	config.AudioSampleRateHz = 1_000_000
	machine, err := NewROMMachine(config, make([]byte, 8*1024))
	if err != nil {
		t.Fatal(err)
	}

	var reference []int16
	for address := 0x40; address <= 0x7F; address++ {
		machine.Reset()
		machine.system.WritePort(0x40, 0x90)
		machine.system.WritePort(uint8(address), 0x82)
		for step := 0; step < 100; step++ {
			if _, err := machine.Step(); err != nil {
				t.Fatalf("Step %d at port $%02X: %v", step, address, err)
			}
		}
		batch := machine.DrainAudio()
		if address == 0x40 {
			reference = batch.Samples
		} else if !reflect.DeepEqual(reference, batch.Samples) {
			t.Errorf("write at $%02X produced audio different from $40", address)
		}
	}

	machine.system.WritePort(0x7F, 0x9E)
	for address := 0x40; address <= 0x7F; address++ {
		want := machine.video.ReadVCounter()
		if address&1 != 0 {
			want = machine.video.ReadHCounter()
		}
		if got := machine.system.ReadPort(uint8(address)); got != want {
			t.Errorf("read at $%02X = $%02X, want counter $%02X", address, got, want)
		}
	}
}

func TestROMMachinePSGWriteTakesEffectBeforeInstructionTickAdvance(t *testing.T) {
	config := DefaultConfig()
	config.AudioSampleRateHz = 1_000_000
	rom := make([]byte, 8*1024)
	copy(rom, []byte{
		0x3E, 0x90, // LD A,$90: tone 0, maximum volume
		0xD3, 0x40, // OUT ($40),A
		0x3E, 0x82, // LD A,$82: tone 0, period 2
		0xD3, 0x7F, // OUT ($7F),A
	})
	machine, err := NewROMMachine(config, rom)
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 8; index++ {
		if _, err := machine.Step(); err != nil {
			t.Fatalf("Step %d: %v", index, err)
		}
	}
	if machine.Now() != 156 {
		t.Fatalf("after eight instruction steps time = %d, want 156", machine.Now())
	}
	batch := machine.DrainAudio()
	if len(batch.Samples) == 0 || batch.Samples[len(batch.Samples)-1] >= 0 {
		t.Fatalf("last sample after the CPU write and tone transition = %v; want a low output", batch.Samples)
	}
}

func TestROMMachineAdvancesAndDrainsAudioWithoutAdvancingTime(t *testing.T) {
	config := DefaultConfig()
	config.AudioSampleRateHz = 1_000_000
	machine, err := NewROMMachine(config, make([]byte, 8*1024))
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 100; index++ {
		if _, err := machine.Step(); err != nil {
			t.Fatalf("Step %d: %v", index, err)
		}
	}
	beforeDrain := machine.Now()
	batch := machine.DrainAudio()
	wantSamples := int(beforeDrain * Tick(config.AudioSampleRateHz) / Tick(NTSCClockHz))
	if batch.SampleRateHz != config.AudioSampleRateHz || batch.Format != audio.SampleFormatSignedPCM16 || len(batch.Samples) != wantSamples {
		t.Fatalf("machine audio batch = rate %d format %d samples %d, want rate %d signed PCM16 samples %d", batch.SampleRateHz, batch.Format, len(batch.Samples), config.AudioSampleRateHz, wantSamples)
	}
	if machine.Now() != beforeDrain {
		t.Fatalf("DrainAudio advanced machine time from %d to %d", beforeDrain, machine.Now())
	}
	if empty := machine.DrainAudio(); empty.SampleRateHz != config.AudioSampleRateHz || empty.Format != audio.SampleFormatSignedPCM16 || len(empty.Samples) != 0 {
		t.Fatalf("empty machine batch = %+v", empty)
	}
}

func TestROMMachineResetReplayReproducesAudio(t *testing.T) {
	rom := make([]byte, 8*1024)
	copy(rom, []byte{
		0x3E, 0x90, // LD A,$90: tone 0 maximum volume
		0xD3, 0x40, // OUT ($40),A
		0x3E, 0x82, // LD A,$82: tone 0 period 2
		0xD3, 0x7F, // OUT ($7F),A
	})
	machine, err := NewROMMachine(DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	run := func() audio.Batch {
		for index := 0; index < 500; index++ {
			if _, err := machine.Step(); err != nil {
				t.Fatalf("Step %d: %v", index, err)
			}
		}
		return machine.DrainAudio()
	}
	first := run()
	machine.Reset()
	if machine.Now() != 0 {
		t.Fatalf("reset did not clear machine time: %d", machine.Now())
	}
	if pending := machine.DrainAudio(); pending.SampleRateHz != DefaultAudioSampleRate || pending.Format != audio.SampleFormatSignedPCM16 || len(pending.Samples) != 0 {
		t.Fatalf("reset did not clear queued audio: %+v", pending)
	}
	second := run()
	if !reflect.DeepEqual(first, second) {
		t.Fatal("machine reset/replay produced different audio batches")
	}
}
