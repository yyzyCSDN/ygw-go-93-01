package pump

import (
	"fmt"

	"waterbooster/internal/model"
)

func (c *Controller) SetSequence(seq []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sequence = append([]string(nil), seq...)
	c.redispatch()
}

func (c *Controller) Sequence() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.sequence...)
}

func (c *Controller) ApplyManual(id string, manual bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, ok := c.pumps[id]
	if !ok {
		return model.ErrPumpNotFound
	}
	if manual {
		// 维修工就地操作：同步手动状态给自动供水，使其让开、不再覆盖手动指令。
		c.manual[id] = true
		st.status.Mode = model.PumpManual
		if st.status.Running {
			_ = c.driver.SetSpeed(id, 0)
			st.status.Speed = 0
		}
	} else {
		// 退出就地操作：撤销手动状态，自动供水恢复可驱动。
		delete(c.manual, id)
		if st.status.Mode == model.PumpManual {
			st.status.Mode = model.PumpAuto
		}
		if st.status.Running && st.status.Zone != "" {
			speed := c.zoneSpeed(st.status.Zone)
			if err := c.driver.SetSpeed(id, speed); err == nil {
				st.status.Speed = speed
			}
		}
	}
	return nil
}

func (c *Controller) Manual(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.manual[id]
}

func (c *Controller) AutoDrivable(id string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, ok := c.pumps[id]
	if !ok {
		return false, model.ErrPumpNotFound
	}
	if c.manual[id] {
		return false, nil
	}
	return st.status.Mode == model.PumpAuto || st.status.Mode == model.PumpRestored, nil
}

func (c *Controller) ApplyZoneSequence(zone string, seq []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if zone == "" {
		return fmt.Errorf("zone must not be empty")
	}
	if len(seq) == 0 {
		return fmt.Errorf("sequence must not be empty")
	}
	seen := make(map[string]bool, len(seq))
	for _, id := range seq {
		st, ok := c.pumps[id]
		if !ok {
			return fmt.Errorf("sequence references unregistered pump %s", id)
		}
		if st.status.Zone != zone {
			return fmt.Errorf("pump %s does not belong to zone %s", id, zone)
		}
		if seen[id] {
			return fmt.Errorf("sequence contains duplicate pump %s", id)
		}
		seen[id] = true
	}
	c.sequence = append([]string(nil), seq...)
	c.redispatch()
	return nil
}

func (c *Controller) redispatch() {
	if len(c.sequence) == 0 {
		return
	}
	for _, id := range c.sequence {
		st, ok := c.pumps[id]
		if !ok {
			continue
		}
		if !st.status.Running || st.status.Mode != model.PumpAuto {
			continue
		}
		speed := c.zoneSpeed(st.status.Zone)
		if err := c.driver.SetSpeed(id, speed); err == nil {
			st.status.Speed = speed
		}
	}
}
