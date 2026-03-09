package payment

import (
	"context"
	"fmt"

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

func (s *Service) Contribute(ctx context.Context, req domain.CreateContributionReq) error {
	//p, err := s.projectClient.GetProjectByID(ctx, req.ProjectID)
	//if err != nil {
	//	return fmt.Errorf("project client: %w", err)
	//}

	//if p.Status != project.StatusActive || time.Now().After(p.StartDate.Add(time.Hour*24*time.Duration(p.DurationDays))) {
	//	return domain.ErrProjectNotActive
	//}

	err := domain.ValidateContribAmount(req.Amount)
	if err != nil {
		return fmt.Errorf("validation: %w", err)
	}

	err = s.paymentRepo.CreateContribution(ctx, req)
	if err != nil {
		return fmt.Errorf("repo: %w", err)
	}

	// Here payment logic...

	// TODO: and publis event that read project, email, notification

	return nil
}

func (s *Service) Payout(ctx context.Context, req domain.CreatePayoutReq) error {
	// Check user payment data here
	// Do payment

	err := s.paymentRepo.CreatePayout(ctx, payment.PayoutDB{
		ProjectID: req.ProjectID,
	})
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
