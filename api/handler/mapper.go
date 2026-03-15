package handler

import (
	"net/http"

	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/akemoon/crowdfunding-app-payment/golib/httplib"
)

var GetProjectStatsMapRules = []httplib.ErrMapRule{
	{
		Err:     domain.ErrNotProjectOwner,
		Status:  http.StatusForbidden,
		Code:    "not_project_owner",
		Message: domain.ErrNotProjectOwner.Error(),
	},
	{
		Err:     domain.ErrProjectNotFound,
		Status:  http.StatusNotFound,
		Code:    "project_not_found",
		Message: domain.ErrProjectNotFound.Error(),
	},
}

var GetPayoutMapRules = []httplib.ErrMapRule{
	{
		Err:     domain.ErrPayoutNotFound,
		Status:  http.StatusNotFound,
		Code:    "payout_not_found",
		Message: domain.ErrPayoutNotFound.Error(),
	},
}

var CreateContributionMapRules = []httplib.ErrMapRule{
	{
		Err:     domain.ErrProjectNotFound,
		Status:  http.StatusNotFound,
		Code:    "project_not_found",
		Message: domain.ErrProjectNotFound.Error(),
	},
	{
		Err:     domain.ErrProjectNotActive,
		Status:  http.StatusBadRequest,
		Code:    "project_not_active",
		Message: domain.ErrProjectNotActive.Error(),
	},
	{
		Err:     domain.ErrInvalidContributionAmount,
		Status:  http.StatusBadRequest,
		Code:    "invalid_contribution_amount",
		Message: domain.ErrInvalidContributionAmount.Error(),
	},
}
