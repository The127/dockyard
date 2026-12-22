package queries

import (
	"context"
	"fmt"

	"github.com/The127/ioc"
	"github.com/google/uuid"
	db "github.com/the127/dockyard/internal/database"
	"github.com/the127/dockyard/internal/middlewares"
	"github.com/the127/dockyard/internal/repositories"
)

type ListProjects struct {
	TenantSlug string
}

type ListProjectsResponse PagedResponse[ListProjectsResponseItem]

type ListProjectsResponseItem struct {
	Id          uuid.UUID
	Slug        string
	DisplayName string
	Description *string
}

func HandleListProjects(ctx context.Context, query ListProjects) (*ListProjectsResponse, error) {
	scope := middlewares.GetScope(ctx)
	dbContext := ioc.GetDependency[db.Context](scope)

	tenantFilter := repositories.NewTenantFilter().BySlug(query.TenantSlug)
	tenant, err := dbContext.Tenants().Single(ctx, tenantFilter)
	if err != nil {
		return nil, fmt.Errorf("getting tenant: %w", err)
	}

	projectFilter := repositories.NewProjectFilter().ByTenantId(tenant.ID)
	projects, _, err := dbContext.Projects().List(ctx, projectFilter)
	if err != nil {
		return nil, fmt.Errorf("listing projects: %w", err)
	}

	items := make([]ListProjectsResponseItem, len(projects))
	for i, project := range projects {
		items[i] = ListProjectsResponseItem{
			Id:          project.ID,
			Slug:        project.Slug,
			DisplayName: project.DisplayName,
			Description: project.Description,
		}
	}

	return &ListProjectsResponse{
		Items: items,
	}, nil
}
