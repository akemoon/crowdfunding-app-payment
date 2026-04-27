package project

import (
	"context"

	"github.com/google/uuid"
)

type Client interface {
	GetProjectByID(ctx context.Context, id uuid.UUID) (Project, error)
}
