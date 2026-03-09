package project

import "github.com/google/uuid"

type EventType int

const (
	EventTypeUnknown  EventType = iota
	EventTypeFinished EventType = 1
)

type Project struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"userID"`
}

type Event struct {
	EventID uuid.UUID `json:"eventID"`
	Type    EventType `json:"type"`
	Project Project   `json:"project"`
}
