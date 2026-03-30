package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/google/uuid"
)

type PaymentRepo struct {
	db *sql.DB
}

func NewPaymentRepo(db *sql.DB) *PaymentRepo {
	return &PaymentRepo{db: db}
}

//go:embed sql/create_contribution.sql
var createContribSQL string

func (r *PaymentRepo) CreateContribution(ctx context.Context, req domain.ContributeReq) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRowContext(ctx, createContribSQL, req.UserID, req.ProjectID, req.Amount).Scan(&id)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("%w: %s", domain.ErrInternal, err)
	}
	return id, nil
}

//go:embed sql/get_contribution.sql
var getContribSQL string

func (r *PaymentRepo) GetContribution(ctx context.Context, id uuid.UUID) (domain.Contribution, error) {
	var c domain.Contribution
	err := r.db.QueryRowContext(ctx, getContribSQL, id).Scan(&c.ID, &c.UserID, &c.ProjectID, &c.Amount)
	if err == sql.ErrNoRows {
		return domain.Contribution{}, domain.ErrContributionNotFound
	}
	if err != nil {
		return domain.Contribution{}, fmt.Errorf("%w: %s", domain.ErrInternal, err)
	}
	return c, nil
}

//go:embed sql/list_contributions.sql
var listContribSQL string

func (r *PaymentRepo) ListContributions(ctx context.Context) ([]domain.Contribution, error) {
	rows, err := r.db.QueryContext(ctx, listContribSQL)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrInternal, err)
	}
	defer rows.Close()

	var result []domain.Contribution
	for rows.Next() {
		var c domain.Contribution
		err = rows.Scan(&c.ID, &c.UserID, &c.ProjectID, &c.Amount)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", domain.ErrInternal, err)
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

//go:embed sql/get_user_stats.sql
var getUserStatsSQL string

func (r *PaymentRepo) GetUserStats(ctx context.Context, userID uuid.UUID) (domain.UserStats, error) {
	var s domain.UserStats
	err := r.db.QueryRowContext(ctx, getUserStatsSQL, userID).Scan(&s.ContributionsNum, &s.TotalAmount, &s.ContributedProjectsNum)
	if err != nil {
		return domain.UserStats{}, fmt.Errorf("%w: %s", domain.ErrInternal, err)
	}
	return s, nil
}

//go:embed sql/get_project_stats.sql
var getProjectStatsSQL string

func (r *PaymentRepo) GetProjectStats(ctx context.Context, projectID uuid.UUID) (domain.ProjectStats, error) {
	var s domain.ProjectStats
	err := r.db.QueryRowContext(ctx, getProjectStatsSQL, projectID).Scan(&s.ContributionsNum, &s.TotalAmount, &s.ContributorsNum)
	if err != nil {
		return domain.ProjectStats{}, fmt.Errorf("%w: %s", domain.ErrInternal, err)
	}
	return s, nil
}
