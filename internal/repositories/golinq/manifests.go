package golinq

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

type ManifestRepository struct {
	session *linq.Session
}

func NewManifestRepository(session *linq.Session) *ManifestRepository {
	return &ManifestRepository{session: session}
}

func (r *ManifestRepository) query(filter *repositories.ManifestFilter) linq.Set[repositories.Manifest] {
	query := r.session.Source[repositories.Manifest]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositories.Manifest) bool { return row.ID == id })
	}

	if filter.HasBlobId() {
		blobId := filter.GetBlobId()
		query = query.Where(func(row repositories.Manifest) bool { return row.BlobID == blobId })
	}

	if filter.HasRepositoryId() {
		repositoryId := filter.GetRepositoryId()
		query = query.Where(func(row repositories.Manifest) bool { return row.RepositoryID == repositoryId })
	}

	if filter.HasDigest() {
		digest := filter.GetDigest()
		query = query.Where(func(row repositories.Manifest) bool { return row.Digest == digest })
	}

	return query
}

func (r *ManifestRepository) First(ctx context.Context, filter *repositories.ManifestFilter) (*repositories.Manifest, error) {
	manifest, err := r.query(filter).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying db: %w", err)
	}

	return manifest, nil
}

func (r *ManifestRepository) Single(ctx context.Context, filter *repositories.ManifestFilter) (*repositories.Manifest, error) {
	manifest, err := r.First(ctx, filter)
	if err != nil {
		return nil, err
	}
	if manifest == nil {
		return nil, apiError.ErrApiManifestNotFound
	}

	return manifest, nil
}

func (r *ManifestRepository) List(ctx context.Context, filter *repositories.ManifestFilter) ([]*repositories.Manifest, int, error) {
	found, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	return found, len(found), nil
}

func (r *ManifestRepository) Insert(manifest *repositories.Manifest) error {
	return r.session.Add(manifest)
}

func (r *ManifestRepository) Delete(manifest *repositories.Manifest) error {
	return r.session.Remove(manifest)
}
