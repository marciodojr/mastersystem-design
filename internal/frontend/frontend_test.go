package frontend

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"strings"
	"sync"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/audio"
	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/vdp"
)

type fakeMachine struct {
	frameNumber   uint64
	stepsPerFrame int
	steps         int
	stepErr       error
	frame         vdp.Frame
	batch         audio.Batch
	diagnostic    emulator.DiagnosticSnapshot
	states        [2]input.ControllerState
	events        []string
	trace         *[]string
	drains        int
}

func (machine *fakeMachine) Step() (z80.StepResult, error) {
	machine.record("step")
	if machine.stepErr != nil {
		return z80.StepResult{}, machine.stepErr
	}
	machine.steps++
	if machine.steps%machine.stepsPerFrame == 0 {
		machine.frameNumber++
	}
	return z80.StepResult{MachineTicks: 4}, nil
}

func (machine *fakeMachine) FrameNumber() uint64       { return machine.frameNumber }
func (machine *fakeMachine) CompletedFrame() vdp.Frame { return machine.frame }
func (machine *fakeMachine) Diagnostics() emulator.DiagnosticSnapshot {
	return machine.diagnostic
}
func (machine *fakeMachine) DrainAudio() audio.Batch {
	machine.drains++
	return machine.batch
}
func (machine *fakeMachine) SetState(port input.Port, state input.ControllerState) {
	machine.states[port] = state
	machine.record(fmt.Sprintf("input:%d", port))
}
func (machine *fakeMachine) record(event string) {
	machine.events = append(machine.events, event)
	if machine.trace != nil {
		*machine.trace = append(*machine.trace, event)
	}
}

type fakeInput struct {
	states [2]input.ControllerState
	trace  *[]string
}

func (source *fakeInput) Poll() (input.ControllerState, input.ControllerState) {
	if source.trace != nil {
		*source.trace = append(*source.trace, "poll")
	}
	return source.states[0], source.states[1]
}

type fakeVideo struct {
	frames []vdp.Frame
	err    error
}

func (sink *fakeVideo) Present(frame vdp.Frame) error {
	sink.frames = append(sink.frames, frame)
	return sink.err
}

type fakeAudio struct {
	batches []audio.Batch
	clears  int
	err     error
	trace   *[]string
}

func (sink *fakeAudio) Enqueue(batch audio.Batch) error {
	sink.batches = append(sink.batches, batch)
	return sink.err
}
func (sink *fakeAudio) Clear() {
	sink.clears++
	if sink.trace != nil {
		*sink.trace = append(*sink.trace, "audio-clear")
	}
}

type fakePlayerLifecycle struct {
	starts int
	stops  int
	err    error
	trace  *[]string
}

func (lifecycle *fakePlayerLifecycle) Start() error {
	lifecycle.starts++
	if lifecycle.trace != nil {
		*lifecycle.trace = append(*lifecycle.trace, "player-start")
	}
	return lifecycle.err
}

func (lifecycle *fakePlayerLifecycle) Stop() error {
	lifecycle.stops++
	if lifecycle.trace != nil {
		*lifecycle.trace = append(*lifecycle.trace, "player-stop")
	}
	return lifecycle.err
}

func validFrame() vdp.Frame {
	return vdp.Frame{
		Width: 256, Height: 192, PixelFormat: vdp.PixelFormatRGB24,
		Display: vdp.AspectRatio{Width: 8, Height: 7},
		Pixels:  make([]byte, 256*192*3),
	}
}

