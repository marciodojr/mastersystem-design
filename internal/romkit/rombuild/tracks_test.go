package rombuild_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/bus"
	"github.com/marciodojr/mastersystem-design/internal/cartridge"
	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild/gocompile"
)

type trackBus struct {
	memory                 [65536]byte
	writes                 [][]byte
	controls               []byte
	videoWrites, transfers int
}

func (b *trackBus) Read(a uint16) byte     { return b.memory[a] }
func (b *trackBus) Write(a uint16, v byte) { b.memory[a] = v }
func (b *trackBus) ReadPort(port byte) byte {
	if port == 0xbe {
		return 0 // Blank tile data on the audio-only bus.
	}
	// A ready VBlank separates successive updates in these driver-only ROMs.
	if port == 0xdc {
		if len(b.writes) < len(b.controls) {
			return b.controls[len(b.writes)]
		}
		switch n := len(b.writes); {
		case n >= 101 && n <= 140:
			return 0xfe
		case n >= 170 && n <= 209:
			return 0xfd
		default:
			return 0xff
		}
	}
	if port == 0xbf {
		b.videoWrites = 0
		b.writes = append(b.writes, nil)
	}
	return 0x80
}
func (b *trackBus) WritePort(port, v byte) {
	if port == 0xbe {
		b.videoWrites++
		if b.videoWrites == 32*24*2 {
			b.transfers++
		}
	}
	if port == 0x7f && len(b.writes) > 0 {
		i := len(b.writes) - 1
		b.writes[i] = append(b.writes[i], v)
	}
}

func traceTracks(t *testing.T, body string, assets ...gocompile.Asset) [][]byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "main.go")
	source := `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main(){` + body + "}"
	if err := os.WriteFile(path, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	rom, err := gocompile.Compile([]string{path}, assets...)
	if err != nil {
		t.Fatal(err)
	}
	b := new(trackBus)
	copy(b.memory[:], rom)
	cpu := z80.NewCPU(b, b)
	var start, worst uint64
	for i := 0; i < 2000000; i++ {
		before := len(b.writes)
		ticks := cpu.Step().TotalTStates
		if before != len(b.writes) || cpu.Halted {
			if before != 0 {
				worst = max(worst, ticks-start)
			}
			start = ticks
		}
		if cpu.Halted {
			t.Logf("slowest update interval including harness: %d T-states", worst)
			if worst >= 59736 {
				t.Fatal("audio exceeded NTSC frame budget")
			}
			return b.writes
		}
	}
	t.Fatal("track program did not finish")
	return nil
}

func TestTrackPriorityAndResume(t *testing.T) {
	assets := []gocompile.Asset{
		{Name: "Song", Kind: "psg", Data: []byte{2, 11, 0x81, 4, 0x92, 0xa2, 5, 0xb3, 0xc3, 6, 0xd4, 0xe7, 0xf6, 2, 3, 0xc8, 7, 0xd5, 0}},
		{Name: "Water", Kind: "psg", Data: []byte{1, 2, 0xe5, 0xf8, 0}},
		{Name: "Bell", Kind: "psg", Data: []byte{3, 3, 0xca, 8, 0xd2, 0}},
	}
	const template = `sms.StartMusic(Song)
 for n:=uint8(0);n<10;n++{
  sms.WaitVBlank()
  EDIT
  sms.StepAudio()
 }`
	clean := traceTracks(t, strings.ReplaceAll(template, "EDIT", ""), assets...)
	mixed := traceTracks(t, strings.ReplaceAll(template, "EDIT", `
  if n==1 {sms.StartAmbience(Water);sms.SetAmbienceAttenuation(2)}
  if n==3 {sms.PlayCue(Bell)}
  if n==5 {sms.StopAmbience()}
  if n==8 {sms.SetMusicAttenuation(14)}
  if n==9 {sms.SetMusicAttenuation(0)}`), assets...)
	if len(clean) != 10 || len(mixed) != 10 {
		t.Fatal("wrong update count")
	}
	for i, w := range mixed {
		if len(w) < 10 || len(clean[i]) < 10 {
			t.Fatalf("missing writes on frame %d: %x", i, w)
		}
		if i != 8 && !bytes.Equal(w[:6], clean[i][:6]) {
			t.Fatalf("melody drift on frame %d: %x", i, w)
		}
		if i >= 3 && i <= 5 && !bytes.Equal(w[6:9], []byte{0xca, 8, 0xd2}) {
			t.Fatalf("lost cue: %x", w)
		}
		if i >= 1 && i < 5 && w[len(w)-1] != 0xfa {
			t.Fatalf("wrong water fade: %x", w)
		}
		if (i == 0 || i == 1 || i == 6) != (len(w) == 11) {
			t.Fatalf("noise reseed on wrong frame %d: %x", i, w)
		}
	}
	if !bytes.Equal(mixed[5][9:], []byte{0xff}) || !bytes.Equal(mixed[6][6:], []byte{0xc8, 7, 0xd5, 0xe7, 0xf6}) {
		t.Fatalf("dependent noise or divider not restored: %x", mixed)
	}
	if !bytes.Equal(mixed[8], []byte{0x81, 4, 0x9f, 0xa2, 5, 0xbf, 0xc3, 6, 0xdf, 0xff}) || !bytes.Equal(mixed[9], clean[9]) {
		t.Fatal("music fade failed")
	}
}

