package project

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusActive   = "active"
	StatusFinished = "finished"
)

type Project struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"userID"`
	Category     string    `json:"category"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Currency     string    `json:"currency"`
	GoalAmount   int64     `json:"goalAmount"`
	CurrAmount   int64     `json:"currAmount"`
	StartDate    time.Time `json:"startDate"`
	DurationDays int       `json:"durationDays"`
	Status       Status    `json:"status"`
}
