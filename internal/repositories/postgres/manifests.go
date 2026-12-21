package postgres

import (
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/change"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

func newManifestRow(manifest *repositories.Manifest) manifestRow {
	return manifestRow{
		ID:           manifest.GetId(),
		CreatedAt:    manifest.GetCreatedAt(),
		UpdatedAt:    manifest.GetUpdatedAt(),
		Version:      versionOf(manifest.BaseModel),
		RepositoryID: manifest.GetRepositoryId(),
		BlobID:       manifest.GetBlobId(),
		Digest:       manifest.GetDigest(),
		MediaType:    manifest.GetMediaType(),
	}
}

func (row manifestRow) toManifest() *repositories.Manifest {
	return repositories.NewManifestFromDB(
		row.RepositoryID,
		row.BlobID,
		row.Digest,
		row.MediaType,
		repositories.NewBaseModelFromDB(row.ID, row.CreatedAt, row.UpdatedAt, row.Version),
	)
}

type ManifestRepository struct {
	db            *linq.DB
	changeTracker *change.Tracker
	entityType    int
}

func NewPostgresManifestRepository(db *linq.DB, changeTracker *change.Tracker, entityType int) *ManifestRepository {
	return &ManifestRepository{
		db:            db,
		changeTracker: changeTracker,
		entityType:    entityType,
	}
}

func (r *ManifestRepository) query(filter *repositories.ManifestFilter) linq.Query[manifestRow] {
	query := r.db.Source[manifestRow]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row manifestRow) bool { return row.ID == id })
	}

	if filter.HasBlobId() {
		blobID := filter.GetBlobId()
		query = query.Where(func(row manifestRow) bool { return row.BlobID == blobID })
	}

	if filter.HasRepositoryId() {
		repositoryID := filter.GetRepositoryId()
		query = query.Where(func(row manifestRow) bool { return row.RepositoryID == repositoryID })
	}

	if filter.HasDigest() {
		digest := filter.GetDigest()
		query = query.Where(func(row manifestRow) bool { return row.Digest == digest })
	}

	return query
}

func (r *ManifestRepository) First(ctx context.Context, filter *repositories.ManifestFilter) (*repositories.Manifest, error) {
	row, err := firstOrNil(r.query(filter).First(ctx))
	if err != nil || row == nil {
		return nil, err
	}

	return row.toManifest(), nil
}

func (r *ManifestRepository) Single(ctx context.Context, filter *repositories.ManifestFilter) (*repositories.Manifest, error) {
	result, err := r.First(ctx, filter)
	return singleOrError(result, err, apiError.ErrApiManifestNotFound)
}

func (r *ManifestRepository) List(ctx context.Context, filter *repositories.ManifestFilter) ([]*repositories.Manifest, int, error) {
	rows, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	var manifests []*repositories.Manifest
	for _, row := range rows {
		manifests = append(manifests, row.toManifest())
	}

	return manifests, len(rows), nil
}

func (r *ManifestRepository) Insert(manifest *repositories.Manifest) {
	r.changeTracker.Add(change.NewEntry(change.Added, r.entityType, manifest))
}

func (r *ManifestRepository) ExecuteInsert(ctx context.Context, tx *linq.DB, manifest *repositories.Manifest) error {
	row := newManifestRow(manifest)

	err := insertRow(ctx, tx, &row)
	if err != nil {
		return fmt.Errorf("inserting manifest: %w", err)
	}

	manifest.SetVersion(row.Version)
	return nil
}

func (r *ManifestRepository) Delete(manifest *repositories.Manifest) {
	r.changeTracker.Add(change.NewEntry(change.Deleted, r.entityType, manifest))
}

func (r *ManifestRepository) ExecuteDelete(ctx context.Context, tx *linq.DB, manifest *repositories.Manifest) error {
	id := manifest.GetId()

	_, err := tx.Source[manifestRow]().
		Where(func(row manifestRow) bool { return row.ID == id }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting manifest: %w", err)
	}

	return nil
}
