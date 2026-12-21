package postgres

import (
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
	"github.com/the127/dockyard/internal/change"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

func newRepositoryRow(repository *repositories.Repository) repositoryRow {
	return repositoryRow{
		ID:           repository.GetId(),
		CreatedAt:    repository.GetCreatedAt(),
		UpdatedAt:    repository.GetUpdatedAt(),
		Version:      versionOf(repository.BaseModel),
		ProjectID:    repository.GetProjectId(),
		Slug:         repository.GetSlug(),
		DisplayName:  repository.GetDisplayName(),
		Description:  repository.GetDescription(),
		ReadmeFileID: repository.GetReadmeFileId(),
		IsPublic:     repository.GetIsPublic(),
	}
}

func (row repositoryRow) toRepository() *repositories.Repository {
	return repositories.NewRepositoryFromDB(
		row.ProjectID,
		row.Slug,
		row.DisplayName,
		row.Description,
		row.ReadmeFileID,
		row.IsPublic,
		repositories.NewBaseModelFromDB(row.ID, row.CreatedAt, row.UpdatedAt, row.Version),
	)
}

type RepositoryRepository struct {
	db            *linq.DB
	changeTracker *change.Tracker
	entityType    int
}

func NewPostgresRepositoryRepository(db *linq.DB, changeTracker *change.Tracker, entityType int) *RepositoryRepository {
	return &RepositoryRepository{
		db:            db,
		changeTracker: changeTracker,
		entityType:    entityType,
	}
}

func (r *RepositoryRepository) query(filter *repositories.RepositoryFilter) linq.Query[repositoryRow] {
	query := r.db.Source[repositoryRow]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositoryRow) bool { return row.ID == id })
	}

	if filter.HasProjectId() {
		projectID := filter.GetProjectId()
		query = query.Where(func(row repositoryRow) bool { return row.ProjectID == projectID })
	}

	if filter.HasSlug() {
		slug := filter.GetSlug()
		query = query.Where(func(row repositoryRow) bool { return row.Slug == slug })
	}

	return query
}

func (r *RepositoryRepository) First(ctx context.Context, filter *repositories.RepositoryFilter) (*repositories.Repository, error) {
	row, err := firstOrNil(r.query(filter).First(ctx))
	if err != nil || row == nil {
		return nil, err
	}

	return row.toRepository(), nil
}

func (r *RepositoryRepository) Single(ctx context.Context, filter *repositories.RepositoryFilter) (*repositories.Repository, error) {
	result, err := r.First(ctx, filter)
	return singleOrError(result, err, apiError.ErrApiRepositoryNotFound)
}

func (r *RepositoryRepository) List(ctx context.Context, filter *repositories.RepositoryFilter) ([]*repositories.Repository, int, error) {
	rows, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	var found []*repositories.Repository
	for _, row := range rows {
		found = append(found, row.toRepository())
	}

	return found, len(rows), nil
}

func (r *RepositoryRepository) Insert(repository *repositories.Repository) {
	r.changeTracker.Add(change.NewEntry(change.Added, r.entityType, repository))
}

func (r *RepositoryRepository) ExecuteInsert(ctx context.Context, tx *linq.DB, repository *repositories.Repository) error {
	row := newRepositoryRow(repository)

	err := insertRow(ctx, tx, &row)
	if err != nil {
		return fmt.Errorf("inserting repository: %w", err)
	}

	repository.SetVersion(row.Version)
	repository.ClearChanges()
	return nil
}

func (r *RepositoryRepository) Update(repository *repositories.Repository) {
	r.changeTracker.Add(change.NewEntry(change.Updated, r.entityType, repository))
}

func (r *RepositoryRepository) ExecuteUpdate(ctx context.Context, tx *linq.DB, repository *repositories.Repository) error {
	if !repository.HasChanges() {
		return nil
	}

	row := newRepositoryRow(repository)
	nextVersion := row.Version + 1

	updatedRows, err := tx.Source[repositoryRow]().
		Where(func(existing repositoryRow) bool { return existing.ID == row.ID && existing.Version == row.Version }).
		ExecuteUpdate(ctx, func(existing repositoryRow) repositoryRow {
			return repositoryRow{
				Version:      nextVersion,
				DisplayName:  row.DisplayName,
				Description:  row.Description,
				ReadmeFileID: row.ReadmeFileID,
				IsPublic:     row.IsPublic,
			}
		})
	err = requireUpdatedRow(updatedRows, err)
	if err != nil {
		return fmt.Errorf("updating repository: %w", err)
	}

	repository.SetVersion(nextVersion)
	repository.ClearChanges()
	return nil
}

func (r *RepositoryRepository) Delete(repository *repositories.Repository) {
	r.changeTracker.Add(change.NewEntry(change.Deleted, r.entityType, repository))
}

func (r *RepositoryRepository) ExecuteDelete(ctx context.Context, tx *linq.DB, repository *repositories.Repository) error {
	id := repository.GetId()

	_, err := tx.Source[repositoryRow]().
		Where(func(row repositoryRow) bool { return row.ID == id }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting repository: %w", err)
	}

	return nil
}