func TestVillageAudioLoop(t *testing.T) {
	project, err := rombuild.ReadProject(filepath.Join(filepath.Dir(mode4Example), "grimoires", workspaceFilename))
	if err != nil {
		t.Fatal(err)
	}
	var assets []gocompile.Asset
	for _, asset := range project.Assets {
		if asset.Type != "psg" {
			continue
		}
		for _, effect := range project.Sound.Effects {
			if project.Effects[asset.Name] != effect.Name {
				continue
			}
			data, err := effect.Project().Encode()
			if err != nil {
				t.Fatal(err)
			}
			assets = append(assets, gocompile.Asset{Name: asset.Name, Kind: "psg", Data: data})
		}
	}
	// Overlay a 36-frame page cue across the 576-frame village loop.
	const program = `sms.StartMusic(VillageTheme)
 for n:=uint16(0);n<608;n++{
  sms.WaitVBlank()
  EDIT
  sms.StepAudio()
 }`
	clean := traceTracks(t, strings.ReplaceAll(program, "EDIT", ""), assets...)
	mix := traceTracks(t, strings.ReplaceAll(program, "EDIT", `
 if n==540{sms.StartAmbience(Fountain)}
 if n==560{sms.PlayCue(PageChime)}
 if n==600{sms.StopAmbience()}`), assets...)
	if len(clean) != 608 || len(mix) != 608 {
		t.Fatal("incomplete playback")
	}
	for n, w := range mix {
		if len(w) < 10 || len(clean[n]) != 10 {
			t.Fatalf("frame %d incomplete: %x", n, w)
		}
		if n >= 576 && !bytes.Equal(clean[n], clean[n-576]) {
			t.Fatalf("loop drift at %d", n)
		}
		if !bytes.Equal(w[:6], clean[n][:6]) {
			t.Fatalf("melody or bass changed at %d", n)
		}
		cue := n >= 560 && n < 596
		if !cue && !bytes.Equal(w[6:9], clean[n][6:9]) {
			t.Fatalf("harmony drift at %d", n)
		}
		if n == 560 && bytes.Equal(w[6:9], clean[n][6:9]) {
			t.Fatal("missing chime")
		}
		if (w[len(w)-1] != 0xff) != (n >= 540 && n < 600) {
			t.Fatalf("water at %d: %x", n, w)
		}
	}
}

// Use the cartridge mapper for complete ROMs, including banked builds.
func (b *trackBus) machine(t *testing.T, rom []byte) *z80.CPU {
	t.Helper()
	cart, err := cartridge.Load(rom)
	if err != nil {
		t.Fatal(err)
	}
	system, err := bus.NewSystem(cart, b)
	if err != nil {
		t.Fatal(err)
	}
	return z80.NewCPU(system, system)
}

