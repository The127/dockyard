package postgres

import (
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/change"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

func newRepositoryBlobRow(repositoryBlob *repositories.RepositoryBlob) repositoryBlobRow {
	return repositoryBlobRow{
		ID:           repositoryBlob.GetId(),
		CreatedAt:    repositoryBlob.GetCreatedAt(),
		UpdatedAt:    repositoryBlob.GetUpdatedAt(),
		Version:      versionOf(repositoryBlob.BaseModel),
		RepositoryID: repositoryBlob.GetRepositoryId(),
		BlobID:       repositoryBlob.GetBlobId(),
	}
}

func (row repositoryBlobRow) toRepositoryBlob() *repositories.RepositoryBlob {
	return repositories.NewRepositoryBlobFromDB(
		row.RepositoryID,
		row.BlobID,
		repositories.NewBaseModelFromDB(row.ID, row.CreatedAt, row.UpdatedAt, row.Version),
	)
}

type RepositoryBlobRepository struct {
	db            *linq.DB
	changeTracker *change.Tracker
	entityType    int
}

func NewPostgresRepositoryBlobRepository(db *linq.DB, changeTracker *change.Tracker, entityType int) *RepositoryBlobRepository {
	return &RepositoryBlobRepository{
		db:            db,
		changeTracker: changeTracker,
		entityType:    entityType,
	}
}

func (r *RepositoryBlobRepository) query(filter *repositories.RepositoryBlobFilter) linq.Query[repositoryBlobRow] {
	query := r.db.Source[repositoryBlobRow]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositoryBlobRow) bool { return row.ID == id })
	}

	if filter.HasRepositoryId() {
		repositoryID := filter.GetRepositoryId()
		query = query.Where(func(row repositoryBlobRow) bool { return row.RepositoryID == repositoryID })
	}

	if filter.HasBlobId() {
		blobID := filter.GetBlobId()
		query = query.Where(func(row repositoryBlobRow) bool { return row.BlobID == blobID })
	}

	return query
}

func (r *RepositoryBlobRepository) First(ctx context.Context, filter *repositories.RepositoryBlobFilter) (*repositories.RepositoryBlob, error) {
	row, err := firstOrNil(r.query(filter).First(ctx))
	if err != nil || row == nil {
		return nil, err
	}

	return row.toRepositoryBlob(), nil
}

func (r *RepositoryBlobRepository) Single(ctx context.Context, filter *repositories.RepositoryBlobFilter) (*repositories.RepositoryBlob, error) {
	result, err := r.First(ctx, filter)
	return singleOrError(result, err, apiError.ErrApiRepositoryBlobNotFound)
}

func (r *RepositoryBlobRepository) List(ctx context.Context, filter *repositories.RepositoryBlobFilter) ([]*repositories.RepositoryBlob, int, error) {
	rows, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	var repositoryBlobs []*repositories.RepositoryBlob
	for _, row := range rows {
		repositoryBlobs = append(repositoryBlobs, row.toRepositoryBlob())
	}

	return repositoryBlobs, len(rows), nil
}

func (r *RepositoryBlobRepository) Insert(repositoryBlob *repositories.RepositoryBlob) {
	r.changeTracker.Add(change.NewEntry(change.Added, r.entityType, repositoryBlob))
}

func (r *RepositoryBlobRepository) ExecuteInsert(ctx context.Context, tx *linq.DB, repositoryBlob *repositories.RepositoryBlob) error {
	row := newRepositoryBlobRow(repositoryBlob)

	// Pushing a layer that the repository has already is not an error. golinq has no
	// upsert, so this is plain SQL. It runs in the transaction of the save.
	insertedRows, err := tx.ExecuteSQL(ctx,
		`INSERT INTO repository_blobs (id, created_at, updated_at, version, repository_id, blob_id)
		 VALUES ($1, $2, $3, 1, $4, $5)
		 ON CONFLICT (repository_id, blob_id) DO NOTHING`,
		row.ID, row.CreatedAt, row.UpdatedAt, row.RepositoryID, row.BlobID,
	)
	if err != nil {
		return fmt.Errorf("inserting repository blob: %w", err)
	}

	if insertedRows == 1 {
		repositoryBlob.SetVersion(1)
	}

	return nil
}

func (r *RepositoryBlobRepository) Delete(repositoryBlob *repositories.RepositoryBlob) {
	r.changeTracker.Add(change.NewEntry(change.Deleted, r.entityType, repositoryBlob))
}

func (r *RepositoryBlobRepository) ExecuteDelete(ctx context.Context, tx *linq.DB, repositoryBlob *repositories.RepositoryBlob) error {
	id := repositoryBlob.GetId()

	_, err := tx.Source[repositoryBlobRow]().
		Where(func(row repositoryBlobRow) bool { return row.ID == id }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting repository blob: %w", err)
	}

	return nil
}
