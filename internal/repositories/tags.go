package repositories

import (
	"context"
	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/utils/pointer"
	"time"
)

type TagManifestInfo struct {
	Digest string
}

type Tag struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	RepositoryID uuid.UUID `index:"ix_tags_repository_id_name,unique"`
	Repository   linq.ManyToOne[Repository]
	ManifestID   uuid.UUID
	Manifest     linq.ManyToOne[Manifest]

	Name string `index:"ix_tags_repository_id_name,unique"`

	// ManifestInfo is not a column. The repository fills it when the filter asks for it.
	ManifestInfo *TagManifestInfo `db:"-"`
}

func (Tag) TableName() string { return "tags" }

func NewTag(repositoryID uuid.UUID, manifestID uuid.UUID, name string) *Tag {
	now := time.Now()
	return &Tag{
		ID:           uuid.New(),
		CreatedAt:    now,
		UpdatedAt:    now,
		RepositoryID: repositoryID,
		ManifestID:   manifestID,
		Name:         name,
	}
}

type TagFilter struct {
	id                   *uuid.UUID
	repositoryId         *uuid.UUID
	repositoryManifestId *uuid.UUID
	name                 *string

	includeManifestInfo bool
}

func NewTagFilter() *TagFilter {
	return &TagFilter{}
}

func (f *TagFilter) clone() *TagFilter {
	cloned := *f
	return &cloned
}

func (f *TagFilter) ById(id uuid.UUID) *TagFilter {
	cloned := f.clone()
	cloned.id = &id
	return cloned
}

func (f *TagFilter) HasId() bool {
	return f.id != nil
}

func (f *TagFilter) GetId() uuid.UUID {
	return pointer.DerefOrZero(f.id)
}

func (f *TagFilter) ByRepositoryManifestId(id uuid.UUID) *TagFilter {
	cloned := f.clone()
	cloned.repositoryManifestId = &id
	return cloned
}

func (f *TagFilter) HasRepositoryManifestId() bool {
	return f.repositoryManifestId != nil
}

func (f *TagFilter) GetRepositoryManifestId() uuid.UUID {
	return pointer.DerefOrZero(f.repositoryManifestId)
}

func (f *TagFilter) ByRepositoryId(id uuid.UUID) *TagFilter {
	cloned := f.clone()
	cloned.repositoryId = &id
	return cloned
}

func (f *TagFilter) HasRepositoryId() bool {
	return f.repositoryId != nil
}

func (f *TagFilter) GetRepositoryId() uuid.UUID {
	return pointer.DerefOrZero(f.repositoryId)
}

func (f *TagFilter) ByName(name string) *TagFilter {
	cloned := f.clone()
	cloned.name = &name
	return cloned
}

func (f *TagFilter) HasName() bool {
	return f.name != nil
}

func (f *TagFilter) GetName() string {
	return pointer.DerefOrZero(f.name)
}

func (f *TagFilter) WithManifestInfo() *TagFilter {
	cloned := f.clone()
	cloned.includeManifestInfo = true
	return cloned
}

func (f *TagFilter) GetIncludeManifestInfo() bool {
	return f.includeManifestInfo
}

type TagRepository interface {
	Single(ctx context.Context, filter *TagFilter) (*Tag, error)
	First(ctx context.Context, filter *TagFilter) (*Tag, error)
	List(ctx context.Context, filter *TagFilter) ([]*Tag, int, error)
	Insert(tag *Tag) error
	Delete(tag *Tag) error
}