func TestCoordinatorStepsWholeInstructionsAndConsumesOnlyFreshFrames(t *testing.T) {
	machine := &fakeMachine{stepsPerFrame: 3, frame: validFrame(), batch: audio.Batch{SampleRateHz: 44100, Format: audio.SampleFormatSignedPCM16}}
	inputSource := &fakeInput{}
	video := &fakeVideo{}
	sound := &fakeAudio{}
	coordinator := newCoordinator(machine, inputSource, video, sound, &fakePlayerLifecycle{})

	if err := coordinator.update(true); err != nil {
		t.Fatal(err)
	}
	if machine.steps != 0 || machine.drains != 0 || len(video.frames) != 0 {
		t.Fatal("non-due host update advanced or drained emulation")
	}
	if err := coordinator.update(true); err != nil {
		t.Fatal(err)
	}
	if machine.steps != 3 || machine.frameNumber != 1 || len(video.frames) != 1 || machine.drains != 1 {
		t.Fatalf("after first due frame: steps=%d sequence=%d presents=%d drains=%d", machine.steps, machine.frameNumber, len(video.frames), machine.drains)
	}
	if err := coordinator.update(true); err != nil {
		t.Fatal(err)
	}
	if err := coordinator.update(true); err != nil {
		t.Fatal(err)
	}
	if machine.steps != 9 || len(video.frames) != 3 || machine.drains != 3 {
		t.Fatalf("subsequent due frames: steps=%d presents=%d drains=%d", machine.steps, len(video.frames), machine.drains)
	}
}

func TestFramePacerRationalRateAndRebase(t *testing.T) {
	var pacer framePacer
	due := 0
	for update := 0; update < 60000; update++ {
		if pacer.due() {
			due++
		}
	}
	if due != 59922 {
		t.Fatalf("frames scheduled in 60000 updates = %d, want 59922", due)
	}
	pacer.rebase()
	if pacer.credit != 0 || pacer.due() {
		t.Fatalf("rebased pacer credit=%d, first update unexpectedly due", pacer.credit)
	}
}

func TestCoordinatorFocusLifecycleReleasesOnceAndRebasesBeforeResume(t *testing.T) {
	trace := []string{}
	machine := &fakeMachine{stepsPerFrame: 1, frame: validFrame()}
	machine.trace = &trace
	inputSource := &fakeInput{trace: &trace}
	video := &fakeVideo{}
	sound := &fakeAudio{trace: &trace}
	players := &fakePlayerLifecycle{trace: &trace}
	coordinator := newCoordinator(machine, inputSource, video, sound, players)
	if err := coordinator.update(true); err != nil {
		t.Fatal(err)
	}
	threshold := uint64(emulator.NTSCFrameTicks) * 60
	coordinator.pacer.credit = threshold - 1
	if err := coordinator.update(false); err != nil {
		t.Fatal(err)
	}
	if machine.steps != 0 || coordinator.pacer.credit != threshold-1 {
		t.Fatalf("unfocused update changed emulation or credit: steps=%d credit=%d", machine.steps, coordinator.pacer.credit)
	}
	if machine.states != [2]input.ControllerState{} || sound.clears != 1 || players.stops != 1 {
		t.Fatalf("focus loss did not release/clear/stop: states=%v clears=%d stops=%d", machine.states, sound.clears, players.stops)
	}
	traceAfterLoss := len(trace)
	if err := coordinator.update(false); err != nil {
		t.Fatal(err)
	}
	if len(trace) != traceAfterLoss || sound.clears != 1 || players.stops != 1 {
		t.Fatalf("repeated unfocused update repeated transition actions: trace=%v", trace)
	}
	if countEvents(trace, "input:0") < 2 || countEvents(trace, "input:1") < 2 {
		t.Fatalf("focus loss did not submit both released states: %v", trace)
	}
	inputSource.states = [2]input.ControllerState{{Buttons: input.Buttons(input.ButtonLeft)}, {Buttons: input.Buttons(input.Button2)}}
	if err := coordinator.update(true); err != nil {
		t.Fatal(err)
	}
	if coordinator.pacer.credit != emulator.NTSCClockHz || sound.clears != 2 || machine.states != inputSource.states || players.starts != 2 {
		t.Fatalf("resume state mismatch: credit=%d clears=%d states=%v starts=%d", coordinator.pacer.credit, sound.clears, machine.states, players.starts)
	}
	if machine.steps != 0 {
		t.Fatal("resume update stepped before rebased frame credit became due")
	}
	if err := coordinator.update(true); err != nil {
		t.Fatal(err)
	}
	firstStep := -1
	for index, event := range trace {
		if event == "step" {
			firstStep = index
			break
		}
	}
	if firstStep < 2 || trace[firstStep-1] != "input:1" || trace[firstStep-2] != "input:0" {
		t.Fatalf("resumed step was not preceded by both complete input states: %v", trace)
	}
	if !hasOrderedEvents(trace, "audio-clear", "player-start", "step") {
		t.Fatalf("resume did not clear queue and start a fresh player before stepping: %v", trace)
	}
}

