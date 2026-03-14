package project

type EventType int

const (
	EventTypeUnknown  EventType = iota
	EventTypeFinished EventType = 1
)

type Event struct {
	Type    EventType `json:"type"`
	Project Project   `json:"project"`
}
