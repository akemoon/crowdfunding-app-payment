package project

import "github.com/google/uuid"

type EventType int

const (
	EventTypeUnknown  EventType = iota
	EventTypeFinished EventType = 1
)

type Event struct {
	EventID uuid.UUID `json:"eventID"`
	Type    EventType `json:"type"`
	Project Project   `json:"project"`
}
