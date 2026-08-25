package alarm

import (
	"errors"
	"testing"

	"waterbooster/internal/model"
	"waterbooster/internal/pump"
)

type failStore struct{}

func (failStore) SavePumpState(string, model.PumpStatus) error { return errors.New("write failed") }
func (failStore) LoadSnapshot() (map[string]model.PumpStatus, error) {
	return map[string]model.PumpStatus{}, nil
}
func (failStore) SaveAlarm(model.AlarmRecord) error { return nil }

type okDriver struct{}

func (okDriver) Start(string) error            { return nil }
func (okDriver) Stop(string) error             { return nil }
func (okDriver) SetSpeed(string, float64) error { return nil }

func TestRestoreWritebackErrorNotSwallowed(t *testing.T) {
	c := pump.NewController(okDriver{})
	if err := c.Register("p1", "A"); err != nil {
		t.Fatal(err)
	}
	if err := c.MarkFaulted("p1"); err != nil {
		t.Fatal(err)
	}
	a := NewManager(failStore{}, c)
	if err := a.RestorePump("p1"); err == nil {
		t.Fatalf("restore writeback error was swallowed")
	}
	st, err := c.Status("p1")
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode == model.PumpRestored {
		t.Fatalf("pump marked restored despite failed writeback")
	}
}