// Walk north from spawn, wait at the fountain, then retrace the route.
func checkFountainAudio(t *testing.T, rom []byte) {
	t.Helper()
	b := new(trackBus)
	cpu := b.machine(t, rom)
	var start, worst uint64
	for i := 0; i < 3000000; i++ {
		n := len(b.writes)
		ticks := cpu.Step().TotalTStates
		if n == len(b.writes) {
			continue
		}
		if n > 20 {
			worst = max(worst, ticks-start)
			w := b.writes[n-1]
			if len(w) < 10 || w[len(w)-1]>>4 != 15 {
				t.Fatalf("frame %d: missing PSG update %x", n, w)
			}
			muted := w[len(w)-1] == 0xff
			if (n < 100 || n > 220) && !muted || n >= 155 && n < 170 && muted {
				t.Fatalf("frame %d: unexpected water level %x", n, w)
			}
		}
		start = ticks
		if n == 240 {
			t.Logf("longest village update: %d T-states", worst)
			if worst >= 59736 {
				t.Fatal("village exceeded frame budget")
			}
			return
		}
	}
	t.Fatal("village trace timed out")
}

// Compare the pickup and spell cues against an uninterrupted score. Use active-low
// controller bytes on port DC and one ready VBlank per game loop.
func checkPageAudio(t *testing.T, rom []byte, project rombuild.Manifest) {
	t.Helper()
	const (
		up    = 0xfe
		down  = 0xfd
		left  = 0xfb
		right = 0xf7
		talk  = 0xef
		cast  = 0xdf
		idle  = 0xff
	)
	buttons := bytes.Repeat([]byte{idle}, 60)
	hold := func(key byte, n int) {
		buttons = append(buttons, bytes.Repeat([]byte{key}, n)...)
		buttons = append(buttons, idle, idle, idle, idle)
	}
	hold(up, 32)
	hold(left, 8)
	hold(up, 40)
	hold(right, 16)
	hold(up, 8)
	for range 3 {
		hold(talk, 20)
	}
	hold(left, 16)
	hold(down, 24)
	hold(left, 48)
	hold(up, 8)
	beforePickup := len(buttons)
	hold(cast, 1) // Light is unavailable before recovery.
	pickup := len(buttons)
	hold(talk, 45)
	hold(talk, 20)
	hold(talk, 20)
	hold(talk, 45) // Try to collect again after both panels close.
	firstCast := len(buttons)
	buttons = append(buttons, bytes.Repeat([]byte{idle}, 80)...)
	// Tap during the first cast, recast on the first free frame and hold
	// another premature press across the end. It must not queue a third cast.
	for _, offset := range []int{0, 3, 12, 22, 24} {
		buttons[firstCast+offset] = cast
	}
	for i := firstCast + 47; i < len(buttons); i++ {
		buttons[i] = cast
	}
	var transfers int
	trace := func() [][]byte {
		b := &trackBus{controls: buttons}
		cpu := b.machine(t, rom)
		var start, worst, lastWrite, latest uint64
		for i := 0; i < len(buttons)*5000; i++ {
			n := len(b.writes)
			before := b.videoWrites
			ticks := cpu.Step().TotalTStates
			if b.videoWrites > before {
				lastWrite = ticks - start
			}
			if len(b.writes) != n {
				// Exclude full name-table transfers with the display disabled.
				if n > 60 && before < 32*24*2 {
					latest = max(latest, lastWrite)
				}
				lastWrite = 0
				if n > 60 {
					worst = max(worst, ticks-start)
				}
				start = ticks
			}
			if len(b.writes) == len(buttons) {
				if worst >= 59736 {
					t.Fatalf("quest update too long: %d", worst)
				}
				// The fixed game already writes beyond nominal VBlank on some
				// updates. Guard its measured worst case (milestone 95).
				if latest > 20381 {
					t.Fatalf("non-transfer VDP data write regressed to %d T-states", latest)
				}
				t.Logf("longest quest update: %d T-states, latest non-transfer VDP data write: %d", worst, latest)
				transfers = b.transfers
				return b.writes[60 : len(buttons)-1]
			}
		}
		t.Fatal("page replay timed out")
		return nil
	}
	actual := trace()
	// Compare the round trip with waiting at the arch for the same duration.
	pageButtons := buttons
	buttons = bytes.Clone(buttons)
	hold(idle, 8)
	hold(down, 16)
	hold(right, 23*8)
	hold(right, 24)
	hold(right, 11*8)
	hold(cast, 32)
	cleared := bytes.Clone(buttons)
	// Cast on the patrol row with both side sparks, cape and moth active.
	hold(right, 9*8)
	hold(up, 8*8)
	hold(cast, 36)
	trace()
	buttons = bytes.Clone(cleared)
	hold(right, 17*8)
	hold(up, 16)
	atArch := len(buttons)
	hold(up, 24)
	// Wait by the open carving for a reference without the battle theme.
	// Both traces include the cast so its cue ends at the same update.
	landing := bytes.Clone(buttons)
	// Cross the stones and read the tablet before approaching the carving.
	hold(right, 13*8)
	hold(cast, 32)
	hold(right, 11*8)
	hold(up, 7*8)
	hold(talk, 32)
	hold(talk, 32)
	tablet := bytes.Clone(buttons)
	// The sentries cannot touch the traveler here. Compare the pickup
	// and cast against standing on the same square, one row below the page.
	hold(right, 8)
	hold(up, 8)
	windPickup := len(buttons)
	hold(talk, 40)
	hold(talk, 32)
	hold(talk, 32)
	hold(talk, 8) // Examine the empty space again.
	hold(talk, 36)
	windCast := len(buttons)
	hold(cast, 40)
	windTrip := trace()
	for i := windPickup; i < len(buttons); i++ {
		buttons[i] = idle
	}
	windScore := trace()
	buttons = tablet
	hold(down, 6*8)
	hold(left, 17*8)
	hold(up, 11*8)
	hold(cast, 32)
	door := len(buttons)
	hold(up, 40)
	for range 6 {
		hold(talk, 36)
	}
	warning := len(buttons)
	atWarning := bytes.Clone(buttons)
	hold(talk, 36)
	hold(down, 96)
	hold(idle, 330)
	chamber := trace()
	chamberTransfers := transfers
	for i := door; i < len(buttons); i++ {
		buttons[i] = idle
	}
	waitingAtDoor := trace()
	startBattle := warning - 60
	for i, writes := range waitingAtDoor[:startBattle] {
		if !bytes.Equal(writes, chamber[i]) {
			t.Fatalf("ruins music interrupted before warning closed at %d", i+60)
		}
	}
	if chamberTransfers != transfers+1 {
		t.Fatal("expected entry and a locked stair")
	}
	// Hurt borrows one channel. The two leading voices keep time through
	// every impact and wrap together after 64 six-update steps.
	score := chamber[startBattle:]
	if bytes.Equal(score[0], waitingAtDoor[startBattle]) || bytes.Equal(score[0], score[6]) {
		t.Fatalf("missing opening battle motif: %x", score[0])
	}
	for i := range 60 {
		if !bytes.Equal(score[i][:6], score[i+384][:6]) {
			t.Fatalf("battle loop lost its place at %d", i)
		}
	}

	// Dodge the three volleys along row 17. Cast from column 6, then
	// close to three tiles away and hold X through the hit reaction.
	buttons = atWarning
	hold(talk, 106)
	hold(up, 24)
	hold(left, 72)
	hold(idle, 104)
	hold(right, 8)
	hold(idle, 144)
	hold(left, 8)
	hold(idle, 124)
	miss := len(buttons) - 60
	hold(cast, 20)
	hold(right, 80)
	hit := len(buttons) - 60
	hold(cast, 32)
	fight := trace()
	if !bytes.Equal(fight[miss][6:9], []byte{0xc6, 0x0d, 0xd7}) {
		t.Fatalf("expected ordinary Light on a miss, got %x", fight[miss])
	}
	// Light Hit borrows tone 2 and noise for 16 updates. The other
	// voices stay in time with the same passage one loop earlier.
	if !bytes.Equal(fight[hit][6:], []byte{0xc6, 0x0d, 0xd5, 0xe4, 0xf5}) {
		t.Fatalf("missing Light impact, got %x", fight[hit])
	}
	for i := range 32 {
		got, prior := fight[hit+i], fight[hit+i-384]
		if !bytes.Equal(got[:6], prior[:6]) {
			t.Fatalf("battle melody interrupted %d updates after hit: %x vs %x", i, got, prior)
		}
		if i >= 16 && (!bytes.Equal(got[6:9], prior[6:9]) || got[len(got)-1] != prior[len(prior)-1]) {
			t.Fatalf("backing channels did not resume after hit at %d: %x vs %x", i, got, prior)
		}
	}

	buttons = landing
	hold(right, 12*8)
	stoneCast := len(buttons)
	hold(cast, 1)
	hold(cast, 28) // A premature press held through cooldown must stay silent.
	hold(idle, 60) // Stay long enough to hear the loop repeat.
	hold(left, 12*8)
	atExit := len(buttons)
	hold(left, 24)
	hold(idle, 8)
	trip := trace()
	tripTransfers := transfers
	for i := atArch; i < len(buttons); i++ {
		buttons[i] = idle
	}
	waiting := trace()
	if tripTransfers != transfers+2 {
		t.Fatalf("expected two extra name table uploads, got %d vs %d", tripTransfers, transfers)
	}
	// The fruit is east of the roots. Compare each visit with waiting
	// one step short, after the same spell and damage cues.
	buttons = cleared
	hold(right, 13*8)
	hold(up, 10*8)
	full := len(buttons)
	hold(up, 8)
	hold(idle, 24)
	fullVisit := trace()
	for i := full; i < len(buttons); i++ {
		buttons[i] = idle
	}
	for i, writes := range trace() {
		if !bytes.Equal(writes, fullVisit[i]) {
			t.Fatalf("full-health fruit changed PSG at update %d", i+60)
		}
	}
	hold(down, 10*8)
	hold(left, 18*8)
	hold(down, 8)
	// Step onto thorns during Light. Damage must replace the unfinished cue.
	overlap := len(buttons)
	hold(cast, 1)
	hold(down, 8)
	interrupted := trace()
	buttons[overlap] = idle
	silent := trace()
	for i, w := range silent {
		if i >= overlap+5+8-1-60 && !bytes.Equal(w, interrupted[i]) {
			t.Fatalf("damage did not replace Light at update %d", i+60)
		}
	}
	if bytes.Equal(interrupted[overlap-60], silent[overlap-60]) {
		t.Fatal("missing cue change on damage")
	}
	hold(idle, 130)
	hold(up, 16)
	hold(right, 18*8)
	hold(up, 10*8)
	approach := len(buttons)
	hold(up, 8)
	hold(idle, 20)
	hold(down, 8)
	hold(up, 8)
	hold(idle, 24)
	fruitVisit := trace()
	for i := approach; i < len(buttons); i++ {
		buttons[i] = idle
	}
	fruitScore := trace()
	buttons = pageButtons
	// Stay by the pedestal without interacting for the music-only reference.
	for i := beforePickup; i < len(buttons); i++ {
		buttons[i] = idle
	}
	reference := trace()
	type note struct {
		frames         int
		period, volume byte
	}
	overlay := func(reference [][]byte, start int, notes []note) {
		// StepAudio runs before input, so each accepted press is heard on
		// the following update. The trace omits the startup frames.
		frame := start - 60
		for _, step := range notes {
			for range step.frames {
				copy(reference[frame][6:9], []byte{0xc0 | step.period&15, step.period >> 4, 0xd0 | step.volume})
				frame++
			}
		}
	}
	overlay(fruitScore, approach+8-1, []note{{3, 170, 4}, {3, 113, 4}, {5, 85, 5}, {4, 85, 10}})
	for i, writes := range fruitVisit {
		if !bytes.Equal(writes, fruitScore[i]) {
			t.Fatalf("fruit PSG update %d: got %x, want %x", i+60, writes, fruitScore[i])
		}
	}
	page := []note{
		{4, 170, 4}, {4, 143, 4}, {4, 113, 4}, {6, 85, 5}, {6, 85, 8}, {6, 85, 11}, {6, 85, 14},
	}
	overlay(reference, pickup, page)
	overlay(windScore, windPickup, page)
	// Wind uses only the noise channel. A held cast must leave the
	// three tones uninterrupted and return to the ruins after 24 updates.
	noise := []byte{
		12, 12, 12, 8, 8, 8, 6, 6, 6, 7, 7, 7,
		9, 9, 9, 9, 11, 11, 11, 11, 14, 14, 14, 14,
	}
	for i, writes := range windTrip {
		want := windScore[i]
		frame := i + 60 - windCast
		if frame >= 0 && frame < len(noise) {
			if len(writes) < 10 || !bytes.Equal(writes[:9], want[:9]) || writes[len(writes)-1] != 0xf0|noise[frame] {
				t.Fatalf("Wind frame %d: %x, backing track %x", frame, writes, want)
			}
		} else if !bytes.Equal(writes, want) {
			t.Fatalf("Wind route update %d: got %x, want %x", i+60, writes, want)
		}
	}
	light := []note{
		{2, 214, 7}, {2, 170, 6}, {2, 143, 5}, {2, 107, 5}, {4, 85, 4}, {3, 107, 7}, {3, 71, 8}, {3, 85, 10}, {3, 71, 13},
	}
	// The first visible room update follows the transfer blank. The
	// ambience owns all channels until the exit, except for the Light cue.
	var ruins [][]byte
	for _, effect := range project.Sound.Effects {
		if effect.Name != project.Effects["Ruins"] {
			continue
		}
		data, err := effect.Project().Encode()
		if err != nil {
			t.Fatal(err)
		}
		ruins = traceTracks(t, `sms.StartAmbience(Ruins)
 for n:=uint16(0);n<360;n++{sms.WaitVBlank();sms.StepAudio()}`, gocompile.Asset{Name: "Ruins", Kind: "psg", Data: data})
	}
	if len(ruins) < atExit-atArch {
		t.Fatal("missing ruins ambience")
	}
	for i, w := range ruins[:atExit-atArch] {
		// The fountain already selected the same noise mode. Avoid reseeding it.
		if i == 0 && len(w) == 11 && w[9] == 0xe6 {
			w = append(w[:9], w[10])
		}
		waiting[atArch+1-60+i] = w
	}
	overlay(waiting, stoneCast, light)
	for i, writes := range trip {
		if !bytes.Equal(writes, waiting[i]) {
			t.Fatalf("ruins crossing changed PSG writes on update %d", i+60)
		}
	}
	overlay(reference, firstCast, light)
	overlay(reference, firstCast+24, light)
	for i, w := range actual {
		if !bytes.Equal(w, reference[i]) {
			t.Fatalf("quest PSG frame %d: got %x, want %x", i+60, w, reference[i])
		}
	}
}

