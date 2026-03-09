package payment

import (
	"context"

	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/google/uuid"
)

type Repo interface {
	CreateContribution(ctx context.Context, req domain.CreateContributionReq) error
	CreatePayout(ctx context.Context, payout PayoutDB) error
	GetProjectStats(ctx context.Context, projectID uuid.UUID) (domain.ProjectStats, error)
	GetUserStats(ctx context.Context, userID uuid.UUID) (domain.UserStats, error)
}
