package repositories

import (
	"context"
	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/utils/pointer"
	"time"
)

type Repository struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	ProjectID uuid.UUID `index:"ix_repositories_project_id_slug,unique"`
	Project   linq.ManyToOne[Project]

	Slug        string `index:"ix_repositories_project_id_slug,unique"`
	DisplayName string
	Description *string

	ReadmeFileID *uuid.UUID
	ReadmeFile   linq.ManyToOne[File] `fk:"ReadmeFileID"`

	IsPublic bool
}

func (Repository) TableName() string { return "repositories" }

func NewRepository(projectID uuid.UUID, slug string, displayName string) *Repository {
	now := time.Now()
	return &Repository{
		ID:          uuid.New(),
		CreatedAt:   now,
		UpdatedAt:   now,
		ProjectID:   projectID,
		Slug:        slug,
		DisplayName: displayName,
	}
}

type RepositoryFilter struct {
	projectId *uuid.UUID
	id        *uuid.UUID
	slug      *string
}

func NewRepositoryFilter() *RepositoryFilter {
	return &RepositoryFilter{}
}

func (f *RepositoryFilter) clone() *RepositoryFilter {
	cloned := *f
	return &cloned
}

func (f *RepositoryFilter) ById(id uuid.UUID) *RepositoryFilter {
	cloned := f.clone()
	cloned.id = &id
	return cloned
}

func (f *RepositoryFilter) HasId() bool {
	return f.id != nil
}

func (f *RepositoryFilter) GetId() uuid.UUID {
	return pointer.DerefOrZero(f.id)
}

func (f *RepositoryFilter) ByProjectId(id uuid.UUID) *RepositoryFilter {
	cloned := f.clone()
	cloned.projectId = &id
	return cloned
}

func (f *RepositoryFilter) HasProjectId() bool {
	return f.projectId != nil
}

func (f *RepositoryFilter) GetProjectId() uuid.UUID {
	return pointer.DerefOrZero(f.projectId)
}

func (f *RepositoryFilter) BySlug(slug string) *RepositoryFilter {
	cloned := f.clone()
	cloned.slug = &slug
	return cloned
}

func (f *RepositoryFilter) HasSlug() bool {
	return f.slug != nil
}

func (f *RepositoryFilter) GetSlug() string {
	return pointer.DerefOrZero(f.slug)
}

type RepositoryRepository interface {
	Single(ctx context.Context, filter *RepositoryFilter) (*Repository, error)
	First(ctx context.Context, filter *RepositoryFilter) (*Repository, error)
	List(ctx context.Context, filter *RepositoryFilter) ([]*Repository, int, error)
	Insert(repository *Repository) error
	Delete(repository *Repository) error
}
