package pump

import (
	"errors"
	"testing"

	"waterbooster/internal/model"
)

// recordingDriver 记录下发到每台泵的最后一次转速。
type recordingDriver struct {
	speeds  map[string]float64
	running map[string]bool
}

func newRecordingDriver() *recordingDriver {
	return &recordingDriver{speeds: map[string]float64{}, running: map[string]bool{}}
}

func (d *recordingDriver) Start(id string) error  { d.running[id] = true; return nil }
func (d *recordingDriver) Stop(id string) error   { d.running[id] = false; return nil }
func (d *recordingDriver) SetSpeed(id string, speed float64) error {
	d.speeds[id] = speed
	return nil
}

func newTestController(t *testing.T) (*Controller, *recordingDriver) {
	t.Helper()
	drv := newRecordingDriver()
	c := NewController(drv)
	if err := c.Register("p1", "low"); err != nil {
		t.Fatalf("register p1: %v", err)
	}
	c.SetZoneTarget("low", 3.0) // 在 Register 后建立分区目标，供 zoneSpeed 计算
	return c, drv
}

func startPump(t *testing.T, c *Controller, id string) {
	t.Helper()
	if err := c.Start(id); err != nil {
		t.Fatalf("start %s: %v", id, err)
	}
}

// 维修工就地操作后，自动路径下发的转速必须被挡住、不得覆盖手动状态。
func TestApplyManual_BlocksAutoSpeedOverride(t *testing.T) {
	c, drv := newTestController(t)
	startPump(t, c, "p1")

	// 先让自动供水下转速，确认驱动链路正常工作。
	if err := c.SetSpeed("p1", 0.5); err != nil {
		t.Fatalf("auto set speed before manual: %v", err)
	}
	if got := drv.speeds["p1"]; got != 0.5 {
		t.Fatalf("auto speed not applied, got %v", got)
	}

	// 维修工就地操作 → 转入手动。
	if err := c.ApplyManual("p1", true); err != nil {
		t.Fatalf("apply manual: %v", err)
	}
	if got := drv.speeds["p1"]; got != 0 {
		t.Fatalf("manual should zero speed, got %v", got)
	}
	if !c.Manual("p1") {
		t.Fatal("Manual() must reflect manual state after ApplyManual(true)")
	}
	if drivable, _ := c.AutoDrivable("p1"); drivable {
		t.Fatal("AutoDrivable() must be false under manual override")
	}

	// 自动供水再次尝试下发转速：必须被挡住，不得覆盖手动转速。
	err := c.SetSpeed("p1", 0.8)
	if !errors.Is(err, model.ErrManualOverride) {
		t.Fatalf("auto SetSpeed under manual must return ErrManualOverride, got %v", err)
	}
	if got := drv.speeds["p1"]; got != 0 {
		t.Fatalf("auto path must not override manual speed, driver got %v", got)
	}

	// 退出就地操作 → 自动恢复可驱动并立即补回自动转速。
	if err := c.ApplyManual("p1", false); err != nil {
		t.Fatalf("clear manual: %v", err)
	}
	if c.Manual("p1") {
		t.Fatal("Manual() must be false after clearing manual")
	}
	if err := c.SetSpeed("p1", 0.6); err != nil {
		t.Fatalf("auto set speed after manual cleared: %v", err)
	}
	if got := drv.speeds["p1"]; got != 0.6 {
		t.Fatalf("auto speed not restored after manual clear, got %v", got)
	}
}

// 重启恢复持久化状态后，手动泵仍须被自动供水挡住。
func TestRecover_SyncsManualFlag(t *testing.T) {
	c, drv := newTestController(t)
	startPump(t, c, "p1")
	if err := c.ApplyManual("p1", true); err != nil {
		t.Fatalf("apply manual: %v", err)
	}
	snapshot := c.Snapshot()

	// 模拟重启：新建控制器，从快照恢复。
	fresh := NewController(drv)
	if err := fresh.Recover(snapshot); err != nil {
		t.Fatalf("recover: %v", err)
	}
	if !fresh.Manual("p1") {
		t.Fatal("Recover() must sync manual flag from persisted PumpManual mode")
	}
	err := fresh.SetSpeed("p1", 0.9)
	if !errors.Is(err, model.ErrManualOverride) {
		t.Fatalf("auto SetSpeed after recover must be blocked, got %v", err)
	}
}
