package golinq

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

// repositoryBlobKey names the fields of the unique index that finds a repository blob that exists.
type repositoryBlobKey struct {
	RepositoryID uuid.UUID
	BlobID       uuid.UUID
}

type RepositoryBlobRepository struct {
	session *linq.Session
}

func NewRepositoryBlobRepository(session *linq.Session) *RepositoryBlobRepository {
	return &RepositoryBlobRepository{session: session}
}

func (r *RepositoryBlobRepository) query(filter *repositories.RepositoryBlobFilter) linq.Set[repositories.RepositoryBlob] {
	query := r.session.Source[repositories.RepositoryBlob]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositories.RepositoryBlob) bool { return row.ID == id })
	}

	if filter.HasBlobId() {
		blobId := filter.GetBlobId()
		query = query.Where(func(row repositories.RepositoryBlob) bool { return row.BlobID == blobId })
	}

	if filter.HasRepositoryId() {
		repositoryId := filter.GetRepositoryId()
		query = query.Where(func(row repositories.RepositoryBlob) bool { return row.RepositoryID == repositoryId })
	}

	return query
}

func (r *RepositoryBlobRepository) First(ctx context.Context, filter *repositories.RepositoryBlobFilter) (*repositories.RepositoryBlob, error) {
	repositoryBlob, err := r.query(filter).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying db: %w", err)
	}

	return repositoryBlob, nil
}

func (r *RepositoryBlobRepository) Single(ctx context.Context, filter *repositories.RepositoryBlobFilter) (*repositories.RepositoryBlob, error) {
	repositoryBlob, err := r.First(ctx, filter)
	if err != nil {
		return nil, err
	}
	if repositoryBlob == nil {
		return nil, apiError.ErrApiRepositoryBlobNotFound
	}

	return repositoryBlob, nil
}

func (r *RepositoryBlobRepository) List(ctx context.Context, filter *repositories.RepositoryBlobFilter) ([]*repositories.RepositoryBlob, int, error) {
	found, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	return found, len(found), nil
}

func (r *RepositoryBlobRepository) Insert(repositoryBlob *repositories.RepositoryBlob) error {
	// Pushing a layer that the repository has already is not an error.
	return r.session.InsertIgnore(repositoryBlob,
		func(repositoryBlob repositories.RepositoryBlob) any {
			return repositoryBlobKey{RepositoryID: repositoryBlob.RepositoryID, BlobID: repositoryBlob.BlobID}
		})
}

func (r *RepositoryBlobRepository) Delete(repositoryBlob *repositories.RepositoryBlob) error {
	return r.session.Remove(repositoryBlob)
}
