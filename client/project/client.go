package project

import (
	"context"

	"github.com/akemoon/crowdfunding-app-payment/cluster/project"
	"github.com/google/uuid"
)

type Client interface {
	GetProjectByID(ctx context.Context, id uuid.UUID) (project.Project, error)
}
