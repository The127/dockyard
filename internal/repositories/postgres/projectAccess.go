package postgres

import (
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/change"
	"github.com/the127/dockyard/internal/repositories"
)

func newProjectAccessRow(projectAccess *repositories.ProjectAccess) projectAccessRow {
	return projectAccessRow{
		ID:        projectAccess.GetId(),
		CreatedAt: projectAccess.GetCreatedAt(),
		UpdatedAt: projectAccess.GetUpdatedAt(),
		Version:   versionOf(projectAccess.BaseModel),
		ProjectID: projectAccess.GetProjectId(),
		UserID:    projectAccess.GetUserId(),
		Role:      string(projectAccess.GetRole()),
	}
}

func (row projectAccessRow) toProjectAccess() *repositories.ProjectAccess {
	return repositories.NewProjectAccessFromDB(
		row.ProjectID,
		row.UserID,
		repositories.ProjectAccessRole(row.Role),
		repositories.NewBaseModelFromDB(row.ID, row.CreatedAt, row.UpdatedAt, row.Version),
	)
}

type ProjectAccessRepository struct {
	db            *linq.DB
	changeTracker *change.Tracker
	entityType    int
}

func NewPostgresProjectAccessRepository(db *linq.DB, changeTracker *change.Tracker, entityType int) *ProjectAccessRepository {
	return &ProjectAccessRepository{
		db:            db,
		changeTracker: changeTracker,
		entityType:    entityType,
	}
}

func (r *ProjectAccessRepository) query(filter *repositories.ProjectAccessFilter) linq.Query[projectAccessRow] {
	query := r.db.Source[projectAccessRow]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row projectAccessRow) bool { return row.ID == id })
	}

	if filter.HasProjectId() {
		projectID := filter.GetProjectId()
		query = query.Where(func(row projectAccessRow) bool { return row.ProjectID == projectID })
	}

	if filter.HasUserId() {
		userID := filter.GetUserId()
		query = query.Where(func(row projectAccessRow) bool { return row.UserID == userID })
	}

	return query
}

func (r *ProjectAccessRepository) First(ctx context.Context, filter *repositories.ProjectAccessFilter) (*repositories.ProjectAccess, error) {
	row, err := firstOrNil(r.query(filter).First(ctx))
	if err != nil || row == nil {
		return nil, err
	}

	return row.toProjectAccess(), nil
}

func (r *ProjectAccessRepository) List(ctx context.Context, filter *repositories.ProjectAccessFilter) ([]*repositories.ProjectAccess, int, error) {
	rows, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	var projectAccesses []*repositories.ProjectAccess
	for _, row := range rows {
		projectAccesses = append(projectAccesses, row.toProjectAccess())
	}

	return projectAccesses, len(rows), nil
}

func (r *ProjectAccessRepository) Insert(projectAccess *repositories.ProjectAccess) {
	r.changeTracker.Add(change.NewEntry(change.Added, r.entityType, projectAccess))
}

func (r *ProjectAccessRepository) ExecuteInsert(ctx context.Context, tx *linq.DB, projectAccess *repositories.ProjectAccess) error {
	row := newProjectAccessRow(projectAccess)

	err := insertRow(ctx, tx, &row)
	if err != nil {
		return fmt.Errorf("inserting project access: %w", err)
	}

	projectAccess.SetVersion(row.Version)
	projectAccess.ClearChanges()
	return nil
}

func (r *ProjectAccessRepository) Update(projectAccess *repositories.ProjectAccess) {
	r.changeTracker.Add(change.NewEntry(change.Updated, r.entityType, projectAccess))
}

func (r *ProjectAccessRepository) ExecuteUpdate(ctx context.Context, tx *linq.DB, projectAccess *repositories.ProjectAccess) error {
	if !projectAccess.HasChanges() {
		return nil
	}

	row := newProjectAccessRow(projectAccess)
	nextVersion := row.Version + 1

	updatedRows, err := tx.Source[projectAccessRow]().
		Where(func(existing projectAccessRow) bool { return existing.ID == row.ID && existing.Version == row.Version }).
		ExecuteUpdate(ctx, func(existing projectAccessRow) projectAccessRow {
			return projectAccessRow{
				Version: nextVersion,
				Role:    row.Role,
			}
		})
	err = requireUpdatedRow(updatedRows, err)
	if err != nil {
		return fmt.Errorf("updating project access: %w", err)
	}

	projectAccess.SetVersion(nextVersion)
	projectAccess.ClearChanges()
	return nil
}

func (r *ProjectAccessRepository) Delete(projectAccess *repositories.ProjectAccess) {
	r.changeTracker.Add(change.NewEntry(change.Deleted, r.entityType, projectAccess))
}

func (r *ProjectAccessRepository) ExecuteDelete(ctx context.Context, tx *linq.DB, projectAccess *repositories.ProjectAccess) error {
	id := projectAccess.GetId()

	_, err := tx.Source[projectAccessRow]().
		Where(func(row projectAccessRow) bool { return row.ID == id }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting project access: %w", err)
	}

	return nil
}
