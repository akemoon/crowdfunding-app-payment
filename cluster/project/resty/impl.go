package resty

import (
	"context"
	"fmt"
	"net/http"

	"github.com/akemoon/crowdfunding-app-payment/cluster/project"
	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/go-resty/resty/v2"
	"github.com/google/uuid"
)

type ProjectClient struct {
	client *resty.Client
}

func NewProjectClient(baseURL string) *ProjectClient {
	return &ProjectClient{
		client: resty.New().SetBaseURL(baseURL),
	}
}

func (c *ProjectClient) GetProjectByID(ctx context.Context, id uuid.UUID) (project.Project, error) {
	var p project.Project

	resp, err := c.client.R().
		SetContext(ctx).
		SetPathParam("id", id.String()).
		SetResult(&p).
		Get("/projects/{id}")

	if err != nil {
		return project.Project{}, fmt.Errorf("get project by id: %v", err)
	}

	if resp.StatusCode() == http.StatusNotFound {
		return project.Project{}, domain.ErrProjectNotFound
	}

	if resp.StatusCode() != http.StatusOK {
		return project.Project{}, fmt.Errorf("unexpected status: %d", resp.StatusCode())
	}

	return p, nil
}
