package press

import (
	"errors"
	"fmt"
	"sync"

	"waterbooster/internal/model"
	"waterbooster/internal/pump"
	"waterbooster/internal/zone"
)

type Controller struct {
	mu       sync.Mutex
	mode     model.SupplyMode
	zones    *zone.Manager
	pumps    *pump.Controller
	sequence map[string][]string
}

func NewController(z *zone.Manager, p *pump.Controller) *Controller {
	return &Controller{
		mode:     model.SupplyIdle,
		zones:    z,
		pumps:    p,
		sequence: make(map[string][]string),
	}
}

func (c *Controller) Mode() model.SupplyMode {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.mode
}

func (c *Controller) SetSequence(zone string, seq []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(seq) == 0 {
		return fmt.Errorf("zone %s sequence must not be empty", zone)
	}
	if err := c.pumps.ApplyZoneSequence(zone, seq); err != nil {
		return err
	}
	c.sequence[zone] = append([]string(nil), seq...)
	return nil
}

func (c *Controller) Start(zoneName string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !model.SupplyCanPressurize(c.mode) {
		return fmt.Errorf("supply cannot pressurize from mode %s", c.mode)
	}
	if _, err := c.zones.Target(zoneName); err != nil {
		return fmt.Errorf("unknown zone %s: %w", zoneName, err)
	}
	c.mode = model.NextSupplyMode(c.mode)
	return nil
}

func (c *Controller) ReachConstant(zoneName string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.mode != model.SupplyPressurizing {
		return fmt.Errorf("supply cannot reach constant from mode %s", c.mode)
	}
	c.mode = model.NextSupplyMode(c.mode)
	return nil
}

func (c *Controller) Stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !model.SupplyCanStop(c.mode) {
		return fmt.Errorf("supply cannot stop from mode %s", c.mode)
	}
	c.mode = model.NextSupplyMode(c.mode)
	for _, id := range c.pumps.List() {
		if id.Running {
			_ = c.pumps.Stop(id.ID)
		}
	}
	c.mode = model.NextSupplyMode(c.mode)
	return nil
}

func (c *Controller) Drive(zoneName string, speed float64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := model.ValidateSpeed(speed); err != nil {
		return err
	}
	seq, ok := c.sequence[zoneName]
	if !ok {
		return fmt.Errorf("zone %s has no supply sequence", zoneName)
	}
	for _, id := range seq {
		st, err := c.pumps.Status(id)
		if err != nil {
			return fmt.Errorf("read pump %s status: %w", id, err)
		}
		if st == nil {
			continue
		}
		if !st.Running {
			continue
		}
		// 维修工就地操作的手动泵：自动供水让开、跳过该泵，继续驱动其余自动泵。
		if drivable, _ := c.pumps.AutoDrivable(id); !drivable {
			continue
		}
		if err := c.pumps.SetSpeed(id, speed); err != nil {
			if errors.Is(err, model.ErrManualOverride) {
				continue
			}
			return fmt.Errorf("drive pump %s: %w", id, err)
		}
	}
	return nil
}
