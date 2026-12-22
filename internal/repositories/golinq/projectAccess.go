package golinq

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/repositories"
)

type ProjectAccessRepository struct {
	session *linq.Session
}

func NewProjectAccessRepository(session *linq.Session) *ProjectAccessRepository {
	return &ProjectAccessRepository{session: session}
}

func (r *ProjectAccessRepository) query(filter *repositories.ProjectAccessFilter) linq.Set[repositories.ProjectAccess] {
	query := r.session.Source[repositories.ProjectAccess]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositories.ProjectAccess) bool { return row.ID == id })
	}

	if filter.HasProjectId() {
		projectId := filter.GetProjectId()
		query = query.Where(func(row repositories.ProjectAccess) bool { return row.ProjectID == projectId })
	}

	if filter.HasUserId() {
		userId := filter.GetUserId()
		query = query.Where(func(row repositories.ProjectAccess) bool { return row.UserID == userId })
	}

	return query
}

func (r *ProjectAccessRepository) First(ctx context.Context, filter *repositories.ProjectAccessFilter) (*repositories.ProjectAccess, error) {
	projectAccess, err := r.query(filter).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying db: %w", err)
	}

	return projectAccess, nil
}

func (r *ProjectAccessRepository) List(ctx context.Context, filter *repositories.ProjectAccessFilter) ([]*repositories.ProjectAccess, int, error) {
	found, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	return found, len(found), nil
}

func (r *ProjectAccessRepository) Insert(projectAccess *repositories.ProjectAccess) error {
	return r.session.Add(projectAccess)
}

func (r *ProjectAccessRepository) Delete(projectAccess *repositories.ProjectAccess) error {
	return r.session.Remove(projectAccess)
}
