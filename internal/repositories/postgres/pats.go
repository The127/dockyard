package postgres

import (
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/change"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

func newPatRow(pat *repositories.Pat) patRow {
	return patRow{
		ID:           pat.GetId(),
		CreatedAt:    pat.GetCreatedAt(),
		UpdatedAt:    pat.GetUpdatedAt(),
		Version:      versionOf(pat.BaseModel),
		UserID:       pat.GetUserId(),
		DisplayName:  pat.GetDisplayName(),
		HashedSecret: pat.GetHashedSecret(),
	}
}

func (row patRow) toPat() *repositories.Pat {
	return repositories.NewPatFromDB(
		row.UserID,
		row.DisplayName,
		row.HashedSecret,
		repositories.NewBaseModelFromDB(row.ID, row.CreatedAt, row.UpdatedAt, row.Version),
	)
}

type PatRepository struct {
	db            *linq.DB
	changeTracker *change.Tracker
	entityType    int
}

func NewPostgresPatRepository(db *linq.DB, changeTracker *change.Tracker, entityType int) *PatRepository {
	return &PatRepository{
		db:            db,
		changeTracker: changeTracker,
		entityType:    entityType,
	}
}

func (r *PatRepository) query(filter *repositories.PatFilter) linq.Query[patRow] {
	query := r.db.Source[patRow]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row patRow) bool { return row.ID == id })
	}

	if filter.HasUserId() {
		userID := filter.GetUserId()
		query = query.Where(func(row patRow) bool { return row.UserID == userID })
	}

	return query
}

func (r *PatRepository) First(ctx context.Context, filter *repositories.PatFilter) (*repositories.Pat, error) {
	row, err := firstOrNil(r.query(filter).First(ctx))
	if err != nil || row == nil {
		return nil, err
	}

	return row.toPat(), nil
}

func (r *PatRepository) Single(ctx context.Context, filter *repositories.PatFilter) (*repositories.Pat, error) {
	result, err := r.First(ctx, filter)
	return singleOrError(result, err, apiError.ErrApiPatNotFound)
}

func (r *PatRepository) List(ctx context.Context, filter *repositories.PatFilter) ([]*repositories.Pat, int, error) {
	rows, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	var pats []*repositories.Pat
	for _, row := range rows {
		pats = append(pats, row.toPat())
	}

	return pats, len(rows), nil
}

func (r *PatRepository) Insert(pat *repositories.Pat) {
	r.changeTracker.Add(change.NewEntry(change.Added, r.entityType, pat))
}

func (r *PatRepository) ExecuteInsert(ctx context.Context, tx *linq.DB, pat *repositories.Pat) error {
	row := newPatRow(pat)

	err := insertRow(ctx, tx, &row)
	if err != nil {
		return fmt.Errorf("inserting pat: %w", err)
	}

	pat.SetVersion(row.Version)
	pat.ClearChanges()
	return nil
}

func (r *PatRepository) Update(pat *repositories.Pat) {
	r.changeTracker.Add(change.NewEntry(change.Updated, r.entityType, pat))
}

func (r *PatRepository) ExecuteUpdate(ctx context.Context, tx *linq.DB, pat *repositories.Pat) error {
	if !pat.HasChanges() {
		return nil
	}

	row := newPatRow(pat)
	nextVersion := row.Version + 1

	updatedRows, err := tx.Source[patRow]().
		Where(func(existing patRow) bool { return existing.ID == row.ID && existing.Version == row.Version }).
		ExecuteUpdate(ctx, func(existing patRow) patRow {
			return patRow{
				Version:     nextVersion,
				DisplayName: row.DisplayName,
			}
		})
	err = requireUpdatedRow(updatedRows, err)
	if err != nil {
		return fmt.Errorf("updating pat: %w", err)
	}

	pat.SetVersion(nextVersion)
	pat.ClearChanges()
	return nil
}

func (r *PatRepository) Delete(pat *repositories.Pat) {
	r.changeTracker.Add(change.NewEntry(change.Deleted, r.entityType, pat))
}

func (r *PatRepository) ExecuteDelete(ctx context.Context, tx *linq.DB, pat *repositories.Pat) error {
	id := pat.GetId()

	_, err := tx.Source[patRow]().
		Where(func(row patRow) bool { return row.ID == id }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting pat: %w", err)
	}

	return nil
}
