package pump

import "testing"

type okDriver struct{}

func (okDriver) Start(string) error            { return nil }
func (okDriver) Stop(string) error             { return nil }
func (okDriver) SetSpeed(string, float64) error { return nil }

func TestManualStateSyncedToAuto(t *testing.T) {
	c := NewController(okDriver{})
	if err := c.Register("p1", "A"); err != nil {
		t.Fatal(err)
	}
	if err := c.ApplyManual("p1", true); err != nil {
		t.Fatal(err)
	}
	if !c.Manual("p1") {
		t.Fatalf("manual state was not synced")
	}
}
