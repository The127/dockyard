package postgres

import (
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/change"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

func newBlobRow(blob *repositories.Blob) blobRow {
	return blobRow{
		ID:        blob.GetId(),
		CreatedAt: blob.GetCreatedAt(),
		UpdatedAt: blob.GetUpdatedAt(),
		Version:   versionOf(blob.BaseModel),
		Digest:    blob.GetDigest(),
		Size:      blob.GetSize(),
	}
}

func (row blobRow) toBlob() *repositories.Blob {
	return repositories.NewBlobFromDB(
		row.Digest,
		row.Size,
		repositories.NewBaseModelFromDB(row.ID, row.CreatedAt, row.UpdatedAt, row.Version),
	)
}

type BlobRepository struct {
	db            *linq.DB
	changeTracker *change.Tracker
	entityType    int
}

func NewPostgresBlobRepository(db *linq.DB, changeTracker *change.Tracker, entityType int) *BlobRepository {
	return &BlobRepository{
		db:            db,
		changeTracker: changeTracker,
		entityType:    entityType,
	}
}

func (r *BlobRepository) query(filter *repositories.BlobFilter) linq.Query[blobRow] {
	query := r.db.Source[blobRow]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row blobRow) bool { return row.ID == id })
	}

	if filter.HasDigest() {
		digest := filter.GetDigest()
		query = query.Where(func(row blobRow) bool { return row.Digest == digest })
	}

	return query
}

func (r *BlobRepository) First(ctx context.Context, filter *repositories.BlobFilter) (*repositories.Blob, error) {
	row, err := firstOrNil(r.query(filter).First(ctx))
	if err != nil || row == nil {
		return nil, err
	}

	return row.toBlob(), nil
}

func (r *BlobRepository) Single(ctx context.Context, filter *repositories.BlobFilter) (*repositories.Blob, error) {
	result, err := r.First(ctx, filter)
	return singleOrError(result, err, apiError.ErrApiBlobNotFound)
}

func (r *BlobRepository) List(ctx context.Context, filter *repositories.BlobFilter) ([]*repositories.Blob, int, error) {
	rows, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	var blobs []*repositories.Blob
	for _, row := range rows {
		blobs = append(blobs, row.toBlob())
	}

	return blobs, len(rows), nil
}

func (r *BlobRepository) Insert(blob *repositories.Blob) {
	r.changeTracker.Add(change.NewEntry(change.Added, r.entityType, blob))
}

func (r *BlobRepository) ExecuteInsert(ctx context.Context, tx *linq.DB, blob *repositories.Blob) error {
	row := newBlobRow(blob)

	err := insertRow(ctx, tx, &row)
	if err != nil {
		return fmt.Errorf("inserting blob: %w", err)
	}

	blob.SetVersion(row.Version)
	return nil
}

func (r *BlobRepository) Delete(blob *repositories.Blob) {
	r.changeTracker.Add(change.NewEntry(change.Deleted, r.entityType, blob))
}

func (r *BlobRepository) ExecuteDelete(ctx context.Context, tx *linq.DB, blob *repositories.Blob) error {
	id := blob.GetId()

	_, err := tx.Source[blobRow]().
		Where(func(row blobRow) bool { return row.ID == id }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting blob: %w", err)
	}

	return nil
}
