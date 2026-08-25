package tank

import (
	"context"
	"testing"
	"time"

	"waterbooster/internal/model"
)

type staticSensor struct {
	level float64
}

func (s staticSensor) Level() float64 { return s.level }

func TestTankWaitTimeoutHandled(t *testing.T) {
	m := NewMonitor(staticSensor{level: 0.5}, nil)
	m.Configure(3.0, "")
	m.Observe(0.5)
	if err := m.Fill(context.Background(), 20*time.Millisecond); err == nil {
		t.Fatalf("tank fill timeout was ignored")
	}
	if m.Phase() == model.TankHigh {
		t.Fatalf("tank marked high despite level not reached")
	}
}
