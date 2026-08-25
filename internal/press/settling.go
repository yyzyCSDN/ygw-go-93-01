package press

import (
	"time"

	"waterbooster/internal/zone"
)

type SettleState struct {
	Zone    string    `json:"zone"`
	Stable  bool      `json:"stable"`
	Deficit float64   `json:"deficit"`
	At      time.Time `json:"at"`
}

func (c *Controller) SettleStates(band float64) []SettleState {
	zones := c.zones.List()
	out := make([]SettleState, 0, len(zones))
	for _, entry := range zones {
		target := entry.Target
		pressure := entry.Pressure
		out = append(out, SettleState{
			Zone:    entry.Name,
			Stable:  c.IsSettled(entry.Name, band),
			Deficit: zone.PressureDeficit(target, pressure),
			At:      time.Now(),
		})
	}
	return out
}

func (c *Controller) IsSettled(zoneName string, band float64) bool {
	target, err := c.zones.Target(zoneName)
	if err != nil {
		return false
	}
	pressure, err := c.zones.Pressure(zoneName)
	if err != nil {
		return false
	}
	return zone.WithinBand(target, pressure, band)
}
