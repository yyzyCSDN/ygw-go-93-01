package zone

func WithinBand(target, pressure, band float64) bool {
	if band < 0 {
		band = -band
	}
	delta := target - pressure
	return delta <= band && delta >= -band
}

func PressureDeficit(target, pressure float64) float64 {
	if pressure >= target {
		return 0
	}
	return target - pressure
}

func Stabilize(target, pressure, rate float64) float64 {
	if rate < 0 {
		rate = -rate
	}
	delta := target - pressure
	if delta > rate {
		delta = rate
	}
	if delta < -rate {
		delta = -rate
	}
	return pressure + delta
}

func Clamp(value, lo, hi float64) float64 {
	if value < lo {
		return lo
	}
	if value > hi {
		return hi
	}
	return value
}
