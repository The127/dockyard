package golinq

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/repositories"
	"github.com/the127/dockyard/internal/utils/apiError"
)

// tagNameKey names the fields of the unique index that finds the tag to move.
type tagNameKey struct {
	RepositoryID uuid.UUID
	Name         string
}

type TagRepository struct {
	session *linq.Session
}

func NewTagRepository(session *linq.Session) *TagRepository {
	return &TagRepository{session: session}
}

func (r *TagRepository) query(filter *repositories.TagFilter) linq.Set[repositories.Tag] {
	query := r.session.Source[repositories.Tag]()

	if filter.HasId() {
		id := filter.GetId()
		query = query.Where(func(row repositories.Tag) bool { return row.ID == id })
	}

	if filter.HasRepositoryManifestId() {
		repositoryManifestId := filter.GetRepositoryManifestId()
		query = query.Where(func(row repositories.Tag) bool { return row.ManifestID == repositoryManifestId })
	}

	if filter.HasRepositoryId() {
		repositoryId := filter.GetRepositoryId()
		query = query.Where(func(row repositories.Tag) bool { return row.RepositoryID == repositoryId })
	}

	if filter.HasName() {
		name := filter.GetName()
		query = query.Where(func(row repositories.Tag) bool { return row.Name == name })
	}

	return query
}

// withManifestInfo loads the digest of the manifest of every tag with one more query, if the filter asks for it.
func (r *TagRepository) withManifestInfo(ctx context.Context, filter *repositories.TagFilter, found []*repositories.Tag) error {
	if !filter.GetIncludeManifestInfo() || len(found) == 0 {
		return nil
	}

	manifestIDs := make([]uuid.UUID, len(found))
	for position, tag := range found {
		manifestIDs[position] = tag.ManifestID
	}

	manifests, err := r.session.Source[repositories.Manifest]().
		AsNoTracking().
		Where(func(manifest repositories.Manifest) bool { return slices.Contains(manifestIDs, manifest.ID) }).
		ToList(ctx)
	if err != nil {
		return fmt.Errorf("querying manifests of the found: %w", err)
	}

	manifestDigests := make(map[uuid.UUID]string, len(manifests))
	for _, manifest := range manifests {
		manifestDigests[manifest.ID] = manifest.Digest
	}

	for _, tag := range found {
		tag.ManifestInfo = &repositories.TagManifestInfo{Digest: manifestDigests[tag.ManifestID]}
	}

	return nil
}

func (r *TagRepository) First(ctx context.Context, filter *repositories.TagFilter) (*repositories.Tag, error) {
	tag, err := r.query(filter).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying db: %w", err)
	}

	err = r.withManifestInfo(ctx, filter, []*repositories.Tag{tag})
	if err != nil {
		return nil, err
	}

	return tag, nil
}

func (r *TagRepository) Single(ctx context.Context, filter *repositories.TagFilter) (*repositories.Tag, error) {
	tag, err := r.First(ctx, filter)
	if err != nil {
		return nil, err
	}
	if tag == nil {
		return nil, apiError.ErrApiTagNotFound
	}

	return tag, nil
}

func (r *TagRepository) List(ctx context.Context, filter *repositories.TagFilter) ([]*repositories.Tag, int, error) {
	found, err := r.query(filter).ToList(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("querying db: %w", err)
	}

	err = r.withManifestInfo(ctx, filter, found)
	if err != nil {
		return nil, 0, err
	}

	return found, len(found), nil
}

func (r *TagRepository) Insert(tag *repositories.Tag) error {
	// Tagging again moves the tag to the new manifest.
	return r.session.Upsert(tag,
		func(tag repositories.Tag) any { return tagNameKey{RepositoryID: tag.RepositoryID, Name: tag.Name} },
		func(existing, incoming repositories.Tag) repositories.Tag {
			return repositories.Tag{ManifestID: incoming.ManifestID, UpdatedAt: incoming.UpdatedAt, Version: existing.Version + 1}
		})
}

func (r *TagRepository) Delete(tag *repositories.Tag) error {
	return r.session.Remove(tag)
}
