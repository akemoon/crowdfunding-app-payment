package payment

import (
	"context"

	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/google/uuid"
)

type Repo interface {
	CreateContribution(ctx context.Context, userID uuid.UUID, req domain.ContributeReq) (uuid.UUID, error)
	CreatePayout(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error
	GetPayout(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) (domain.Payout, error)
	GetProjectStats(ctx context.Context, projectID uuid.UUID) (domain.ProjectStats, error)
	GetUserStats(ctx context.Context, userID uuid.UUID) (domain.UserStats, error)
}
