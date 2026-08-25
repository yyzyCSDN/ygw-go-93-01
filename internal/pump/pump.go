package pump

import (
	"fmt"
	"sync"

	"waterbooster/internal/model"
)

type zoneState struct {
	target   float64
	pressure float64
}

type pumpState struct {
	status    model.PumpStatus
	adjusting bool
	stable    bool
}

type Controller struct {
	mu         sync.Mutex
	pumps      map[string]*pumpState
	zones      map[string]*zoneState
	driver     Driver
	speedCache map[string]float64
	sequence   []string
	manual     map[string]bool
}

func NewController(driver Driver) *Controller {
	return &Controller{
		pumps:      make(map[string]*pumpState),
		zones:      make(map[string]*zoneState),
		driver:     driver,
		speedCache: make(map[string]float64),
		manual:     make(map[string]bool),
	}
}

func (c *Controller) Register(id, zone string) error {
	if err := model.ValidatePumpID(id); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.pumps[id]; exists {
		return fmt.Errorf("pump %s already registered", id)
	}
	c.pumps[id] = &pumpState{
		status: model.PumpStatus{
			ID:    id,
			Zone:  zone,
			Mode:  model.PumpAuto,
			Speed: 0,
		},
	}
	if zone != "" {
		if _, ok := c.zones[zone]; !ok {
			c.zones[zone] = &zoneState{}
		}
	}
	return nil
}

func (c *Controller) Status(id string) (*model.PumpStatus, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, ok := c.pumps[id]
	if !ok {
		return nil, model.ErrPumpNotFound
	}
	clone := st.status
	return &clone, nil
}

func (c *Controller) Start(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, ok := c.pumps[id]
	if !ok {
		return model.ErrPumpNotFound
	}
	if st.status.Faulted {
		return model.ErrPumpFaulted
	}
	if st.status.Running {
		return fmt.Errorf("pump %s is already running", id)
	}
	if err := c.driver.Start(id); err != nil {
		st.status.Mode = model.PumpFault
		st.status.Faulted = true
		st.status.Running = false
		st.status.Speed = 0
		return fmt.Errorf("start pump %s: %w", id, err)
	}
	st.status.Running = true
	st.status.Faulted = false
	st.status.Mode = model.PumpAuto
	st.status.Speed = 0
	return nil
}

func (c *Controller) Stop(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, ok := c.pumps[id]
	if !ok {
		return model.ErrPumpNotFound
	}
	if !st.status.Running && st.status.Speed == 0 {
		return fmt.Errorf("pump %s is already stopped", id)
	}
	if err := c.driver.Stop(id); err != nil {
		return fmt.Errorf("stop pump %s: %w", id, err)
	}
	st.status.Running = false
	st.status.Speed = 0
	return nil
}

func (c *Controller) SetSpeed(id string, speed float64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, ok := c.pumps[id]
	if !ok {
		return model.ErrPumpNotFound
	}
	if !st.status.Running {
		return model.ErrNotRunning
	}
	// 自动供水不得覆盖维修工的就地操作：手动期间由自动路径下发的转速一律让开。
	if c.manual[id] {
		return model.ErrManualOverride
	}
	speed = clamp(speed, 0, 1)
	if err := c.driver.SetSpeed(id, speed); err != nil {
		return fmt.Errorf("set speed pump %s: %w", id, err)
	}
	st.status.Speed = speed
	return nil
}

func (c *Controller) MarkFaulted(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, ok := c.pumps[id]
	if !ok {
		return model.ErrPumpNotFound
	}
	st.status.Mode = model.PumpFault
	st.status.Faulted = true
	st.status.Running = false
	return nil
}

func (c *Controller) Restore(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, ok := c.pumps[id]
	if !ok {
		return model.ErrPumpNotFound
	}
	if !st.status.Faulted {
		return fmt.Errorf("pump %s is not faulted", id)
	}
	st.status.Mode = model.PumpRestored
	st.status.Faulted = false
	st.status.Running = false
	st.status.Speed = 0
	return nil
}

func (c *Controller) List() []model.PumpStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]model.PumpStatus, 0, len(c.pumps))
	for _, st := range c.pumps {
		out = append(out, st.status)
	}
	return out
}

func (c *Controller) Snapshot() map[string]model.PumpStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]model.PumpStatus, len(c.pumps))
	for id, st := range c.pumps {
		out[id] = st.status
	}
	return out
}

func (c *Controller) Recover(snapshot map[string]model.PumpStatus) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, status := range snapshot {
		existing := c.pumps[id]
		if existing == nil {
			existing = &pumpState{}
			c.pumps[id] = existing
		}
		existing.status = status
		existing.adjusting = false
		existing.stable = false
		// 恢复持久化状态时同步手动标记，避免重启后自动供水再次覆盖就地操作的手动泵。
		if status.Mode == model.PumpManual {
			c.manual[id] = true
		} else {
			delete(c.manual, id)
		}
	}
	return nil
}

func (c *Controller) finishWait(st *pumpState, stable bool) {
	st.adjusting = false
	st.stable = stable
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
