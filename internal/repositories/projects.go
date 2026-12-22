package repositories

import (
	"context"
	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/utils/pointer"
	"time"
)

type Project struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	TenantID uuid.UUID `index:"ix_projects_tenant_id_slug,unique"`
	Tenant   linq.ManyToOne[Tenant]

	Slug        string `index:"ix_projects_tenant_id_slug,unique"`
	DisplayName string
	Description *string
}

func (Project) TableName() string { return "projects" }

func NewProject(tenantID uuid.UUID, slug string, displayName string) *Project {
	now := time.Now()
	return &Project{
		ID:          uuid.New(),
		CreatedAt:   now,
		UpdatedAt:   now,
		TenantID:    tenantID,
		Slug:        slug,
		DisplayName: displayName,
	}
}

type ProjectFilter struct {
	tenantId *uuid.UUID
	id       *uuid.UUID
	slug     *string
}

func NewProjectFilter() *ProjectFilter {
	return &ProjectFilter{}
}

func (f *ProjectFilter) clone() *ProjectFilter {
	cloned := *f
	return &cloned
}

func (f *ProjectFilter) ById(id uuid.UUID) *ProjectFilter {
	cloned := f.clone()
	cloned.id = &id
	return cloned
}

func (f *ProjectFilter) HasId() bool {
	return f.id != nil
}

func (f *ProjectFilter) GetId() uuid.UUID {
	return pointer.DerefOrZero(f.id)
}

func (f *ProjectFilter) ByTenantId(tenantId uuid.UUID) *ProjectFilter {
	cloned := f.clone()
	cloned.tenantId = &tenantId
	return cloned
}

func (f *ProjectFilter) HasTenantId() bool {
	return f.tenantId != nil
}

func (f *ProjectFilter) GetTenantId() uuid.UUID {
	return pointer.DerefOrZero(f.tenantId)
}

func (f *ProjectFilter) BySlug(slug string) *ProjectFilter {
	cloned := f.clone()
	cloned.slug = &slug
	return cloned
}

func (f *ProjectFilter) HasSlug() bool {
	return f.slug != nil
}

func (f *ProjectFilter) GetSlug() string {
	return pointer.DerefOrZero(f.slug)
}

type ProjectRepository interface {
	Single(ctx context.Context, filter *ProjectFilter) (*Project, error)
	First(ctx context.Context, filter *ProjectFilter) (*Project, error)
	List(ctx context.Context, filter *ProjectFilter) ([]*Project, int, error)
	Insert(project *Project) error
	Delete(project *Project) error
}
