package domain

import "fmt"

var (
	ErrProjectNotActive = fmt.Errorf("project not active")
	ErrInternal         = fmt.Errorf("internal error")
	ErrEventProcessed   = fmt.Errorf("event already processed")
)
