package filter

import (
	"math"
	"sync"
)

type AdaptiveKalman struct {
	mu sync.Mutex

	x float64
	P float64

	Q float64
	R float64

	RMin    float64
	RMax    float64
	RAlpha  float64
	Beta    float64

	innovation float64
	innovationCov float64

	initialized bool
}

func NewAdaptiveKalman() *AdaptiveKalman {
	return &AdaptiveKalman{
		Q:      0.01,
		R:      0.5,
		RMin:   0.001,
		RMax:   10.0,
		RAlpha: 0.1,
		Beta:   2.0,
	}
}

func (k *AdaptiveKalman) SetProcessNoise(q float64) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.Q = q
}

func (k *AdaptiveKalman) SetMeasurementNoise(r float64) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.R = r
}

func (k *AdaptiveKalman) Reset() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.initialized = false
	k.x = 0
	k.P = 1.0
	k.R = 0.5
}

func (k *AdaptiveKalman) Predict() {
	k.P = k.P + k.Q
}

func (k *AdaptiveKalman) Update(z float64) float64 {
	k.innovation = z - k.x
	k.innovationCov = k.P + k.R

	K := k.P / k.innovationCov

	k.x = k.x + K*k.innovation
	k.P = (1 - K) * k.P

	k.adaptR()

	return k.x
}

func (k *AdaptiveKalman) adaptR() {
	innovAbs := math.Abs(k.innovation)
	expectedDev := math.Sqrt(k.innovationCov)

	ratio := innovAbs / expectedDev

	if ratio > k.Beta {
		deltaR := k.RAlpha * (innovAbs*innovAbs - k.P)
		if deltaR > 0 {
			k.R += deltaR
		}
	} else {
		k.R = k.R*(1-k.RAlpha) + k.RMin*k.RAlpha
	}

	if k.R < k.RMin {
		k.R = k.RMin
	}
	if k.R > k.RMax {
		k.R = k.RMax
	}
}

func (k *AdaptiveKalman) Filter(z float64) float64 {
	k.mu.Lock()
	defer k.mu.Unlock()

	if !k.initialized {
		k.x = z
		k.P = 1.0
		k.initialized = true
		return z
	}

	k.Predict()
	return k.Update(z)
}

func (k *AdaptiveKalman) State() float64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.x
}

func (k *AdaptiveKalman) Variance() float64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.P
}

func (k *AdaptiveKalman) CurrentR() float64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.R
}

func (k *AdaptiveKalman) IsOutlier(z float64, sigma float64) bool {
	k.mu.Lock()
	defer k.mu.Unlock()

	if !k.initialized {
		return false
	}

	diff := math.Abs(z - k.x)
	threshold := sigma * math.Sqrt(k.P + k.R)
	return diff > threshold
}

type ArcEventClassifier struct {
	mu             sync.Mutex
	energyFilter   *AdaptiveKalman
	baseline       float64
	offlineThreshold float64
	noiseThreshold   float64
	consecutiveCount int
	requiredSamples  int
}

func NewArcEventClassifier() *ArcEventClassifier {
	kf := NewAdaptiveKalman()
	kf.SetProcessNoise(0.005)
	kf.SetMeasurementNoise(0.1)
	return &ArcEventClassifier{
		energyFilter:    kf,
		baseline:        0.0,
		offlineThreshold: 3.0,
		noiseThreshold:   1.5,
		requiredSamples: 3,
	}
}

func (c *ArcEventClassifier) SetOfflineThreshold(t float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.offlineThreshold = t
}

func (c *ArcEventClassifier) Process(energy float64) (filtered float64, isOffline bool, isNoise bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	filtered = c.energyFilter.Filter(energy)

	innov := energy - filtered
	innovAbs := math.Abs(innov)

	if innovAbs > c.offlineThreshold*math.Sqrt(c.energyFilter.CurrentR()) {
		c.consecutiveCount++
		if c.consecutiveCount >= c.requiredSamples {
			isOffline = true
			isNoise = false
			c.consecutiveCount = c.requiredSamples
		} else {
			isOffline = false
			isNoise = false
		}
	} else if innovAbs > c.noiseThreshold*math.Sqrt(c.energyFilter.CurrentR()) {
		isNoise = true
		isOffline = false
		c.consecutiveCount = 0
	} else {
		isNoise = false
		isOffline = false
		c.consecutiveCount = 0
	}

	return filtered, isOffline, isNoise
}

func (c *ArcEventClassifier) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.energyFilter.Reset()
	c.consecutiveCount = 0
}
