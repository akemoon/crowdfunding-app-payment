package handler

import (
	"errors"
	"net/http"

	"github.com/akemoon/crowdfunding-app-payment/domain"
)

const (
	HttpErrProjectNotActive     = "project_not_active"
	HttpErrInvalidContribAmount = "invalid_contribution_amount"
	HttpErrInternal             = "internal_error"
)

type ErrResp struct {
	Error   string `json:"error"`
	Details string `json:"details"`
}

func mapContributeErrToHTTP(err error) (int, ErrResp) {
	if errors.Is(err, domain.ErrProjectNotActive) {
		return http.StatusBadRequest, ErrResp{
			Error:   HttpErrProjectNotActive,
			Details: domain.ErrProjectNotActive.Error(),
		}
	}

	if errors.Is(err, domain.ErrInvalidContributionAmount) {
		return http.StatusBadRequest, ErrResp{
			Error:   HttpErrInvalidContribAmount,
			Details: domain.ErrInvalidContributionAmount.Error(),
		}
	}

	return http.StatusInternalServerError, ErrResp{
		Error:   HttpErrInternal,
		Details: domain.ErrInternal.Error(),
	}
}
