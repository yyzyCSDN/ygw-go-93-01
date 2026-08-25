package alarm

import (
	"fmt"
	"strings"
)

const (
	SeverityInfo     = "info"
	SeverityWarn     = "warn"
	SeverityCritical = "critical"
)

func SeverityFor(kind string) string {
	lower := strings.ToLower(kind)
	switch lower {
	case "start", "stop", "manual":
		return SeverityInfo
	case "pressure", "level":
		return SeverityWarn
	case "restore", "recovery", "fault":
		return SeverityCritical
	default:
		return SeverityWarn
	}
}

func (m *Manager) Escalate(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	record, ok := m.alarms[id]
	if !ok {
		return fmt.Errorf("alarm %s not found", id)
	}
	record.Severity = SeverityCritical
	if err := m.store.SaveAlarm(record); err != nil {
		return err
	}
	m.alarms[id] = record
	return nil
}
