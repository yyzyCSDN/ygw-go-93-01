package model

import "fmt"

type PumpMode string

const (
	PumpAuto     PumpMode = "auto"
	PumpManual   PumpMode = "manual"
	PumpFault    PumpMode = "fault"
	PumpRestored PumpMode = "restored"
)

type SupplyMode string

const (
	SupplyIdle         SupplyMode = "idle"
	SupplyPressurizing SupplyMode = "pressurizing"
	SupplyConstant     SupplyMode = "constant"
	SupplyStopping     SupplyMode = "stopping"
)

type TankPhase string

const (
	TankIdle    TankPhase = "idle"
	TankFilling TankPhase = "filling"
	TankHigh    TankPhase = "high"
	TankLow     TankPhase = "low"
)

type RotatePhase string

const (
	RotateIdle    RotatePhase = "idle"
	RotateSwapping RotatePhase = "swapping"
	RotateSettled RotatePhase = "settled"
)

type PumpStatus struct {
	ID      string   `json:"id"`
	Mode    PumpMode `json:"mode"`
	Running bool     `json:"running"`
	Speed   float64  `json:"speed"`
	Faulted bool     `json:"faulted"`
	Zone    string   `json:"zone"`
}

type ZoneStatus struct {
	Name     string  `json:"name"`
	Pressure float64 `json:"pressure"`
	Target   float64 `json:"target"`
}

type TankStatus struct {
	Phase   TankPhase `json:"phase"`
	Level   float64   `json:"level"`
	Target  float64   `json:"target"`
	Filling bool      `json:"filling"`
}

type AlarmRecord struct {
	ID        string `json:"id"`
	PumpID    string `json:"pump_id"`
	Kind      string `json:"kind"`
	Severity  string `json:"severity"`
	Resolved  bool   `json:"resolved"`
	Message   string `json:"message"`
}

type RotateStatus struct {
	Phase    RotatePhase `json:"phase"`
	Sequence []string    `json:"sequence"`
}

func (s PumpStatus) String() string {
	return fmt.Sprintf("pump %s mode=%s running=%v speed=%.3f", s.ID, s.Mode, s.Running, s.Speed)
}

func (s TankStatus) String() string {
	return fmt.Sprintf("tank phase=%s level=%.3f target=%.3f filling=%v", s.Phase, s.Level, s.Target, s.Filling)
}
