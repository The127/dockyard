package postgres

import (
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/change"
	"github.com/the127/dockyard/internal/repositories"
)

func newRepositoryAccessRow(repositoryAccess *repositories.RepositoryAccess) repositoryAccessRow {
	return repositoryAccessRow{
		ID:           repositoryAccess.GetId(),
		CreatedAt:    repositoryAccess.GetCreatedAt(),
		UpdatedAt:    repositoryAccess.GetUpdatedAt(),
		Version:      versionOf(repositoryAccess.BaseModel),
		RepositoryID: repositoryAccess.GetRepositoryId(),
		UserID:       repositoryAccess.GetUserId(),
		Role:         string(repositoryAccess.GetRole()),
	}
}

func (row repositoryAccessRow) toRepositoryAccess() *repositories.RepositoryAccess {
	return repositories.NewRepositoryAccessFromDB(
		row.RepositoryID,
		row.UserID,
		repositories.RepositoryAccessRole(row.Role),
		repositories.NewBaseModelFromDB(row.ID, row.CreatedAt, row.UpdatedAt, row.Version),
	)
}

type RepositoryAccessRepository struct {
	db            *linq.DB
	changeTracker *change.Tracker
	entityType    int
}

func NewPostgresRepositoryAccessRepository(db *linq.DB, changeTracker *change.Tracker, entityType int) *RepositoryAccessRepository {
	return &RepositoryAccessRepository{
		db:            db,
		changeTracker: changeTracker,
		entityType:    entityType,
	}
}

func (r *RepositoryAccessRepository) query(filter *repositories.RepositoryAccessFilter) linq.Query[repositoryAccessRow] {
	query := r.db.Source[repositoryAccessRow]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositoryAccessRow) bool { return row.ID == id })
	}

	if filter.HasRepositoryId() {
		repositoryID := filter.GetRepositoryId()
		query = query.Where(func(row repositoryAccessRow) bool { return row.RepositoryID == repositoryID })
	}

	if filter.HasUserId() {
		userID := filter.GetUserId()
		query = query.Where(func(row repositoryAccessRow) bool { return row.UserID == userID })
	}

	return query
}

func (r *RepositoryAccessRepository) First(ctx context.Context, filter *repositories.RepositoryAccessFilter) (*repositories.RepositoryAccess, error) {
	row, err := firstOrNil(r.query(filter).First(ctx))
	if err != nil || row == nil {
		return nil, err
	}

	return row.toRepositoryAccess(), nil
}

func (r *RepositoryAccessRepository) List(ctx context.Context, filter *repositories.RepositoryAccessFilter) ([]*repositories.RepositoryAccess, int, error) {
	rows, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	var repositoryAccesses []*repositories.RepositoryAccess
	for _, row := range rows {
		repositoryAccesses = append(repositoryAccesses, row.toRepositoryAccess())
	}

	return repositoryAccesses, len(rows), nil
}

func (r *RepositoryAccessRepository) Insert(repositoryAccess *repositories.RepositoryAccess) {
	r.changeTracker.Add(change.NewEntry(change.Added, r.entityType, repositoryAccess))
}

func (r *RepositoryAccessRepository) ExecuteInsert(ctx context.Context, tx *linq.DB, repositoryAccess *repositories.RepositoryAccess) error {
	row := newRepositoryAccessRow(repositoryAccess)

	err := insertRow(ctx, tx, &row)
	if err != nil {
		return fmt.Errorf("inserting repository access: %w", err)
	}

	repositoryAccess.SetVersion(row.Version)
	repositoryAccess.ClearChanges()
	return nil
}

func (r *RepositoryAccessRepository) Update(repositoryAccess *repositories.RepositoryAccess) {
	r.changeTracker.Add(change.NewEntry(change.Updated, r.entityType, repositoryAccess))
}

func (r *RepositoryAccessRepository) ExecuteUpdate(ctx context.Context, tx *linq.DB, repositoryAccess *repositories.RepositoryAccess) error {
	if !repositoryAccess.HasChanges() {
		return nil
	}

	row := newRepositoryAccessRow(repositoryAccess)
	nextVersion := row.Version + 1

	updatedRows, err := tx.Source[repositoryAccessRow]().
		Where(func(existing repositoryAccessRow) bool {
			return existing.ID == row.ID && existing.Version == row.Version
		}).
		ExecuteUpdate(ctx, func(existing repositoryAccessRow) repositoryAccessRow {
			return repositoryAccessRow{
				Version: nextVersion,
				Role:    row.Role,
			}
		})
	err = requireUpdatedRow(updatedRows, err)
	if err != nil {
		return fmt.Errorf("updating repository access: %w", err)
	}

	repositoryAccess.SetVersion(nextVersion)
	repositoryAccess.ClearChanges()
	return nil
}

func (r *RepositoryAccessRepository) Delete(repositoryAccess *repositories.RepositoryAccess) {
	r.changeTracker.Add(change.NewEntry(change.Deleted, r.entityType, repositoryAccess))
}

func (r *RepositoryAccessRepository) ExecuteDelete(ctx context.Context, tx *linq.DB, repositoryAccess *repositories.RepositoryAccess) error {
	id := repositoryAccess.GetId()

	_, err := tx.Source[repositoryAccessRow]().
		Where(func(row repositoryAccessRow) bool { return row.ID == id }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting repository access: %w", err)
	}

	return nil
}
