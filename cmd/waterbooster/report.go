package main

import (
	"net/http"
)

type Report struct {
	Summary   any `json:"summary"`
	Telemetry any `json:"telemetry"`
	Settling  any `json:"settling"`
	Healthy   any `json:"healthy"`
	Capacity  any `json:"capacity"`
	Checksum  any `json:"checksum"`
}

func (svc *Service) buildReport() Report {
	return Report{
		Summary:   svc.pumps.Summary(),
		Telemetry: svc.press.AllTelemetry(),
		Settling:  svc.press.SettleStates(0.1),
		Healthy:   svc.pumps.Healthy(),
		Capacity:  svc.tank.Capacity(5.0),
		Checksum:  svc.pumpsChecksum(),
	}
}

func (svc *Service) handleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, svc.buildReport())
}
