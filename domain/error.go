package domain

import "fmt"

var (
	ErrProjectNotActive = fmt.Errorf("project not active")
	ErrProjectNotFound  = fmt.Errorf("project not found")
	ErrInternal         = fmt.Errorf("internal error")
	ErrEventProcessed   = fmt.Errorf("event already processed")
)
