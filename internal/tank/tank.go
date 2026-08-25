package tank

import (
	"context"
	"fmt"
	"sync"
	"time"

	"waterbooster/internal/model"
	"waterbooster/internal/pump"
)

type LevelSensor interface {
	Level() float64
}

type Monitor struct {
	mu         sync.Mutex
	phase      model.TankPhase
	level      float64
	target     float64
	filling    bool
	sensor     LevelSensor
	pumps      *pump.Controller
	refillPump string
	history    *History
}

func NewMonitor(sensor LevelSensor, p *pump.Controller) *Monitor {
	return &Monitor{
		phase:  model.TankIdle,
		sensor: sensor,
		pumps:  p,
		history: newHistory(128),
	}
}

func (m *Monitor) Configure(target float64, refillPump string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.target = target
	m.refillPump = refillPump
}

func (m *Monitor) Observe(level float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.level = level
	m.phase = classify(level, m.target, 0.1)
	m.history.add(Sample{At: time.Now().UTC(), Level: level})
}

func (m *Monitor) Phase() model.TankPhase {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.phase
}

func (m *Monitor) Level() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.level
}

func (m *Monitor) Target() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.target
}

func (m *Monitor) Status() model.TankStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	return model.TankStatus{
		Phase:   m.phase,
		Level:   m.level,
		Target:  m.target,
		Filling: m.filling,
	}
}

func (m *Monitor) Recent(limit int) []Sample {
	return m.history.recent(limit)
}

func (m *Monitor) Fill(ctx context.Context, timeout time.Duration) error {
	m.mu.Lock()
	if !model.TankCanFill(m.phase) {
		m.mu.Unlock()
		return fmt.Errorf("tank cannot fill from phase %s", m.phase)
	}
	m.phase = model.TankFilling
	m.filling = true
	m.mu.Unlock()

	if m.refillPump != "" {
		if err := m.pumps.Start(m.refillPump); err != nil {
			m.mu.Lock()
			m.phase = model.TankLow
			m.filling = false
			m.mu.Unlock()
			return fmt.Errorf("start refill pump %s: %w", m.refillPump, err)
		}
	}

	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-waitCtx.Done():
			if m.refillPump != "" {
				_ = m.pumps.Stop(m.refillPump)
			}
			m.mu.Lock()
			m.filling = false
			m.phase = model.TankLow
			m.level = m.sensor.Level()
			m.mu.Unlock()
			return model.ErrLevelNotReached
		case <-ticker.C:
			if m.sensor.Level() >= m.target {
				if m.refillPump != "" {
					_ = m.pumps.Stop(m.refillPump)
				}
				m.mu.Lock()
				m.phase = model.NextTankPhase(m.phase)
				m.filling = false
				m.level = m.sensor.Level()
				m.mu.Unlock()
				return nil
			}
		}
	}
}
