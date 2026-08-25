package press

import (
	"testing"

	"waterbooster/internal/pump"
	"waterbooster/internal/zone"
)

type stubDriver struct {
	speeds map[string]float64
}

func (d *stubDriver) Start(id string) error  { return nil }
func (d *stubDriver) Stop(id string) error   { return nil }
func (d *stubDriver) SetSpeed(id string, speed float64) error {
	d.speeds[id] = speed
	return nil
}

// 维修工就地操作一台泵后，自动供水循环（press.Drive）必须让开该泵、
// 继续驱动其余自动泵，且不得返回错误中断整条自动链路。
func TestDrive_SkipsManualPumpAndDrivesAutoPumps(t *testing.T) {
	drv := &stubDriver{speeds: map[string]float64{}}
	pumps := pump.NewController(drv)
	zones := zone.NewManager(pumps)
	ctrl := NewController(zones, pumps)

	if err := zones.AddZone("low", 3.0); err != nil {
		t.Fatalf("add zone: %v", err)
	}
	for _, id := range []string{"p1", "p2"} {
		if err := pumps.Register(id, "low"); err != nil {
			t.Fatalf("register %s: %v", id, err)
		}
		if err := pumps.Start(id); err != nil {
			t.Fatalf("start %s: %v", id, err)
		}
	}
	if err := ctrl.SetSequence("low", []string{"p1", "p2"}); err != nil {
		t.Fatalf("set sequence: %v", err)
	}

	// 自动供水下发转速，两台泵都应被驱动。
	if err := ctrl.Drive("low", 0.5); err != nil {
		t.Fatalf("drive all auto: %v", err)
	}
	if drv.speeds["p1"] != 0.5 || drv.speeds["p2"] != 0.5 {
		t.Fatalf("auto pumps not driven: p1=%v p2=%v", drv.speeds["p1"], drv.speeds["p2"])
	}

	// 维修工就地操作 p1 → 转入手动。
	if err := pumps.ApplyManual("p1", true); err != nil {
		t.Fatalf("apply manual p1: %v", err)
	}

	// 自动供水再次下发：p1 必须保持手动转速 0，p2 继续自动驱动，无错误。
	if err := ctrl.Drive("low", 0.7); err != nil {
		t.Fatalf("drive with manual pump must not error: %v", err)
	}
	if got := drv.speeds["p1"]; got != 0 {
		t.Fatalf("manual pump p1 must not be overridden, got %v", got)
	}
	if got := drv.speeds["p2"]; got != 0.7 {
		t.Fatalf("auto pump p2 must still be driven, got %v", got)
	}
}
