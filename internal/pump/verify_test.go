package pump

import (
	"testing"

	"waterbooster/internal/model"
)

type okDriver struct{}

func (okDriver) Start(string) error            { return nil }
func (okDriver) Stop(string) error             { return nil }
func (okDriver) SetSpeed(string, float64) error { return nil }

func TestRecoveryUsesLatestSnapshot(t *testing.T) {
	c := NewController(okDriver{})
	if err := c.Register("p1", "A"); err != nil {
		t.Fatal(err)
	}
	if err := c.MarkFaulted("p1"); err != nil {
		t.Fatal(err)
	}
	if err := c.Restore("p1"); err != nil {
		t.Fatal(err)
	}
	latest := c.Snapshot()

	c2 := NewController(okDriver{})
	if err := c2.Recover(latest); err != nil {
		t.Fatal(err)
	}
	st, err := c2.Status("p1")
	if err != nil {
		t.Fatalf("pump not rebuilt from latest snapshot: %v", err)
	}
	if st.Mode != model.PumpRestored {
		t.Fatalf("recovery used stale snapshot: mode = %s, want restored", st.Mode)
	}
}
