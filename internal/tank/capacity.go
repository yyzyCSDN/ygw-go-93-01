package tank

type Capacity struct {
	MaxVolume   float64 `json:"max_volume"`
	Level       float64 `json:"level"`
	Volume      float64 `json:"volume"`
	Utilization float64 `json:"utilization"`
}

func ComputeCapacity(level, maxVolume float64) Capacity {
	if maxVolume <= 0 {
		return Capacity{Level: level}
	}
	volume := level
	if volume < 0 {
		volume = 0
	}
	if volume > maxVolume {
		volume = maxVolume
	}
	return Capacity{
		MaxVolume:   maxVolume,
		Level:       level,
		Volume:      volume,
		Utilization: volume / maxVolume,
	}
}

func (m *Monitor) Capacity(maxVolume float64) Capacity {
	return ComputeCapacity(m.Level(), maxVolume)
}
