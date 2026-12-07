package frontend

import (
	"encoding/binary"
	"fmt"
	"io"
	"sync"
	"sync/atomic"

	"github.com/marciodojr/mastersystem-design/internal/audio"
)

const defaultAudioQueueFrames = 2205

type pcmQueue struct {
	mu         sync.Mutex
	data       []byte
	head       int
	size       int
	sampleRate uint32
	consumed   atomic.Uint64
}

func newPCMQueue(sampleRate uint32, capacityFrames int) *pcmQueue {
	return &pcmQueue{data: make([]byte, capacityFrames*4), sampleRate: sampleRate}
}

func (queue *pcmQueue) Enqueue(batch audio.Batch) error {
	if batch.Format != audio.SampleFormatSignedPCM16 {
		return fmt.Errorf("unsupported audio format %d", batch.Format)
	}
	if batch.SampleRateHz != queue.sampleRate {
		return fmt.Errorf("audio sample rate is %d Hz, want %d Hz", batch.SampleRateHz, queue.sampleRate)
	}
	queue.mu.Lock()
	defer queue.mu.Unlock()
	capacityFrames := len(queue.data) / 4
	if capacityFrames == 0 {
		return fmt.Errorf("audio queue capacity must be positive")
	}
	start := 0
	if len(batch.Samples) > capacityFrames {
		start = len(batch.Samples) - capacityFrames
	}
	for _, sample := range batch.Samples[start:] {
		if queue.size+4 > len(queue.data) {
			queue.head = (queue.head + 4) % len(queue.data)
			queue.size -= 4
		}
		var encoded [4]byte
		binary.LittleEndian.PutUint16(encoded[0:2], uint16(sample))
		binary.LittleEndian.PutUint16(encoded[2:4], uint16(sample))
		for _, value := range encoded {
			position := (queue.head + queue.size) % len(queue.data)
			queue.data[position] = value
			queue.size++
		}
	}
	return nil
}

func (queue *pcmQueue) Read(destination []byte) (int, error) {
	queue.mu.Lock()
	defer queue.mu.Unlock()
	read := 0
	for read < len(destination) && queue.size > 0 {
		count := len(destination) - read
		if available := len(queue.data) - queue.head; count > available {
			count = available
		}
		if count > queue.size {
			count = queue.size
		}
		copy(destination[read:read+count], queue.data[queue.head:queue.head+count])
		queue.head = (queue.head + count) % len(queue.data)
		queue.size -= count
		read += count
	}
	queue.consumed.Add(uint64(read))
	clear(destination[read:])
	return len(destination), nil
}

func (queue *pcmQueue) BufferedBytes() int {
	queue.mu.Lock()
	defer queue.mu.Unlock()
	return queue.size
}

func (queue *pcmQueue) ConsumedBytes() uint64 {
	return queue.consumed.Load()
}

func (queue *pcmQueue) Clear() {
	queue.mu.Lock()
	queue.head = 0
	queue.size = 0
	queue.mu.Unlock()
}

var _ io.Reader = (*pcmQueue)(nil)
