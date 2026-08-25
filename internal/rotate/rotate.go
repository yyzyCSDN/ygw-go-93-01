package rotate

import (
	"fmt"
	"sync"

	"waterbooster/internal/model"
	"waterbooster/internal/pump"
)

type Manager struct {
	mu    sync.Mutex
	phase model.RotatePhase
	pumps *pump.Controller
	seq   []string
}

func NewManager(p *pump.Controller) *Manager {
	return &Manager{
		phase: model.RotateIdle,
		pumps: p,
	}
}

func (m *Manager) Phase() model.RotatePhase {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.phase
}

func (m *Manager) Current() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.seq...)
}

func (m *Manager) Swap(zone string, seq []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !model.RotateCanSwap(m.phase) {
		return fmt.Errorf("rotation cannot swap from phase %s", m.phase)
	}
	if zone == "" {
		return fmt.Errorf("rotation zone must not be empty")
	}
	if len(seq) == 0 {
		return fmt.Errorf("rotation sequence must not be empty")
	}
	allowed := make(map[string]bool)
	for _, p := range m.pumps.List() {
		allowed[p.ID] = true
	}
	if err := ValidateSequence(seq, allowed); err != nil {
		return fmt.Errorf("invalid rotation sequence: %w", err)
	}
	m.phase = model.NextRotatePhase(m.phase)
	if err := m.pumps.ApplyZoneSequence(zone, seq); err != nil {
		m.phase = model.RotateIdle
		return fmt.Errorf("apply rotated sequence: %w", err)
	}
	m.seq = append([]string(nil), seq...)
	m.phase = model.NextRotatePhase(m.phase)
	return nil
}

func (m *Manager) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.phase = model.RotateIdle
}
