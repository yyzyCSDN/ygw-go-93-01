package alarm

func (m *Manager) Recover() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pumps.Recover(m.snapshot)
}
