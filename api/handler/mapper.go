package handler

import (
	"net/http"

	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/akemoon/golib/httplib"
)

var CreateContributionRules = []httplib.ErrMapRule{
	{
		Err:     domain.ErrInvalidContributionAmount,
		Status:  http.StatusBadRequest,
		Code:    "invalid_amount",
		Message: domain.ErrInvalidContributionAmount.Error(),
	},
}

var GetContributionRules = []httplib.ErrMapRule{
	{
		Err:     domain.ErrContributionNotFound,
		Status:  http.StatusNotFound,
		Code:    "contribution_not_found",
		Message: "contribution not found",
	},
}
