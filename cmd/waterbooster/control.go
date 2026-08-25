package main

import (
	"context"
	"math/rand"
	"sync"
	"time"

	"waterbooster/internal/tank"
	"waterbooster/internal/zone"
)

type pressureSource struct {
	mu     sync.Mutex
	values map[string]float64
	target map[string]float64
}

func (s *pressureSource) Read(name string) (float64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.values[name], nil
}

func (s *pressureSource) perturb(rng *rand.Rand) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for name, value := range s.values {
		target := s.target[name]
		next := zone.Stabilize(target, value, 0.18)
		next += (rng.Float64() - 0.5) * 0.08
		if next < 0.5 {
			next = 0.5
		}
		if next > 6 {
			next = 6
		}
		s.values[name] = next
	}
}

func (svc *Service) Run(ctx context.Context) {
	source := &pressureSource{
		values: make(map[string]float64),
		target: make(map[string]float64),
	}
	for _, entry := range svc.zones.List() {
		source.values[entry.Name] = entry.Target
		source.target[entry.Name] = entry.Target
	}
	monitor := zone.NewMonitor(svc.zones, source)
	scheduler := tank.NewScheduler(svc.tank, 2*time.Second)
	rng := rand.New(rand.NewSource(7))
	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			source.perturb(rng)
			if err := monitor.Sample(); err != nil {
				continue
			}
			priorities := svc.zones.Priorities()
			deficient := zone.MostDeficient(priorities)
			for _, priority := range priorities {
				drift, err := monitor.Drift(priority.Name)
				if err != nil {
					continue
				}
				_ = svc.press.Adjust(priority.Name)
				if priority.Name == deficient || drift > 0.05 {
					speed := svc.pumps.ZoneSpeed(priority.Name)
					speed = svc.regulator.Step(priority.Name, speed)
					_ = svc.press.Drive(priority.Name, speed)
				}
			}
			svc.tank.Observe(svc.sensor.Level())
			scheduler.Step(ctx)
		}
	}
}
