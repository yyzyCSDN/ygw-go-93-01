package press

import (
	"sync"
)

type Regulator struct {
	mu       sync.Mutex
	current  map[string]float64
	maxStep  float64
}

func NewRegulator(maxStep float64) *Regulator {
	return &Regulator{
		current: make(map[string]float64),
		maxStep: maxStep,
	}
}

func (r *Regulator) Step(id string, target float64) float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	previous := r.current[id]
	delta := target - previous
	if delta > r.maxStep {
		delta = r.maxStep
	}
	if delta < -r.maxStep {
		delta = -r.maxStep
	}
	next := previous + delta
	if next < 0 {
		next = 0
	}
	if next > 1 {
		next = 1
	}
	r.current[id] = next
	return next
}

func (r *Regulator) Reset(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.current, id)
}
