package pump

import (
	"context"
	"errors"
	"testing"
	"time"

	"waterbooster/internal/model"
)

type timeoutDriver struct{}

func (timeoutDriver) Start(string) error            { return nil }
func (timeoutDriver) Stop(string) error             { return nil }
func (timeoutDriver) SetSpeed(string, float64) error { return nil }

func TestPressTimeoutRecovers(t *testing.T) {
	c := NewController(timeoutDriver{})
	if err := c.Register("p1", "A"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := c.WaitStable(ctx, "p1", 3.0, 20*time.Millisecond); !errors.Is(err, model.ErrTimeout) {
		t.Fatalf("first wait err = %v, want timeout", err)
	}
	if err := c.WaitStable(ctx, "p1", 3.0, 20*time.Millisecond); !errors.Is(err, model.ErrTimeout) {
		t.Fatalf("pump stuck after timeout: second wait err = %v, want timeout", err)
	}
}
