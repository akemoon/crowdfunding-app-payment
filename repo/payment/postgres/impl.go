package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/akemoon/crowdfunding-app-payment/golib/pglib"
	"github.com/google/uuid"
)

type PaymentRepo struct {
	db *sql.DB
}

func NewPaymentRepo(db *sql.DB) *PaymentRepo {
	return &PaymentRepo{
		db: db,
	}
}

//go:embed sql/create_contribution.sql
var createContribSQL string

func (r *PaymentRepo) CreateContribution(ctx context.Context, userID uuid.UUID, req domain.ContributeReq) (uuid.UUID, error) {
	var id uuid.UUID

	err := r.db.QueryRowContext(ctx, createContribSQL, userID, req.ProjectID, req.Amount).Scan(&id)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("%w: %s", domain.ErrInternal, err)
	}

	return id, nil
}

//go:embed sql/create_payout.sql
var createPayoutSQL string

var createPayoutConstraints = map[string]error{
	"payouts_pk": domain.ErrEventProcessed,
}

func (r *PaymentRepo) CreatePayout(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, createPayoutSQL, projectID, userID)
	if err != nil {
		return pglib.MapConstraintErr(err, createPayoutConstraints, err)
	}

	return nil
}

//go:embed sql/get_payout.sql
var getPayoutSQL string

func (r *PaymentRepo) GetPayout(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) (domain.Payout, error) {
	var p domain.Payout

	err := r.db.QueryRowContext(ctx, getPayoutSQL, projectID, userID).Scan(&p.ProjectID, &p.CreatedAt)
	if err == sql.ErrNoRows {
		return domain.Payout{}, domain.ErrPayoutNotFound
	}
	if err != nil {
		return domain.Payout{}, err
	}

	return p, nil
}

//go:embed sql/get_project_stats.sql
var getProjectStatsSQL string

func (r *PaymentRepo) GetProjectStats(ctx context.Context, projectID uuid.UUID) (domain.ProjectStats, error) {
	var stats domain.ProjectStats

	err := r.db.QueryRowContext(
		ctx, getProjectStatsSQL, projectID,
	).Scan(
		&stats.CurrentAmount,
		&stats.ContributionsNum,
		&stats.ContributersNum,
	)
	if err != nil {
		return domain.ProjectStats{}, fmt.Errorf("%w: %v", domain.ErrInternal, err)
	}

	return stats, nil
}

//go:embed sql/get_user_stats.sql
var getUserStatsSQL string

func (r *PaymentRepo) GetUserStats(ctx context.Context, userID uuid.UUID) (domain.UserStats, error) {
	var stats domain.UserStats

	err := r.db.QueryRowContext(
		ctx, getUserStatsSQL, userID,
	).Scan(
		&stats.TotalContributedAmount,
		&stats.ContributionsNum,
		&stats.ContributedProjectsNum,
	)
	if err != nil {
		return domain.UserStats{}, fmt.Errorf("%w: %v", domain.ErrInternal, err)
	}

	return stats, nil
}
