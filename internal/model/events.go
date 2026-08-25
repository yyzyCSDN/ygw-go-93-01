package model

import "time"

type Event struct {
	Time      time.Time `json:"time"`
	Component string    `json:"component"`
	Action    string    `json:"action"`
	Detail    string    `json:"detail"`
}

func NewEvent(component, action, detail string) Event {
	return Event{
		Time:      time.Now().UTC(),
		Component: component,
		Action:    action,
		Detail:    detail,
	}
}

type EventLog interface {
	Append(Event)
	Recent(limit int) []Event
}
