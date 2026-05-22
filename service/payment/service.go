package payment

import (
	"context"
	"fmt"
	"log"
	"time"

	projectClient "github.com/akemoon/crowdfunding-app-payment/client/project"
	"github.com/akemoon/crowdfunding-app-payment/cluster/project"
	"github.com/akemoon/crowdfunding-app-payment/domain"
	paymentPublisher "github.com/akemoon/crowdfunding-app-payment/publisher/payment"
	"github.com/akemoon/crowdfunding-app-payment/publisher/payment/contribution"
	"github.com/akemoon/crowdfunding-app-payment/repo/payment"
	"github.com/google/uuid"
)

type Service struct {
	paymentRepo   payment.Repo
	projectClient projectClient.Client
	publisher     *paymentPublisher.Publisher
}

func NewService(r payment.Repo, c projectClient.Client, p *paymentPublisher.Publisher) *Service {
	return &Service{
		paymentRepo:   r,
		projectClient: c,
		publisher:     p,
	}
}

func (s *Service) Contribute(ctx context.Context, userID uuid.UUID, req domain.ContributeReq) error {
	err := domain.ValidateContribAmount(req.Amount)
	if err != nil {
		return fmt.Errorf("validation: %w", err)
	}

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

	contributionID, err := s.paymentRepo.CreateContribution(ctx, userID, req)
	if err != nil {
		return fmt.Errorf("repo: %w", err)
	}

	// TODO: call payment provider, return payment URL for redirect
	// signature should become (string, error), handler returns {"paymentUrl": "..."}

	// At-most-once: event may not be delivered if publish fails.
	event := contribution.Event{
		EventID:   contributionID,
		Type:      contribution.EventTypeCreated,
		ProjectID: req.ProjectID,
		Amount:    req.Amount,
	}
	err = s.publisher.PublishContribution(ctx, event)
	if err != nil {
		log.Printf("contribution publisher: %v", err)
	}

	return nil
}

func (s *Service) Payout(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error {
	// NOTE: payment provider integration

	// TODO: move maybe to another case: InitPayout
	// create payout note and publish eventt to notification service
	err := s.paymentRepo.CreatePayout(ctx, projectID, userID)
	if err != nil {
		return fmt.Errorf("repo: %w", err)
	}

	return nil
}

func (s *Service) GetPayout(ctx context.Context, userID uuid.UUID, projectID uuid.UUID) (domain.Payout, error) {
	payout, err := s.paymentRepo.GetPayout(ctx, projectID, userID)
	if err != nil {
		return domain.Payout{}, fmt.Errorf("repo: %w", err)
	}

	return payout, nil
}

func (s *Service) GetProjectStats(ctx context.Context, userID uuid.UUID, projectID uuid.UUID) (domain.ProjectStats, error) {
	p, err := s.projectClient.GetProjectByID(ctx, projectID)
	if err != nil {
		return domain.ProjectStats{}, fmt.Errorf("project client: %w", err)
	}

	if p.UserID != userID {
		return domain.ProjectStats{}, domain.ErrNotProjectOwner
	}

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
