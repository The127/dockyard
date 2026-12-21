package postgres

import (
	"context"
	"fmt"
	"slices"

	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/change"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

func newTagRow(tag *repositories.Tag) tagRow {
	return tagRow{
		ID:           tag.GetId(),
		CreatedAt:    tag.GetCreatedAt(),
		UpdatedAt:    tag.GetUpdatedAt(),
		Version:      versionOf(tag.BaseModel),
		RepositoryID: tag.GetRepositoryId(),
		ManifestID:   tag.GetRepositoryManifestId(),
		Name:         tag.GetName(),
	}
}

func (row tagRow) toTag(manifestInfo *repositories.TagManifestInfo) *repositories.Tag {
	return repositories.NewTagFromDB(
		row.RepositoryID,
		row.ManifestID,
		row.Name,
		manifestInfo,
		repositories.NewBaseModelFromDB(row.ID, row.CreatedAt, row.UpdatedAt, row.Version),
	)
}

type TagRepository struct {
	db            *linq.DB
	changeTracker *change.Tracker
	entityType    int
}

func NewPostgresTagRepository(db *linq.DB, changeTracker *change.Tracker, entityType int) *TagRepository {
	return &TagRepository{
		db:            db,
		changeTracker: changeTracker,
		entityType:    entityType,
	}
}

func (r *TagRepository) query(filter *repositories.TagFilter) linq.Query[tagRow] {
	query := r.db.Source[tagRow]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row tagRow) bool { return row.ID == id })
	}

	if filter.HasRepositoryId() {
		repositoryID := filter.GetRepositoryId()
		query = query.Where(func(row tagRow) bool { return row.RepositoryID == repositoryID })
	}

	if filter.HasRepositoryManifestId() {
		manifestID := filter.GetRepositoryManifestId()
		query = query.Where(func(row tagRow) bool { return row.ManifestID == manifestID })
	}

	if filter.HasName() {
		name := filter.GetName()
		query = query.Where(func(row tagRow) bool { return row.Name == name })
	}

	return query
}

// toTags maps the rows. If the filter asks for it, it loads the digest of
// the manifest of every tag with one more query.
func (r *TagRepository) toTags(ctx context.Context, filter *repositories.TagFilter, rows []tagRow) ([]*repositories.Tag, error) {
	manifestDigests := make(map[uuid.UUID]string)

	if filter.GetIncludeManifestInfo() && len(rows) > 0 {
		manifestIDs := make([]uuid.UUID, len(rows))
		for position, row := range rows {
			manifestIDs[position] = row.ManifestID
		}

		manifests, err := r.db.Source[manifestRow]().
			Where(func(manifest manifestRow) bool { return slices.Contains(manifestIDs, manifest.ID) }).
			ToList(ctx)
		if err != nil {
			return nil, fmt.Errorf("querying manifests of the tags: %w", err)
		}

		for _, manifest := range manifests {
			manifestDigests[manifest.ID] = manifest.Digest
		}
	}

	var tags []*repositories.Tag
	for _, row := range rows {
		var manifestInfo *repositories.TagManifestInfo
		if filter.GetIncludeManifestInfo() {
			manifestInfo = &repositories.TagManifestInfo{Digest: manifestDigests[row.ManifestID]}
		}

		tags = append(tags, row.toTag(manifestInfo))
	}

	return tags, nil
}

func (r *TagRepository) First(ctx context.Context, filter *repositories.TagFilter) (*repositories.Tag, error) {
	row, err := firstOrNil(r.query(filter).First(ctx))
	if err != nil || row == nil {
		return nil, err
	}

	tags, err := r.toTags(ctx, filter, []tagRow{*row})
	if err != nil {
		return nil, err
	}

	return tags[0], nil
}

func (r *TagRepository) Single(ctx context.Context, filter *repositories.TagFilter) (*repositories.Tag, error) {
	result, err := r.First(ctx, filter)
	return singleOrError(result, err, apiError.ErrApiTagNotFound)
}

func (r *TagRepository) List(ctx context.Context, filter *repositories.TagFilter) ([]*repositories.Tag, int, error) {
	rows, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	tags, err := r.toTags(ctx, filter, rows)
	if err != nil {
		return nil, 0, err
	}

	return tags, len(rows), nil
}

func (r *TagRepository) Insert(tag *repositories.Tag) {
	r.changeTracker.Add(change.NewEntry(change.Added, r.entityType, tag))
}

func (r *TagRepository) ExecuteInsert(ctx context.Context, tx *linq.DB, tag *repositories.Tag) error {
	row := newTagRow(tag)

	// Tagging again moves the tag to the new manifest. golinq has no upsert, so this
	// is plain SQL. It runs in the transaction of the save.
	_, err := tx.ExecuteSQL(ctx,
		`INSERT INTO tags (id, created_at, updated_at, version, repository_id, manifest_id, name)
		 VALUES ($1, $2, $3, 1, $4, $5, $6)
		 ON CONFLICT (repository_id, name) DO UPDATE
		 SET manifest_id = EXCLUDED.manifest_id, updated_at = EXCLUDED.updated_at, version = tags.version + 1`,
		row.ID, row.CreatedAt, row.UpdatedAt, row.RepositoryID, row.ManifestID, row.Name,
	)
	if err != nil {
		return fmt.Errorf("inserting tag: %w", err)
	}

	saved, err := tx.Source[tagRow]().
		Where(func(existing tagRow) bool {
			return existing.RepositoryID == row.RepositoryID && existing.Name == row.Name
		}).
		First(ctx)
	if err != nil {
		return fmt.Errorf("reading the inserted tag: %w", err)
	}

	tag.SetVersion(saved.Version)
	return nil
}

func (r *TagRepository) Delete(tag *repositories.Tag) {
	r.changeTracker.Add(change.NewEntry(change.Deleted, r.entityType, tag))
}

func (r *TagRepository) ExecuteDelete(ctx context.Context, tx *linq.DB, tag *repositories.Tag) error {
	id := tag.GetId()

	_, err := tx.Source[tagRow]().
		Where(func(row tagRow) bool { return row.ID == id }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting tag: %w", err)
	}

	return nil
}
