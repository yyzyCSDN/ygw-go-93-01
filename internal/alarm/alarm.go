package alarm

import (
	"fmt"
	"sync"
	"time"

	"waterbooster/internal/model"
	"waterbooster/internal/pump"
)

type Store interface {
	SavePumpState(id string, status model.PumpStatus) error
	LoadSnapshot() (map[string]model.PumpStatus, error)
	SaveAlarm(record model.AlarmRecord) error
}

type Manager struct {
	mu     sync.Mutex
	store  Store
	pumps  *pump.Controller
	alarms map[string]model.AlarmRecord
	seq    int
	snapshot map[string]model.PumpStatus
}

func NewManager(store Store, p *pump.Controller) *Manager {
	return &Manager{
		store:  store,
		pumps:  p,
		alarms: make(map[string]model.AlarmRecord),
		snapshot: make(map[string]model.PumpStatus),
	}
}

func (m *Manager) Raise(pumpID, kind, message string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	id := fmt.Sprintf("alarm-%04d", m.seq)
	record := model.AlarmRecord{
		ID:      id,
		PumpID:  pumpID,
		Kind:    kind,
		Severity: SeverityFor(kind),
		Message: message,
	}
	if err := m.store.SaveAlarm(record); err != nil {
		return fmt.Errorf("save alarm %s: %w", id, err)
	}
	m.alarms[id] = record
	return nil
}

func (m *Manager) Resolve(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	record, ok := m.alarms[id]
	if !ok {
		return fmt.Errorf("alarm %s not found", id)
	}
	record.Resolved = true
	if err := m.store.SaveAlarm(record); err != nil {
		return fmt.Errorf("save resolved alarm %s: %w", id, err)
	}
	m.alarms[id] = record
	return nil
}

func (m *Manager) RestorePump(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, err := m.pumps.Status(id)
	if err != nil {
		return err
	}
	if st == nil {
		return fmt.Errorf("pump %s has no status", id)
	}
	restored := *st
	restored.Mode = model.PumpRestored
	restored.Faulted = false
	if err := m.store.SavePumpState(id, restored); err != nil {
		return fmt.Errorf("restore writeback for pump %s: %w: %w", id, model.ErrRestoreFailed, err)
	}
	if err := m.pumps.Restore(id); err != nil {
		return fmt.Errorf("restore pump %s: %w", id, err)
	}
	return nil
}

func (m *Manager) EnsurePumpRunning(id string) error {
	if err := m.pumps.Start(id); err == nil {
		return nil
	} else {
		if raiseErr := m.Raise(id, "start", err.Error()); raiseErr != nil {
			return fmt.Errorf("raise start alarm for pump %s: %w", id, raiseErr)
		}
		for attempt := 0; attempt < 2; attempt++ {
			time.Sleep(time.Duration(attempt+1) * 40 * time.Millisecond)
			if retryErr := m.pumps.Start(id); retryErr == nil {
				return nil
			} else {
				err = retryErr
			}
		}
		return fmt.Errorf("start pump %s after retries: %w", id, err)
	}
}

func (m *Manager) List() []model.AlarmRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.AlarmRecord, 0, len(m.alarms))
	for _, record := range m.alarms {
		out = append(out, record)
	}
	return out
}
