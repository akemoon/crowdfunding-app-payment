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

//go:embed sql/mark_event.sql
var markEventSQL string

//go:embed sql/create_payout.sql
var createPayoutSQL string

var markEventConstraints = map[string]error{
	"processed_events_pk": domain.ErrEventProcessed,
}

func (r *PaymentRepo) PayoutWithEvent(ctx context.Context, eventID uuid.UUID, projectID uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, markEventSQL, eventID)
	if err != nil {
		return pglib.MapConstraintErr(err, markEventConstraints, err)
	}

	_, err = tx.ExecContext(ctx, createPayoutSQL, projectID)
	if err != nil {
		return err
	}

	return tx.Commit()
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
