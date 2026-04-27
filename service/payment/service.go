package payment

import (
	"context"
	"fmt"
	"time"

	project "github.com/akemoon/crowdfunding-app-payment/client/project"
	"github.com/akemoon/crowdfunding-app-payment/domain"
	payment "github.com/akemoon/crowdfunding-app-payment/repo/payment"
	"github.com/google/uuid"
)

type Service struct {
	repo          payment.Repo
	projectClient project.Client
}

func NewService(repo payment.Repo, projectClient project.Client) *Service {
	return &Service{
		repo:          repo,
		projectClient: projectClient,
	}
}

func (s *Service) Contribute(ctx context.Context, req domain.ContributeReq) (uuid.UUID, error) {
	p, err := s.projectClient.GetProjectByID(ctx, req.ProjectID)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("project client: %w", err)
	}

	// Check status: a project may be finished early before the deadline.
	// Use startedAt + durationDays to compute the deadline deterministically.
	deadline := p.StartedAt.Add(time.Hour * 24 * time.Duration(p.DurationDays))
	if p.Status != project.StatusActive || time.Now().After(deadline) {
		return uuid.UUID{}, domain.ErrProjectNotActive
	}

	err = domain.ValidateContribAmount(req.Amount)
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