func countEvents(events []string, want string) int {
	count := 0
	for _, event := range events {
		if event == want {
			count++
		}
	}
	return count
}

func hasOrderedEvents(events []string, first, second, third string) bool {
	firstIndex, secondIndex, thirdIndex := -1, -1, -1
	for index, event := range events {
		if event == first {
			firstIndex = index
		}
		if firstIndex >= 0 && secondIndex < 0 && event == second {
			secondIndex = index
		}
		if secondIndex >= 0 && event == third {
			thirdIndex = index
			break
		}
	}
	return firstIndex >= 0 && secondIndex > firstIndex && thirdIndex > secondIndex
}

func TestCoordinatorPropagatesStepAndFrameErrors(t *testing.T) {
	machine := &fakeMachine{stepsPerFrame: 1, stepErr: errors.New("CPU fault")}
	coordinator := newCoordinator(machine, &fakeInput{}, &fakeVideo{}, &fakeAudio{}, &fakePlayerLifecycle{})
	_ = coordinator.update(true)
	if err := coordinator.update(true); err == nil || !strings.Contains(err.Error(), "step machine") {
		t.Fatalf("step error = %v", err)
	}

	machine = &fakeMachine{stepsPerFrame: 1, frame: vdp.Frame{}}
	coordinator = newCoordinator(machine, &fakeInput{}, &fakeVideo{}, &fakeAudio{}, &fakePlayerLifecycle{})
	_ = coordinator.update(true)
	if err := coordinator.update(true); err == nil || !strings.Contains(err.Error(), "validate completed frame") {
		t.Fatalf("invalid frame error = %v", err)
	}
}

func TestDiagnosticsAreDisabledUnlessExplicitlyEnabled(t *testing.T) {
	var output bytes.Buffer
	if log := newDiagnostics("", &output); log != nil {
		t.Fatal("diagnostics enabled with an empty setting")
	}
	if log := newDiagnostics("0", &output); log != nil {
		t.Fatal("diagnostics enabled with setting 0")
	}
	if output.Len() != 0 {
		t.Fatalf("disabled diagnostics wrote %q", output.String())
	}
}

