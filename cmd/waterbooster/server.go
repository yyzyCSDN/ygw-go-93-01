package main

import (
	"net/http"
	"os"
	"path/filepath"
)

func (svc *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", svc.handleHealth)
	mux.HandleFunc("/api/v1/pumps", svc.handleListPumps)
	mux.HandleFunc("/api/v1/pumps/start", svc.handleStartPump)
	mux.HandleFunc("/api/v1/pumps/start-all", svc.handleStartAll)
	mux.HandleFunc("/api/v1/pumps/stop-all", svc.handleStopAll)
	mux.HandleFunc("/api/v1/pumps/stop", svc.handleStopPump)
	mux.HandleFunc("/api/v1/pumps/fault", svc.handleFaultPump)
	mux.HandleFunc("/api/v1/pumps/restore", svc.handleRestorePump)
	mux.HandleFunc("/api/v1/pumps/stable", svc.handleWaitStable)
	mux.HandleFunc("/api/v1/pumps/manual", svc.handleManualPump)
	mux.HandleFunc("/api/v1/zones/pressure", svc.handleZonePressure)
	mux.HandleFunc("/api/v1/zones/target", svc.handleSetZoneTarget)
	mux.HandleFunc("/api/v1/tank/fill", svc.handleTankFill)
	mux.HandleFunc("/api/v1/rotate", svc.handleRotate)
	mux.HandleFunc("/api/v1/rotate/reset", svc.handleRotateReset)
	mux.HandleFunc("/api/v1/supply/constant", svc.handleReachConstant)
	mux.HandleFunc("/api/v1/recover", svc.handleRecover)
	mux.HandleFunc("/api/v1/alarms", svc.handleListAlarms)
	mux.HandleFunc("/api/v1/alarms/escalate", svc.handleEscalate)
	mux.HandleFunc("/api/v1/alarms/resolve", svc.handleResolveAlarm)
	mux.HandleFunc("/api/v1/status", svc.handleStatus)
	mux.HandleFunc("/api/v1/journal", svc.handleJournal)
	mux.HandleFunc("/api/v1/journal/archive", svc.handleJournalArchive)
	mux.HandleFunc("/api/v1/journal/rotate", svc.handleJournalRotate)
	mux.HandleFunc("/api/v1/events", svc.handleEvents)
	mux.HandleFunc("/api/v1/report", svc.handleReport)
	mux.HandleFunc("/", svc.handleConsole)
	return mux
}

func (svc *Service) handleConsole(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	html, err := os.ReadFile(filepath.Join(svc.dir, "..", "web", "console.html"))
	if err != nil {
		http.Error(w, "console unavailable", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(html)
}
