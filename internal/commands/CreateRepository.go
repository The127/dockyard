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

type CreateRepository struct {
	UserId      uuid.UUID
	TenantSlug  string
	ProjectSlug string
	Slug        string
	Description *string
	IsPublic    bool
}

type CreateRepositoryResponse struct {
	Id uuid.UUID
}

func HandleCreateRepository(ctx context.Context, command CreateRepository) (*CreateRepositoryResponse, error) {
	scope := middlewares.GetScope(ctx)
	dbContext := ioc.GetDependency[db.Context](scope)

	tenantRepository := dbContext.Tenants()
	tenantFilter := repositories.NewTenantFilter().
		BySlug(command.TenantSlug)
	tenant, err := tenantRepository.Single(ctx, tenantFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}

	projectRepository := dbContext.Projects()
	projectFilter := repositories.NewProjectFilter().
		ByTenantId(tenant.ID).
		BySlug(command.ProjectSlug)
	project, err := projectRepository.Single(ctx, projectFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}

	repository := repositories.NewRepository(project.ID, command.Slug, fmt.Sprintf("%s/%s", project.Slug, command.Slug))
	repository.Description = command.Description
	repository.IsPublic = command.IsPublic

	repositoryRepository := dbContext.Repositories()
	if err := repositoryRepository.Insert(repository); err != nil {
		return nil, fmt.Errorf("failed to insert repository: %w", err)
	}

	repositoryAccess := repositories.NewRepositoryAccess(repository.ID, command.UserId, repositories.RepositoryAccessRoleAdmin)
	if err := dbContext.RepositoryAccess().Insert(repositoryAccess); err != nil {
		return nil, fmt.Errorf("failed to insert repository access: %w", err)
	}

	return &CreateRepositoryResponse{
		Id: repository.ID,
	}, nil
}
