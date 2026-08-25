package main

import (
	"sync"

	"waterbooster/internal/model"
)

type eventLog struct {
	mu     sync.Mutex
	events []model.Event
	limit  int
}

func newEventLog(limit int) *eventLog {
	return &eventLog{limit: limit}
}

func (l *eventLog) Append(event model.Event) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, event)
	if len(l.events) > l.limit {
		l.events = l.events[len(l.events)-l.limit:]
	}
}

func (l *eventLog) Recent(limit int) []model.Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	if limit <= 0 || limit > len(l.events) {
		limit = len(l.events)
	}
	out := make([]model.Event, limit)
	copy(out, l.events[len(l.events)-limit:])
	return out
}

var _ model.EventLog = (*eventLog)(nil)
