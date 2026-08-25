package tank

import (
	"context"
	"time"

	"waterbooster/internal/model"
)

type Scheduler struct {
	monitor *Monitor
	timeout time.Duration
}

func NewScheduler(monitor *Monitor, timeout time.Duration) *Scheduler {
	return &Scheduler{
		monitor: monitor,
		timeout: timeout,
	}
}

func (s *Scheduler) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.Step(ctx)
		}
	}
}

func (s *Scheduler) Step(ctx context.Context) bool {
	phase := s.monitor.Phase()
	if phase != model.TankLow && phase != model.TankIdle {
		return false
	}
	return s.monitor.Fill(ctx, s.timeout) == nil
}
