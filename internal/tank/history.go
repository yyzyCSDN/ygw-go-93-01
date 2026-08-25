package tank

import (
	"sync"
	"time"
)

type Sample struct {
	At    time.Time `json:"at"`
	Level float64   `json:"level"`
}

type History struct {
	mu      sync.Mutex
	samples []Sample
	limit   int
}

func newHistory(limit int) *History {
	return &History{
		limit: limit,
	}
}

func (h *History) add(sample Sample) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.samples = append(h.samples, sample)
	if len(h.samples) > h.limit {
		h.samples = h.samples[len(h.samples)-h.limit:]
	}
}

func (h *History) recent(limit int) []Sample {
	h.mu.Lock()
	defer h.mu.Unlock()
	if limit <= 0 || limit > len(h.samples) {
		limit = len(h.samples)
	}
	out := make([]Sample, limit)
	copy(out, h.samples[len(h.samples)-limit:])
	return out
}
