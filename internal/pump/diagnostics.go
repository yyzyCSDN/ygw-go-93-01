package pump

import (
	"waterbooster/internal/model"
)

type Summary struct {
	Total    int `json:"total"`
	Running  int `json:"running"`
	Faulted  int `json:"faulted"`
	Manual   int `json:"manual"`
	Auto     int `json:"auto"`
	Restored int `json:"restored"`
}

func (c *Controller) Summary() Summary {
	c.mu.Lock()
	defer c.mu.Unlock()
	var summary Summary
	summary.Total = len(c.pumps)
	for _, st := range c.pumps {
		if st.status.Running {
			summary.Running++
		}
		switch st.status.Mode {
		case model.PumpFault:
			summary.Faulted++
		case model.PumpManual:
			summary.Manual++
		case model.PumpAuto:
			summary.Auto++
		case model.PumpRestored:
			summary.Restored++
		}
	}
	return summary
}

func (c *Controller) FaultedIDs() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var ids []string
	for id, st := range c.pumps {
		if st.status.Faulted {
			ids = append(ids, id)
		}
	}
	return ids
}
