package payment

import (
	"context"
	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/google/uuid"
)

type Repo interface {
	CreateContribution(ctx context.Context, req domain.ContributeReq) (uuid.UUID, error)
	GetContribution(ctx context.Context, id uuid.UUID) (domain.Contribution, error)
	ListContributions(ctx context.Context) ([]domain.Contribution, error)
	GetUserStats(ctx context.Context, userID uuid.UUID) (domain.UserStats, error)
	GetProjectStats(ctx context.Context, projectID uuid.UUID) (domain.ProjectStats, error)
}
