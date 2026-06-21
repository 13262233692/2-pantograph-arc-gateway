package types

import "time"

const (
	FrameHeader     uint16 = 0xAA55
	FrameTail       uint16 = 0x55AA
	FrameDataLength int    = 32
	FrameTotalLength int   = 36
)

type RawFrame struct {
	Header      uint16
	Timestamp   uint64
	ArcEnergy   float32
	AccelX      float32
	AccelY      float32
	AccelZ      float32
	SampleCount uint32
	Status      uint16
	Tail        uint16
}

type ArcStatus struct {
	Timestamp     time.Time
	ArcEnergy     float64
	FilteredEnergy float64
	IsOffline     bool
	AccelVert     float64
	AccelHoriz    float64
	AccelAxial    float64
}

type MonitorStats struct {
	StartTime         time.Time
	TotalSamples      uint64
	OfflineCount      uint64
	OfflineRate       float64
	AvgArcEnergy      float64
	MaxArcEnergy      float64
	MaxVertAccel      float64
	LastUpdate        time.Time
	PhaseZoneEvents   uint64
	FilteredNoise     uint64
}

type DAQConfig struct {
	DeviceID    int
	SampleRate  int
	Channel     int
	Gain        float64
}
