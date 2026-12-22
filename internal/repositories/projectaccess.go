package repositories

import (
	"context"
	"github.com/The127/golinq/linq"
	"github.com/google/uuid"
	"github.com/the127/dockyard/internal/utils/pointer"
	"time"
)

type ProjectAccessRole string

const (
	ProjectAccessRoleAdmin ProjectAccessRole = "admin"
	ProjectAccessRoleUser  ProjectAccessRole = "user"
)

type ProjectAccess struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int `db:",version"`

	ProjectID uuid.UUID `index:"ix_project_accesses_project_id_user_id,unique"`
	Project   linq.ManyToOne[Project]
	UserID    uuid.UUID `index:"ix_project_accesses_project_id_user_id,unique"`
	User      linq.ManyToOne[User]

	Role ProjectAccessRole
}

func (ProjectAccess) TableName() string { return "project_accesses" }

func NewProjectAccess(projectID uuid.UUID, userID uuid.UUID, role ProjectAccessRole) *ProjectAccess {
	now := time.Now()
	return &ProjectAccess{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		ProjectID: projectID,
		UserID:    userID,
		Role:      role,
	}
}

type ProjectAccessFilter struct {
	id        *uuid.UUID
	projectId *uuid.UUID
	userId    *uuid.UUID
}

func NewProjectAccessFilter() *ProjectAccessFilter {
	return &ProjectAccessFilter{}
}

func (f *ProjectAccessFilter) clone() *ProjectAccessFilter {
	cloned := *f
	return &cloned
}

func (f *ProjectAccessFilter) ById(id uuid.UUID) *ProjectAccessFilter {
	cloned := f.clone()
	cloned.id = &id
	return cloned
}

func (f *ProjectAccessFilter) HasId() bool {
	return f.id != nil
}

func (f *ProjectAccessFilter) GetId() uuid.UUID {
	return pointer.DerefOrZero(f.id)
}

func (f *ProjectAccessFilter) ByProjectId(id uuid.UUID) *ProjectAccessFilter {
	cloned := f.clone()
	cloned.projectId = &id
	return cloned
}

func (f *ProjectAccessFilter) HasProjectId() bool {
	return f.projectId != nil
}

func (f *ProjectAccessFilter) GetProjectId() uuid.UUID {
	return pointer.DerefOrZero(f.projectId)
}

func (f *ProjectAccessFilter) ByUserId(id uuid.UUID) *ProjectAccessFilter {
	cloned := f.clone()
	cloned.userId = &id
	return cloned
}

func (f *ProjectAccessFilter) HasUserId() bool {
	return f.userId != nil
}

func (f *ProjectAccessFilter) GetUserId() uuid.UUID {
	return pointer.DerefOrZero(f.userId)
}

type ProjectAccessRepository interface {
	First(ctx context.Context, filter *ProjectAccessFilter) (*ProjectAccess, error)
	Insert(entity *ProjectAccess) error
	Delete(entity *ProjectAccess) error
}
