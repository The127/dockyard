package golinq

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type BlobRepository struct {
	session *linq.Session
}

func NewBlobRepository(session *linq.Session) *BlobRepository {
	return &BlobRepository{session: session}
}

func (r *BlobRepository) query(filter *repositories.BlobFilter) linq.Set[repositories.Blob] {
	query := r.session.Source[repositories.Blob]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositories.Blob) bool { return row.ID == id })
	}

	if filter.HasDigest() {
		digest := filter.GetDigest()
		query = query.Where(func(row repositories.Blob) bool { return row.Digest == digest })
	}

	return query
}

func (r *BlobRepository) First(ctx context.Context, filter *repositories.BlobFilter) (*repositories.Blob, error) {
	blob, err := r.query(filter).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying db: %w", err)
	}

	return blob, nil
}

func (r *BlobRepository) Single(ctx context.Context, filter *repositories.BlobFilter) (*repositories.Blob, error) {
	blob, err := r.First(ctx, filter)
	if err != nil {
		return nil, err
	}
	if blob == nil {
		return nil, apiError.ErrApiBlobNotFound
	}

	return blob, nil
}

func (r *BlobRepository) List(ctx context.Context, filter *repositories.BlobFilter) ([]*repositories.Blob, int, error) {
	found, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	return found, len(found), nil
}

func (r *BlobRepository) Insert(blob *repositories.Blob) error {
	return r.session.Add(blob)
}

func (r *BlobRepository) Delete(blob *repositories.Blob) error {
	return r.session.Remove(blob)
}
