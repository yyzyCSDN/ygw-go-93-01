package pump

func (c *Controller) StartAll() int {
	c.mu.Lock()
	ids := make([]string, 0, len(c.pumps))
	for id := range c.pumps {
		ids = append(ids, id)
	}
	c.mu.Unlock()

	started := 0
	for _, id := range ids {
		if c.Start(id) == nil {
			started++
		}
	}
	return started
}

func (c *Controller) StopAll() int {
	c.mu.Lock()
	ids := make([]string, 0, len(c.pumps))
	for id := range c.pumps {
		ids = append(ids, id)
	}
	c.mu.Unlock()

	stopped := 0
	for _, id := range ids {
		if c.Stop(id) == nil {
			stopped++
		}
	}
	return stopped
}

func (c *Controller) Healthy() bool {
	return c.Summary().Faulted == 0
}

func (c *Controller) ReadyCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	ready := 0
	for _, st := range c.pumps {
		if !st.status.Faulted {
			ready++
		}
	}
	return ready
}
