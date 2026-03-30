package domain

import (
	"fmt"
	"github.com/google/uuid"
)

const ContributionMinAmount int64 = 1

var ErrInvalidContributionAmount = fmt.Errorf("amount must be greater than %d", ContributionMinAmount)

type ContributeReq struct {
	UserID    uuid.UUID `json:"userID"`
	ProjectID uuid.UUID `json:"projectID"`
	Amount    int64     `json:"amount"`
}

type Contribution struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"userID"`
	ProjectID uuid.UUID `json:"projectID"`
	Amount    int64     `json:"amount"`
}


type UserStats struct {
	ContributionsNum       int64 `json:"contributionsNum"`
	TotalAmount            int64 `json:"totalAmount"`
	ContributedProjectsNum int64 `json:"contributedProjectsNum"`
}

type ProjectStats struct {
	ContributionsNum int64 `json:"contributionsNum"`
	TotalAmount      int64 `json:"totalAmount"`
	ContributorsNum  int64 `json:"contributorsNum"`
}

func ValidateContribAmount(amount int64) error {
	if amount < ContributionMinAmount {
		return ErrInvalidContributionAmount
	}
	return nil
}
