package alarm

import (
	"fmt"
)

func (m *Manager) Recover() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	snapshot, err := m.store.LoadSnapshot()
	if err != nil {
		return fmt.Errorf("load snapshot for recovery: %w", err)
	}
	if err := m.pumps.Recover(snapshot); err != nil {
		return fmt.Errorf("rebuild pump state from snapshot: %w", err)
	}
	return nil
}
