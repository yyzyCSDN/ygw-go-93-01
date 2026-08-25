package zone

import (
	"fmt"
	"sync"

	"waterbooster/internal/model"
	"waterbooster/internal/pump"
)

type zoneEntry struct {
	name     string
	target   float64
	pressure float64
}

type Manager struct {
	mu    sync.Mutex
	zones map[string]*zoneEntry
	pumps *pump.Controller
}

func NewManager(p *pump.Controller) *Manager {
	return &Manager{
		zones: make(map[string]*zoneEntry),
		pumps: p,
	}
}

func (m *Manager) AddZone(name string, target float64) error {
	if err := model.ValidateZoneName(name); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.zones[name]; exists {
		return fmt.Errorf("zone %s already registered", name)
	}
	m.zones[name] = &zoneEntry{name: name, target: target}
	m.pumps.SetZoneTarget(name, target)
	return nil
}

func (m *Manager) UpdatePressure(name string, pressure float64) error {
	if err := model.ValidatePressure(pressure); err != nil {
		return fmt.Errorf("zone %s: %w", name, err)
	}
	pressure = Clamp(pressure, 0, 6)
	m.mu.Lock()
	defer m.mu.Unlock()
	z, ok := m.zones[name]
	if !ok {
		return model.ErrZoneNotFound
	}
	z.pressure = pressure
	m.pumps.OnPressure(name, pressure)
	return nil
}

func (m *Manager) SetTarget(name string, target float64) error {
	if err := model.ValidatePressure(target); err != nil {
		return fmt.Errorf("zone %s target: %w", name, err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	z, ok := m.zones[name]
	if !ok {
		return model.ErrZoneNotFound
	}
	z.target = target
	m.pumps.SetZoneTarget(name, target)
	return nil
}

func (m *Manager) Pressure(name string) (float64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	z, ok := m.zones[name]
	if !ok {
		return 0, model.ErrZoneNotFound
	}
	return z.pressure, nil
}

func (m *Manager) Target(name string) (float64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	z, ok := m.zones[name]
	if !ok {
		return 0, model.ErrZoneNotFound
	}
	return z.target, nil
}

func (m *Manager) Status(name string) (model.ZoneStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	z, ok := m.zones[name]
	if !ok {
		return model.ZoneStatus{}, model.ErrZoneNotFound
	}
	return model.ZoneStatus{Name: z.name, Pressure: z.pressure, Target: z.target}, nil
}

func (m *Manager) List() []model.ZoneStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.ZoneStatus, 0, len(m.zones))
	for _, z := range m.zones {
		out = append(out, model.ZoneStatus{Name: z.name, Pressure: z.pressure, Target: z.target})
	}
	return out
}
