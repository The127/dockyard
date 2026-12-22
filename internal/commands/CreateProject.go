package commands

import (
	"context"
	"fmt"

	"github.com/The127/ioc"
	"github.com/google/uuid"
	db "github.com/the127/dockyard/internal/database"
	"github.com/the127/dockyard/internal/middlewares"
	"github.com/the127/dockyard/internal/repositories"
)

type CreateProject struct {
	UserId      uuid.UUID
	TenantSlug  string
	Slug        string
	DisplayName string

	Description *string
}

type CreateProjectResponse struct {
	Id uuid.UUID
}

func HandleCreateProject(ctx context.Context, command CreateProject) (*CreateProjectResponse, error) {
	scope := middlewares.GetScope(ctx)
	dbContext := ioc.GetDependency[db.Context](scope)

	tenantRepository := dbContext.Tenants()
	tenantFilter := repositories.NewTenantFilter().
		BySlug(command.TenantSlug)
	tenant, err := tenantRepository.Single(ctx, tenantFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}

	project := repositories.NewProject(tenant.ID, command.Slug, command.DisplayName)
	project.Description = command.Description

	projectRepository := dbContext.Projects()
	if err := projectRepository.Insert(project); err != nil {
		return nil, fmt.Errorf("failed to insert project: %w", err)
	}

	projectAccess := repositories.NewProjectAccess(project.ID, command.UserId, repositories.ProjectAccessRoleAdmin)
	if err := dbContext.ProjectAccess().Insert(projectAccess); err != nil {
		return nil, fmt.Errorf("failed to insert project access: %w", err)
	}

	return &CreateProjectResponse{
		Id: project.ID,
	}, nil
}
