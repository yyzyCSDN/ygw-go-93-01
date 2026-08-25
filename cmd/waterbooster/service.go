package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"waterbooster/internal/alarm"
	"waterbooster/internal/model"
	"waterbooster/internal/press"
	"waterbooster/internal/pump"
	"waterbooster/internal/record"
	"waterbooster/internal/rotate"
	"waterbooster/internal/tank"
	"waterbooster/internal/zone"
)

type Store struct {
	dir string
	mu  sync.Mutex
}

func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

func (s *Store) SavePumpState(id string, status model.PumpStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	pumpsDir := filepath.Join(s.dir, "pumps")
	if err := os.MkdirAll(pumpsDir, 0o755); err != nil {
		return err
	}
	data, err := alarm.EncodePump(status)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(pumpsDir, id+".json"), data, 0o644)
}

func (s *Store) LoadSnapshot() (map[string]model.PumpStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pumpsDir := filepath.Join(s.dir, "pumps")
	entries, err := os.ReadDir(pumpsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]model.PumpStatus{}, nil
		}
		return nil, err
	}
	out := make(map[string]model.PumpStatus, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(pumpsDir, entry.Name()))
		if err != nil {
			return nil, err
		}
		status, err := alarm.DecodePump(data)
		if err != nil {
			return nil, err
		}
		out[status.ID] = status
	}
	return out, nil
}

func (s *Store) SaveAlarm(rec model.AlarmRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	alarmsPath := filepath.Join(s.dir, "alarms.jsonl")
	data, err := alarm.EncodeAlarm(rec)
	if err != nil {
		return err
	}
	handle, err := os.OpenFile(alarmsPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer handle.Close()
	_, err = handle.Write(append(data, '\n'))
	return err
}

type simulatedDriver struct {
	mu      sync.Mutex
	running map[string]bool
	speed   map[string]float64
}

func newSimulatedDriver() *simulatedDriver {
	return &simulatedDriver{
		running: make(map[string]bool),
		speed:   make(map[string]float64),
	}
}

func (d *simulatedDriver) Start(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.running[id] = true
	return nil
}

func (d *simulatedDriver) Stop(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.running[id] = false
	return nil
}

func (d *simulatedDriver) SetSpeed(id string, speed float64) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.speed[id] = speed
	return nil
}

type levelSensor struct {
	mu    sync.Mutex
	level float64
}

func (s *levelSensor) Level() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.level
}

func (s *levelSensor) Set(level float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.level = level
}

type Service struct {
	dir     string
	pumps   *pump.Controller
	zones   *zone.Manager
	press   *press.Controller
	tank    *tank.Monitor
	rotate  *rotate.Manager
	alarm   *alarm.Manager
	journal *record.Journal
	store   *Store
	sensor  *levelSensor
	events  *eventLog
	regulator *press.Regulator
}

func NewService(dir string) (*Service, error) {
	driver := newSimulatedDriver()
	sensor := &levelSensor{level: 1.8}
	store := NewStore(dir)

	pumps := pump.NewController(driver)
	zones := zone.NewManager(pumps)
	pressController := press.NewController(zones, pumps)
	tankMonitor := tank.NewMonitor(sensor, pumps)
	rotateManager := rotate.NewManager(pumps)
	alarmManager := alarm.NewManager(store, pumps)

	journal, err := record.NewJournal(filepath.Join(dir, "journal"))
	if err != nil {
		return nil, err
	}

	service := &Service{
		dir:     dir,
		pumps:   pumps,
		zones:   zones,
		press:   pressController,
		tank:    tankMonitor,
		rotate:  rotateManager,
		alarm:   alarmManager,
		journal: journal,
		store:   store,
		sensor:  sensor,
		events:  newEventLog(200),
		regulator: press.NewRegulator(0.05),
	}
	if err := service.seed(); err != nil {
		return nil, err
	}
	return service, nil
}

func (svc *Service) seed() error {
	zones := []struct {
		name   string
		target float64
	}{
		{name: "low", target: 3.0},
		{name: "mid", target: 3.2},
		{name: "high", target: 3.5},
	}
	for _, z := range zones {
		if err := svc.zones.AddZone(z.name, z.target); err != nil {
			return err
		}
	}
	pumpSeeds := []struct {
		id   string
		zone string
	}{
		{id: "p1", zone: "low"},
		{id: "p2", zone: "low"},
		{id: "p3", zone: "mid"},
		{id: "p4", zone: "high"},
	}
	for _, p := range pumpSeeds {
		if err := svc.pumps.Register(p.id, p.zone); err != nil {
			return err
		}
	}
	lowOrder := rotate.BalanceWear([]model.PumpStatus{
		{ID: "p1"},
		{ID: "p2"},
	}, map[string]float64{"p1": 120, "p2": 80})
	_ = svc.press.SetSequence("low", lowOrder)
	_ = svc.press.SetSequence("mid", []string{"p3"})
	_ = svc.press.SetSequence("high", []string{"p4"})
	svc.tank.Configure(3.0, "p1")
	return nil
}

func (svc *Service) pumpsChecksum() uint64 {
	list := svc.sortedPumps()
	ids := make([]string, 0, len(list))
	for _, status := range list {
		ids = append(ids, status.ID)
	}
	return record.HashBytes([]byte(strings.Join(ids, ",")))
}

func (svc *Service) sortedPumps() []model.PumpStatus {
	list := svc.pumps.List()
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

func (svc *Service) Close() error {
	snapshot := svc.pumps.Snapshot()
	for id, status := range snapshot {
		_ = svc.store.SavePumpState(id, status)
	}
	return svc.journal.Close()
}

func (svc *Service) zoneSpeeds() map[string]float64 {
	out := make(map[string]float64)
	for _, entry := range svc.zones.List() {
		out[entry.Name] = svc.pumps.ZoneSpeed(entry.Name)
	}
	return out
}

func (svc *Service) String() string {
	return fmt.Sprintf("waterbooster service dir=%s", svc.dir)
}
