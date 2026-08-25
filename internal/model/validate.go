package model

import "fmt"

func ValidatePumpID(id string) error {
	if id == "" {
		return fmt.Errorf("pump id must not be empty")
	}
	if len(id) > 32 {
		return fmt.Errorf("pump id too long: %d", len(id))
	}
	return nil
}

func ValidateZoneName(name string) error {
	if name == "" {
		return fmt.Errorf("zone name must not be empty")
	}
	if len(name) > 32 {
		return fmt.Errorf("zone name too long: %d", len(name))
	}
	return nil
}

func ValidateSpeed(speed float64) error {
	if speed < 0 || speed > 1 {
		return fmt.Errorf("speed out of range: %f", speed)
	}
	return nil
}

func ValidatePressure(pressure float64) error {
	if pressure < 0 {
		return fmt.Errorf("pressure must not be negative: %f", pressure)
	}
	return nil
}
