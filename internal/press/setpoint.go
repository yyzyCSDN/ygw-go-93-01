package press

func Setpoint(target, pressure float64) float64 {
	delta := target - pressure
	speed := 0.3 + delta*0.2
	if speed < 0 {
		return 0
	}
	if speed > 1 {
		return 1
	}
	return speed
}

func (c *Controller) Adjust(zoneName string) error {
	target, err := c.zones.Target(zoneName)
	if err != nil {
		return err
	}
	pressure, err := c.zones.Pressure(zoneName)
	if err != nil {
		return err
	}
	speed := Setpoint(target, pressure)
	return c.Drive(zoneName, speed)
}