func TestDiagnosticsEmitBoundedRuntimeSnapshots(t *testing.T) {
	var output bytes.Buffer
	log := newDiagnostics("1", &output)
	log.startup()
	machine := &fakeMachine{
		stepsPerFrame: 1,
		frame:         validFrame(),
		batch:         audio.Batch{SampleRateHz: 44100, Format: audio.SampleFormatSignedPCM16, Samples: []int16{12, 34}},
		diagnostic: emulator.DiagnosticSnapshot{
			Ticks: 12345, Frame: 7, PC: 0x746A, VDPRegisters: [11]byte{0x04, 0x00, 0x00, 0, 0, 0, 0, 0x3F},
			HasFrame: true, NonBlackPixels: 15,
		},
	}
	inputSource := &fakeInput{states: [2]input.ControllerState{{Buttons: input.Buttons(input.Button1)}}}
	sound := newPCMQueue(44100, defaultAudioQueueFrames)
	coordinator := newCoordinator(machine, inputSource, &fakeVideo{}, sound, &fakePlayerLifecycle{}, log)
	for update := 0; update < 600; update++ {
		if err := coordinator.update(true); err != nil {
			t.Fatalf("update %d: %v", update, err)
		}
		if update == 29 {
			_, _ = sound.Read(make([]byte, 8))
		}
	}
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 11 {
		t.Fatalf("diagnostic event count = %d, want startup plus 10 periodic snapshots", len(lines))
	}
	wantFields := []string{
		"event=runtime_snapshot", "updates=60", "focused=true", "player_active=true", "frame=7",
		"presented_frame=59", "machine_ticks=12345", "cpu_pc=0x746A", "cpu_halted=false",
		"vdp_r0=0x04", "vdp_r7=0x3F", "frame_available=true", "non_black_pixels=15",
		"input_p1_buttons=0x10", "input_p1_changes=1", "audio_generated_samples=118",
		"audio_queue_bytes=464", "audio_consumed_bytes=8",
	}
	for _, field := range wantFields {
		if !strings.Contains(lines[1], field) {
			t.Errorf("first periodic snapshot lacks %q: %s", field, lines[1])
		}
	}
	if !strings.HasPrefix(lines[0], "event=diagnostics_start component=frontend") {
		t.Errorf("startup record = %q", lines[0])
	}
}

func TestAudioQueueDiagnosticCountersAreConcurrentSafe(t *testing.T) {
	queue := newPCMQueue(44100, 32)
	batch := audio.Batch{SampleRateHz: 44100, Format: audio.SampleFormatSignedPCM16, Samples: make([]int16, 8)}
	var readers sync.WaitGroup
	readers.Add(1)
	go func() {
		defer readers.Done()
		buffer := make([]byte, 12)
		for index := 0; index < 500; index++ {
			_, _ = queue.Read(buffer)
			_ = queue.BufferedBytes()
			_ = queue.ConsumedBytes()
		}
	}()
	for index := 0; index < 500; index++ {
		if err := queue.Enqueue(batch); err != nil {
			t.Fatal(err)
		}
		_ = queue.BufferedBytes()
	}
	readers.Wait()
	if queue.ConsumedBytes() == 0 {
		t.Fatal("audio reader counter did not record copied bytes")
	}
}

func TestFrameValidationConversionAndDisplayGeometry(t *testing.T) {
	frame := validFrame()
	frame.Pixels[0], frame.Pixels[1], frame.Pixels[2] = 0x12, 0x34, 0x56
	rgba := make([]byte, 256*192*4)
	if err := ConvertRGB24ToRGBA(frame, rgba); err != nil {
		t.Fatal(err)
	}
	if got := rgba[:4]; got[0] != 0x12 || got[1] != 0x34 || got[2] != 0x56 || got[3] != 0xFF {
		t.Fatalf("converted pixel = %v, want [18 52 86 255]", got)
	}
	if got := DisplayRect(320, 210); got != (image.Rect(0, 0, 320, 210)) {
		t.Fatalf("32:21 viewport fitted to %v", got)
	}
	if got := DisplayRect(1920, 1080); got.Dx() != 1645 || got.Dy() != 1080 || got.Min.X != 137 {
		t.Fatalf("16:9 viewport fitted to %v, want centered 1645x1080", got)
	}
	invalidFrames := []struct {
		name   string
		mutate func(*vdp.Frame)
	}{
		{name: "dimensions", mutate: func(frame *vdp.Frame) { frame.Width-- }},
		{name: "pixel format", mutate: func(frame *vdp.Frame) { frame.PixelFormat = vdp.PixelFormat(0) }},
		{name: "display aspect", mutate: func(frame *vdp.Frame) { frame.Display = vdp.AspectRatio{Width: 4, Height: 3} }},
		{name: "RGB byte length", mutate: func(frame *vdp.Frame) { frame.Pixels = frame.Pixels[:len(frame.Pixels)-1] }},
	}
	for _, test := range invalidFrames {
		t.Run(test.name, func(t *testing.T) {
			invalid := validFrame()
			test.mutate(&invalid)
			if err := ValidateFrame(invalid); err == nil {
				t.Fatal("accepted invalid frame contract")
			}
		})
	}
	if err := ConvertRGB24ToRGBA(frame, rgba[:len(rgba)-1]); err == nil {
		t.Fatal("accepted malformed RGBA destination")
	}
}

