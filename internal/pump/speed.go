package pump

import (
	"context"
	"math"
	"time"

	"waterbooster/internal/model"
)

func (c *Controller) computeZoneSpeed(zone string) float64 {
	z := c.zones[zone]
	if z == nil {
		return 0
	}
	delta := z.target - z.pressure
	return clamp(0.3+delta*0.2, 0, 1)
}

func (c *Controller) zoneSpeed(zone string) float64 {
	if v, ok := c.speedCache[zone]; ok {
		return v
	}
	v := c.computeZoneSpeed(zone)
	c.speedCache[zone] = v
	return v
}

func (c *Controller) ZoneSpeed(zone string) float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.zoneSpeed(zone)
}

func (c *Controller) SetZoneTarget(zone string, target float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	z := c.zones[zone]
	if z == nil {
		z = &zoneState{}
		c.zones[zone] = z
	}
	z.target = target
	delete(c.speedCache, zone)
	c.applyZone(zone)
}

func (c *Controller) OnPressure(zone string, pressure float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	z := c.zones[zone]
	if z == nil {
		z = &zoneState{}
		c.zones[zone] = z
	}
	z.pressure = pressure
	delete(c.speedCache, zone)
	speed := c.computeZoneSpeed(zone)
	c.speedCache[zone] = speed
	for _, st := range c.pumps {
		if st.status.Zone != zone {
			continue
		}
		if !st.status.Running || st.status.Mode != model.PumpAuto {
			continue
		}
		if err := c.driver.SetSpeed(st.status.ID, speed); err != nil {
			st.status.Faulted = true
			continue
		}
		st.status.Speed = speed
		st.status.Faulted = false
	}
}

func (c *Controller) invalidateZoneSpeed(zone string) {
	delete(c.speedCache, zone)
	speed := c.zoneSpeed(zone)
	for _, st := range c.pumps {
		if st.status.Zone != zone {
			continue
		}
		if !st.status.Running || st.status.Mode != model.PumpAuto {
			continue
		}
		if err := c.driver.SetSpeed(st.status.ID, speed); err == nil {
			st.status.Speed = speed
		}
	}
}

func (c *Controller) applyZone(zone string) {
	c.invalidateZoneSpeed(zone)
}

func (c *Controller) WaitStable(ctx context.Context, id string, target float64, timeout time.Duration) error {
	c.mu.Lock()
	st, ok := c.pumps[id]
	if !ok {
		c.mu.Unlock()
		return model.ErrPumpNotFound
	}
	if st.adjusting {
		c.mu.Unlock()
		return model.ErrNotRunning
	}
	st.adjusting = true
	c.mu.Unlock()

	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-waitCtx.Done():
			c.mu.Lock()
			c.finishWait(st, false)
			st.status.Speed = 0
			c.mu.Unlock()
			return model.ErrTimeout
		case <-ticker.C:
			if c.withinBand(id, target) {
				c.mu.Lock()
				c.finishWait(st, true)
				st.status.Speed = c.zoneSpeed(st.status.Zone)
				c.mu.Unlock()
				return nil
			}
		}
	}
}

func (c *Controller) withinBand(id string, target float64) bool {
	c.mu.Lock()
	st := c.pumps[id]
	var zone string
	if st != nil {
		zone = st.status.Zone
	}
	z := c.zones[zone]
	c.mu.Unlock()
	if z == nil {
		return false
	}
	return math.Abs(z.pressure-target) <= 0.05
}
