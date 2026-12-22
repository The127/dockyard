package golinq

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/repositories"
)

type RepositoryAccessRepository struct {
	session *linq.Session
}

func NewRepositoryAccessRepository(session *linq.Session) *RepositoryAccessRepository {
	return &RepositoryAccessRepository{session: session}
}

func (r *RepositoryAccessRepository) query(filter *repositories.RepositoryAccessFilter) linq.Set[repositories.RepositoryAccess] {
	query := r.session.Source[repositories.RepositoryAccess]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositories.RepositoryAccess) bool { return row.ID == id })
	}

	if filter.HasRepositoryId() {
		repositoryId := filter.GetRepositoryId()
		query = query.Where(func(row repositories.RepositoryAccess) bool { return row.RepositoryID == repositoryId })
	}

	if filter.HasUserId() {
		userId := filter.GetUserId()
		query = query.Where(func(row repositories.RepositoryAccess) bool { return row.UserID == userId })
	}

	return query
}

func (r *RepositoryAccessRepository) First(ctx context.Context, filter *repositories.RepositoryAccessFilter) (*repositories.RepositoryAccess, error) {
	repositoryAccess, err := r.query(filter).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying db: %w", err)
	}

	return repositoryAccess, nil
}

func (r *RepositoryAccessRepository) List(ctx context.Context, filter *repositories.RepositoryAccessFilter) ([]*repositories.RepositoryAccess, int, error) {
	found, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	return found, len(found), nil
}

func (r *RepositoryAccessRepository) Insert(repositoryAccess *repositories.RepositoryAccess) error {
	return r.session.Add(repositoryAccess)
}

func (r *RepositoryAccessRepository) Delete(repositoryAccess *repositories.RepositoryAccess) error {
	return r.session.Remove(repositoryAccess)
}