func TestControllerStatesCombineKeyboardAndStandardGamepads(t *testing.T) {
	keyboard := [2]input.ControllerState{{Buttons: input.Buttons(input.ButtonRight)}, {Buttons: input.Buttons(input.Button1)}}
	gamepads := []gamepadState{
		{Connected: true, StandardLayout: true, Buttons: input.Buttons(input.ButtonLeft | input.Button2), AxisY: -0.8},
		{Connected: true, StandardLayout: false, Buttons: input.Buttons(input.ButtonDown)},
		{Connected: true, StandardLayout: true, Buttons: input.Buttons(input.ButtonUp), AxisX: 0.2},
	}
	port1, port2 := controllerStates(keyboard, gamepads)
	want1 := input.Buttons(input.ButtonRight | input.ButtonLeft | input.Button2 | input.ButtonUp)
	want2 := input.Buttons(input.Button1 | input.ButtonUp)
	if port1.Buttons != want1 || port2.Buttons != want2 {
		t.Fatalf("controller states = %06b, %06b; want %06b, %06b", port1.Buttons, port2.Buttons, want1, want2)
	}
}

func TestPCMQueueConvertsBoundsAndReturnsSilence(t *testing.T) {
	queue := newPCMQueue(44100, 2)
	batch := audio.Batch{SampleRateHz: 44100, Format: audio.SampleFormatSignedPCM16, Samples: []int16{-2, 0x1234, 7}}
	if err := queue.Enqueue(batch); err != nil {
		t.Fatal(err)
	}
	if queue.size > len(queue.data) {
		t.Fatalf("queue size %d exceeds capacity %d", queue.size, len(queue.data))
	}
	output := make([]byte, 12)
	if count, err := queue.Read(output); err != nil || count != len(output) {
		t.Fatalf("Read = %d, %v", count, err)
	}
	want := []byte{0x34, 0x12, 0x34, 0x12, 7, 0, 7, 0, 0, 0, 0, 0}
	for index := range want {
		if output[index] != want[index] {
			t.Fatalf("PCM output = %v, want %v", output, want)
		}
	}
	if err := queue.Enqueue(audio.Batch{SampleRateHz: 48000, Format: audio.SampleFormatSignedPCM16}); err == nil {
		t.Fatal("accepted wrong audio sample rate")
	}
	if err := queue.Enqueue(audio.Batch{SampleRateHz: 44100, Format: audio.SampleFormatUnknown}); err == nil {
		t.Fatal("accepted unknown audio format")
	}
	queue.Clear()

	machine := &fakeMachine{stepsPerFrame: 1}
	stepsBeforeRead := machine.steps
	if count, err := queue.Read(output); err != nil || count != len(output) {
		t.Fatalf("underrun Read = %d, %v", count, err)
	}
	if machine.steps != stepsBeforeRead {
		t.Fatalf("audio underrun advanced the machine: steps before=%d after=%d", stepsBeforeRead, machine.steps)
	}
}