// Compare each PSG update with a traveler who stops just before the exit.
// The forest route reaches the sealed trail and returns to the entrance.
func checkCrossingAudio(t *testing.T, rom []byte) {
	t.Helper()
	controls := bytes.Repeat([]byte{0xff}, 700)
	hold := func(start, n int, key byte) {
		for i := range n {
			controls[start+i] = key
		}
	}
	hold(60, 32, 0xfe)
	hold(100, 128, 0xf7)
	trace := func() [][]byte {
		b := &trackBus{controls: controls}
		cpu := b.machine(t, rom)
		var start, worst uint64
		for range 4000000 {
			n := len(b.writes)
			ticks := cpu.Step().TotalTStates
			if len(b.writes) == n {
				continue
			}
			if n > 50 {
				worst = max(worst, ticks-start)
			}
			start = ticks
			if n == len(controls)-1 {
				if worst >= 59736 {
					t.Fatalf("crossing update exceeded NTSC frame: %d", worst)
				}
				t.Logf("longest route update: %d T-states", worst)
				return b.writes[:n]
			}
		}
		t.Fatal("crossing audio trace timed out")
		return nil
	}
	reference := trace()
	hold(238, 24, 0xf7)
	hold(270, 120, 0xf7)
	hold(410, 88, 0xfb)
	hold(540, 24, 0xfb)
	for i, writes := range trace() {
		if !bytes.Equal(writes, reference[i]) {
			t.Fatalf("PSG diverged at update %d: %x vs %x", i, writes, reference[i])
		}
	}

	// Stop on the thorns. Expect one cue on entry and another every
	// 120 updates until the third hit returns the traveler to safety.
	hold(270, 300, 0xff)
	hold(270, 48, 0xf7)
	hold(330, 16, 0xfd)
	for hit := range 3 {
		frame := 330 + 16 - 1 + hit*120
		for _, note := range []struct{ frames, period, volume int }{
			{3, 213, 3}, {3, 338, 4}, {4, 507, 6}, {4, 676, 10},
		} {
			for range note.frames {
				copy(reference[frame][6:9], []byte{0xc0 | byte(note.period&15), byte(note.period >> 4), 0xd0 | byte(note.volume)})
				frame++
			}
		}
	}
	for i, writes := range trace() {
		if !bytes.Equal(writes, reference[i]) {
			t.Fatalf("thorn cue update %d: got %x, want %x", i, writes, reference[i])
		}
	}
}
