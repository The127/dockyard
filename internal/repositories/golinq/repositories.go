package golinq

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type RepositoryRepository struct {
	session *linq.Session
}

func NewRepositoryRepository(session *linq.Session) *RepositoryRepository {
	return &RepositoryRepository{session: session}
}

func (r *RepositoryRepository) query(filter *repositories.RepositoryFilter) linq.Set[repositories.Repository] {
	query := r.session.Source[repositories.Repository]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositories.Repository) bool { return row.ID == id })
	}

	if filter.HasProjectId() {
		projectId := filter.GetProjectId()
		query = query.Where(func(row repositories.Repository) bool { return row.ProjectID == projectId })
	}

	if filter.HasSlug() {
		slug := filter.GetSlug()
		query = query.Where(func(row repositories.Repository) bool { return row.Slug == slug })
	}

	return query
}

func (r *RepositoryRepository) First(ctx context.Context, filter *repositories.RepositoryFilter) (*repositories.Repository, error) {
	repository, err := r.query(filter).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying db: %w", err)
	}

	return repository, nil
}

func (r *RepositoryRepository) Single(ctx context.Context, filter *repositories.RepositoryFilter) (*repositories.Repository, error) {
	repository, err := r.First(ctx, filter)
	if err != nil {
		return nil, err
	}
	if repository == nil {
		return nil, apiError.ErrApiRepositoryNotFound
	}

	return repository, nil
}

func (r *RepositoryRepository) List(ctx context.Context, filter *repositories.RepositoryFilter) ([]*repositories.Repository, int, error) {
	found, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	return found, len(found), nil
}

func (r *RepositoryRepository) Insert(repository *repositories.Repository) error {
	return r.session.Add(repository)
}

func (r *RepositoryRepository) Delete(repository *repositories.Repository) error {
	return r.session.Remove(repository)
}
