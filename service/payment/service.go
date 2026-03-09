package payment

import (
	"context"
	"fmt"
	"time"

	"github.com/akemoon/crowdfunding-app-payment/cluster/project"
	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/akemoon/crowdfunding-app-payment/repo/payment"
	"github.com/google/uuid"
)

type Service struct {
	paymentRepo   payment.Repo
	projectClient project.Client
}

func NewService(r payment.Repo, c project.Client) *Service {
	return &Service{
		paymentRepo:   r,
		projectClient: c,
	}
}

func (s *Service) Contribute(ctx context.Context, userID uuid.UUID, req domain.ContributeReq) error {
	p, err := s.projectClient.GetProjectByID(ctx, req.ProjectID)
	if err != nil {
		return fmt.Errorf("project client: %w", err)
	}

	// Check status: a project may be finished early before the deadline.
	// Use startedAt + durationDays to compute the deadline deterministically.
	deadline := p.StartedAt.Add(time.Hour * 24 * time.Duration(p.DurationDays))
	if p.Status != project.StatusActive || time.Now().After(deadline) {
		return domain.ErrProjectNotActive
	}

	// NOTE: there is a TOCTOU window between the check above and the DB write below.
	// This is acceptable for this domain - if the project was active at check time,
	// the contribution intent was valid.

	err = domain.ValidateContribAmount(req.Amount)
	if err != nil {
		return fmt.Errorf("validation: %w", err)
	}

	err = s.paymentRepo.CreateContribution(ctx, userID, req)
	if err != nil {
		return fmt.Errorf("repo: %w", err)
	}

	// TODO: call payment provider, return payment URL for redirect
	// signature should become (string, error), handler returns {"paymentUrl": "..."}

	// TODO: publish contribution.created event -> notification service (email/push)

	return nil
}

func (s *Service) Payout(ctx context.Context, eventID uuid.UUID, projectID uuid.UUID) error {
	// TODO: payment provider integration

	err := s.paymentRepo.PayoutWithEvent(ctx, eventID, projectID)
	if err != nil {
		return fmt.Errorf("repo: %w", err)
	}

	return nil
}

func (s *Service) GetProjectStats(ctx context.Context, projectID uuid.UUID) (domain.ProjectStats, error) {
	// TODO: maybe check that request from author?

	stats, err := s.paymentRepo.GetProjectStats(ctx, projectID)
	if err != nil {
		return domain.ProjectStats{}, fmt.Errorf("repo: %w", err)
	}

	return stats, nil
}

func (s *Service) GetUserStats(ctx context.Context, userID uuid.UUID) (domain.UserStats, error) {
	stats, err := s.paymentRepo.GetUserStats(ctx, userID)
	if err != nil {
		return domain.UserStats{}, fmt.Errorf("repo: %w", err)
	}

	return stats, err
}

//func (s *Service) GetProjectContributers(ctx context.Context, projectID uuid.UUID) ...
