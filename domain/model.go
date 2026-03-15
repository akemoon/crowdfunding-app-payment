package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

const ContributionMinAmount int64 = 1

var ErrInvalidContributionAmount = fmt.Errorf("amount must be greater than %d", ContributionMinAmount)

type ContributeReq struct {
	ProjectID uuid.UUID `json:"projectID"`
	Amount    int64     `json:"amount"`
}

type CreatePayoutReq struct {
	ProjectID uuid.UUID
	UserID    uuid.UUID
}

type ProjectStats struct {
	CurrentAmount    int64 `json:"currentAmount"`
	ContributionsNum int   `json:"contributionsNum"`
	ContributersNum  int   `json:"contributersNum"`
}

type UserStats struct {
	TotalContributedAmount int64 `json:"totalContributedAmount"`
	ContributionsNum       int   `json:"contributionsNum"`
	ContributedProjectsNum int   `json:"contributedProjectsNum"`
}

type Payout struct {
	ProjectID uuid.UUID `json:"projectID"`
	CreatedAt time.Time `json:"createdAt"`
}

func ValidateContribAmount(amount int64) error {
	if amount < ContributionMinAmount {
		return ErrInvalidContributionAmount
	}
	return nil
}
