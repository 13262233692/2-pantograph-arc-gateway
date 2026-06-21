package monitor

import (
	"sync"
	"time"

	"github.com/crrc/pantograph-arc-gateway/internal/filter"
	"github.com/crrc/pantograph-arc-gateway/pkg/types"
)

type ArcMonitor struct {
	mu         sync.RWMutex
	classifier *filter.ArcEventClassifier

	stats types.MonitorStats

	energySum    float64
	maxVertAccel float64
	maxArcEnergy float64

	lastStatus types.ArcStatus
	running    bool
	startTime  time.Time
}

func NewArcMonitor() *ArcMonitor {
	return &ArcMonitor{
		classifier:   filter.NewArcEventClassifier(),
		maxVertAccel: 0,
		maxArcEnergy: 0,
	}
}

func (m *ArcMonitor) Start() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return
	}

	m.running = true
	m.startTime = time.Now()
	m.stats = types.MonitorStats{
		StartTime: time.Now(),
		LastUpdate: time.Now(),
	}
	m.energySum = 0
	m.maxVertAccel = 0
	m.maxArcEnergy = 0
	m.classifier.Reset()
}

func (m *ArcMonitor) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.running = false
}

func (m *ArcMonitor) ProcessFrame(frame *types.RawFrame) types.ArcStatus {
	m.mu.Lock()
	defer m.mu.Unlock()

	energy := float64(frame.ArcEnergy)
	vertAccel := float64(frame.AccelZ)

	filteredEnergy, isOffline, isNoise := m.classifier.Process(energy)

	status := types.ArcStatus{
		Timestamp:      time.Unix(0, int64(frame.Timestamp)),
		ArcEnergy:      energy,
		FilteredEnergy: filteredEnergy,
		IsOffline:      isOffline,
		AccelVert:      vertAccel,
		AccelHoriz:     float64(frame.AccelY),
		AccelAxial:     float64(frame.AccelX),
	}

	if m.running {
		m.stats.TotalSamples++

		if isOffline {
			m.stats.OfflineCount++
		}

		if isNoise {
			m.stats.FilteredNoise++
		}

		if frame.Status&0x0001 != 0 {
			m.stats.PhaseZoneEvents++
		}

		m.energySum += energy
		m.stats.AvgArcEnergy = m.energySum / float64(m.stats.TotalSamples)

		if energy > m.maxArcEnergy {
			m.maxArcEnergy = energy
			m.stats.MaxArcEnergy = energy
		}

		vertAbs := vertAccel
		if vertAbs < 0 {
			vertAbs = -vertAbs
		}
		if vertAbs > m.maxVertAccel {
			m.maxVertAccel = vertAbs
			m.stats.MaxVertAccel = vertAbs
		}

		if m.stats.TotalSamples > 0 {
			m.stats.OfflineRate = float64(m.stats.OfflineCount) / float64(m.stats.TotalSamples)
		}

		m.stats.LastUpdate = time.Now()
	}

	m.lastStatus = status
	return status
}

func (m *ArcMonitor) GetStats() types.MonitorStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	stats := m.stats
	stats.StartTime = m.startTime
	return stats
}

func (m *ArcMonitor) GetLastStatus() types.ArcStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastStatus
}

func (m *ArcMonitor) IsRunning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.running
}

func (m *ArcMonitor) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stats = types.MonitorStats{
		StartTime: time.Now(),
	}
	m.energySum = 0
	m.maxVertAccel = 0
	m.maxArcEnergy = 0
	m.classifier.Reset()
}

func (m *ArcMonitor) SetOfflineThreshold(threshold float64) {
	m.classifier.SetOfflineThreshold(threshold)
}
