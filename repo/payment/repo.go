package payment

import (
	"context"

	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/google/uuid"
)

type Repo interface {
	CreateContribution(ctx context.Context, userID uuid.UUID, req domain.ContributeReq) (uuid.UUID, error)
	// PayoutWithEvent atomically marks the kafka event as processed and creates a payout.
	// Returns ErrAlreadyProcessed if event_id was already handled.
	PayoutWithEvent(ctx context.Context, eventID uuid.UUID, projectID uuid.UUID) error
	GetProjectStats(ctx context.Context, projectID uuid.UUID) (domain.ProjectStats, error)
	GetUserStats(ctx context.Context, userID uuid.UUID) (domain.UserStats, error)
}
