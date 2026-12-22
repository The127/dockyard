package golinq

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type ProjectRepository struct {
	session *linq.Session
}

func NewProjectRepository(session *linq.Session) *ProjectRepository {
	return &ProjectRepository{session: session}
}

func (r *ProjectRepository) query(filter *repositories.ProjectFilter) linq.Set[repositories.Project] {
	query := r.session.Source[repositories.Project]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositories.Project) bool { return row.ID == id })
	}

	if filter.HasTenantId() {
		tenantId := filter.GetTenantId()
		query = query.Where(func(row repositories.Project) bool { return row.TenantID == tenantId })
	}

	if filter.HasSlug() {
		slug := filter.GetSlug()
		query = query.Where(func(row repositories.Project) bool { return row.Slug == slug })
	}

	return query
}

func (r *ProjectRepository) First(ctx context.Context, filter *repositories.ProjectFilter) (*repositories.Project, error) {
	project, err := r.query(filter).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying db: %w", err)
	}

	return project, nil
}

func (r *ProjectRepository) Single(ctx context.Context, filter *repositories.ProjectFilter) (*repositories.Project, error) {
	project, err := r.First(ctx, filter)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, apiError.ErrApiProjectNotFound
	}

	return project, nil
}

func (r *ProjectRepository) List(ctx context.Context, filter *repositories.ProjectFilter) ([]*repositories.Project, int, error) {
	found, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	return found, len(found), nil
}

func (r *ProjectRepository) Insert(project *repositories.Project) error {
	return r.session.Add(project)
}

func (r *ProjectRepository) Delete(project *repositories.Project) error {
	return r.session.Remove(project)
}
