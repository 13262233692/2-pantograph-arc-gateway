package ringbuf

import (
	"errors"
	"sync/atomic"

	"github.com/crrc/pantograph-arc-gateway/pkg/types"
)

var (
	ErrFull  = errors.New("ring buffer is full")
	ErrEmpty = errors.New("ring buffer is empty")
)

type RingBuffer struct {
	buffer   []types.RawFrame
	capacity uint64
	mask     uint64
	writeIdx uint64
	readIdx  uint64
}

func NewRingBuffer(capacity int) *RingBuffer {
	if capacity <= 0 {
		capacity = 1024
	}

	cap := 1
	for cap < capacity {
		cap <<= 1
	}

	return &RingBuffer{
		buffer:   make([]types.RawFrame, cap),
		capacity: uint64(cap),
		mask:     uint64(cap - 1),
		writeIdx: 0,
		readIdx:  0,
	}
}

func (r *RingBuffer) Capacity() int {
	return int(r.capacity)
}

func (r *RingBuffer) Len() int {
	w := atomic.LoadUint64(&r.writeIdx)
	read := atomic.LoadUint64(&r.readIdx)
	return int(w - read)
}

func (r *RingBuffer) Free() int {
	return int(r.capacity) - r.Len()
}

func (r *RingBuffer) IsFull() bool {
	return r.Len() >= int(r.capacity)
}

func (r *RingBuffer) IsEmpty() bool {
	return r.Len() == 0
}

func (r *RingBuffer) Write(frame *types.RawFrame) error {
	w := atomic.LoadUint64(&r.writeIdx)
	read := atomic.LoadUint64(&r.readIdx)

	if w-read >= r.capacity {
		return ErrFull
	}

	idx := w & r.mask
	r.buffer[idx] = *frame

	atomic.StoreUint64(&r.writeIdx, w+1)
	return nil
}

func (r *RingBuffer) WriteMany(frames []types.RawFrame) (int, error) {
	w := atomic.LoadUint64(&r.writeIdx)
	read := atomic.LoadUint64(&r.readIdx)

	free := r.capacity - (w - read)
	if free == 0 {
		return 0, ErrFull
	}

	n := len(frames)
	if uint64(n) > free {
		n = int(free)
	}

	for i := 0; i < n; i++ {
		idx := (w + uint64(i)) & r.mask
		r.buffer[idx] = frames[i]
	}

	atomic.StoreUint64(&r.writeIdx, w+uint64(n))
	return n, nil
}

func (r *RingBuffer) Read() (*types.RawFrame, error) {
	read := atomic.LoadUint64(&r.readIdx)
	w := atomic.LoadUint64(&r.writeIdx)

	if w == read {
		return nil, ErrEmpty
	}

	idx := read & r.mask
	frame := r.buffer[idx]

	atomic.StoreUint64(&r.readIdx, read+1)
	return &frame, nil
}

func (r *RingBuffer) ReadMany(out []types.RawFrame) (int, error) {
	read := atomic.LoadUint64(&r.readIdx)
	w := atomic.LoadUint64(&r.writeIdx)

	available := w - read
	if available == 0 {
		return 0, ErrEmpty
	}

	n := len(out)
	if uint64(n) > available {
		n = int(available)
	}

	for i := 0; i < n; i++ {
		idx := (read + uint64(i)) & r.mask
		out[i] = r.buffer[idx]
	}

	atomic.StoreUint64(&r.readIdx, read+uint64(n))
	return n, nil
}

func (r *RingBuffer) Peek() (*types.RawFrame, error) {
	read := atomic.LoadUint64(&r.readIdx)
	w := atomic.LoadUint64(&r.writeIdx)

	if w == read {
		return nil, ErrEmpty
	}

	idx := read & r.mask
	return &r.buffer[idx], nil
}

func (r *RingBuffer) Reset() {
	atomic.StoreUint64(&r.writeIdx, 0)
	atomic.StoreUint64(&r.readIdx, 0)
}
