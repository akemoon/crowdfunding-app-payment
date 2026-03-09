package contribution

import "github.com/google/uuid"

type EventType int

const (
	EventTypeUnknown EventType = iota
	EventTypeCreated EventType = 1
)

type Event struct {
	// EventID is the contribution ID, used for idempotency on the consumer side.
	// TODO: if multiple topics share the same processed_events table, consider a
	// composite key (event_id, topic) to eliminate the theoretical UUID collision risk.
	EventID   uuid.UUID `json:"eventID"`
	Type      EventType `json:"type"`
	ProjectID uuid.UUID `json:"projectID"`
	Amount    int64     `json:"amount"`
	// TODO: include aggregated stats (currentAmount, contributionsNum, contributorsNum)
	// once CreateContribution returns them from the DB
}
