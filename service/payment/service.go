package payment

import (
	"context"

	"github.com/akemoon/crowdfunding-app-payment/domain"
	payment "github.com/akemoon/crowdfunding-app-payment/repo/payment"
	"github.com/google/uuid"
)

type Service struct {
	repo payment.Repo
}

func NewService(repo payment.Repo) *Service {
	return &Service{repo: repo}
}

func (s *Service) Contribute(ctx context.Context, req domain.ContributeReq) (uuid.UUID, error) {
	err := domain.ValidateContribAmount(req.Amount)
	if err != nil {
		return uuid.UUID{}, err
	}

	id, err := s.repo.CreateContribution(ctx, req)
	if err != nil {
		return uuid.UUID{}, err
	}

	return id, nil
}

func (s *Service) GetContribution(ctx context.Context, id uuid.UUID) (domain.Contribution, error) {
	c, err := s.repo.GetContribution(ctx, id)
	if err != nil {
		return domain.Contribution{}, err
	}
	return c, nil
}

func (s *Service) ListContributions(ctx context.Context) ([]domain.Contribution, error) {
	items, err := s.repo.ListContributions(ctx)
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Service) GetUserStats(ctx context.Context, userID uuid.UUID) (domain.UserStats, error) {
	stats, err := s.repo.GetUserStats(ctx, userID)
	if err != nil {
		return domain.UserStats{}, err
	}
	return stats, nil
}

func (s *Service) GetProjectStats(ctx context.Context, projectID uuid.UUID) (domain.ProjectStats, error) {
	stats, err := s.repo.GetProjectStats(ctx, projectID)
	if err != nil {
		return domain.ProjectStats{}, err
	}
	return stats, nil
}
