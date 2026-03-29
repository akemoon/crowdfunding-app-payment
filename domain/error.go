package domain

import "fmt"

var (
	ErrInternal             = fmt.Errorf("internal error")
	ErrContributionNotFound = fmt.Errorf("contribution not found")
	ErrInvalidAmount        = fmt.Errorf("invalid amount")
)
