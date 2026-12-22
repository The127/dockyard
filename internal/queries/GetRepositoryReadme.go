package queries

import (
	"context"
	"fmt"

	"github.com/The127/ioc"
	db "github.com/the127/dockyard/internal/database"
	"github.com/the127/dockyard/internal/middlewares"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/pointer"
)

type GetRepositoryReadme struct {
	TenantSlug     string
	ProjectSlug    string
	RepositorySlug string
}

type GetRepositoryReadmeResponse struct {
	Content *[]byte
}

func HandleGetRepositoryReadme(ctx context.Context, query GetRepositoryReadme) (*GetRepositoryReadmeResponse, error) {
	scope := middlewares.GetScope(ctx)
	dbContext := ioc.GetDependency[db.Context](scope)

	tenant, err := dbContext.Tenants().Single(ctx, repositories.NewTenantFilter().BySlug(query.TenantSlug))
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}

	project, err := dbContext.Projects().Single(ctx, repositories.NewProjectFilter().ByTenantId(tenant.ID).BySlug(query.ProjectSlug))
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}

	repository, err := dbContext.Repositories().Single(ctx, repositories.NewRepositoryFilter().ByProjectId(project.ID).BySlug(query.RepositorySlug))
	if err != nil {
		return nil, fmt.Errorf("failed to get repository: %w", err)
	}

	var content *[]byte
	if repository.ReadmeFileID != nil {
		file, err := dbContext.Files().Single(ctx, repositories.NewFileFilter().ById(*repository.ReadmeFileID))
		if err != nil {
			return nil, fmt.Errorf("failed to get readme file: %w", err)
		}

		content = pointer.To(file.Data)
	}

	return &GetRepositoryReadmeResponse{
		Content: content,
	}, nil
}
