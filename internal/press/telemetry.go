package press

type Telemetry struct {
	Zone     string  `json:"zone"`
	Target   float64 `json:"target"`
	Pressure float64 `json:"pressure"`
	Speed    float64 `json:"speed"`
}

func (c *Controller) Telemetry(zone string) (Telemetry, error) {
	target, err := c.zones.Target(zone)
	if err != nil {
		return Telemetry{}, err
	}
	pressure, err := c.zones.Pressure(zone)
	if err != nil {
		return Telemetry{}, err
	}
	return Telemetry{
		Zone:     zone,
		Target:   target,
		Pressure: pressure,
		Speed:    Setpoint(target, pressure),
	}, nil
}

func (c *Controller) AllTelemetry() []Telemetry {
	zones := c.zones.List()
	out := make([]Telemetry, 0, len(zones))
	for _, entry := range zones {
		item, err := c.Telemetry(entry.Name)
		if err != nil {
			continue
		}
		out = append(out, item)
	}
	return out
}
