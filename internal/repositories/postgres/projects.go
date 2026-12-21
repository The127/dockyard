package postgres

import (
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/change"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

func newProjectRow(project *repositories.Project) projectRow {
	return projectRow{
		ID:          project.GetId(),
		CreatedAt:   project.GetCreatedAt(),
		UpdatedAt:   project.GetUpdatedAt(),
		Version:     versionOf(project.BaseModel),
		TenantID:    project.GetTenantId(),
		Slug:        project.GetSlug(),
		DisplayName: project.GetDisplayName(),
		Description: project.GetDescription(),
	}
}

func (row projectRow) toProject() *repositories.Project {
	return repositories.NewProjectFromDB(
		row.TenantID,
		row.Slug,
		row.DisplayName,
		row.Description,
		repositories.NewBaseModelFromDB(row.ID, row.CreatedAt, row.UpdatedAt, row.Version),
	)
}

type ProjectRepository struct {
	db            *linq.DB
	changeTracker *change.Tracker
	entityType    int
}

func NewPostgresProjectRepository(db *linq.DB, changeTracker *change.Tracker, entityType int) *ProjectRepository {
	return &ProjectRepository{
		db:            db,
		changeTracker: changeTracker,
		entityType:    entityType,
	}
}

func (r *ProjectRepository) query(filter *repositories.ProjectFilter) linq.Query[projectRow] {
	query := r.db.Source[projectRow]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row projectRow) bool { return row.ID == id })
	}

	if filter.HasTenantId() {
		tenantID := filter.GetTenantId()
		query = query.Where(func(row projectRow) bool { return row.TenantID == tenantID })
	}

	if filter.HasSlug() {
		slug := filter.GetSlug()
		query = query.Where(func(row projectRow) bool { return row.Slug == slug })
	}

	return query
}

func (r *ProjectRepository) First(ctx context.Context, filter *repositories.ProjectFilter) (*repositories.Project, error) {
	row, err := firstOrNil(r.query(filter).First(ctx))
	if err != nil || row == nil {
		return nil, err
	}

	return row.toProject(), nil
}

func (r *ProjectRepository) Single(ctx context.Context, filter *repositories.ProjectFilter) (*repositories.Project, error) {
	result, err := r.First(ctx, filter)
	return singleOrError(result, err, apiError.ErrApiProjectNotFound)
}

func (r *ProjectRepository) List(ctx context.Context, filter *repositories.ProjectFilter) ([]*repositories.Project, int, error) {
	rows, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	var projects []*repositories.Project
	for _, row := range rows {
		projects = append(projects, row.toProject())
	}

	return projects, len(rows), nil
}

func (r *ProjectRepository) Insert(project *repositories.Project) {
	r.changeTracker.Add(change.NewEntry(change.Added, r.entityType, project))
}

func (r *ProjectRepository) ExecuteInsert(ctx context.Context, tx *linq.DB, project *repositories.Project) error {
	row := newProjectRow(project)

	err := insertRow(ctx, tx, &row)
	if err != nil {
		return fmt.Errorf("inserting project: %w", err)
	}

	project.SetVersion(row.Version)
	project.ClearChanges()
	return nil
}

func (r *ProjectRepository) Update(project *repositories.Project) {
	r.changeTracker.Add(change.NewEntry(change.Updated, r.entityType, project))
}

func (r *ProjectRepository) ExecuteUpdate(ctx context.Context, tx *linq.DB, project *repositories.Project) error {
	if !project.HasChanges() {
		return nil
	}

	row := newProjectRow(project)
	nextVersion := row.Version + 1

	updatedRows, err := tx.Source[projectRow]().
		Where(func(existing projectRow) bool { return existing.ID == row.ID && existing.Version == row.Version }).
		ExecuteUpdate(ctx, func(existing projectRow) projectRow {
			return projectRow{
				Version:     nextVersion,
				DisplayName: row.DisplayName,
				Description: row.Description,
			}
		})
	err = requireUpdatedRow(updatedRows, err)
	if err != nil {
		return fmt.Errorf("updating project: %w", err)
	}

	project.SetVersion(nextVersion)
	project.ClearChanges()
	return nil
}

func (r *ProjectRepository) Delete(project *repositories.Project) {
	r.changeTracker.Add(change.NewEntry(change.Deleted, r.entityType, project))
}

func (r *ProjectRepository) ExecuteDelete(ctx context.Context, tx *linq.DB, project *repositories.Project) error {
	id := project.GetId()

	_, err := tx.Source[projectRow]().
		Where(func(row projectRow) bool { return row.ID == id }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting project: %w", err)
	}

	return nil
}
