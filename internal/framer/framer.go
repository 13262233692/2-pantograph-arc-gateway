package framer

import (
	"encoding/binary"
	"errors"
	"math"
	"sync"

	"github.com/crrc/pantograph-arc-gateway/pkg/types"
)

var (
	ErrFrameHeaderNotFound = errors.New("frame header not found")
	ErrFrameTailInvalid    = errors.New("frame tail invalid")
	ErrFrameTooShort       = errors.New("frame too short")
)

type Parser struct {
	buffer []byte
	mu     sync.Mutex
}

func NewParser() *Parser {
	return &Parser{
		buffer: make([]byte, 0, types.FrameTotalLength*2),
	}
}

func (p *Parser) Write(data []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.buffer = append(p.buffer, data...)
}

func (p *Parser) Parse() ([]types.RawFrame, int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	var frames []types.RawFrame
	parsedBytes := 0

	for len(p.buffer) >= types.FrameTotalLength {
		headerIdx := p.findHeader()
		if headerIdx < 0 {
			if len(p.buffer) >= 2 {
				discard := len(p.buffer) - 1
				p.buffer = p.buffer[discard:]
				parsedBytes += discard
			}
			break
		}

		if headerIdx > 0 {
			p.buffer = p.buffer[headerIdx:]
			parsedBytes += headerIdx
		}

		if len(p.buffer) < types.FrameTotalLength {
			break
		}

		frame, err := p.parseFrame(p.buffer[:types.FrameTotalLength])
		if err != nil {
			p.buffer = p.buffer[1:]
			parsedBytes++
			continue
		}

		frames = append(frames, *frame)
		p.buffer = p.buffer[types.FrameTotalLength:]
		parsedBytes += types.FrameTotalLength
	}

	return frames, parsedBytes, nil
}

func (p *Parser) findHeader() int {
	n := len(p.buffer)
	for i := 0; i <= n-2; i++ {
		if p.buffer[i] == 0x55 && p.buffer[i+1] == 0xAA {
			return i
		}
	}
	return -1
}

func (p *Parser) parseFrame(data []byte) (*types.RawFrame, error) {
	if len(data) < types.FrameTotalLength {
		return nil, ErrFrameTooShort
	}

	header := binary.LittleEndian.Uint16(data[0:2])
	if header != types.FrameHeader {
		return nil, ErrFrameHeaderNotFound
	}

	tail := binary.LittleEndian.Uint16(data[types.FrameTotalLength-2 : types.FrameTotalLength])
	if tail != types.FrameTail {
		return nil, ErrFrameTailInvalid
	}

	frame := &types.RawFrame{
		Header:      header,
		Timestamp:   binary.LittleEndian.Uint64(data[2:10]),
		ArcEnergy:   math.Float32frombits(binary.LittleEndian.Uint32(data[10:14])),
		AccelX:      math.Float32frombits(binary.LittleEndian.Uint32(data[14:18])),
		AccelY:      math.Float32frombits(binary.LittleEndian.Uint32(data[18:22])),
		AccelZ:      math.Float32frombits(binary.LittleEndian.Uint32(data[22:26])),
		SampleCount: binary.LittleEndian.Uint32(data[26:30]),
		Status:      binary.LittleEndian.Uint16(data[30:32]),
		Tail:        tail,
	}

	return frame, nil
}

func SerializeFrame(frame *types.RawFrame) []byte {
	buf := make([]byte, types.FrameTotalLength)
	binary.LittleEndian.PutUint16(buf[0:2], frame.Header)
	binary.LittleEndian.PutUint64(buf[2:10], frame.Timestamp)
	binary.LittleEndian.PutUint32(buf[10:14], math.Float32bits(frame.ArcEnergy))
	binary.LittleEndian.PutUint32(buf[14:18], math.Float32bits(frame.AccelX))
	binary.LittleEndian.PutUint32(buf[18:22], math.Float32bits(frame.AccelY))
	binary.LittleEndian.PutUint32(buf[22:26], math.Float32bits(frame.AccelZ))
	binary.LittleEndian.PutUint32(buf[26:30], frame.SampleCount)
	binary.LittleEndian.PutUint16(buf[30:32], frame.Status)
	binary.LittleEndian.PutUint16(buf[32:34], 0)
	binary.LittleEndian.PutUint16(buf[34:36], frame.Tail)
	return buf
}

func (p *Parser) Buffered() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.buffer)
}

func (p *Parser) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.buffer = p.buffer[:0]
}
