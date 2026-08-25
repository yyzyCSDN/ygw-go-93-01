package zone

import (
	"sort"
)

type Priority struct {
	Name    string  `json:"name"`
	Deficit float64 `json:"deficit"`
}

func (m *Manager) Priorities() []Priority {
	list := m.List()
	out := make([]Priority, 0, len(list))
	for _, entry := range list {
		deficit := ClampPressure(entry.Target - entry.Pressure)
		out = append(out, Priority{Name: entry.Name, Deficit: deficit})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Deficit > out[j].Deficit
	})
	return out
}

func MostDeficient(list []Priority) string {
	if len(list) == 0 {
		return ""
	}
	return list[0].Name
}

func ClampPressure(value float64) float64 {
	if value < 0 {
		return 0
	}
	return value
}
