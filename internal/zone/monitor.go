package zone

import (
	"fmt"
	"sync"
)

type PressureSource interface {
	Read(name string) (float64, error)
}

type Monitor struct {
	mu     sync.Mutex
	zones  *Manager
	source PressureSource
}

func NewMonitor(z *Manager, source PressureSource) *Monitor {
	return &Monitor{
		zones:  z,
		source: source,
	}
}

func (m *Monitor) Sample() error {
	if m.source == nil {
		return fmt.Errorf("zone monitor has no pressure source")
	}
	for _, entry := range m.zones.List() {
		value, err := m.source.Read(entry.Name)
		if err != nil {
			return fmt.Errorf("read pressure for zone %s: %w", entry.Name, err)
		}
		if err := m.zones.UpdatePressure(entry.Name, value); err != nil {
			return fmt.Errorf("update pressure for zone %s: %w", entry.Name, err)
		}
	}
	return nil
}

func (m *Monitor) Drift(name string) (float64, error) {
	target, err := m.zones.Target(name)
	if err != nil {
		return 0, err
	}
	pressure, err := m.zones.Pressure(name)
	if err != nil {
		return 0, err
	}
	return target - pressure, nil
}