func TestFocusAwareReaderSilencesWithoutConsumingQueuedAudio(t *testing.T) {
	queue := newPCMQueue(44100, 2)
	if err := queue.Enqueue(audio.Batch{
		SampleRateHz: 44100,
		Format:       audio.SampleFormatSignedPCM16,
		Samples:      []int16{0x1234, -2},
	}); err != nil {
		t.Fatal(err)
	}
	reader := &focusAwareReader{queue: queue}
	machine := &fakeMachine{stepsPerFrame: 1}
	destination := make([]byte, 8)
	queuedBytes := queue.size

	count, err := reader.readWithFocus(destination, false)
	if err != nil || count != len(destination) {
		t.Fatalf("unfocused read = %d, %v; want %d bytes", count, err, len(destination))
	}
	for index, value := range destination {
		if value != 0 {
			t.Fatalf("unfocused read byte %d = %d, want silence", index, value)
		}
	}
	if !reader.unfocusedObserved.Load() {
		t.Fatal("unfocused read did not set the marker")
	}
	if queue.size != queuedBytes {
		t.Fatalf("unfocused read consumed queued audio: size=%d, want %d", queue.size, queuedBytes)
	}
	if machine.steps != 0 {
		t.Fatalf("audio read advanced the machine by %d steps", machine.steps)
	}
	if !reader.unfocusedObserved.Swap(false) || reader.unfocusedObserved.Swap(false) {
		t.Fatal("focus marker did not transition from observed to consumed")
	}

	count, err = reader.readWithFocus(destination, true)
	if err != nil || count != len(destination) {
		t.Fatalf("focused read = %d, %v; want %d bytes", count, err, len(destination))
	}
	want := []byte{0x34, 0x12, 0x34, 0x12, 0xFE, 0xFF, 0xFE, 0xFF}
	for index := range want {
		if destination[index] != want[index] {
			t.Fatalf("focused read = %v, want %v", destination, want)
		}
	}
	if reader.unfocusedObserved.Load() {
		t.Fatal("focused read unexpectedly set the focus-loss marker")
	}
}

func TestObservedAudioFocusLossTransitionsBeforeResumedUpdate(t *testing.T) {
	trace := []string{}
	machine := &fakeMachine{stepsPerFrame: 1, frame: validFrame()}
	machine.trace = &trace
	inputSource := &fakeInput{
		states: [2]input.ControllerState{{Buttons: input.Buttons(input.ButtonLeft)}, {Buttons: input.Buttons(input.Button2)}},
		trace:  &trace,
	}
	sound := &fakeAudio{trace: &trace}
	players := &fakePlayerLifecycle{trace: &trace}
	queue := newPCMQueue(44100, 2)
	reader := &focusAwareReader{queue: queue}
	game := &Playback{
		coordinator: newCoordinator(machine, inputSource, &fakeVideo{}, sound, players),
		focusReader: reader,
	}
	if _, err := reader.readWithFocus(make([]byte, 4), false); err != nil {
		t.Fatal(err)
	}
	if err := game.updateWithFocus(func() bool {
		trace = append(trace, "is-focused")
		return true
	}); err != nil {
		t.Fatal(err)
	}
	wantTrace := []string{
		"input:0", "input:1", "audio-clear", "player-stop",
		"is-focused", "poll", "input:0", "input:1", "audio-clear", "player-start",
	}
	if len(trace) != len(wantTrace) {
		t.Fatalf("focus transition trace = %v, want %v", trace, wantTrace)
	}
	for index := range wantTrace {
		if trace[index] != wantTrace[index] {
			t.Fatalf("focus transition trace = %v, want %v", trace, wantTrace)
		}
	}
	if reader.unfocusedObserved.Load() {
		t.Fatal("resumed update did not consume the focus marker")
	}
	if machine.steps != 0 || machine.states != inputSource.states {
		t.Fatalf("resumed transition stepped or failed to restore complete input: steps=%d states=%v", machine.steps, machine.states)
	}
	if players.stops != 1 || players.starts != 1 || sound.clears != 2 {
		t.Fatalf("focus lifecycle counts: stops=%d starts=%d clears=%d", players.stops, players.starts, sound.clears)
	}
	if err := game.updateWithFocus(func() bool { return true }); err != nil {
		t.Fatal(err)
	}
	if players.stops != 1 || players.starts != 1 {
		t.Fatalf("consumed focus marker repeated lifecycle actions: stops=%d starts=%d", players.stops, players.starts)
	}
}

