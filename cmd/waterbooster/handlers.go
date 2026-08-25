package main

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"time"

	"waterbooster/internal/model"
	"waterbooster/internal/record"
	"waterbooster/internal/rotate"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (svc *Service) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (svc *Service) handleListPumps(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pumps": svc.sortedPumps()})
}

func (svc *Service) handleStartPump(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if err := svc.alarm.EnsurePumpRunning(body.ID); err != nil {
		svc.events.Append(model.NewEvent("pump", "start", err.Error()))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	svc.events.Append(model.NewEvent("pump", "start", body.ID))
	if st, statusErr := svc.pumps.Status(body.ID); statusErr == nil && st != nil {
		svc.events.Append(model.NewEvent("pump", "detail", st.String()))
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "started"})
}

func (svc *Service) handleStartAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	started := svc.pumps.StartAll()
	writeJSON(w, http.StatusOK, map[string]int{"started": started})
}

func (svc *Service) handleStopAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	stopped := svc.pumps.StopAll()
	writeJSON(w, http.StatusOK, map[string]int{"stopped": stopped})
}

func (svc *Service) handleStopPump(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if err := svc.pumps.Stop(body.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
}

func (svc *Service) handleFaultPump(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if err := svc.pumps.MarkFaulted(body.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "faulted"})
}

func (svc *Service) handleRestorePump(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if err := svc.alarm.RestorePump(body.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "restored"})
}

func (svc *Service) handleWaitStable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID        string  `json:"id"`
		Target    float64 `json:"target"`
		TimeoutMS int     `json:"timeout_ms"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if body.TimeoutMS <= 0 {
		body.TimeoutMS = 5000
	}
	if err := svc.pumps.WaitStable(r.Context(), body.ID, body.Target, time.Duration(body.TimeoutMS)*time.Millisecond); err != nil {
		status := http.StatusInternalServerError
		if model.IsTimeout(err) {
			status = http.StatusRequestTimeout
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "stable"})
}

func (svc *Service) handleManualPump(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID     string `json:"id"`
		Manual bool   `json:"manual"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if err := svc.pumps.ApplyManual(body.ID, body.Manual); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "manual": svc.pumps.Manual(body.ID)})
}

func (svc *Service) handleZonePressure(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Name     string  `json:"name"`
		Pressure float64 `json:"pressure"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if err := svc.zones.UpdatePressure(body.Name, body.Pressure); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	svc.events.Append(model.NewEvent("zone", "pressure", body.Name))
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (svc *Service) handleSetZoneTarget(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Name   string  `json:"name"`
		Target float64 `json:"target"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if err := svc.zones.SetTarget(body.Name, body.Target); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	svc.regulator.Reset(body.Name)
	svc.events.Append(model.NewEvent("zone", "target", body.Name))
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (svc *Service) handleTankFill(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	err := svc.tank.Fill(r.Context(), 6*time.Second)
	if err != nil {
		writeJSON(w, http.StatusRequestTimeout, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "filled"})
}

func (svc *Service) handleRotate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Zone     string   `json:"zone"`
		Sequence []string `json:"sequence"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	sequence := body.Sequence
	if len(sequence) == 0 {
		sequence = rotate.NextSequence(svc.rotate.Current())
	}
	if err := svc.rotate.Swap(body.Zone, sequence); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	svc.events.Append(model.NewEvent("rotate", "swap", body.Zone))
	writeJSON(w, http.StatusOK, map[string]string{"status": "rotated"})
}

func (svc *Service) handleRotateReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	svc.rotate.Reset()
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset"})
}

func (svc *Service) handleReachConstant(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Zone string `json:"zone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if err := svc.press.ReachConstant(body.Zone); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "constant"})
}

func (svc *Service) handleRecover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := svc.alarm.Recover(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "recovered"})
}

func (svc *Service) handleListAlarms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"alarms": svc.alarm.List()})
}

func (svc *Service) handleResolveAlarm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if err := svc.alarm.Resolve(body.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "resolved"})
}

func (svc *Service) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"pumps":         svc.sortedPumps(),
		"zones":         svc.zones.List(),
		"tank":          svc.tank.Status(),
		"rotate":        svc.rotate.Phase(),
		"summary":       svc.pumps.Summary(),
		"journal":       svc.journal.Stats(),
		"primary":       rotate.PrimaryOf(svc.rotate.Current()),
		"healthy":       svc.pumps.Healthy(),
		"ready":         svc.pumps.ReadyCount(),
		"telemetry":     svc.press.AllTelemetry(),
		"capacity":      svc.tank.Capacity(5.0),
		"pumps_checksum": svc.pumpsChecksum(),
		"settling":      svc.press.SettleStates(0.1),
		"tank_history":  svc.tank.Recent(20),
		"faulted_ids":   svc.pumps.FaultedIDs(),
		"open_files":    svc.journal.OpenFiles(),
		"zone_speeds":   svc.zoneSpeeds(),
		"rotate_status": model.RotateStatus{Phase: svc.rotate.Phase(), Sequence: svc.rotate.Current()},
		"supply_mode":   string(svc.press.Mode()),
		"sequence":      svc.pumps.Sequence(),
		"journal_checksum": svc.journal.Checksum(),
		"tank_status":   svc.tank.Status().String(),
	})
}

func (svc *Service) handleJournal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	entries, err := record.ReadEntries(filepath.Join(svc.dir, "journal"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"entries":           entries,
		"checksum":          record.EntryChecksum(entries),
		"journal_checksum":  svc.journal.Checksum(),
	})
}

func (svc *Service) handleJournalArchive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	archived, err := record.ArchiveDir(filepath.Join(svc.dir, "journal"), 24*time.Hour)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"archived": archived})
}

func (svc *Service) handleJournalRotate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := svc.journal.Rotate(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "rotated"})
}

func (svc *Service) handleEscalate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if err := svc.alarm.Escalate(body.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "escalated"})
}

func (svc *Service) handleEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": svc.events.Recent(100)})
}
