package postgres

import (
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/change"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

func newFileRow(file *repositories.File) fileRow {
	return fileRow{
		ID:          file.GetId(),
		CreatedAt:   file.GetCreatedAt(),
		UpdatedAt:   file.GetUpdatedAt(),
		Version:     versionOf(file.BaseModel),
		Digest:      file.GetDigest(),
		ContentType: file.GetContentType(),
		Data:        file.GetData(),
		Size:        file.GetSize(),
	}
}

func (row fileRow) toFile() *repositories.File {
	return repositories.NewFileFromDB(
		row.Digest,
		row.ContentType,
		row.Data,
		row.Size,
		repositories.NewBaseModelFromDB(row.ID, row.CreatedAt, row.UpdatedAt, row.Version),
	)
}

type FileRepository struct {
	db            *linq.DB
	changeTracker *change.Tracker
	entityType    int
}

func NewPostgresFileRepository(db *linq.DB, changeTracker *change.Tracker, entityType int) *FileRepository {
	return &FileRepository{
		db:            db,
		changeTracker: changeTracker,
		entityType:    entityType,
	}
}

func (r *FileRepository) query(filter *repositories.FileFilter) linq.Query[fileRow] {
	query := r.db.Source[fileRow]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row fileRow) bool { return row.ID == id })
	}

	if filter.HasDigest() {
		digest := filter.GetDigest()
		query = query.Where(func(row fileRow) bool { return row.Digest == digest })
	}

	return query
}

func (r *FileRepository) First(ctx context.Context, filter *repositories.FileFilter) (*repositories.File, error) {
	row, err := firstOrNil(r.query(filter).First(ctx))
	if err != nil || row == nil {
		return nil, err
	}

	return row.toFile(), nil
}

func (r *FileRepository) Single(ctx context.Context, filter *repositories.FileFilter) (*repositories.File, error) {
	result, err := r.First(ctx, filter)
	return singleOrError(result, err, apiError.ErrApiFileNotFound)
}

func (r *FileRepository) List(ctx context.Context, filter *repositories.FileFilter) ([]*repositories.File, int, error) {
	rows, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	var files []*repositories.File
	for _, row := range rows {
		files = append(files, row.toFile())
	}

	return files, len(rows), nil
}

func (r *FileRepository) Insert(file *repositories.File) {
	r.changeTracker.Add(change.NewEntry(change.Added, r.entityType, file))
}

func (r *FileRepository) ExecuteInsert(ctx context.Context, tx *linq.DB, file *repositories.File) error {
	row := newFileRow(file)

	err := insertRow(ctx, tx, &row)
	if err != nil {
		return fmt.Errorf("inserting file: %w", err)
	}

	file.SetVersion(row.Version)
	return nil
}

func (r *FileRepository) Delete(file *repositories.File) {
	r.changeTracker.Add(change.NewEntry(change.Deleted, r.entityType, file))
}

func (r *FileRepository) ExecuteDelete(ctx context.Context, tx *linq.DB, file *repositories.File) error {
	id := file.GetId()

	_, err := tx.Source[fileRow]().
		Where(func(row fileRow) bool { return row.ID == id }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting file: %w", err)
	}

	return nil
}