func TestPCMQueueConcurrentProducerAndReaderStayBounded(t *testing.T) {
	const capacityFrames = 8
	const operations = 1000

	queue := newPCMQueue(44100, capacityFrames)
	start := make(chan struct{})
	failures := make(chan error, 4)
	var workers sync.WaitGroup
	checkBounds := func() bool {
		queue.mu.Lock()
		size, capacity := queue.size, len(queue.data)
		queue.mu.Unlock()
		if size < 0 || size > capacity || capacity != capacityFrames*4 || size%4 != 0 {
			failures <- fmt.Errorf("queue size %d violates capacity/alignment %d", size, capacity)
			return false
		}
		return true
	}

	workers.Add(2)
	go func() {
		defer workers.Done()
		defer func() {
			if recovered := recover(); recovered != nil {
				failures <- fmt.Errorf("producer panicked: %v", recovered)
			}
		}()
		<-start
		for operation := 0; operation < operations; operation++ {
			batch := audio.Batch{
				SampleRateHz: 44100,
				Format:       audio.SampleFormatSignedPCM16,
				Samples:      []int16{int16(operation), int16(operation + 1), int16(operation + 2), int16(operation + 3)},
			}
			if err := queue.Enqueue(batch); err != nil {
				failures <- fmt.Errorf("producer enqueue: %w", err)
				return
			}
			if !checkBounds() {
				return
			}
		}
	}()
	go func() {
		defer workers.Done()
		defer func() {
			if recovered := recover(); recovered != nil {
				failures <- fmt.Errorf("reader panicked: %v", recovered)
			}
		}()
		<-start
		buffer := make([]byte, 7*4)
		for operation := 0; operation < operations; operation++ {
			if count, err := queue.Read(buffer); err != nil || count != len(buffer) {
				failures <- fmt.Errorf("reader read %d bytes, want %d: %v", count, len(buffer), err)
				return
			}
			if !checkBounds() {
				return
			}
		}
	}()

	close(start)
	workers.Wait()
	close(failures)
	for err := range failures {
		t.Error(err)
	}
	if !checkBounds() {
		t.Fatal("queue exceeded its bounded storage")
	}
}

func TestMachineTimingConstantsMatchFrontendContract(t *testing.T) {
	if emulator.NTSCClockHz != 10738635 || emulator.NTSCFrameTicks != 179208 {
		t.Fatalf("NTSC timing = %d/%d", emulator.NTSCClockHz, emulator.NTSCFrameTicks)
	}
}

func TestManualPauseSurvivesActivation(t *testing.T) {
	machine := &fakeMachine{stepsPerFrame: 1, frame: validFrame()}
	players := &fakePlayerLifecycle{}
	sound := &fakeAudio{}
	game := &Playback{
		coordinator: newCoordinator(machine, &fakeInput{}, &fakeVideo{}, sound, players),
		focusReader: &focusAwareReader{},
	}
	if err := game.updateWithFocus(func() bool { return true }); err != nil {
		t.Fatal(err)
	}
	if err := game.SetPaused(true); err != nil {
		t.Fatal(err)
	}
	if !game.focusReader.inactive.Load() || players.stops != 1 || sound.clears != 1 {
		t.Fatal("pause did not silence playback immediately")
	}
	for _, active := range []bool{true, false, true} {
		if err := game.Update(active); err != nil {
			t.Fatal(err)
		}
	}
	if !game.Paused() || machine.steps != 0 || players.stops != 1 || !game.focusReader.inactive.Load() {
		t.Fatal("tab changes disturbed paused playback")
	}
	if err := game.SetPaused(false); err != nil {
		t.Fatal(err)
	}
	if game.Paused() || !game.focusReader.inactive.Load() {
		t.Fatal("resume must wait for active input")
	}
}
