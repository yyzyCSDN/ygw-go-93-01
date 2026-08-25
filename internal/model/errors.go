package model

import "errors"

var (
	ErrPumpNotFound   = errors.New("pump not registered")
	ErrPumpFaulted    = errors.New("pump is faulted")
	ErrZoneNotFound   = errors.New("zone not registered")
	ErrNotRunning     = errors.New("pump is not running")
	ErrManualOverride = errors.New("pump under manual override")
	ErrTimeout        = errors.New("operation timed out")
	ErrRestoreFailed  = errors.New("restore writeback failed")
	ErrLevelNotReached = errors.New("tank level not reached")
)

func IsTimeout(err error) bool {
	return errors.Is(err, ErrTimeout)
}
