package hal

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/crrc/pantograph-arc-gateway/pkg/types"
)

var (
	ErrNotInitialized = errors.New("daq not initialized")
	ErrBufferFull     = errors.New("buffer full")
	ErrHardware       = errors.New("hardware error")
	ErrTimeout        = errors.New("read timeout")
	ErrAlreadyRunning = errors.New("already running")
	ErrNotRunning     = errors.New("not running")
)

type DAQDriver interface {
	Init(cfg types.DAQConfig) error
	Start() error
	Stop() error
	Close() error
	ReadFrame(timeout time.Duration) (*types.RawFrame, error)
	BufferUsage() int
	IsRunning() bool
}

type SimulatedDAQ struct {
	cfg       types.DAQConfig
	running   atomic.Bool
	frames    chan *types.RawFrame
	mu        sync.Mutex
	sampleIdx uint64
	closeCh   chan struct{}
	wg        sync.WaitGroup
}

func NewSimulatedDAQ() DAQDriver {
	return &SimulatedDAQ{}
}

func (s *SimulatedDAQ) Init(cfg types.DAQConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running.Load() {
		return ErrAlreadyRunning
	}

	bufSize := cfg.SampleRate * 2
	if bufSize < 1024 {
		bufSize = 1024
	}
	if bufSize > 65536 {
		bufSize = 65536
	}

	s.cfg = cfg
	s.frames = make(chan *types.RawFrame, bufSize)
	s.sampleIdx = 0
	s.closeCh = make(chan struct{})
	return nil
}

func (s *SimulatedDAQ) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running.Load() {
		return ErrAlreadyRunning
	}
	if s.frames == nil {
		return ErrNotInitialized
	}

	s.running.Store(true)
	s.closeCh = make(chan struct{})
	s.wg.Add(1)

	go s.simulateAcquisition()
	return nil
}

func (s *SimulatedDAQ) simulateAcquisition() {
	defer s.wg.Done()

	interval := time.Second / time.Duration(s.cfg.SampleRate)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	phaseZoneCounter := 0
	inPhaseZone := false

	for {
		select {
		case <-s.closeCh:
			return
		case <-ticker.C:
			s.sampleIdx++

			arcEnergy := float32(0.0)
			accelZ := float32(9.8 + randFloat(-0.2, 0.2))

			if s.sampleIdx%500 == 0 {
				phaseZoneCounter = 100
				inPhaseZone = true
			}

			if phaseZoneCounter > 0 {
				phaseZoneCounter--
				if phaseZoneCounter == 0 {
					inPhaseZone = false
				}
				if inPhaseZone && s.sampleIdx%3 == 0 {
					arcEnergy = float32(randFloat(0.5, 2.0))
				}
			}

			if s.sampleIdx%120 == 0 && !inPhaseZone {
				arcEnergy = float32(randFloat(5.0, 25.0))
			}

			if !inPhaseZone && arcEnergy < 0.01 {
				arcEnergy = float32(randFloat(0.001, 0.05))
			}

			frame := &types.RawFrame{
				Header:      types.FrameHeader,
				Timestamp:   uint64(time.Now().UnixNano()),
				ArcEnergy:   arcEnergy * float32(s.cfg.Gain),
				AccelX:      float32(randFloat(-0.1, 0.1)),
				AccelY:      float32(randFloat(-0.3, 0.3)),
				AccelZ:      float32(accelZ),
				SampleCount: uint32(s.sampleIdx),
				Status:      0,
				Tail:        types.FrameTail,
			}

			if inPhaseZone {
				frame.Status |= 0x0001
			}

			select {
			case s.frames <- frame:
			default:
			}
		}
	}
}

func (s *SimulatedDAQ) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running.Load() {
		return ErrNotRunning
	}

	s.running.Store(false)
	close(s.closeCh)
	s.wg.Wait()
	return nil
}

func (s *SimulatedDAQ) Close() error {
	if s.running.Load() {
		_ = s.Stop()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.frames != nil {
		close(s.frames)
		s.frames = nil
	}
	return nil
}

func (s *SimulatedDAQ) ReadFrame(timeout time.Duration) (*types.RawFrame, error) {
	if !s.running.Load() {
		return nil, ErrNotRunning
	}

	if timeout <= 0 {
		select {
		case frame := <-s.frames:
			return frame, nil
		default:
			return nil, ErrTimeout
		}
	}

	select {
	case frame := <-s.frames:
		return frame, nil
	case <-time.After(timeout):
		return nil, ErrTimeout
	}
}

func (s *SimulatedDAQ) BufferUsage() int {
	if s.frames == nil {
		return 0
	}
	return len(s.frames)
}

func (s *SimulatedDAQ) IsRunning() bool {
	return s.running.Load()
}

func randFloat(min, max float64) float64 {
	return min + (max-min)*(float64(time.Now().UnixNano()%100000) / 100000.0)
}
